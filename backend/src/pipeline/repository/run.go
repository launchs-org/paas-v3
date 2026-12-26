package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
)

// InsertRun は、実行(queued)と step の記録を足し、回の番号を決めて返す。request は、runtime に送る内容を暗号化したもの。
// 定義の行をロックして、動いている回が無いことを確かめるので、同じ定義の回は、同時に 2 つできない(一意の索引でも守る)。
func (repo *PipelineRepository) InsertRun(ctx context.Context, run model.Run, request []byte) (model.Run, error) {
	transactionError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if lockError := lockPipeline(transaction, run.PipelineID); lockError != nil {
			return lockError
		}
		var inFlight int64
		if countError := transaction.Table("pipeline_runs").Where("pipeline_id = ? AND state IN ('queued', 'starting', 'running')", run.PipelineID).Count(&inFlight).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if inFlight > 0 {
			return ErrRunInFlight
		}
		counter := `INSERT INTO pipeline_counters (project_id, name, last_number) VALUES (?, ?, 1)
			ON CONFLICT (project_id, name) DO UPDATE SET last_number = pipeline_counters.last_number + 1 RETURNING last_number`
		if numberError := transaction.Raw(counter, run.ProjectID, run.PipelineName).Row().Scan(&run.Number); numberError != nil {
			return fmt.Errorf("回の番号を決められません: %w", numberError)
		}
		statement := `INSERT INTO pipeline_runs (id, pipeline_id, project_id, user_id, pipeline_name, number, state, cpu_millis, memory_mb, workspace_mb, request, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
		execError := transaction.Exec(statement, run.ID, run.PipelineID, run.ProjectID, run.UserID, run.PipelineName, run.Number, run.State,
			run.CPUMillis, run.MemoryMB, run.WorkspaceMB, request, run.CreatedAt, run.CreatedAt).Error
		if execError != nil {
			return fmt.Errorf("実行を足せません: %w", execError)
		}
		for position, step := range run.Steps {
			insert := "INSERT INTO pipeline_run_steps (run_id, position, name, spec_name, command, state) VALUES (?, ?, ?, ?, ?, ?)"
			if stepError := transaction.Exec(insert, run.ID, position, step.Name, step.SpecName, step.Command, step.State).Error; stepError != nil {
				return fmt.Errorf("step の記録を足せません: %w", stepError)
			}
		}
		return nil
	})
	return run, transactionError
}

// Request は、runtime に送る内容(暗号化したもの)を返す。
func (repo *PipelineRepository) Request(ctx context.Context, runID string) ([]byte, error) {
	var request []byte
	scanError := repo.database.WithContext(ctx).Raw("SELECT request FROM pipeline_runs WHERE id = ?", runID).Row().Scan(&request)
	if errors.Is(scanError, sql.ErrNoRows) || (scanError == nil && request == nil) {
		return nil, ErrNotFound
	}
	if scanError != nil {
		return nil, fmt.Errorf("実行を読めません: %w", scanError)
	}
	return request, nil
}

// DeleteQueued は、まだ上限を確保していない(queued)記録を消す(動かせないと分かった実行を、記録に残さないため)。
func (repo *PipelineRepository) DeleteQueued(ctx context.Context, runID string) error {
	if deleteError := repo.database.WithContext(ctx).Exec("DELETE FROM pipeline_runs WHERE id = ? AND state = 'queued'", runID).Error; deleteError != nil {
		return fmt.Errorf("実行を消せません: %w", deleteError)
	}
	return nil
}

// FindRun は、定義の中の実行を ID で探す。他の定義のものは、無いのと同じ ErrNotFound。
func (repo *PipelineRepository) FindRun(ctx context.Context, pipelineID string, runID string) (model.Run, error) {
	if !ids.Valid(runID) {
		return model.Run{}, ErrNotFound
	}
	runs, listError := repo.loadRuns(ctx, "SELECT "+runColumns+" FROM pipeline_runs WHERE id = ? AND pipeline_id = ?", runID, pipelineID)
	if listError != nil {
		return model.Run{}, listError
	}
	if len(runs) == 0 {
		return model.Run{}, ErrNotFound
	}
	return runs[0], nil
}

// ListRuns は、定義の実行を、新しい順に返す。
func (repo *PipelineRepository) ListRuns(ctx context.Context, pipelineID string, limit int) ([]model.Run, error) {
	return repo.loadRuns(ctx, "SELECT "+runColumns+" FROM pipeline_runs WHERE pipeline_id = ? ORDER BY created_at DESC, number DESC LIMIT ?", pipelineID, limit)
}

// LastRuns は、定義ごとの、いちばん新しい実行を返す(一覧に添える)。
func (repo *PipelineRepository) LastRuns(ctx context.Context, projectID string) (map[string]model.Run, error) {
	query := "SELECT DISTINCT ON (pipeline_id) " + runColumns + " FROM pipeline_runs WHERE project_id = ? ORDER BY pipeline_id, created_at DESC, number DESC"
	runs, listError := repo.loadRuns(ctx, query, projectID)
	if listError != nil {
		return nil, listError
	}
	last := make(map[string]model.Run, len(runs))
	for _, run := range runs {
		last[run.PipelineID] = run
	}
	return last, nil
}

// Open は、見回りが進める実行を返す: 一定の時間更新が無い queued と starting(落ちた後の続き)、running、runtime に残っている終わった実行。
func (repo *PipelineRepository) Open(ctx context.Context, staleBefore time.Time, limit int) ([]model.Run, error) {
	query := `SELECT ` + runColumns + ` FROM pipeline_runs
		WHERE (state IN ('queued', 'starting') AND updated_at < ?) OR state = 'running' OR (state NOT IN ('queued', 'starting', 'running') AND NOT cleaned)
		ORDER BY updated_at LIMIT ?`
	return repo.loadRuns(ctx, query, staleBefore, limit)
}

// UnfinishedRuns は、定義の、runtime に残っている実行を返す(定義を消す前に片付ける)。
func (repo *PipelineRepository) UnfinishedRuns(ctx context.Context, pipelineID string) ([]model.Run, error) {
	return repo.loadRuns(ctx, "SELECT "+runColumns+" FROM pipeline_runs WHERE pipeline_id = ? AND NOT cleaned", pipelineID)
}

// loadRuns は、問い合わせに合う実行を、step と一緒に読む。
func (repo *PipelineRepository) loadRuns(ctx context.Context, query string, arguments ...any) ([]model.Run, error) {
	database := repo.database.WithContext(ctx)
	var rows []runRow
	if listError := database.Raw(query, arguments...).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("実行を読めません: %w", listError)
	}
	if len(rows) == 0 {
		return []model.Run{}, nil
	}
	runIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		runIDs = append(runIDs, row.ID)
	}
	var steps []runStepRow
	stepQuery := `SELECT run_id, name, spec_name, command, state, reason, exit_code, output, runtime_workload_id, finished_at
		FROM pipeline_run_steps WHERE run_id IN ? ORDER BY run_id, position`
	if stepsError := database.Raw(stepQuery, runIDs).Scan(&steps).Error; stepsError != nil {
		return nil, fmt.Errorf("step の記録を読めません: %w", stepsError)
	}
	byRun := map[string][]model.RunStep{}
	for _, step := range steps {
		byRun[step.RunID] = append(byRun[step.RunID], step.toModel())
	}
	runs := make([]model.Run, 0, len(rows))
	for _, row := range rows {
		run := row.toModel()
		run.Steps = byRun[row.ID]
		runs = append(runs, run)
	}
	return runs, nil
}

// MarkStarting は、queued の実行を starting にする(確保する量を、利用者の上限に数え始める)。
func (repo *PipelineRepository) MarkStarting(ctx context.Context, runID string) (bool, error) {
	result := repo.database.WithContext(ctx).Exec("UPDATE pipeline_runs SET state = 'starting', updated_at = ? WHERE id = ? AND state = 'queued'", repo.clock(), runID)
	if result.Error != nil {
		return false, fmt.Errorf("実行を更新できません: %w", result.Error)
	}
	return result.RowsAffected > 0, nil
}

// Touch は、見回りが続きを試みたことを記録する(同じ実行を、すぐに何度も試さないため)。
func (repo *PipelineRepository) Touch(ctx context.Context, runID string) error {
	if execError := repo.database.WithContext(ctx).Exec("UPDATE pipeline_runs SET updated_at = ? WHERE id = ?", repo.clock(), runID).Error; execError != nil {
		return fmt.Errorf("実行を更新できません: %w", execError)
	}
	return nil
}

// Record は、実行の今の様子(状態と step)を記録する。from の状態のときだけ書き、書いたら true。
// runtime に作った後は、送る内容(秘密の値を含む)は要らないので消す。
func (repo *PipelineRepository) Record(ctx context.Context, run model.Run, from []string) (bool, error) {
	recorded := false
	transactionError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		statement := `UPDATE pipeline_runs SET state = ?, reason = ?, runtime_pipeline_id = COALESCE(?::uuid, runtime_pipeline_id), request = NULL,
			started_at = ?, finished_at = ?, cleaned = ?, updated_at = ? WHERE id = ? AND state IN ?`
		result := transaction.Exec(statement, run.State, run.Reason, idOrNil(run.RuntimePipelineID), timeOrNil(run.StartedAt), timeOrNil(run.FinishedAt),
			run.Cleaned, repo.clock(), run.ID, from)
		if result.Error != nil {
			return fmt.Errorf("実行を記録できません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}
		recorded = true
		for position, step := range run.Steps {
			update := `UPDATE pipeline_run_steps SET state = ?, reason = ?, exit_code = ?, output = ?, runtime_workload_id = COALESCE(?::uuid, runtime_workload_id), finished_at = ?
				WHERE run_id = ? AND position = ?`
			stepError := transaction.Exec(update, step.State, step.Reason, step.ExitCode, step.Output, idOrNil(step.RuntimeWorkloadID), timeOrNil(step.FinishedAt), run.ID, position).Error
			if stepError != nil {
				return fmt.Errorf("step の結果を記録できません: %w", stepError)
			}
		}
		return nil
	})
	return recorded && transactionError == nil, transactionError
}

// MarkCleaned は、runtime のパイプラインを消し終えたと記録する。
func (repo *PipelineRepository) MarkCleaned(ctx context.Context, runID string) error {
	statement := "UPDATE pipeline_runs SET cleaned = true, updated_at = ? WHERE id = ? AND state NOT IN ('queued', 'starting', 'running')"
	if execError := repo.database.WithContext(ctx).Exec(statement, repo.clock(), runID).Error; execError != nil {
		return fmt.Errorf("実行を更新できません: %w", execError)
	}
	return nil
}

// Prune は、定義の、終わって片付け済みの実行のうち、新しい keep 件より古いものを消す。
func (repo *PipelineRepository) Prune(ctx context.Context, pipelineID string, keep int) error {
	statement := `DELETE FROM pipeline_runs WHERE pipeline_id = ? AND state NOT IN ('queued', 'starting', 'running') AND cleaned
		AND id NOT IN (SELECT id FROM pipeline_runs WHERE pipeline_id = ? ORDER BY created_at DESC, number DESC LIMIT ?)`
	if pruneError := repo.database.WithContext(ctx).Exec(statement, pipelineID, pipelineID, keep).Error; pruneError != nil {
		return fmt.Errorf("古い実行を消せません: %w", pruneError)
	}
	return nil
}
