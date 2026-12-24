//go:build e2e

package e2e

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // DB の接続(予定の時刻を動かすために使う)
)

// jobEnv は、ジョブの E2E が使う、プロジェクトとワークロードと DB。
type jobEnv struct {
	test       *testing.T
	user       *session
	base       string
	workloadID string
	database   *sql.DB
}

// newJobEnv は、利用者、プロジェクト、写す元のワークロードを用意する。後片付けは、作ったプロジェクトを消すだけ。
func newJobEnv(test *testing.T) *jobEnv {
	test.Helper()
	databaseURL := os.Getenv("E2E_DATABASE_URL")
	if databaseURL == "" {
		test.Skip("E2E_DATABASE_URL が無いので、予定の時刻を動かせません")
	}
	database, openError := sql.Open("pgx", databaseURL)
	if openError != nil {
		test.Fatal(openError)
	}
	test.Cleanup(func() { _ = database.Close() })
	user := signup(test, "e2e-jobs")
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "e2e-jobs"})
	projectID := text(project, "id")
	test.Cleanup(func() { _, _ = user.call("DELETE", "/api/v1/projects/"+projectID, nil) })
	waitFor(test, 2*time.Minute, "プロジェクトが使える", func() bool {
		return text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") == "active"
	})
	base := "/api/v1/projects/" + projectID
	workload := user.must(http.StatusAccepted, "POST", base+"/workloads", map[string]any{"name": "base", "image": "busybox:1.36", "command": []string{"sleep", "3600"},
		"cpu": 0.1, "memory_mb": 64, "count": 1, "env": []map[string]any{{"name": "E2E_SECRET", "value": "e2e-secret-value", "secret": true}}})
	return &jobEnv{test: test, user: user, base: base, workloadID: text(workload, "id"), database: database}
}

// create は、ジョブを作って ID を返す。
func (env *jobEnv) create(name string, command string, schedule map[string]any) string {
	env.test.Helper()
	body := map[string]any{"name": name, "workload_id": env.workloadID, "command": command, "schedule": schedule}
	return text(env.user.must(http.StatusCreated, "POST", env.base+"/jobs", body), "id")
}

// runs は、ジョブの実行を新しい順に返す。
func (env *jobEnv) runs(jobID string) []map[string]any {
	env.test.Helper()
	return items(env.user.must(http.StatusOK, "GET", env.base+"/jobs/"+jobID+"/runs", nil))
}

// waitRun は、実行が終わる(state が終わりのもの)まで待ち、その記録を返す。
func (env *jobEnv) waitRun(jobID string, runID string) map[string]any {
	env.test.Helper()
	var run map[string]any
	waitFor(env.test, 5*time.Minute, "実行が終わる", func() bool {
		run = env.user.must(http.StatusOK, "GET", env.base+"/jobs/"+jobID+"/runs/"+runID, nil)
		state := text(run, "state")
		return state == "succeeded" || state == "failed" || state == "skipped" || state == "cancelled"
	})
	return run
}

// waitSaved は、ログが PaaS に写されて、runtime の job が片付くまで待つ。
func (env *jobEnv) waitSaved(jobID string, runID string) map[string]any {
	env.test.Helper()
	var logs map[string]any
	waitFor(env.test, 3*time.Minute, "ログが写され、runtime の job が片付く", func() bool {
		run := env.user.must(http.StatusOK, "GET", env.base+"/jobs/"+jobID+"/runs/"+runID, nil)
		logs = env.user.must(http.StatusOK, "GET", env.base+"/jobs/"+jobID+"/runs/"+runID+"/logs", nil)
		return run["logs_saved"] == true && text(logs, "source") == "saved"
	})
	return logs
}

// due は、ジョブの次の時刻を、今より前にする(時刻が来たことにする)。once は、日時そのものも前にする。
func (env *jobEnv) due(jobID string) {
	env.test.Helper()
	statement := "UPDATE jobs SET next_run_at = now() - interval '1 second', run_at = CASE WHEN schedule_kind = 'once' THEN now() - interval '1 second' ELSE run_at END WHERE id = $1"
	if _, execError := env.database.ExecContext(context.Background(), statement, jobID); execError != nil {
		env.test.Fatal(execError)
	}
}

// hasLine は、ログに、その文を含む行があるか。
func hasLine(logs map[string]any, want string) bool {
	for _, line := range items(logs) {
		if strings.Contains(text(line, "message"), want) {
			return true
		}
	}
	return false
}

// TestJobs は、本物の runtime で、今すぐ実行(成功と失敗)、決めた日時に 1 回、くり返しの 2 回、記録とログ、片付けを通す。
func TestJobs(test *testing.T) {
	env := newJobEnv(test)
	good := env.create("e2e-ok", "sh -c 'echo hello-e2e; echo secret=$E2E_SECRET >/dev/null; exit 0'", map[string]any{"kind": "manual"})
	bad := env.create("e2e-ng", "sh -c 'echo oops-e2e >&2; exit 3'", map[string]any{"kind": "manual"})
	once := env.create("e2e-once", "echo once-e2e", map[string]any{"kind": "once", "at": time.Now().In(time.FixedZone("JST", 9*3600)).Add(time.Hour).Format("2006-01-02T15:04")})
	repeat := env.create("e2e-repeat", "echo repeat-e2e", map[string]any{"kind": "hourly", "minute": 0})

	goodRun := text(env.user.must(http.StatusAccepted, "POST", env.base+"/jobs/"+good+"/runs", nil), "id")
	badRun := text(env.user.must(http.StatusAccepted, "POST", env.base+"/jobs/"+bad+"/runs", nil), "id")
	env.user.must(http.StatusConflict, "POST", env.base+"/jobs/"+good+"/runs", nil) // 前の回が動いている間は、重ねない
	if run := env.waitRun(good, goodRun); text(run, "state") != "succeeded" || run["exit_code"] != float64(0) {
		test.Fatalf("成功を記録できていません: %v", run)
	}
	if run := env.waitRun(bad, badRun); text(run, "state") != "failed" || run["exit_code"] != float64(3) {
		test.Fatalf("失敗を記録できていません: %v", run)
	}
	if logs := env.waitSaved(good, goodRun); !hasLine(logs, "hello-e2e") {
		test.Fatalf("成功のログが残っていません: %v", logs)
	}
	if logs := env.waitSaved(bad, badRun); !hasLine(logs, "oops-e2e") {
		test.Fatalf("失敗のログが残っていません: %v", logs)
	}

	env.due(once)
	var onceRun string
	waitFor(test, time.Minute, "決めた日時の実行が始まる", func() bool {
		runs := env.runs(once)
		if len(runs) > 0 {
			onceRun = text(runs[0], "id")
		}
		return len(runs) > 0
	})
	if run := env.waitRun(once, onceRun); text(run, "state") != "succeeded" || text(run, "trigger") != "schedule" {
		test.Fatalf("決めた日時の実行が違います: %v", run)
	}
	env.waitSaved(once, onceRun)
	time.Sleep(12 * time.Second) // 見回りを 2 回以上またいでも、1 回しか動かない
	if len(env.runs(once)) != 1 {
		test.Fatalf("1 回の予定が、2 度動きました: %v", env.runs(once))
	}

	for round := 1; round <= 2; round++ {
		env.due(repeat)
		waitFor(test, time.Minute, "くり返しの実行が始まる", func() bool { return len(env.runs(repeat)) == round })
		runID := text(env.runs(repeat)[0], "id")
		if run := env.waitRun(repeat, runID); text(run, "state") != "succeeded" {
			test.Fatalf("くり返しの %d 回目が違います: %v", round, run)
		}
		if logs := env.waitSaved(repeat, runID); !hasLine(logs, "repeat-e2e") {
			test.Fatalf("くり返しのログが残っていません: %v", logs)
		}
	}
	env.checkCleanup(test)
}

// checkCleanup は、終わった実行の runtime の job がすべて片付き(cleaned)、上限の使用量が元に戻っていることを確かめる。
func (env *jobEnv) checkCleanup(test *testing.T) {
	test.Helper()
	var left int
	row := env.database.QueryRowContext(context.Background(), "SELECT count(*) FROM job_runs WHERE project_id::text = $1 AND NOT cleaned", strings.TrimPrefix(env.base, "/api/v1/projects/"))
	if scanError := row.Scan(&left); scanError != nil || left != 0 {
		test.Fatalf("片付いていない実行があります: %d %v", left, scanError)
	}
	quota := env.user.must(http.StatusOK, "GET", "/api/v1/quota", nil)
	usage, _ := quota["usage"].(map[string]any)
	if usage["cpu_millis"] != float64(100) {
		test.Fatalf("終わったジョブの CPU が、上限に数えられたままです: %v", usage)
	}
}
