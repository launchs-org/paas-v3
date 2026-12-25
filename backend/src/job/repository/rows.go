// Package repository は、jobs と job_runs テーブルを読み書きする。DB だけを扱う。
package repository

import (
	"encoding/json"
	"time"

	"github.com/launchs-org/paas-v3/src/job/model"
)

// jobRow は、jobs テーブルの 1 行(SpecExists は、ワークロードの台帳と突き合わせた結果)。
type jobRow struct {
	ID           string
	ProjectID    string
	UserID       string
	Name         string
	SpecID       *string
	SpecName     string
	CPUMillis    int
	MemoryMB     int
	Volumes      []byte
	Command      string
	ScheduleKind string
	RunAt        *time.Time
	Hour         *int
	Minute       *int
	Weekday      *int
	Cron         string
	Enabled      bool
	NextRunAt    *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	SpecExists   bool
}

// toModel は、行をジョブにする。
func (row jobRow) toModel() model.Job {
	schedule := model.Schedule{Kind: row.ScheduleKind, Cron: row.Cron}
	if row.RunAt != nil {
		schedule.At = row.RunAt.UTC()
	}
	if row.Hour != nil {
		schedule.Hour = *row.Hour
	}
	if row.Minute != nil {
		schedule.Minute = *row.Minute
	}
	if row.Weekday != nil {
		schedule.Weekday = time.Weekday(*row.Weekday)
	}
	job := model.Job{ID: row.ID, ProjectID: row.ProjectID, UserID: row.UserID, Name: row.Name, SpecName: row.SpecName, CPUMillis: row.CPUMillis, MemoryMB: row.MemoryMB,
		Command: row.Command, Schedule: schedule, Enabled: row.Enabled, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}
	if row.SpecID != nil {
		job.SpecID = *row.SpecID
	}
	// 読めない内容は、ボリュームを選んでいないものとして扱う(実行のときに、つながないだけになる)。
	_ = json.Unmarshal(row.Volumes, &job.Volumes)
	if row.NextRunAt != nil {
		job.NextRunAt = row.NextRunAt.UTC()
	}
	return job
}

// jobColumns は、ジョブの予定の列の値(書き込みに使う)。種類に使わない列は NULL にする。
type jobColumns struct {
	RunAt   *time.Time
	Hour    *int
	Minute  *int
	Weekday *int
}

// columnsOf は、予定を列の値にする。
func columnsOf(schedule model.Schedule) jobColumns {
	var columns jobColumns
	number := func(value int) *int { return &value }
	switch schedule.Kind {
	case model.KindOnce:
		at := schedule.At.UTC()
		columns.RunAt = &at
	case model.KindHourly:
		columns.Minute = number(schedule.Minute)
	case model.KindDaily:
		columns.Hour, columns.Minute = number(schedule.Hour), number(schedule.Minute)
	case model.KindWeekly:
		columns.Hour, columns.Minute, columns.Weekday = number(schedule.Hour), number(schedule.Minute), number(int(schedule.Weekday))
	default:
	}
	return columns
}

// nextOrNil は、次の時刻(ゼロ値なら NULL)を返す。
func nextOrNil(next time.Time) *time.Time {
	if next.IsZero() {
		return nil
	}
	utc := next.UTC()
	return &utc
}

// runRow は、job_runs テーブルの 1 行(ログの本文は、別の問い合わせで読む)。
type runRow struct {
	ID                string
	JobID             string
	ProjectID         string
	UserID            string
	JobName           string
	SpecName          string
	Command           string
	Trigger           string
	ScheduledFor      *time.Time
	State             string
	Reason            string
	ExitCode          *int
	CPUMillis         int
	MemoryMB          int
	RuntimeWorkloadID *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	StartedAt         *time.Time
	FinishedAt        *time.Time
	LogsTruncated     bool
	LogsSavedAt       *time.Time
	Cleaned           bool
}

// runColumns は、実行の列の並び(Raw の SELECT で使う。ログの本文 logs は含めない)。
const runColumns = `id, job_id, project_id, user_id, job_name, spec_name, command, trigger, scheduled_for, state, reason, exit_code, cpu_millis, memory_mb,
	runtime_workload_id, created_at, updated_at, started_at, finished_at, logs_truncated, logs_saved_at, cleaned`

// toModel は、行を実行にする。
func (row runRow) toModel() model.Run {
	run := model.Run{ID: row.ID, JobID: row.JobID, ProjectID: row.ProjectID, UserID: row.UserID, JobName: row.JobName, SpecName: row.SpecName,
		Command: row.Command, Trigger: row.Trigger, State: row.State, Reason: row.Reason, ExitCode: row.ExitCode, CPUMillis: row.CPUMillis, MemoryMB: row.MemoryMB,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), LogsTruncated: row.LogsTruncated, LogsSaved: row.LogsSavedAt != nil, Cleaned: row.Cleaned}
	if row.ScheduledFor != nil {
		run.ScheduledFor = row.ScheduledFor.UTC()
	}
	if row.RuntimeWorkloadID != nil {
		run.RuntimeWorkloadID = *row.RuntimeWorkloadID
	}
	if row.StartedAt != nil {
		run.StartedAt = row.StartedAt.UTC()
	}
	if row.FinishedAt != nil {
		run.FinishedAt = row.FinishedAt.UTC()
	}
	return run
}

// volumesOf は、ジョブのボリュームの指定を、列に入れる JSON にする。
func volumesOf(job model.Job) string {
	encoded, marshalError := json.Marshal(job.Volumes)
	if marshalError != nil || job.Volumes == nil {
		return "{}" // 文字列の対応は、JSON にできないことがない
	}
	return string(encoded)
}

// nullable は、空の ID を NULL にする。
func nullable(id string) any {
	if id == "" {
		return nil
	}
	return id
}
