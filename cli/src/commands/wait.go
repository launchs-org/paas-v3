package commands

import (
	"time"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// waitFlags は、終わりまで待つオプション。
func waitFlags() []cli.Flag {
	return []cli.Flag{
		{Name: "wait", Help: "終わるまで待つ(失敗や時間切れは終了コード 7)"},
		{Name: "wait-timeout", Value: "秒", Help: "待つ長さの上限(既定 600)"},
	}
}

// pollEvery は、状態を見る間隔。
const pollEvery = 2 * time.Second

// waitFor は、check が終わりと言うまで、間を置いて呼ぶ。
func waitFor(current *session, what string, check func() (map[string]any, bool, error)) (map[string]any, error) {
	seconds, numberError := current.run.Int("wait-timeout", 600)
	if numberError != nil {
		return nil, numberError
	}
	expired := time.After(time.Duration(seconds) * time.Second)
	current.run.Note("%sを待っています。この操作には時間がかかります。", what)
	for {
		state, done, checkError := check()
		if checkError != nil || done {
			return state, checkError
		}
		select {
		case <-expired:
			return state, cli.Fail(cli.ExitWait, "wait_timeout", "%sが時間内に終わりませんでした", what)
		case <-current.run.Context.Done():
			return state, current.run.Context.Err()
		case <-time.After(pollEvery):
		}
	}
}

// waitWorkload は、ワークロードの反映を待つ。
func waitWorkload(current *session, path string) (map[string]any, error) {
	return waitFor(current, "反映", func() (map[string]any, bool, error) {
		view, getError := current.get(path)
		if getError != nil {
			return nil, false, getError
		}
		if view["runtime_status"] == "failed" {
			return view, false, cli.Fail(cli.ExitWait, "wait_failed", "起動に失敗しました。launchs workloads logs と get で理由を確かめてください")
		}
		count, _ := view["count"].(float64)
		ready, _ := view["ready_count"].(float64)
		stopped := view["status"] == "stopped"
		return view, stopped || (view["reflected"] == true && ready == count), nil
	})
}

// waitRun は、ジョブやパイプラインの実行の終わりを待つ。
func waitRun(current *session, path string) (map[string]any, error) {
	return waitFor(current, "実行の終了", func() (map[string]any, bool, error) {
		view, getError := current.get(path)
		if getError != nil {
			return nil, false, getError
		}
		switch view["state"] {
		case "queued", "starting", "running":
			return view, false, nil
		case "succeeded":
			return view, true, nil
		default:
			return view, false, cli.Fail(cli.ExitWait, "wait_failed", "実行が成功しませんでした(%s): %s", cli.Text(view["state"]), cli.Text(view["reason"]))
		}
	})
}
