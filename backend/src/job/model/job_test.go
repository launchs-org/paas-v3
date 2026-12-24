package model_test

import (
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/job/model"
)

// newJobForTest は、予定を持つジョブを作る。
func newJobForTest(test *testing.T, schedule model.ScheduleInput, now time.Time) model.Job {
	test.Helper()
	job, jobError := model.NewJob("job-id", "project-id", "user-id", model.JobInput{Name: "朝のメール", WorkloadID: "w", WorkloadName: "diary", Command: "python send.py", Schedule: schedule}, now)
	if jobError != nil {
		test.Fatalf("ジョブを作れません: %v", jobError)
	}
	return job
}

// TestPlanDue_止まっていた間の分は、まとめて実行しない は、予定の時刻から大きく遅れたくり返しの回を飛ばし、遅れた 1 回だけの予定は実行することを確かめる。
func TestPlanDue_止まっていた間の分はまとめて実行しない(test *testing.T) {
	created := jst(2026, 12, 24, 12, 0)
	hourly := newJobForTest(test, model.ScheduleInput{Kind: "hourly", Minute: minute(0)}, created)
	due := jst(2026, 12, 24, 13, 0)

	onTime := hourly.PlanDue(due, due.Add(10*time.Second))
	if !onTime.Run || !onTime.Next.Equal(jst(2026, 12, 24, 14, 0)) {
		test.Fatalf("時刻どおりなら実行して、次は 1 時間後です: %+v", onTime)
	}
	slightlyLate := hourly.PlanDue(due, due.Add(model.LateLimit))
	if !slightlyLate.Run {
		test.Fatalf("少しの遅れは実行します: %+v", slightlyLate)
	}
	// 5 時間止まっていた: 13、14、15、16、17 時の分を、まとめて実行せず、1 つも実行しない。次は今より後の時刻。
	downtimeEnd := jst(2026, 12, 24, 18, 20)
	late := hourly.PlanDue(due, downtimeEnd)
	if late.Run || late.SkipReason == "" || !late.Next.Equal(jst(2026, 12, 24, 19, 0)) {
		test.Fatalf("止まっていた間の分は飛ばして、次は 19:00 です: %+v", late)
	}

	once := newJobForTest(test, model.ScheduleInput{Kind: "once", At: "2026-12-24T13:00"}, created)
	lateOnce := once.PlanDue(due, downtimeEnd)
	if !lateOnce.Run || !lateOnce.Next.IsZero() {
		test.Fatalf("遅れた 1 回だけの予定は、実行して、次はありません: %+v", lateOnce)
	}
}

// TestPauseResume_一時停止の間の分は実行しない は、一時停止で次の時刻が無くなり、動かし直すと今より後の時刻から始まることを確かめる。
func TestPauseResume_一時停止の間の分は実行しない(test *testing.T) {
	created := jst(2026, 12, 24, 12, 0)
	job := newJobForTest(test, model.ScheduleInput{Kind: "daily", Time: "07:00"}, created)
	if !job.NextRunAt.Equal(jst(2026, 12, 25, 7, 0)) {
		test.Fatalf("作ったときの次の時刻が違います: %v", job.NextRunAt.In(model.Location))
	}
	job.Pause(created)
	if job.Enabled || !job.NextRunAt.IsZero() {
		test.Fatalf("一時停止なのに次の時刻があります: %+v", job)
	}
	job.Resume(jst(2026, 12, 28, 8, 0))
	if !job.Enabled || !job.NextRunAt.Equal(jst(2026, 12, 29, 7, 0)) {
		test.Fatalf("動かし直した後の次の時刻が、止まっていた間の分を含んでいます: %v", job.NextRunAt.In(model.Location))
	}
}

// TestApply_変えると次の時刻を決め直す は、予定を変えたとき、一時停止のままなら次の時刻を付けないことを確かめる。
func TestApply_変えると次の時刻を決め直す(test *testing.T) {
	now := jst(2026, 12, 24, 12, 0)
	job := newJobForTest(test, model.ScheduleInput{Kind: "manual"}, now)
	if !job.NextRunAt.IsZero() {
		test.Fatal("手で動かすだけなのに、次の時刻があります")
	}
	changeError := job.Apply(model.JobInput{Name: " 夜の片付け ", WorkloadID: "w", WorkloadName: "diary", Command: "sh -c 'rm -rf /tmp/x'", Schedule: model.ScheduleInput{Kind: "daily", Time: "23:00"}}, now)
	if changeError != nil || job.Name != "夜の片付け" || !job.NextRunAt.Equal(jst(2026, 12, 24, 23, 0)) {
		test.Fatalf("変えられていません: %+v %v", job, changeError)
	}
	job.Pause(now)
	if applyError := job.Apply(model.JobInput{Name: "夜の片付け", WorkloadID: "w", WorkloadName: "diary", Command: "true", Schedule: model.ScheduleInput{Kind: "daily", Time: "22:00"}}, now); applyError != nil || !job.NextRunAt.IsZero() {
		test.Fatalf("一時停止のまま変えたのに、次の時刻があります: %+v %v", job, applyError)
	}
}

// TestValidateName_名前の規則 は、名前の長さと制御文字を確かめる。
func TestValidateName_名前の規則(test *testing.T) {
	for _, bad := range []string{"", "   ", "名\n前", string(make([]rune, 51))} {
		if _, nameError := model.ValidateName(bad); nameError == nil {
			test.Errorf("%q が通りました", bad)
		}
	}
	if name, nameError := model.ValidateName("  朝のまとめメール  "); nameError != nil || name != "朝のまとめメール" {
		test.Errorf("正しい名前が通りません: %q %v", name, nameError)
	}
}

// TestRuntimeName_同じ実行は同じ名前になる は、runtime の job の名前が、実行の ID から決まり、DNS の名前の形であることを確かめる。
func TestRuntimeName_同じ実行は同じ名前になる(test *testing.T) {
	name := model.RuntimeName("0193a5e0-1234-7abc-8def-0123456789ab")
	if name != model.RuntimeName("0193a5e0-1234-7abc-8def-0123456789ab") || name == model.RuntimeName("0193a5e0-1234-7abc-8def-0123456789ac") {
		test.Fatalf("名前が実行の ID から決まっていません: %s", name)
	}
	if !regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`).MatchString(name) || len(name) > 63 {
		test.Fatalf("DNS の名前の形ではありません: %s", name)
	}
}

// TestRunState_状態の分け方 は、上限に数える状態と、動いている状態を確かめる。
func TestRunState_状態の分け方(test *testing.T) {
	cases := map[string][2]bool{ // 状態: {上限に数える、まだ終わっていない}
		model.RunQueued: {false, true}, model.RunStarting: {true, true}, model.RunRunning: {true, true},
		model.RunSucceeded: {false, false}, model.RunFailed: {false, false}, model.RunSkipped: {false, false}, model.RunCancelled: {false, false},
	}
	for state, want := range cases {
		run := model.Run{State: state}
		if run.Counted() != want[0] || run.InFlight() != want[1] || run.Finished() == want[1] {
			test.Errorf("%s の分け方が違います", state)
		}
	}
}

// TestSplitCommand_コマンドの分け方 は、空白、引用符、エスケープ、誤りを確かめる。
func TestSplitCommand_コマンドの分け方(test *testing.T) {
	cases := []struct {
		text string
		want []string
	}{
		{"python send_digest.py", []string{"python", "send_digest.py"}},
		{"  a   b  ", []string{"a", "b"}},
		{"sh -c 'echo hello; exit 3'", []string{"sh", "-c", "echo hello; exit 3"}},
		{`echo "a b" "c\"d" 'e\f'`, []string{"echo", "a b", `c"d`, `e\f`}},
		{`echo a\ b`, []string{"echo", "a b"}},
		{`echo ""`, []string{"echo", ""}},
		{`echo x'y z'w`, []string{"echo", "xy zw"}},
		{"echo 日本語 $HOME", []string{"echo", "日本語", "$HOME"}},
	}
	for _, testCase := range cases {
		got, splitError := model.SplitCommand(testCase.text)
		if splitError != nil || !reflect.DeepEqual(got, testCase.want) {
			test.Errorf("%q: 期待 %q、結果 %q(%v)", testCase.text, testCase.want, got, splitError)
		}
	}
	for _, bad := range []string{"", "   ", "echo 'abc", `echo "abc`} {
		if _, splitError := model.SplitCommand(bad); splitError == nil {
			test.Errorf("%q が通りました", bad)
		}
	}
}
