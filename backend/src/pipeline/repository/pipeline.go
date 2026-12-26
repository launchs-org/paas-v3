package repository

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
)

// 呼び出し側が errors.Is で見分けるエラー。
var (
	// ErrNotFound は、定義か実行が無いとき。
	ErrNotFound = errors.New("見つかりません")
	// ErrNameTaken は、同じ名前の定義がプロジェクトにあるとき。
	ErrNameTaken = errors.New("同じ名前のパイプラインがすでにあります")
	// ErrTooMany は、プロジェクトの定義の数が上限のとき。
	ErrTooMany = errors.New("パイプラインの数が上限です")
	// ErrRunInFlight は、動いている(動かし始める)実行があるとき。
	ErrRunInFlight = errors.New("前の回がまだ動いています")
	// ErrRunsLeft は、runtime のパイプラインが残っている実行があるとき(消してから定義を消す)。
	ErrRunsLeft = errors.New("runtime に残っている実行があります")
	// ErrSpecGone は、step の spec が、保存する間に消されたとき。
	ErrSpecGone = errors.New("spec が見つかりません")
)

// PipelineRepository は、パイプラインのテーブルを読み書きする。
type PipelineRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewPipelineRepository は、リポジトリを作る。
func NewPipelineRepository(database *gorm.DB, clock func() time.Time) *PipelineRepository {
	return &PipelineRepository{database: database, clock: clock}
}

// pipelineColumns は、定義の列の並び。
const pipelineColumns = "id, project_id, user_id, name, kind, timeout_seconds, workspace_mb, workspace_path, created_at, updated_at"

// Create は、定義と step を足す。プロジェクトごとの数の上限と、名前の重なりを、同じトランザクションで確かめる。
func (repo *PipelineRepository) Create(ctx context.Context, pipeline model.Pipeline) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if lockError := transaction.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "pipelines|"+pipeline.ProjectID).Error; lockError != nil {
			return fmt.Errorf("ロックを取れません: %w", lockError)
		}
		var count int64
		if countError := transaction.Table("pipelines").Where("project_id = ?", pipeline.ProjectID).Count(&count).Error; countError != nil {
			return fmt.Errorf("パイプラインを数えられません: %w", countError)
		}
		if count >= model.MaxPipelinesPerProject {
			return ErrTooMany
		}
		statement := "INSERT INTO pipelines (" + pipelineColumns + ") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
		kind := cmp.Or(pipeline.Kind, model.KindUser)
		execError := transaction.Exec(statement, pipeline.ID, pipeline.ProjectID, pipeline.UserID, pipeline.Name, kind, pipeline.TimeoutSeconds, pipeline.WorkspaceMB,
			pipeline.WorkspacePath, pipeline.CreatedAt, pipeline.UpdatedAt).Error
		if errors.Is(execError, gorm.ErrDuplicatedKey) {
			return ErrNameTaken
		}
		if execError != nil {
			return fmt.Errorf("パイプラインを足せません: %w", execError)
		}
		return insertSteps(transaction, pipeline)
	})
}

// Update は、定義の内容と step を置き換える。
func (repo *PipelineRepository) Update(ctx context.Context, pipeline model.Pipeline) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		statement := "UPDATE pipelines SET name = ?, timeout_seconds = ?, workspace_mb = ?, workspace_path = ?, updated_at = ? WHERE id = ?"
		result := transaction.Exec(statement, pipeline.Name, pipeline.TimeoutSeconds, pipeline.WorkspaceMB, pipeline.WorkspacePath, pipeline.UpdatedAt, pipeline.ID)
		if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
			return ErrNameTaken
		}
		if result.Error != nil {
			return fmt.Errorf("パイプラインを更新できません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		if deleteError := transaction.Exec("DELETE FROM pipeline_steps WHERE pipeline_id = ?", pipeline.ID).Error; deleteError != nil {
			return fmt.Errorf("step を置き換えられません: %w", deleteError)
		}
		return insertSteps(transaction, pipeline)
	})
}

// insertSteps は、定義の step を順に足す。
func insertSteps(transaction *gorm.DB, pipeline model.Pipeline) error {
	statement := `INSERT INTO pipeline_steps (pipeline_id, position, name, spec_id, command, cpu_millis, memory_mb, retries, timeout_seconds, volumes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	for position, step := range pipeline.Steps {
		execError := transaction.Exec(statement, pipeline.ID, position, step.Name, step.SpecID, step.Command, step.CPUMillis, step.MemoryMB, step.Retries, step.TimeoutSeconds, volumesOf(step)).Error
		if errors.Is(execError, gorm.ErrForeignKeyViolated) {
			return ErrSpecGone
		}
		if execError != nil {
			return fmt.Errorf("step を足せません: %w", execError)
		}
	}
	return nil
}

// Find は、プロジェクトの中の定義を ID で探す。他のプロジェクトのものは、無いのと同じ ErrNotFound。
func (repo *PipelineRepository) Find(ctx context.Context, projectID string, pipelineID string) (model.Pipeline, error) {
	if !ids.Valid(pipelineID) {
		return model.Pipeline{}, ErrNotFound
	}
	pipelines, listError := repo.load(ctx, "id = ? AND project_id = ?", pipelineID, projectID)
	if listError != nil {
		return model.Pipeline{}, listError
	}
	if len(pipelines) == 0 {
		return model.Pipeline{}, ErrNotFound
	}
	return pipelines[0], nil
}

// List は、プロジェクトの定義を、作った順に返す。
func (repo *PipelineRepository) List(ctx context.Context, projectID string) ([]model.Pipeline, error) {
	return repo.load(ctx, "project_id = ?", projectID)
}

// load は、条件に合う定義を、step と一緒に読む。
func (repo *PipelineRepository) load(ctx context.Context, condition string, arguments ...any) ([]model.Pipeline, error) {
	database := repo.database.WithContext(ctx)
	var rows []pipelineRow
	query := "SELECT " + pipelineColumns + " FROM pipelines WHERE " + condition + " ORDER BY created_at, id"
	if listError := database.Raw(query, arguments...).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("パイプラインを読めません: %w", listError)
	}
	if len(rows) == 0 {
		return []model.Pipeline{}, nil
	}
	pipelineIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		pipelineIDs = append(pipelineIDs, row.ID)
	}
	var steps []stepRow
	stepQuery := `SELECT s.pipeline_id, s.name, s.spec_id, specs.name AS spec_name, s.command, s.cpu_millis, s.memory_mb, s.retries, s.timeout_seconds, s.volumes
		FROM pipeline_steps s JOIN specs ON specs.id = s.spec_id WHERE s.pipeline_id IN ? ORDER BY s.pipeline_id, s.position`
	if stepsError := database.Raw(stepQuery, pipelineIDs).Scan(&steps).Error; stepsError != nil {
		return nil, fmt.Errorf("step を読めません: %w", stepsError)
	}
	byPipeline := map[string][]model.Step{}
	for _, step := range steps {
		byPipeline[step.PipelineID] = append(byPipeline[step.PipelineID], step.toModel())
	}
	pipelines := make([]model.Pipeline, 0, len(rows))
	for _, row := range rows {
		pipeline := row.toModel()
		pipeline.Steps = byPipeline[row.ID]
		pipelines = append(pipelines, pipeline)
	}
	return pipelines, nil
}

// Delete は、定義を消す(実行の記録も一緒に消える)。動いている実行があれば ErrRunInFlight、runtime に残っている実行があれば ErrRunsLeft。
// 定義の行をロックして確かめるので、消す間に新しい実行が作られることはない。
func (repo *PipelineRepository) Delete(ctx context.Context, pipelineID string) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if lockError := lockPipeline(transaction, pipelineID); lockError != nil {
			return lockError
		}
		var inFlight, left int64
		if countError := transaction.Table("pipeline_runs").Where("pipeline_id = ? AND state IN ('queued', 'starting', 'running')", pipelineID).Count(&inFlight).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if inFlight > 0 {
			return ErrRunInFlight
		}
		if countError := transaction.Table("pipeline_runs").Where("pipeline_id = ? AND NOT cleaned", pipelineID).Count(&left).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if left > 0 {
			return ErrRunsLeft
		}
		if deleteError := transaction.Exec("DELETE FROM pipelines WHERE id = ?", pipelineID).Error; deleteError != nil {
			return fmt.Errorf("パイプラインを消せません: %w", deleteError)
		}
		return nil
	})
}

// lockPipeline は、定義の行をロックする。無ければ ErrNotFound。
func lockPipeline(transaction *gorm.DB, pipelineID string) error {
	var locked []string
	if lockError := transaction.Raw("SELECT id FROM pipelines WHERE id = ? FOR UPDATE", pipelineID).Scan(&locked).Error; lockError != nil {
		return fmt.Errorf("パイプラインをロックできません: %w", lockError)
	}
	if len(locked) == 0 {
		return ErrNotFound
	}
	return nil
}

// SharedVolumeNames は、プロジェクトの共有のボリュームの名前を返す(専有のボリュームは、1 つの Workload からしかつなげないため、step には付けない)。
func (repo *PipelineRepository) SharedVolumeNames(ctx context.Context, projectID string) (map[string]bool, error) {
	var names []string
	if listError := repo.database.WithContext(ctx).Raw("SELECT name FROM volumes WHERE project_id = ? AND shared", projectID).Scan(&names).Error; listError != nil {
		return nil, fmt.Errorf("共有のボリュームを読めません: %w", listError)
	}
	shared := make(map[string]bool, len(names))
	for _, name := range names {
		shared[name] = true
	}
	return shared, nil
}

// RunExclusive は、他の backend が同時に動かさないように、アドバイザリロックを取れたときだけ work を行う。
func (repo *PipelineRepository) RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var locked bool
		if scanError := transaction.Raw("SELECT pg_try_advisory_xact_lock(?)", key).Row().Scan(&locked); scanError != nil {
			return fmt.Errorf("ロックを取れません: %w", scanError)
		}
		if !locked {
			return nil
		}
		return work(ctx)
	})
}
