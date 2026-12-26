// Package repository は、pipelines と pipeline_runs とその step のテーブルを読み書きする。DB だけを扱う。
package repository

import (
	"encoding/json"
	"time"

	"github.com/launchs-org/paas-v3/src/pipeline/model"
)

// pipelineRow は、pipelines の 1 行。
type pipelineRow struct {
	ID             string
	ProjectID      string
	UserID         string
	Name           string
	Kind           string
	TimeoutSeconds int
	WorkspaceMB    int `gorm:"column:workspace_mb"`
	WorkspacePath  string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// toModel は、行を定義にする(step は別に読む)。
func (row pipelineRow) toModel() model.Pipeline {
	return model.Pipeline{ID: row.ID, ProjectID: row.ProjectID, UserID: row.UserID, Name: row.Name, Kind: row.Kind, TimeoutSeconds: row.TimeoutSeconds,
		WorkspaceMB: row.WorkspaceMB, WorkspacePath: row.WorkspacePath, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}
}

// stepRow は、pipeline_steps の 1 行と、spec の名前。
type stepRow struct {
	PipelineID     string
	Name           string
	SpecID         string
	SpecName       string
	Command        string
	CPUMillis      int `gorm:"column:cpu_millis"`
	MemoryMB       int `gorm:"column:memory_mb"`
	Retries        int
	TimeoutSeconds int
	Volumes        []byte
}

// toModel は、行を step にする。
func (row stepRow) toModel() model.Step {
	step := model.Step{Name: row.Name, SpecID: row.SpecID, SpecName: row.SpecName, Command: row.Command, CPUMillis: row.CPUMillis, MemoryMB: row.MemoryMB,
		Retries: row.Retries, TimeoutSeconds: row.TimeoutSeconds}
	// 読めない内容は、ボリュームを選んでいないものとして扱う(実行のときに、つながないだけになる)。
	_ = json.Unmarshal(row.Volumes, &step.Volumes)
	return step
}

// volumesOf は、step のボリュームの指定を、列に入れる JSON にする。
func volumesOf(step model.Step) string {
	encoded, marshalError := json.Marshal(step.Volumes)
	if marshalError != nil || step.Volumes == nil {
		return "{}" // 文字列の対応は、JSON にできないことがない
	}
	return string(encoded)
}

// runRow は、pipeline_runs の 1 行(送る内容 request は、別に読む)。
type runRow struct {
	ID                string
	PipelineID        string
	ProjectID         string
	UserID            string
	PipelineName      string
	Number            int
	State             string
	Reason            string
	CPUMillis         int `gorm:"column:cpu_millis"`
	MemoryMB          int `gorm:"column:memory_mb"`
	WorkspaceMB       int `gorm:"column:workspace_mb"`
	RuntimePipelineID *string
	CreatedAt         time.Time
	StartedAt         *time.Time
	FinishedAt        *time.Time
	Cleaned           bool
}

// runColumns は、実行の列の並び。
const runColumns = `id, pipeline_id, project_id, user_id, pipeline_name, number, state, reason, cpu_millis, memory_mb, workspace_mb,
	runtime_pipeline_id, created_at, started_at, finished_at, cleaned`

// toModel は、行を実行にする(step は別に読む)。
func (row runRow) toModel() model.Run {
	run := model.Run{ID: row.ID, PipelineID: row.PipelineID, ProjectID: row.ProjectID, UserID: row.UserID, PipelineName: row.PipelineName, Number: row.Number,
		State: row.State, Reason: row.Reason, CPUMillis: row.CPUMillis, MemoryMB: row.MemoryMB, WorkspaceMB: row.WorkspaceMB, CreatedAt: row.CreatedAt.UTC(), Cleaned: row.Cleaned}
	if row.RuntimePipelineID != nil {
		run.RuntimePipelineID = *row.RuntimePipelineID
	}
	if row.StartedAt != nil {
		run.StartedAt = row.StartedAt.UTC()
	}
	if row.FinishedAt != nil {
		run.FinishedAt = row.FinishedAt.UTC()
	}
	return run
}

// runStepRow は、pipeline_run_steps の 1 行。
type runStepRow struct {
	RunID             string
	Name              string
	SpecName          string
	Command           string
	State             string
	Reason            string
	ExitCode          *int
	Output            string
	RuntimeWorkloadID *string
	FinishedAt        *time.Time
}

// toModel は、行を step の記録にする。
func (row runStepRow) toModel() model.RunStep {
	step := model.RunStep{Name: row.Name, SpecName: row.SpecName, Command: row.Command, State: row.State, Reason: row.Reason, ExitCode: row.ExitCode, Output: row.Output}
	if row.RuntimeWorkloadID != nil {
		step.RuntimeWorkloadID = *row.RuntimeWorkloadID
	}
	if row.FinishedAt != nil {
		step.FinishedAt = row.FinishedAt.UTC()
	}
	return step
}

// timeOrNil は、ゼロ値なら NULL にする。
func timeOrNil(moment time.Time) *time.Time {
	if moment.IsZero() {
		return nil
	}
	utc := moment.UTC()
	return &utc
}

// idOrNil は、空の ID を NULL にする。
func idOrNil(id string) any {
	if id == "" {
		return nil
	}
	return id
}
