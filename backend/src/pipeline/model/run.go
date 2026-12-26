package model

import (
	"fmt"
	"time"
)

// 実行の状態。
const (
	// RunQueued は、記録だけ作った状態(上限をまだ確保していない)。
	RunQueued = "queued"
	// RunStarting は、上限を確保して、runtime に作る前後の状態。
	RunStarting = "starting"
	// RunRunning は、runtime で動いている状態。
	RunRunning = "running"
	// RunSucceeded は、全部の step が成功した状態。
	RunSucceeded = "succeeded"
	// RunFailed は、失敗した状態(step の失敗、時間切れ、作れなかった)。
	RunFailed = "failed"
	// RunCancelled は、利用者が中止した状態。
	RunCancelled = "cancelled"
)

// step の状態。
const (
	// StepPending は、順番待ち。
	StepPending = "pending"
	// StepRunning は、実行中。
	StepRunning = "running"
	// StepSucceeded と StepFailed は、成功と失敗。
	StepSucceeded = "succeeded"
	StepFailed    = "failed"
	// StepSkipped は、実行しなかった(前の step の失敗、時間切れ、中止)。
	StepSkipped = "skipped"
	// StepCancelled は、実行中に中止した。
	StepCancelled = "cancelled"
)

// KeepRuns は、定義ごとに残す、終わった実行の数。
const KeepRuns = 20

// RunStep は、実行の step 1 つの記録。
type RunStep struct {
	// Name と SpecName と Command は、実行の時点のもの。
	Name     string
	SpecName string
	Command  string
	// State は、状態。Reason は、理由。ExitCode は、終了コード。Output は、job が残した出力。
	State    string
	Reason   string
	ExitCode *int
	Output   string
	// RuntimeWorkloadID は、runtime の step の Workload の ID(ログを読む鍵)。
	RuntimeWorkloadID string
	// FinishedAt は、終わった時刻。
	FinishedAt time.Time
}

// Run は、パイプラインの実行 1 回。
type Run struct {
	// ID と PipelineID と ProjectID と UserID は、ID と持ち主。
	ID         string
	PipelineID string
	ProjectID  string
	UserID     string
	// PipelineName と Number は、実行の時点の名前と、何回目か。
	PipelineName string
	Number       int
	// State は、状態。Reason は、失敗の理由。
	State  string
	Reason string
	// CPUMillis、MemoryMB、WorkspaceMB は、確保する量。
	CPUMillis   int
	MemoryMB    int
	WorkspaceMB int
	// RuntimePipelineID は、runtime のパイプラインの ID(作る前は空)。
	RuntimePipelineID string
	// CreatedAt 以下は、時刻。
	CreatedAt  time.Time
	StartedAt  time.Time
	FinishedAt time.Time
	// Cleaned は、runtime のパイプラインを消し終えたか。
	Cleaned bool
	// Steps は、実行の順の step。
	Steps []RunStep
}

// RuntimeName は、runtime に作るパイプラインの名前(定義の名前に回の番号を付ける)。
// 同じ回は必ず同じ名前になるので、作った後に落ちても、名前で見つけて、二重に作らない。
func (run Run) RuntimeName() string { return fmt.Sprintf("%s-%d", run.PipelineName, run.Number) }

// InFlight は、まだ終わっていないか。
func (run Run) InFlight() bool {
	return run.State == RunQueued || run.State == RunStarting || run.State == RunRunning
}

// Finished は、終わった状態か。
func (run Run) Finished() bool { return !run.InFlight() }

// CancelledSteps は、中止したときの step の記録を返す。動いていた step は中止、順番待ちは実行しなかったにする。
func (run Run) CancelledSteps(now time.Time) []RunStep {
	return run.closedSteps(StepCancelled, "中止しました", now)
}

// FailedSteps は、実行が step の結果を残さずに失敗したとき(作れなかったなど)の step の記録を返す。
func (run Run) FailedSteps(now time.Time) []RunStep {
	return run.closedSteps(StepFailed, "", now)
}

// closedSteps は、終わっていない step を閉じる。実行中のものは running の状態に、順番待ちは実行しなかったにする。
func (run Run) closedSteps(running string, reason string, now time.Time) []RunStep {
	steps := make([]RunStep, len(run.Steps))
	copy(steps, run.Steps)
	for index := range steps {
		switch steps[index].State {
		case StepRunning:
			steps[index].State, steps[index].Reason, steps[index].FinishedAt = running, reason, now
		case StepPending:
			steps[index].State = StepSkipped
		default:
		}
	}
	return steps
}
