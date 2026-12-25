package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/job/model"
)

// 呼び出し側が errors.Is で見分けるエラー。
var (
	// ErrNotFound は、ジョブか実行が無いとき。
	ErrNotFound = errors.New("見つかりません")
	// ErrNameTaken は、同じ名前のジョブがプロジェクトにあるとき。
	ErrNameTaken = errors.New("同じ名前のジョブがすでにあります")
	// ErrTooMany は、プロジェクトのジョブの数が上限のとき。
	ErrTooMany = errors.New("ジョブの数が上限です")
	// ErrRunInFlight は、動いている(動かし始める)実行があるとき。
	ErrRunInFlight = errors.New("前の回がまだ動いています")
	// ErrRunsLeft は、runtime の job が残っている実行があるとき(消してからジョブを消す)。
	ErrRunsLeft = errors.New("runtime に残っている実行があります")
)

// JobRepository は、jobs と job_runs を読み書きする。
type JobRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewJobRepository は、リポジトリを作る。
func NewJobRepository(database *gorm.DB, clock func() time.Time) *JobRepository {
	return &JobRepository{database: database, clock: clock}
}

// jobSelect は、ジョブの読み出しの SELECT(ワークロードの台帳と突き合わせる)。
const jobSelect = `SELECT j.id, j.project_id, j.user_id, j.name, j.spec_id, j.spec_name, j.cpu_millis, j.memory_mb, j.volumes, j.command, j.schedule_kind, j.run_at, j.hour, j.minute, j.weekday,
	j.cron, j.enabled, j.next_run_at, j.created_at, j.updated_at, j.spec_id IS NOT NULL AS spec_exists
	FROM jobs j`

// Create は、ジョブを足す。プロジェクトごとの数の上限と、名前の重なりを、同じトランザクションで確かめる。
func (repo *JobRepository) Create(ctx context.Context, job model.Job) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if lockError := transaction.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "jobs|"+job.ProjectID).Error; lockError != nil {
			return fmt.Errorf("ロックを取れません: %w", lockError)
		}
		var count int64
		if countError := transaction.Table("jobs").Where("project_id = ?", job.ProjectID).Count(&count).Error; countError != nil {
			return fmt.Errorf("ジョブを数えられません: %w", countError)
		}
		if count >= model.MaxJobsPerProject {
			return ErrTooMany
		}
		columns := columnsOf(job.Schedule)
		statement := `INSERT INTO jobs (id, project_id, user_id, name, spec_id, spec_name, cpu_millis, memory_mb, volumes, command, schedule_kind, run_at, hour, minute, weekday, cron,
			enabled, next_run_at, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		execError := transaction.Exec(statement, job.ID, job.ProjectID, job.UserID, job.Name, job.SpecID, job.SpecName, job.CPUMillis, job.MemoryMB, volumesOf(job), job.Command, job.Schedule.Kind,
			columns.RunAt, columns.Hour, columns.Minute, columns.Weekday, job.Schedule.Cron, job.Enabled, nextOrNil(job.NextRunAt), job.CreatedAt, job.UpdatedAt).Error
		if errors.Is(execError, gorm.ErrDuplicatedKey) {
			return ErrNameTaken
		}
		if execError != nil {
			return fmt.Errorf("ジョブを足せません: %w", execError)
		}
		return nil
	})
}

// Update は、ジョブの内容と次の時刻を書き換える(名前の重なりは ErrNameTaken)。
func (repo *JobRepository) Update(ctx context.Context, job model.Job) error {
	columns := columnsOf(job.Schedule)
	statement := `UPDATE jobs SET name = ?, spec_id = ?, spec_name = ?, cpu_millis = ?, memory_mb = ?, volumes = ?, command = ?, schedule_kind = ?, run_at = ?, hour = ?, minute = ?, weekday = ?, cron = ?,
		enabled = ?, next_run_at = ?, updated_at = ? WHERE id = ?`
	result := repo.database.WithContext(ctx).Exec(statement, job.Name, nullable(job.SpecID), job.SpecName, job.CPUMillis, job.MemoryMB, volumesOf(job), job.Command, job.Schedule.Kind, columns.RunAt, columns.Hour,
		columns.Minute, columns.Weekday, job.Schedule.Cron, job.Enabled, nextOrNil(job.NextRunAt), job.UpdatedAt, job.ID)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return ErrNameTaken
	}
	if result.Error != nil {
		return fmt.Errorf("ジョブを更新できません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Find は、プロジェクトの中のジョブを ID で探す。他のプロジェクトのものは、無いのと同じ ErrNotFound。
func (repo *JobRepository) Find(ctx context.Context, projectID string, jobID string) (model.Job, bool, error) {
	if !ids.Valid(jobID) {
		return model.Job{}, false, ErrNotFound
	}
	var rows []jobRow
	if findError := repo.database.WithContext(ctx).Raw(jobSelect+" WHERE j.id = ? AND j.project_id = ?", jobID, projectID).Scan(&rows).Error; findError != nil {
		return model.Job{}, false, fmt.Errorf("ジョブを読めません: %w", findError)
	}
	if len(rows) == 0 {
		return model.Job{}, false, ErrNotFound
	}
	return rows[0].toModel(), rows[0].SpecExists, nil
}

// FindByID は、持ち主を確かめずに、ジョブを ID で探す(見回りが使う)。
func (repo *JobRepository) FindByID(ctx context.Context, jobID string) (model.Job, error) {
	var rows []jobRow
	if findError := repo.database.WithContext(ctx).Raw(jobSelect+" WHERE j.id = ?", jobID).Scan(&rows).Error; findError != nil {
		return model.Job{}, fmt.Errorf("ジョブを読めません: %w", findError)
	}
	if len(rows) == 0 {
		return model.Job{}, ErrNotFound
	}
	return rows[0].toModel(), nil
}

// Listed は、一覧の 1 件(ジョブと、ワークロードが今もあるか)。
type Listed struct {
	// Job は、ジョブ。SpecExists は、写す元のワークロードが今もあるか。
	Job        model.Job
	SpecExists bool
}

// List は、プロジェクトのジョブを、作った順に返す。
func (repo *JobRepository) List(ctx context.Context, projectID string) ([]Listed, error) {
	var rows []jobRow
	if listError := repo.database.WithContext(ctx).Raw(jobSelect+" WHERE j.project_id = ? ORDER BY j.created_at, j.id", projectID).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("ジョブの一覧を読めません: %w", listError)
	}
	listed := make([]Listed, 0, len(rows))
	for _, row := range rows {
		listed = append(listed, Listed{Job: row.toModel(), SpecExists: row.SpecExists})
	}
	return listed, nil
}

// Due は、次の時刻が now 以前で、動かしているジョブを、古い順に返す。
func (repo *JobRepository) Due(ctx context.Context, now time.Time, limit int) ([]model.Job, error) {
	var rows []jobRow
	listError := repo.database.WithContext(ctx).Raw(jobSelect+" WHERE j.enabled AND j.next_run_at IS NOT NULL AND j.next_run_at <= ? ORDER BY j.next_run_at LIMIT ?", now, limit).Scan(&rows).Error
	if listError != nil {
		return nil, fmt.Errorf("時刻が来たジョブを読めません: %w", listError)
	}
	jobs := make([]model.Job, 0, len(rows))
	for _, row := range rows {
		jobs = append(jobs, row.toModel())
	}
	return jobs, nil
}

// Delete は、ジョブを消す(実行の記録も一緒に消える)。動いている実行があれば ErrRunInFlight、runtime の job が残っている実行があれば ErrRunsLeft。
// ジョブの行をロックして確かめるので、消す間に新しい実行が作られることはない。
func (repo *JobRepository) Delete(ctx context.Context, jobID string) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var locked []string
		if lockError := transaction.Raw("SELECT id FROM jobs WHERE id = ? FOR UPDATE", jobID).Scan(&locked).Error; lockError != nil {
			return fmt.Errorf("ジョブをロックできません: %w", lockError)
		}
		if len(locked) == 0 {
			return ErrNotFound
		}
		var inFlight, left int64
		if countError := transaction.Table("job_runs").Where("job_id = ? AND state IN ('queued', 'starting', 'running')", jobID).Count(&inFlight).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if inFlight > 0 {
			return ErrRunInFlight
		}
		if countError := transaction.Table("job_runs").Where("job_id = ? AND NOT cleaned", jobID).Count(&left).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if left > 0 {
			return ErrRunsLeft
		}
		if deleteError := transaction.Exec("DELETE FROM jobs WHERE id = ?", jobID).Error; deleteError != nil {
			return fmt.Errorf("ジョブを消せません: %w", deleteError)
		}
		return nil
	})
}

// SharedVolumeNames は、プロジェクトの共有のボリュームの名前を返す(専有のボリュームは、1 つのワークロードからしかつなげないため、ジョブには付けない)。
func (repo *JobRepository) SharedVolumeNames(ctx context.Context, projectID string) (map[string]bool, error) {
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

// RunExclusive は、他の backend が同時に動かさないように、アドバイザリロックを取れたときだけ work を行う(見回りを 1 つの backend だけで進めるため)。
func (repo *JobRepository) RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error {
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
