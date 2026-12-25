package model

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ジョブの実行の状態。
const (
	// RunQueued は、記録だけ作った状態(上限をまだ確保していない)。
	RunQueued = "queued"
	// RunStarting は、上限を確保して、runtime に作る前後の状態。
	RunStarting = "starting"
	// RunRunning は、runtime で動いている状態。
	RunRunning = "running"
	// RunSucceeded は、終了コード 0 で終わった状態。
	RunSucceeded = "succeeded"
	// RunFailed は、失敗した状態(0 以外で終わった、時間切れ、上限を超えた、作れなかった)。
	RunFailed = "failed"
	// RunSkipped は、飛ばした状態(前の回が動いていた、backend が止まっていた)。
	RunSkipped = "skipped"
	// RunCancelled は、利用者が止めた状態。
	RunCancelled = "cancelled"
)

// 実行のきっかけ。
const (
	// TriggerManual は、「今すぐ実行」。
	TriggerManual = "manual"
	// TriggerSchedule は、予定の時刻。
	TriggerSchedule = "schedule"
)

// 実行の記録の上限と、runtime に作る job の決まり。
const (
	// KeepRuns は、ジョブごとに残す、終わった実行の数。
	KeepRuns = 20
	// MaxJobsPerProject は、プロジェクトに作れるジョブの数。
	MaxJobsPerProject = 50
	// TimeoutSeconds は、1 回の実行の時間の上限(runtime の既定と同じ 1 時間)。
	TimeoutSeconds = 3600
	// MaxLogLines と MaxLogBytes は、PaaS に写すログの、行数と大きさの上限(新しい方を残す)。
	MaxLogLines = 2000
	MaxLogBytes = 256 * 1024
)

// ErrName は、ジョブの名前が正しくないとき。
var ErrName = errors.New("ジョブの名前は 1〜50 文字で、制御文字は使えません")

// ValidateName は、名前の前後の空白を除いて、1〜50 文字で制御文字を含まないかを確かめる。
func ValidateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	length := utf8.RuneCountInString(trimmed)
	if length < 1 || length > 50 {
		return "", ErrName
	}
	for _, character := range trimmed {
		if unicode.IsControl(character) {
			return "", ErrName
		}
	}
	return trimmed, nil
}

// Job は、ジョブ(予定)1 つ。
type Job struct {
	// ID と ProjectID と UserID は、ID と持ち主。
	ID        string
	ProjectID string
	UserID    string
	// Name は、画面に出す名前。
	Name string
	// SpecID と SpecName は、起動する spec。
	SpecID   string
	SpecName string
	// CPUMillis と MemoryMB は、大きさ。Volumes は、spec のデータの場所ごとに使うボリュームの名前。
	CPUMillis int
	MemoryMB  int
	Volumes   map[string]string
	// Command は、利用者が書いたコマンド。
	Command string
	// Schedule は、予定。
	Schedule Schedule
	// Enabled は、動かしているか(false なら一時停止)。
	Enabled bool
	// NextRunAt は、次の実行の時刻(無ければゼロ値)。
	NextRunAt time.Time
	// CreatedAt と UpdatedAt は、作った時刻と変えた時刻。
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewJob は、入力を検証してジョブを作る。次の実行の時刻も決める。
func NewJob(id string, projectID string, userID string, input JobInput, now time.Time) (Job, error) {
	job := Job{ID: id, ProjectID: projectID, UserID: userID, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if applyError := job.Apply(input, now); applyError != nil {
		return Job{}, applyError
	}
	return job, nil
}

// JobInput は、ジョブを作る、変えるときの入力(spec の存在は service が確かめて、名前を補う)。
type JobInput struct {
	// Name と SpecID と SpecName と Command は、そのままの入力。
	Name      string
	SpecID    string
	SpecName  string
	Command   string
	CPUMillis int
	MemoryMB  int
	Volumes   map[string]string
	// Schedule は、予定の入力。
	Schedule ScheduleInput
}

// Apply は、入力を検証して、ジョブの内容を置き換える(予定が変わるので、次の時刻も決め直す)。
func (job *Job) Apply(input JobInput, now time.Time) error {
	name, nameError := ValidateName(input.Name)
	if nameError != nil {
		return nameError
	}
	if _, splitError := SplitCommand(input.Command); splitError != nil {
		return splitError
	}
	schedule, scheduleError := NewSchedule(input.Schedule, now)
	if scheduleError != nil {
		return scheduleError
	}
	job.Name, job.SpecID, job.SpecName, job.Command, job.Schedule = name, input.SpecID, input.SpecName, strings.TrimSpace(input.Command), schedule
	job.CPUMillis, job.MemoryMB, job.Volumes = input.CPUMillis, input.MemoryMB, input.Volumes
	job.UpdatedAt = now
	job.NextRunAt = job.planNext(now)
	return nil
}

// planNext は、now より後の、次の実行の時刻を返す(一時停止中と、予定が無いときはゼロ値)。
func (job Job) planNext(now time.Time) time.Time {
	if !job.Enabled {
		return time.Time{}
	}
	next, found := job.Schedule.Next(now)
	if !found {
		return time.Time{}
	}
	return next
}

// Pause は、一時停止にする(次の時刻は無くなる)。
func (job *Job) Pause(now time.Time) {
	job.Enabled = false
	job.NextRunAt = time.Time{}
	job.UpdatedAt = now
}

// Resume は、動かし直す。止まっていた間の分は実行せず、今より後の次の時刻から始める。
func (job *Job) Resume(now time.Time) {
	job.Enabled = true
	job.NextRunAt = job.planNext(now)
	job.UpdatedAt = now
}

// Argv は、コマンドを引数の並びにして返す。
func (job Job) Argv() ([]string, error) { return SplitCommand(job.Command) }

// Plan は、予定の時刻になったジョブの、この回の扱いと、次の時刻。
type Plan struct {
	// Run は、この回を実行するか(false なら飛ばす)。
	Run bool
	// SkipReason は、飛ばす理由。
	SkipReason string
	// Next は、この回の後の、次の時刻(無ければゼロ値)。
	Next time.Time
}

// LateLimit は、予定の時刻から、これだけ遅れても実行する時間。見回りの間隔と、DB の一時的な遅れを許すため。
const LateLimit = 5 * time.Minute

// PlanDue は、予定の時刻(due)になったジョブを、今(now)どう扱うかを決める。
// くり返しの予定で、LateLimit より遅れていたら(backend が止まっていた)、まとめて実行せず、この回は飛ばして次の時刻へ進む。
// 1 回だけの予定は、遅れても 1 回だけ実行する(飛ばすと、二度と動かないため)。
func (job Job) PlanDue(due time.Time, now time.Time) Plan {
	next, found := job.Schedule.Next(now)
	if !found {
		next = time.Time{}
	}
	if job.Schedule.Repeats() && now.Sub(due) > LateLimit {
		return Plan{Run: false, SkipReason: "backend が止まっていた間の分は、実行しません", Next: next}
	}
	return Plan{Run: true, Next: next}
}

// Run は、ジョブの実行 1 回。
type Run struct {
	// ID は、実行の ID(runtime の job の名前の元)。
	ID string
	// JobID と ProjectID と UserID は、ジョブと持ち主。
	JobID     string
	ProjectID string
	UserID    string
	// JobName と SpecName と Command は、実行の時点のもの。
	JobName  string
	SpecName string
	Command  string
	// Trigger は、manual か schedule。ScheduledFor は、予定の時刻(schedule のとき)。
	Trigger      string
	ScheduledFor time.Time
	// State は、状態。Reason は、失敗や飛ばした理由。ExitCode は、終了コード(終わるまで nil)。
	State    string
	Reason   string
	ExitCode *int
	// CPUMillis と MemoryMB は、確保した量。
	CPUMillis int
	MemoryMB  int
	// RuntimeWorkloadID は、runtime に作った job の ID(作る前は空)。
	RuntimeWorkloadID string
	// CreatedAt 以下は、時刻。
	CreatedAt  time.Time
	UpdatedAt  time.Time
	StartedAt  time.Time
	FinishedAt time.Time
	// LogsSaved は、ログを写し終えたか。LogsTruncated は、上限で切ったか。
	LogsSaved     bool
	LogsTruncated bool
	// Cleaned は、runtime の job を消し終えたか。
	Cleaned bool
}

// RuntimeName は、runtime に作る job の名前を、実行の ID から決める。同じ実行は必ず同じ名前になるので、
// 作った後に落ちても、名前で見つけて、二重に作らない(runtime は、同じ名前を 2 つ作らせない)。
func RuntimeName(runID string) string { return "job-" + strings.ReplaceAll(runID, "-", "") }

// Counted は、利用者の上限(CPU とメモリ)に数える状態か。
func (run Run) Counted() bool { return run.State == RunStarting || run.State == RunRunning }

// InFlight は、まだ終わっていない(動いている、動かし始める)状態か。
func (run Run) InFlight() bool { return run.State == RunQueued || run.Counted() }

// Finished は、終わった状態(成功、失敗、飛ばした、止めた)か。
func (run Run) Finished() bool { return !run.InFlight() }

// WithCommand は、コマンドだけを替えたジョブを返す(実行は、記録した時点のコマンドで動かすため)。
func (job Job) WithCommand(command string) Job {
	job.Command = command
	return job
}
