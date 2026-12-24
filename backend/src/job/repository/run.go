package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/job/model"
)

// insertRun は、実行の行を足す(ON CONFLICT DO NOTHING で、同じ予定の回の二重の作成を無視する)。足したら true。
func insertRun(transaction *gorm.DB, run model.Run) (bool, error) {
	var scheduledFor *time.Time
	if !run.ScheduledFor.IsZero() {
		utc := run.ScheduledFor.UTC()
		scheduledFor = &utc
	}
	statement := `INSERT INTO job_runs (id, job_id, project_id, user_id, job_name, workload_name, command, trigger, scheduled_for, state, reason, created_at, updated_at,
		finished_at, cleaned) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`
	var finishedAt *time.Time
	if run.State == model.RunSkipped {
		finishedAt = &run.CreatedAt
	}
	// 飛ばした回は、runtime に何も作らないので、最初から片付け済み。
	result := transaction.Exec(statement, run.ID, run.JobID, run.ProjectID, run.UserID, run.JobName, run.WorkloadName, run.Command, run.Trigger, scheduledFor, run.State,
		run.Reason, run.CreatedAt, run.CreatedAt, finishedAt, run.State == model.RunSkipped)
	if result.Error != nil {
		return false, fmt.Errorf("実行を足せません: %w", result.Error)
	}
	return result.RowsAffected > 0, nil
}

// Advance は、予定の時刻(due)に来たジョブを取り、次の時刻へ進めて、この回の記録(run)を足す。取れたら true。
// 次の時刻が due のままのときだけ進める(条件つきの UPDATE)ので、backend が 2 つ動いても、取れるのは 1 つだけ。
// run が queued で、前の回がまだ動いていたら、skipped の記録に変えて足す。同じ予定の回は、(job_id, scheduled_for) の一意の制約で、2 度は足せない。
func (repo *JobRepository) Advance(ctx context.Context, jobID string, due time.Time, next time.Time, run model.Run) (model.Run, bool, error) {
	claimed := false
	transactionError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		update := transaction.Exec("UPDATE jobs SET next_run_at = ?, updated_at = ? WHERE id = ? AND enabled AND next_run_at = ?", nextOrNil(next), run.CreatedAt, jobID, due.UTC())
		if update.Error != nil {
			return fmt.Errorf("次の時刻へ進められません: %w", update.Error)
		}
		if update.RowsAffected == 0 {
			return nil
		}
		claimed = true
		if run.State == model.RunQueued {
			var inFlight int64
			if countError := transaction.Table("job_runs").Where("job_id = ? AND state IN ('queued', 'starting', 'running')", jobID).Count(&inFlight).Error; countError != nil {
				return fmt.Errorf("実行を数えられません: %w", countError)
			}
			if inFlight > 0 {
				run.State, run.Reason = model.RunSkipped, "前の回がまだ動いていたため、飛ばしました"
			}
		}
		_, insertError := insertRun(transaction, run)
		return insertError
	})
	return run, claimed && transactionError == nil, transactionError
}

// InsertManual は、「今すぐ実行」の記録(queued)を足す。動いている(動かし始める)回があれば ErrRunInFlight。
func (repo *JobRepository) InsertManual(ctx context.Context, run model.Run) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var inFlight int64
		if countError := transaction.Table("job_runs").Where("job_id = ? AND state IN ('queued', 'starting', 'running')", run.JobID).Count(&inFlight).Error; countError != nil {
			return fmt.Errorf("実行を数えられません: %w", countError)
		}
		if inFlight > 0 {
			return ErrRunInFlight
		}
		inserted, insertError := insertRun(transaction, run)
		if insertError != nil {
			return insertError
		}
		if !inserted {
			// 数えた後に、別の要求が足した(動いている回の一意の制約に当たった)。
			return ErrRunInFlight
		}
		return nil
	})
}

// DeleteQueued は、まだ上限を確保していない(queued)記録を消す(動かせないと分かった「今すぐ実行」を、記録に残さないため)。
func (repo *JobRepository) DeleteQueued(ctx context.Context, runID string) error {
	if deleteError := repo.database.WithContext(ctx).Exec("DELETE FROM job_runs WHERE id = ? AND state = 'queued'", runID).Error; deleteError != nil {
		return fmt.Errorf("実行を消せません: %w", deleteError)
	}
	return nil
}

// FindRun は、ジョブの中の実行を ID で探す。他のジョブのものは、無いのと同じ ErrNotFound。
func (repo *JobRepository) FindRun(ctx context.Context, jobID string, runID string) (model.Run, error) {
	if !ids.Valid(runID) {
		return model.Run{}, ErrNotFound
	}
	var rows []runRow
	if findError := repo.database.WithContext(ctx).Raw("SELECT "+runColumns+" FROM job_runs WHERE id = ? AND job_id = ?", runID, jobID).Scan(&rows).Error; findError != nil {
		return model.Run{}, fmt.Errorf("実行を読めません: %w", findError)
	}
	if len(rows) == 0 {
		return model.Run{}, ErrNotFound
	}
	return rows[0].toModel(), nil
}

// ListRuns は、ジョブの実行を、新しい順に返す。
func (repo *JobRepository) ListRuns(ctx context.Context, jobID string, limit int) ([]model.Run, error) {
	return repo.listRuns(ctx, "job_id = ?", jobID, limit)
}

// ListProjectRuns は、プロジェクトの全部のジョブの実行を、新しい順に返す。
func (repo *JobRepository) ListProjectRuns(ctx context.Context, projectID string, limit int) ([]model.Run, error) {
	return repo.listRuns(ctx, "project_id = ?", projectID, limit)
}

// listRuns は、条件に合う実行を、新しい順に返す。
func (repo *JobRepository) listRuns(ctx context.Context, condition string, value string, limit int) ([]model.Run, error) {
	var rows []runRow
	query := "SELECT " + runColumns + " FROM job_runs WHERE " + condition + " ORDER BY created_at DESC, id DESC LIMIT ?"
	if listError := repo.database.WithContext(ctx).Raw(query, value, limit).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("実行の一覧を読めません: %w", listError)
	}
	runs := make([]model.Run, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, row.toModel())
	}
	return runs, nil
}

// LastRuns は、ジョブごとの、いちばん新しい実行を返す(ジョブの一覧に添える)。
func (repo *JobRepository) LastRuns(ctx context.Context, projectID string) (map[string]model.Run, error) {
	var rows []runRow
	query := "SELECT DISTINCT ON (job_id) " + runColumns + " FROM job_runs WHERE project_id = ? ORDER BY job_id, created_at DESC, id DESC"
	if listError := repo.database.WithContext(ctx).Raw(query, projectID).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("直近の実行を読めません: %w", listError)
	}
	last := make(map[string]model.Run, len(rows))
	for _, row := range rows {
		last[row.JobID] = row.toModel()
	}
	return last, nil
}

// Open は、見回りが進める実行を返す: 一定の時間更新が無い queued と starting(落ちた後の続き)、running、runtime の job が残っている終わった実行。
func (repo *JobRepository) Open(ctx context.Context, staleBefore time.Time, limit int) ([]model.Run, error) {
	var rows []runRow
	query := `SELECT ` + runColumns + ` FROM job_runs
		WHERE (state IN ('queued', 'starting') AND updated_at < ?) OR state = 'running' OR (state NOT IN ('queued', 'starting', 'running') AND NOT cleaned)
		ORDER BY created_at LIMIT ?`
	if listError := repo.database.WithContext(ctx).Raw(query, staleBefore, limit).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("進める実行を読めません: %w", listError)
	}
	runs := make([]model.Run, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, row.toModel())
	}
	return runs, nil
}

// execRun は、実行の 1 行を、条件つきで更新する。更新できたら true。
func (repo *JobRepository) execRun(ctx context.Context, statement string, arguments ...any) (bool, error) {
	result := repo.database.WithContext(ctx).Exec(statement, arguments...)
	if result.Error != nil {
		return false, fmt.Errorf("実行を更新できません: %w", result.Error)
	}
	return result.RowsAffected > 0, nil
}

// MarkStarting は、queued の実行を、上限を確保した starting にする(CPU とメモリを、利用者の上限に数え始める)。
func (repo *JobRepository) MarkStarting(ctx context.Context, runID string, cpuMillis int, memoryMB int) (bool, error) {
	return repo.execRun(ctx, "UPDATE job_runs SET state = 'starting', cpu_millis = ?, memory_mb = ?, updated_at = ? WHERE id = ? AND state = 'queued'", cpuMillis, memoryMB, repo.clock(), runID)
}

// MarkRunning は、starting の実行を、runtime に作った job の ID と一緒に running にする。
func (repo *JobRepository) MarkRunning(ctx context.Context, runID string, runtimeID string) (bool, error) {
	now := repo.clock()
	return repo.execRun(ctx, "UPDATE job_runs SET state = 'running', runtime_workload_id = ?, started_at = ?, updated_at = ? WHERE id = ? AND state = 'starting'", runtimeID, now, now, runID)
}

// Touch は、見回りが続きを試みたことを記録する(同じ実行を、すぐに何度も試さないため)。
func (repo *JobRepository) Touch(ctx context.Context, runID string) error {
	_, touchError := repo.execRun(ctx, "UPDATE job_runs SET updated_at = ? WHERE id = ?", repo.clock(), runID)
	return touchError
}

// Result は、終わった実行の結果。
type Result struct {
	// State は、終わりの状態(succeeded、failed、cancelled)。
	State string
	// Reason は、理由。ExitCode は、終了コード(分からなければ nil)。
	Reason   string
	ExitCode *int
	// FinishedAt は、終わった時刻。
	FinishedAt time.Time
	// RuntimeWorkloadID は、分かっていれば、runtime に作った job の ID(見つけた迷子を、結果と一緒に記録する)。
	RuntimeWorkloadID string
	// Cleaned は、runtime に消すものが無いとき true(最初から片付け済み)。
	Cleaned bool
}

// Finish は、まだ終わっていない実行を、結果つきで終わらせる。終わらせたら true(すでに誰かが終わらせていれば false)。
// 終わると、上限に数えなくなり、CPU とメモリが空く。
func (repo *JobRepository) Finish(ctx context.Context, runID string, result Result) (bool, error) {
	statement := `UPDATE job_runs SET state = ?, reason = ?, exit_code = ?, finished_at = ?, cleaned = ?, updated_at = ?,
		runtime_workload_id = COALESCE(NULLIF(?, '')::uuid, runtime_workload_id)
		WHERE id = ? AND state IN ('queued', 'starting', 'running')`
	return repo.execRun(ctx, statement, result.State, result.Reason, result.ExitCode, result.FinishedAt.UTC(), result.Cleaned, repo.clock(), result.RuntimeWorkloadID, runID)
}

// SaveLogs は、写したログを保存する(1 回だけ。JSON の配列)。
func (repo *JobRepository) SaveLogs(ctx context.Context, runID string, logs string, truncated bool) error {
	_, saveError := repo.execRun(ctx, "UPDATE job_runs SET logs = ?, logs_truncated = ?, logs_saved_at = ?, updated_at = ? WHERE id = ? AND logs_saved_at IS NULL", logs, truncated, repo.clock(), repo.clock(), runID)
	return saveError
}

// Logs は、写したログ(JSON の配列)を返す。まだ写していなければ ErrNotFound。
func (repo *JobRepository) Logs(ctx context.Context, runID string) (string, error) {
	var logs sql.NullString
	scanError := repo.database.WithContext(ctx).Raw("SELECT logs FROM job_runs WHERE id = ?", runID).Row().Scan(&logs)
	if errors.Is(scanError, sql.ErrNoRows) || (scanError == nil && !logs.Valid) {
		return "", ErrNotFound
	}
	if scanError != nil {
		return "", fmt.Errorf("ログを読めません: %w", scanError)
	}
	return logs.String, nil
}

// MarkCleaned は、runtime の job を消し終えたと記録する。
func (repo *JobRepository) MarkCleaned(ctx context.Context, runID string) error {
	_, markError := repo.execRun(ctx, "UPDATE job_runs SET cleaned = true, updated_at = ? WHERE id = ?", repo.clock(), runID)
	return markError
}

// Prune は、ジョブの、終わって片付け済みの実行のうち、新しい keep 件より古いものを消す。動いているものと、片付けていないものは消さない。
func (repo *JobRepository) Prune(ctx context.Context, jobID string, keep int) error {
	statement := `DELETE FROM job_runs WHERE job_id = ? AND state NOT IN ('queued', 'starting', 'running') AND cleaned
		AND id NOT IN (SELECT id FROM job_runs WHERE job_id = ? ORDER BY created_at DESC, id DESC LIMIT ?)`
	if pruneError := repo.database.WithContext(ctx).Exec(statement, jobID, jobID, keep).Error; pruneError != nil {
		return fmt.Errorf("古い実行を消せません: %w", pruneError)
	}
	return nil
}

// UnfinishedRuns は、ジョブの、runtime の job が残っている実行を返す(ジョブを消す前に片付ける)。
func (repo *JobRepository) UnfinishedRuns(ctx context.Context, jobID string) ([]model.Run, error) {
	var rows []runRow
	if listError := repo.database.WithContext(ctx).Raw("SELECT "+runColumns+" FROM job_runs WHERE job_id = ? AND NOT cleaned", jobID).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("残っている実行を読めません: %w", listError)
	}
	runs := make([]model.Run, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, row.toModel())
	}
	return runs, nil
}
