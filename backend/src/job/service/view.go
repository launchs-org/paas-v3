package service

import (
	"time"

	"github.com/launchs-org/paas-v3/src/job/model"
)

// ScheduleView は、予定の応答の形(送る形と同じ項目)。
type ScheduleView struct {
	// Kind は、manual、once、hourly、daily、weekly、cron。
	Kind string `json:"kind"`
	// At は、once の日時(日本時間の RFC 3339)。
	At *string `json:"at"`
	// Minute は、hourly の分。
	Minute *int `json:"minute"`
	// Time は、daily と weekly の時刻(日本時間の「07:00」)。
	Time *string `json:"time"`
	// Weekday は、weekly の曜日(sun 〜 sat)。
	Weekday *string `json:"weekday"`
	// Cron は、cron の書き方。
	Cron *string `json:"cron"`
	// Text は、画面に出す説明(日本語)。
	Text string `json:"text"`
}

// RunView は、実行 1 回の応答の形。
type RunView struct {
	// ID は、実行の ID。JobID は、ジョブの ID。
	ID    string `json:"id"`
	JobID string `json:"job_id"`
	// JobName と SpecName と Command は、実行の時点のもの。
	JobName  string `json:"job_name"`
	SpecName string `json:"spec_name"`
	Command  string `json:"command"`
	// Trigger は、manual か schedule。ScheduledFor は、予定の時刻。
	Trigger      string  `json:"trigger"`
	ScheduledFor *string `json:"scheduled_for"`
	// State は、queued、starting、running、succeeded、failed、skipped、cancelled。Reason は、失敗や飛ばした理由。
	State  string `json:"state"`
	Reason string `json:"reason"`
	// ExitCode は、終了コード(終わるまで null)。
	ExitCode *int `json:"exit_code"`
	// CPU はコアの数、MemoryMB はメモリ(MB)。動かしている間に確保した量。
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// CreatedAt 以下は、時刻(RFC 3339)。
	CreatedAt  string  `json:"created_at"`
	StartedAt  *string `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
	// LogsSaved は、ログを PaaS に写し終えたか。
	LogsSaved bool `json:"logs_saved"`
}

// JobView は、ジョブ 1 つの応答の形。
type JobView struct {
	// ID と Name は、ジョブの ID と名前。
	ID   string `json:"id"`
	Name string `json:"name"`
	// SpecID と SpecName は、写す元のワークロード。SpecExists は、それが今もあるか。
	SpecID     string `json:"spec_id"`
	SpecName   string `json:"spec_name"`
	SpecExists bool   `json:"spec_exists"`
	// CPU と MemoryMB は、大きさ。Volumes は、データの場所ごとのボリュームの名前。
	CPU      float64           `json:"cpu"`
	MemoryMB int               `json:"memory_mb"`
	Volumes  map[string]string `json:"volumes"`
	// Command は、コマンド。
	Command string `json:"command"`
	// Schedule は、予定。
	Schedule ScheduleView `json:"schedule"`
	// Enabled は、動かしているか(false なら一時停止)。
	Enabled bool `json:"enabled"`
	// NextRunAt は、次の実行の時刻(無ければ null)。
	NextRunAt *string `json:"next_run_at"`
	// LastRun は、いちばん新しい実行(まだ無ければ null)。
	LastRun *RunView `json:"last_run"`
	// CreatedAt は、作った時刻。
	CreatedAt string `json:"created_at"`
}

// formatTime は、時刻を、日本時間の RFC 3339 の文字列にする。
func formatTime(moment time.Time) string { return moment.In(model.Location).Format(time.RFC3339) }

// optionalTime は、ゼロ値なら nil の時刻の文字列を返す。
func optionalTime(moment time.Time) *string {
	if moment.IsZero() {
		return nil
	}
	text := formatTime(moment)
	return &text
}

// ScheduleViewOf は、予定を応答の形にする。
func ScheduleViewOf(schedule model.Schedule) ScheduleView {
	view := ScheduleView{Kind: schedule.Kind, Text: schedule.Describe()}
	clock := func() *string {
		text := formatClock(schedule.Hour, schedule.Minute)
		return &text
	}
	switch schedule.Kind {
	case model.KindOnce:
		view.At = optionalTime(schedule.At)
	case model.KindHourly:
		minute := schedule.Minute
		view.Minute = &minute
	case model.KindDaily:
		view.Time = clock()
	case model.KindWeekly:
		view.Time = clock()
		weekday := model.WeekdayName(schedule.Weekday)
		view.Weekday = &weekday
	case model.KindCron:
		cron := schedule.Cron
		view.Cron = &cron
	default:
	}
	return view
}

// formatClock は、「07:00」の形にする。
func formatClock(hour int, minute int) string {
	return time.Date(2000, 1, 1, hour, minute, 0, 0, time.UTC).Format("15:04")
}

// RunViewOf は、実行を応答の形にする。
func RunViewOf(run model.Run) RunView {
	return RunView{ID: run.ID, JobID: run.JobID, JobName: run.JobName, SpecName: run.SpecName, Command: run.Command, Trigger: run.Trigger,
		ScheduledFor: optionalTime(run.ScheduledFor), State: run.State, Reason: run.Reason, ExitCode: run.ExitCode, CPU: float64(run.CPUMillis) / 1000, MemoryMB: run.MemoryMB,
		CreatedAt: formatTime(run.CreatedAt), StartedAt: optionalTime(run.StartedAt), FinishedAt: optionalTime(run.FinishedAt), LogsSaved: run.LogsSaved}
}

// JobViewOf は、ジョブを応答の形にする。
func JobViewOf(job model.Job, specExists bool, last *model.Run) JobView {
	view := JobView{ID: job.ID, Name: job.Name, SpecID: job.SpecID, SpecName: job.SpecName, SpecExists: specExists, Command: job.Command,
		CPU: float64(job.CPUMillis) / 1000, MemoryMB: job.MemoryMB, Volumes: map[string]string{},
		Schedule: ScheduleViewOf(job.Schedule), Enabled: job.Enabled, NextRunAt: optionalTime(job.NextRunAt), CreatedAt: formatTime(job.CreatedAt)}
	for path, volume := range job.Volumes {
		view.Volumes[path] = volume
	}
	if last != nil {
		runView := RunViewOf(*last)
		view.LastRun = &runView
	}
	return view
}
