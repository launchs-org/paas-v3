package service

import (
	"time"

	jobmodel "github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/pipeline/model"
)

// WorkspaceView は、作業用の領域の応答の形。
type WorkspaceView struct {
	// SizeMB は、大きさ(MB)。Path は、場所。
	SizeMB int    `json:"size_mb"`
	Path   string `json:"path"`
}

// StepView は、定義の step の応答の形。
type StepView struct {
	// Name は、step の名前。SpecID と SpecName は、起動する spec。
	Name     string `json:"name"`
	SpecID   string `json:"spec_id"`
	SpecName string `json:"spec_name"`
	// Command は、コマンド。CPU はコアの数、MemoryMB はメモリ(MB)。
	Command  string  `json:"command"`
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// Retries は、やり直しの回数。TimeoutSeconds は、制限時間。
	Retries        int `json:"retries"`
	TimeoutSeconds int `json:"timeout_seconds"`
	// Volumes は、データの場所ごとのボリュームの名前。
	Volumes map[string]string `json:"volumes"`
}

// PipelineView は、定義の応答の形。
type PipelineView struct {
	// ID と Name は、ID と名前。
	ID   string `json:"id"`
	Name string `json:"name"`
	// Builtin は、組み込み(読み取り専用)の定義か。
	Builtin bool `json:"builtin"`
	// TimeoutSeconds は、全体の制限時間。Workspace は、作業用の領域(使わなければ null)。
	TimeoutSeconds int            `json:"timeout_seconds"`
	Workspace      *WorkspaceView `json:"workspace"`
	// Steps は、実行の順の step。
	Steps []StepView `json:"steps"`
	// LastRun は、いちばん新しい実行(まだ無ければ null)。
	LastRun *RunView `json:"last_run"`
	// CreatedAt と UpdatedAt は、作った時刻と変えた時刻。
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// RunStepView は、実行の step の応答の形。
type RunStepView struct {
	// Name と SpecName と Command は、実行の時点のもの。
	Name     string `json:"name"`
	SpecName string `json:"spec_name"`
	Command  string `json:"command"`
	// State は、pending、running、succeeded、failed、skipped、cancelled。Reason は、理由。
	State  string `json:"state"`
	Reason string `json:"reason"`
	// ExitCode は、終了コード。Output は、job が残した出力。
	ExitCode *int   `json:"exit_code"`
	Output   string `json:"output"`
	// StartedAt と FinishedAt は、始まりと終わり(分からなければ null)。
	StartedAt  *string `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
}

// RunView は、実行の応答の形。
type RunView struct {
	// ID と PipelineID と PipelineName は、ID と定義。Number は、何回目か。
	ID           string `json:"id"`
	PipelineID   string `json:"pipeline_id"`
	PipelineName string `json:"pipeline_name"`
	Number       int    `json:"number"`
	// State は、queued、starting、running、succeeded、failed、cancelled。Reason は、失敗の理由。
	State  string `json:"state"`
	Reason string `json:"reason"`
	// CreatedAt 以下は、時刻。
	CreatedAt  string  `json:"created_at"`
	StartedAt  *string `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
	// Steps は、実行の順の step。
	Steps []RunStepView `json:"steps"`
}

// formatTime は、時刻を、日本時間の RFC 3339 の文字列にする。
func formatTime(moment time.Time) string {
	return moment.In(jobmodel.Location).Format(time.RFC3339)
}

// optionalTime は、ゼロ値なら nil の時刻の文字列を返す。
func optionalTime(moment time.Time) *string {
	if moment.IsZero() {
		return nil
	}
	text := formatTime(moment)
	return &text
}

// RunViewOf は、実行を応答の形にする。step は 1 つずつ順に動くので、始まりは、前の step の終わり(最初は実行の始まり)とする。
func RunViewOf(run model.Run) RunView {
	view := RunView{ID: run.ID, PipelineID: run.PipelineID, PipelineName: run.PipelineName, Number: run.Number, State: run.State, Reason: run.Reason,
		CreatedAt: formatTime(run.CreatedAt), StartedAt: optionalTime(run.StartedAt), FinishedAt: optionalTime(run.FinishedAt), Steps: []RunStepView{}}
	previous := run.StartedAt
	for _, step := range run.Steps {
		stepView := RunStepView{Name: step.Name, SpecName: step.SpecName, Command: step.Command, State: step.State, Reason: step.Reason,
			ExitCode: step.ExitCode, Output: step.Output, FinishedAt: optionalTime(step.FinishedAt)}
		if step.State != model.StepPending && step.State != model.StepSkipped {
			start := previous
			// runtime の時刻は秒の単位のことがあるので、終わりより後にはしない。
			if !step.FinishedAt.IsZero() && start.After(step.FinishedAt) {
				start = step.FinishedAt
			}
			stepView.StartedAt = optionalTime(start)
		}
		previous = step.FinishedAt
		view.Steps = append(view.Steps, stepView)
	}
	return view
}

// PipelineViewOf は、定義を応答の形にする。
func PipelineViewOf(pipeline model.Pipeline, last *model.Run) PipelineView {
	view := PipelineView{ID: pipeline.ID, Name: pipeline.Name, Builtin: pipeline.Builtin(), TimeoutSeconds: pipeline.TimeoutSeconds, Steps: []StepView{},
		CreatedAt: formatTime(pipeline.CreatedAt), UpdatedAt: formatTime(pipeline.UpdatedAt)}
	if pipeline.WorkspaceMB > 0 {
		view.Workspace = &WorkspaceView{SizeMB: pipeline.WorkspaceMB, Path: pipeline.WorkspacePath}
	}
	for _, step := range pipeline.Steps {
		volumes := map[string]string{}
		for path, volume := range step.Volumes {
			volumes[path] = volume
		}
		view.Steps = append(view.Steps, StepView{Name: step.Name, SpecID: step.SpecID, SpecName: step.SpecName, Command: step.Command,
			CPU: float64(step.CPUMillis) / 1000, MemoryMB: step.MemoryMB, Retries: step.Retries, TimeoutSeconds: step.TimeoutSeconds, Volumes: volumes})
	}
	if last != nil {
		runView := RunViewOf(*last)
		view.LastRun = &runView
	}
	return view
}
