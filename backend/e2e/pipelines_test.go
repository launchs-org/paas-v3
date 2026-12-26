//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestPipeline は、本物の runtime で、3 つの step(作業用の領域で値を渡す)、途中の失敗、中止を確かめる。
func TestPipeline(test *testing.T) {
	user := signup(test, "e2e-pipe")
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "e2e-pipe"})
	projectID := text(project, "id")
	test.Cleanup(func() { _, _ = user.call("DELETE", "/api/v1/projects/"+projectID, nil) })
	waitFor(test, 2*time.Minute, "プロジェクトが使える", func() bool {
		return text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") == "active"
	})
	base := "/api/v1/projects/" + projectID
	spec := user.must(http.StatusCreated, "POST", base+"/specs", map[string]any{"name": "busybox", "image": "busybox:1.36",
		"env": []map[string]any{{"name": "E2E_SECRET", "value": "e2e-secret-value", "secret": true}}})
	specID := text(spec, "id")

	// 3 つの step: 書く → 読んで出力する → 秘密の値があることを確かめる。
	chain := createPipeline(user, base, "chain", specID,
		"sh -c 'echo passed-value > /workspace/value.txt; echo wrote'",
		`sh -c 'cat /workspace/value.txt; cat /workspace/value.txt > /dev/termination-log'`,
		`sh -c 'test -n "$E2E_SECRET" && echo secret-is-set'`)
	run := waitPipeline(user, chain, startPipeline(user, chain), "succeeded")
	steps := stepsOf(run)
	if len(steps) != 3 || !strings.Contains(text(steps[1], "output"), "passed-value") {
		test.Fatalf("step の結果が違います: %v", run)
	}
	waitFor(test, 2*time.Minute, "ログが読める", func() bool {
		status, payload := user.call("GET", chain+"/runs/"+text(run, "id")+"/steps/1/logs", nil)
		return status == http.StatusOK && strings.Contains(string(payload), "passed-value")
	})

	// 途中の失敗: 後ろは実行しない。
	broken := createPipeline(user, base, "broken", specID, "echo first", "sh -c 'echo ng; exit 3'", "echo never")
	failed := waitPipeline(user, broken, startPipeline(user, broken), "failed")
	states := stepsOf(failed)
	if text(states[0], "state") != "succeeded" || text(states[1], "state") != "failed" || states[1]["exit_code"] != float64(3) || text(states[2], "state") != "skipped" {
		test.Fatalf("失敗の扱いが違います: %v", failed)
	}

	// 中止: 動いている step を止め、すぐ次の回を始められる。
	slow := createPipeline(user, base, "slow", specID, "sleep 600", "echo never")
	runID := startPipeline(user, slow)
	waitFor(test, 3*time.Minute, "step が動き出す", func() bool {
		current := user.must(http.StatusOK, "GET", slow+"/runs/"+runID, nil)
		return text(stepsOf(current)[0], "state") == "running"
	})
	user.must(http.StatusConflict, "POST", slow+"/runs", nil)
	cancelled := user.must(http.StatusOK, "POST", slow+"/runs/"+runID+"/cancel", nil)
	if text(cancelled, "state") != "cancelled" {
		test.Fatalf("中止できていません: %v", cancelled)
	}
	var second string
	waitFor(test, 2*time.Minute, "次の回が始められる", func() bool {
		status, _ := user.call("POST", slow+"/runs", nil)
		if status != http.StatusAccepted {
			return false
		}
		second = text(items(user.must(http.StatusOK, "GET", slow+"/runs", nil))[0], "id")
		return true
	})
	user.must(http.StatusOK, "POST", slow+"/runs/"+second+"/cancel", nil)

	// 削除できる。
	for _, path := range []string{chain, broken, slow} {
		waitFor(test, 2*time.Minute, "パイプラインを削除できる", func() bool {
			status, _ := user.call("DELETE", path, nil)
			return status == http.StatusNoContent
		})
	}
}

// createPipeline は、同じ spec の step を並べたパイプラインを作り、その URL のパスを返す。
func createPipeline(user *session, base string, name string, specID string, commands ...string) string {
	user.test.Helper()
	steps := []map[string]any{}
	for index, command := range commands {
		steps = append(steps, map[string]any{"name": "step-" + string(rune('a'+index)), "spec_id": specID, "command": command, "cpu": 0.1, "memory_mb": 64})
	}
	body := map[string]any{"name": name, "timeout_seconds": 900, "workspace": map[string]any{"size_mb": 1024, "path": "/workspace"}, "steps": steps}
	return base + "/pipelines/" + text(user.must(http.StatusCreated, "POST", base+"/pipelines", body), "id")
}

// startPipeline は、実行を始めて、その ID を返す。
func startPipeline(user *session, pipeline string) string {
	user.test.Helper()
	return text(user.must(http.StatusAccepted, "POST", pipeline+"/runs", nil), "id")
}

// waitPipeline は、実行が終わるまで待ち、期待した状態であることを確かめて、記録を返す。
func waitPipeline(user *session, pipeline string, runID string, want string) map[string]any {
	user.test.Helper()
	var run map[string]any
	waitFor(user.test, 6*time.Minute, "実行が終わる", func() bool {
		run = user.must(http.StatusOK, "GET", pipeline+"/runs/"+runID, nil)
		state := text(run, "state")
		return state == "succeeded" || state == "failed" || state == "cancelled"
	})
	if text(run, "state") != want {
		user.test.Fatalf("%s を期待しましたが違います: %v", want, run)
	}
	return run
}

// stepsOf は、実行の step を返す。
func stepsOf(run map[string]any) []map[string]any {
	return items(map[string]any{"items": run["steps"]})
}
