//go:build apitest

package apitest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// jobScope は、ジョブのテストの 1 人分の道具(利用者、プロジェクト、ワークロード)。
type jobScope struct {
	harness    *harness
	user       *client
	projectID  string
	base       string
	workloadID string
	specID     string
}

// newJobScope は、利用者とプロジェクトと、ワークロードを作ってできた spec を用意する。
func newJobScope(test *testing.T, harness *harness, userName string) *jobScope {
	test.Helper()
	user := harness.signup(userName)
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	workload := user.must(http.StatusAccepted, "POST", base+"/workloads", map[string]any{"name": "diary", "image": "python:3", "cpu": 0.25, "memory_mb": 256, "count": 1,
		"env":   []map[string]any{{"name": "SMTP_PASSWORD", "value": "s3cret-value-for-test", "secret": true}, {"name": "MODE", "value": "prod", "secret": false}},
		"ports": []map[string]any{{"name": "http", "port": 80, "protocol": "http"}}})
	specID := text(items(user.must(http.StatusOK, "GET", base+"/specs", nil))[0], "id")
	return &jobScope{harness: harness, user: user, projectID: projectID, base: base, workloadID: text(workload, "id"), specID: specID}
}

// jobBody は、ジョブを作る本文。
func (scope *jobScope) jobBody(name string, schedule map[string]any) map[string]any {
	return map[string]any{"name": name, "spec_id": scope.specID, "command": "python send_digest.py --to 'a b'", "schedule": schedule}
}

// create は、ジョブを作って、ID を返す。
func (scope *jobScope) create(test *testing.T, name string, schedule map[string]any) string {
	test.Helper()
	return text(scope.user.must(http.StatusCreated, "POST", scope.base+"/jobs", scope.jobBody(name, schedule)), "id")
}

// runNow は、今すぐ実行して、実行の ID を返す。
func (scope *jobScope) runNow(test *testing.T, jobID string) string {
	test.Helper()
	return text(scope.user.must(http.StatusAccepted, "POST", scope.base+"/jobs/"+jobID+"/runs", nil), "id")
}

// runs は、ジョブの実行を新しい順に返す。
func (scope *jobScope) runs(jobID string) []map[string]any {
	return items(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs", nil))
}

// patrol は、見回りを 1 回行う。
func (scope *jobScope) patrol(test *testing.T) {
	test.Helper()
	if patrolError := scope.harness.app.Jobs.Patrol(context.Background()); patrolError != nil {
		test.Fatalf("見回りに失敗しました: %v", patrolError)
	}
}

// exec は、DB に直接 SQL を流す(時刻を動かす、テストの準備)。
func (harness *harness) exec(statement string, arguments ...any) {
	harness.test.Helper()
	if _, execError := harness.testDB.ExecContext(context.Background(), statement, arguments...); execError != nil {
		harness.test.Fatalf("SQL を流せません: %v: %s", execError, statement)
	}
}

// count は、数を返す SQL の結果を返す。
func (harness *harness) count(statement string, arguments ...any) int {
	harness.test.Helper()
	var number int
	if scanError := harness.testDB.QueryRowContext(context.Background(), statement, arguments...).Scan(&number); scanError != nil {
		harness.test.Fatalf("SQL を流せません: %v: %s", scanError, statement)
	}
	return number
}

// runtimeJobOf は、実行に対応する runtime の job の ID を返す。
func (scope *jobScope) runtimeJobOf(test *testing.T, runID string) string {
	test.Helper()
	var runtimeID string
	row := scope.harness.testDB.QueryRowContext(context.Background(), "SELECT coalesce(runtime_workload_id::text, '') FROM job_runs WHERE id = $1", runID)
	if scanError := row.Scan(&runtimeID); scanError != nil {
		test.Fatal(scanError)
	}
	return runtimeID
}

// settle は、終わった実行の、ログの収集を待つ時間を過ぎたことにする。
func (scope *jobScope) settle(runID string) {
	scope.harness.exec("UPDATE job_runs SET finished_at = now() - interval '5 minutes' WHERE id = $1", runID)
}

// usageCPU は、利用者の CPU の使用量(ミリコア)を返す。
func (scope *jobScope) usageCPU() int {
	usage, _ := scope.user.must(http.StatusOK, "GET", "/api/v1/quota", nil)["usage"].(map[string]any)
	cpu, _ := usage["cpu_millis"].(float64)
	return int(cpu)
}

// TestJobs_今すぐ実行して成功を記録しログを残して片付ける は、今すぐ実行の流れ(runtime に job を作る、上限に数える、結果、ログを写す、runtime の job を消す)を通す。
func TestJobs_今すぐ実行して成功を記録しログを残して片付ける(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-owner")
	jobID := scope.create(test, "朝のまとめメール", map[string]any{"kind": "manual"})
	before := scope.usageCPU()

	runID := scope.runNow(test, jobID)
	jobs := harness.fake.jobs()
	if len(jobs) != 1 {
		test.Fatalf("runtime に job が 1 つできるはずです: %d", len(jobs))
	}
	checkJobSpec(test, jobs[0], harness.fake.jobSpec(jobs[0].ID))
	if after := scope.usageCPU(); after != before+250 {
		test.Fatalf("動いている間、ジョブの CPU が上限に数えられていません: %d → %d", before, after)
	}
	run := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil)
	if text(run, "state") != "running" || text(run, "trigger") != "manual" || text(run, "spec_name") != "diary" {
		test.Fatalf("実行の記録が違います: %v", run)
	}

	harness.fake.finishJob(jobs[0].ID, 0, "sent 3 mails", "done")
	run = scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil)
	if text(run, "state") != "succeeded" || run["exit_code"] != float64(0) || text(run, "finished_at") == "" {
		test.Fatalf("成功を記録できていません: %v", run)
	}
	if scope.usageCPU() != before {
		test.Fatalf("終わったのに、CPU が空いていません: %d", scope.usageCPU())
	}
	// ログの収集を待つ間は、runtime の job を消さない。
	scope.patrol(test)
	if len(harness.fake.jobs()) != 1 {
		test.Fatal("ログを写す前に、runtime の job を消しました")
	}
	scope.settle(runID)
	scope.patrol(test)
	if len(harness.fake.jobs()) != 0 {
		test.Fatalf("写し終えたのに、runtime の job が残っています: %d", len(harness.fake.jobs()))
	}
	checkSavedLogs(test, scope, jobID, runID)
	if strings.Contains(harness.logs.String(), "s3cret-value-for-test") {
		test.Fatal("秘密の値がログに出ています")
	}
}

// TestJobs_失敗は終了コードを記録する は、0 以外で終わった実行が failed になり、終了コードと理由が残ることを確かめる。
func TestJobs_失敗は終了コードを記録する(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-fail")
	jobID := scope.create(test, "壊れるジョブ", map[string]any{"kind": "manual"})
	runID := scope.runNow(test, jobID)
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 3, "boom")
	scope.patrol(test)
	run := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil)
	if text(run, "state") != "failed" || run["exit_code"] != float64(3) || !strings.Contains(text(run, "reason"), "3") {
		test.Fatalf("失敗を記録できていません: %v", run)
	}
	list := items(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs", nil))
	lastRun, _ := list[0]["last_run"].(map[string]any)
	if text(lastRun, "state") != "failed" {
		test.Fatalf("ジョブの一覧に、直近の実行が出ていません: %v", list[0])
	}
}

// TestJobs_前の回が動いている間は飛ばす は、今すぐ実行が 409 になり、予定の回が skipped で記録され、次の時刻へ進むことを確かめる。
func TestJobs_前の回が動いている間は飛ばす(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-skip")
	jobID := scope.create(test, "毎時", map[string]any{"kind": "hourly", "minute": 0})
	scope.runNow(test, jobID)
	scope.user.must(http.StatusConflict, "POST", scope.base+"/jobs/"+jobID+"/runs", nil)
	scope.user.must(http.StatusConflict, "DELETE", scope.base+"/jobs/"+jobID, nil)

	harness.exec("UPDATE jobs SET next_run_at = now() - interval '10 seconds'")
	scope.patrol(test)
	runs := scope.runs(jobID)
	if len(runs) != 2 || text(runs[0], "state") != "skipped" || text(runs[0], "reason") == "" || text(runs[0], "trigger") != "schedule" {
		test.Fatalf("予定の回が skipped になっていません: %v", runs)
	}
	if len(harness.fake.jobs()) != 1 {
		test.Fatalf("飛ばした回で、runtime に job を作りました: %d", len(harness.fake.jobs()))
	}
	job := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID, nil)
	next, _ := time.Parse(time.RFC3339, text(job, "next_run_at"))
	if !next.After(time.Now()) {
		test.Fatalf("次の時刻へ進んでいません: %v", job["next_run_at"])
	}
}

// TestJobs_止まっていた間の分はまとめて実行しない は、backend が数時間止まっていたくり返しのジョブが、実行されず、1 つだけ記録されて、次の時刻へ進むことを確かめる。
func TestJobs_止まっていた間の分はまとめて実行しない(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-downtime")
	jobID := scope.create(test, "毎時", map[string]any{"kind": "hourly", "minute": 0})
	harness.exec("UPDATE jobs SET next_run_at = now() - interval '5 hours'")
	scope.patrol(test)
	scope.patrol(test)
	runs := scope.runs(jobID)
	if len(runs) != 1 || text(runs[0], "state") != "skipped" || !strings.Contains(text(runs[0], "reason"), "止まっていた") || len(harness.fake.jobs()) != 0 {
		test.Fatalf("止まっていた間の分を、まとめて実行したか、記録が違います: %v", runs)
	}
	job := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID, nil)
	if next, _ := time.Parse(time.RFC3339, text(job, "next_run_at")); !next.After(time.Now()) {
		test.Fatalf("次の時刻が今より後ではありません: %v", job["next_run_at"])
	}
}

// TestJobs_決めた日時に1回だけ動く は、once のジョブが、時刻が来ると 1 回だけ動き、その後は次の時刻が無くなることを確かめる。
func TestJobs_決めた日時に1回だけ動く(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-once")
	at := time.Now().In(time.FixedZone("JST", 9*3600)).Add(time.Hour).Format("2006-01-02T15:04")
	jobID := scope.create(test, "あとで", map[string]any{"kind": "once", "at": at})
	scope.patrol(test)
	if len(scope.runs(jobID)) != 0 {
		test.Fatal("時刻の前に動きました")
	}
	harness.exec("UPDATE jobs SET next_run_at = now() - interval '1 second', run_at = now() - interval '1 second'") // 日時が来たことにする
	scope.patrol(test)
	scope.patrol(test)
	runs := scope.runs(jobID)
	if len(runs) != 1 || text(runs[0], "state") != "running" || text(runs[0], "trigger") != "schedule" || text(runs[0], "scheduled_for") == "" {
		test.Fatalf("1 回の予定が動いていません: %v", runs)
	}
	job := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID, nil)
	if job["next_run_at"] != nil {
		test.Fatalf("済んだ 1 回の予定に、次の時刻が残っています: %v", job["next_run_at"])
	}
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 0)
	scope.patrol(test)
	scope.patrol(test)
	if len(scope.runs(jobID)) != 1 {
		test.Fatal("1 回の予定が、2 度動きました")
	}
}

// TestJobs_くり返しは回ごとに動く は、くり返しのジョブが、時刻が来るたびに 1 回ずつ動き、予定の時刻が回ごとに違うことを確かめる。
func TestJobs_くり返しは回ごとに動く(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-repeat")
	jobID := scope.create(test, "毎日", map[string]any{"kind": "daily", "time": "07:00"})
	for round := 1; round <= 2; round++ {
		harness.exec("UPDATE jobs SET next_run_at = now() - interval '1 second' - make_interval(mins => $1)", round)
		scope.patrol(test)
		runs := scope.runs(jobID)
		if len(runs) != round || text(runs[0], "state") != "running" {
			test.Fatalf("%d 回目が動いていません: %v", round, runs)
		}
		harness.fake.finishJob(harness.fake.jobs()[0].ID, 0, fmt.Sprintf("round %d", round))
		scope.patrol(test)
		scope.settle(text(runs[0], "id"))
		scope.patrol(test)
		if len(harness.fake.jobs()) != 0 {
			test.Fatalf("%d 回目の後、runtime の job が残っています", round)
		}
	}
	runs := scope.runs(jobID)
	if text(runs[0], "scheduled_for") == text(runs[1], "scheduled_for") || text(runs[0], "state") != "succeeded" || text(runs[1], "state") != "succeeded" {
		test.Fatalf("2 回分の記録が違います: %v", runs)
	}
	all := items(scope.user.must(http.StatusOK, "GET", scope.base+"/job-runs", nil))
	if len(all) != 2 || text(all[0], "job_name") != "毎日" {
		test.Fatalf("プロジェクトの実行の記録が違います: %v", all)
	}
}

// TestJobs_同じ回は2度実行しない は、同じ予定の回を取り合う 8 つの要求のうち、1 つだけが取れて、runtime の job も 1 つだけできることを確かめる。
func TestJobs_同じ回は2度実行しない(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-race")
	jobID := scope.create(test, "毎時", map[string]any{"kind": "hourly", "minute": 0})
	harness.exec("UPDATE jobs SET next_run_at = now() - interval '1 second'")
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			_ = harness.app.Jobs.Patrol(context.Background()) // 取れなかった見回りは何もしない。失敗は、下の数で分かる
		}()
	}
	group.Wait()
	if runs := scope.runs(jobID); len(runs) != 1 || len(harness.fake.jobs()) != 1 {
		test.Fatalf("同じ回を 2 度実行しました: 記録 %d、runtime の job %d", len(runs), len(harness.fake.jobs()))
	}
	// DB の一意の制約が、最後の守り(見回りのロックが働かない 2 つ目の backend でも、同じ回は足せない)。
	var duplicate error
	_, duplicate = harness.testDB.ExecContext(context.Background(), `INSERT INTO job_runs (id, job_id, project_id, user_id, job_name, spec_name, command, trigger, scheduled_for, state)
		SELECT gen_random_uuid(), job_id, project_id, user_id, job_name, spec_name, command, trigger, scheduled_for, 'skipped' FROM job_runs WHERE job_id = $1`, jobID)
	if duplicate == nil || !strings.Contains(duplicate.Error(), "23505") {
		test.Fatalf("同じ (ジョブ, 予定の時刻) を、もう 1 つ足せました: %v", duplicate)
	}
}

// TestJobs_上限を超える実行は断り終わると空く は、ジョブの CPU が利用者の上限に数えられ、同時に動かしても上限を超えず、終わると空くことを確かめる。
func TestJobs_上限を超える実行は断り終わると空く(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-quota")
	harness.setLimit("max_cpu_millis", 1000) // ワークロード 250 + ジョブ 250 × 3
	var jobIDs []string
	for index := range 6 {
		jobIDs = append(jobIDs, scope.create(test, fmt.Sprintf("job-%d", index), map[string]any{"kind": "manual"}))
	}
	var group sync.WaitGroup
	var mutex sync.Mutex
	started, refused := 0, 0
	for _, jobID := range jobIDs {
		group.Add(1)
		go func() {
			defer group.Done()
			status, _ := scope.user.call("POST", scope.base+"/jobs/"+jobID+"/runs", nil)
			mutex.Lock()
			defer mutex.Unlock()
			switch status {
			case http.StatusAccepted:
				started++
			case http.StatusConflict:
				refused++
			default:
				test.Errorf("想定外の状態: %d", status)
			}
		}()
	}
	group.Wait()
	if started != 3 || refused != 3 || len(harness.fake.jobs()) != 3 || scope.usageCPU() != 1000 {
		test.Fatalf("上限の中に収まっていません: 開始 %d、拒否 %d、runtime の job %d、CPU %d", started, refused, len(harness.fake.jobs()), scope.usageCPU())
	}
	// 断った「今すぐ実行」は、記録にも残らない。
	if count := harness.count("SELECT count(*) FROM job_runs"); count != 3 {
		test.Fatalf("断った実行が、記録に残っています: %d", count)
	}
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 0)
	scope.patrol(test)
	if scope.usageCPU() != 750 {
		test.Fatalf("終わった実行の CPU が空いていません: %d", scope.usageCPU())
	}
	for _, jobID := range jobIDs {
		if harness.count("SELECT count(*) FROM job_runs WHERE job_id = $1", jobID) == 0 {
			scope.user.must(http.StatusAccepted, "POST", scope.base+"/jobs/"+jobID+"/runs", nil)
			return
		}
	}
	test.Fatal("動かしていないジョブがありません")
}

// TestJobs_runtimeに作った後に落ちても二重に作らず迷子を残さない は、runtime に job を作った後、DB に書く前に落ちた状態から、見回りが、同じ job を引き継ぐことと、あきらめた実行の迷子を消すことを確かめる。
func TestJobs_runtimeに作った後に落ちても二重に作らず迷子を残さない(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-crash")
	jobID := scope.create(test, "落ちる", map[string]any{"kind": "manual"})
	runID := scope.runNow(test, jobID)
	original := harness.fake.jobs()[0]
	// 落ちた状態を作る: runtime に job はあるが、DB は starting のまま、runtime の ID を知らない。
	harness.exec("UPDATE job_runs SET state = 'starting', runtime_workload_id = NULL, started_at = NULL, updated_at = now() - interval '1 minute' WHERE id = $1", runID)
	scope.patrol(test)
	jobs := harness.fake.jobs()
	if len(jobs) != 1 || jobs[0].ID != original.ID || scope.runtimeJobOf(test, runID) != original.ID {
		test.Fatalf("同じ名前の job を引き継げていません(二重に作った、または見つけられない): %d 個", len(jobs))
	}
	// あきらめる場合: 10 分以上動かし始められなかった実行は failed になり、runtime に作っていた job も消える。
	harness.fake.finishJob(original.ID, 0)
	scope.patrol(test)
	scope.settle(runID)
	scope.patrol(test)
	second := scope.runNow(test, jobID)
	harness.exec("UPDATE job_runs SET state = 'starting', runtime_workload_id = NULL, started_at = NULL, created_at = now() - interval '11 minutes', updated_at = now() - interval '1 minute' WHERE id = $1", second)
	scope.patrol(test)
	if state := text(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+second, nil), "state"); state != "failed" {
		test.Fatalf("あきらめた実行が failed になりません: %s", state)
	}
	scope.patrol(test)
	if len(harness.fake.jobs()) != 0 {
		test.Fatalf("迷子の job が残っています: %d", len(harness.fake.jobs()))
	}
}

// TestJobs_runtimeがしばらく使えなくても続きから進む は、runtime への作成が一時的に失敗しても、実行が starting で残り、回復後に見回りが動かすことを確かめる。
func TestJobs_runtimeがしばらく使えなくても続きから進む(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-retry")
	jobID := scope.create(test, "待つ", map[string]any{"kind": "manual"})
	tenantPath := "/api/v1/tenants/" + harness.fake.tenantOf(scope.projectID) + "/workloads"
	harness.fake.force(tenantPath, http.StatusServiceUnavailable)
	runID := scope.runNow(test, jobID)
	if state := text(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil), "state"); state != "starting" || len(harness.fake.jobs()) != 0 {
		test.Fatalf("starting のまま待つはずです: %s", state)
	}
	harness.fake.force(tenantPath, 0)
	harness.exec("UPDATE job_runs SET updated_at = now() - interval '1 minute'")
	scope.patrol(test)
	if state := text(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil), "state"); state != "running" || len(harness.fake.jobs()) != 1 {
		test.Fatalf("回復後に動いていません: %s", state)
	}
}

// TestJobs_一時停止と再開と変更と削除 は、一時停止で予定が止まり、再開は止まっていた間の分を実行せず、変更が次の時刻を決め直し、削除で runtime に残った job も消えることを確かめる。
func TestJobs_一時停止と再開と変更と削除(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-edit")
	jobID := scope.create(test, "毎時", map[string]any{"kind": "hourly", "minute": 30})
	paused := scope.user.must(http.StatusOK, "POST", scope.base+"/jobs/"+jobID+"/pause", nil)
	if paused["enabled"] != false || paused["next_run_at"] != nil {
		test.Fatalf("一時停止になっていません: %v", paused)
	}
	harness.exec("UPDATE jobs SET next_run_at = now() - interval '1 hour'") // 一時停止の間に時刻が来ても、見回りは取らない
	scope.patrol(test)
	if len(scope.runs(jobID)) != 0 {
		test.Fatal("一時停止の間に動きました")
	}
	resumed := scope.user.must(http.StatusOK, "POST", scope.base+"/jobs/"+jobID+"/resume", nil)
	if next, _ := time.Parse(time.RFC3339, text(resumed, "next_run_at")); resumed["enabled"] != true || !next.After(time.Now()) {
		test.Fatalf("再開が、今より後の次の時刻から始まっていません: %v", resumed)
	}
	changed := scope.user.must(http.StatusOK, "PUT", scope.base+"/jobs/"+jobID, scope.jobBody("毎週", map[string]any{"kind": "weekly", "weekday": "mon", "time": "09:00"}))
	schedule, _ := changed["schedule"].(map[string]any)
	if text(changed, "name") != "毎週" || text(schedule, "text") != "毎週月曜 09:00" || text(schedule, "weekday") != "mon" {
		test.Fatalf("変更できていません: %v", changed)
	}
	scope.user.must(http.StatusConflict, "POST", scope.base+"/jobs", scope.jobBody("毎週", map[string]any{"kind": "manual"})) // 同じ名前
	runID := scope.runNow(test, jobID)
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 0)
	scope.patrol(test)
	// runtime に job が残ったままでも、ジョブを消すと、runtime の job も消える。
	scope.user.must(http.StatusNoContent, "DELETE", scope.base+"/jobs/"+jobID, nil)
	if len(harness.fake.jobs()) != 0 || harness.count("SELECT count(*) FROM job_runs WHERE id = $1", runID) != 0 {
		test.Fatal("ジョブを消した後に、runtime の job か記録が残っています")
	}
	scope.user.must(http.StatusNotFound, "GET", scope.base+"/jobs/"+jobID, nil)
}

// TestJobs_入力の誤りは断る は、名前、コマンド、予定、ワークロードの誤りが 400 になることを確かめる。
func TestJobs_入力の誤りは断る(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-invalid")
	manual := map[string]any{"kind": "manual"}
	cases := []map[string]any{
		scope.jobBody("", manual),
		scope.jobBody("名前", map[string]any{"kind": "monthly"}),
		scope.jobBody("名前", map[string]any{"kind": "cron", "cron": "0 7 * *"}),
		scope.jobBody("名前", map[string]any{"kind": "cron", "cron": "* * * * *"}),
		scope.jobBody("名前", map[string]any{"kind": "once", "at": "2020-01-01T00:00"}),
		scope.jobBody("名前", map[string]any{"kind": "daily", "time": "25:00"}),
		{"name": "名前", "spec_id": scope.specID, "command": "echo 'x", "schedule": manual},
		{"name": "名前", "spec_id": scope.specID, "command": "", "schedule": manual},
		{"name": "名前", "workload_id": "00000000-0000-7000-8000-000000000999", "command": "true", "schedule": manual},
	}
	for index, body := range cases {
		scope.user.must(http.StatusBadRequest, "POST", scope.base+"/jobs", body)
		_ = index
	}
}

// TestJobs_ワークロードを消しても動きspecは消せない は、ジョブが spec から動くので、元のワークロードを消しても動かせ、使っている spec は消せないことを確かめる。
func TestJobs_ワークロードを消しても動きspecは消せない(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-gone")
	jobID := scope.create(test, "毎時", map[string]any{"kind": "hourly", "minute": 0})
	scope.user.must(http.StatusAccepted, "DELETE", scope.base+"/workloads/"+scope.workloadID, nil)
	scope.user.must(http.StatusConflict, "DELETE", scope.base+"/specs/"+scope.specID, nil)
	scope.runNow(test, jobID)
}

// TestJobs_専有のボリュームは付けず共有は付ける は、ジョブの Spec に、共有のボリュームだけがつながり、選んだ大きさで動くことを確かめる。
func TestJobs_専有のボリュームは付けず共有は付ける(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-volume")
	scope.user.must(http.StatusAccepted, "POST", scope.base+"/volumes", map[string]any{"name": "private", "size_mb": 1024, "shared": false})
	scope.user.must(http.StatusAccepted, "POST", scope.base+"/volumes", map[string]any{"name": "common", "size_mb": 1024, "shared": true})
	spec := scope.user.must(http.StatusCreated, "POST", scope.base+"/specs", map[string]any{"name": "batch", "image": "python:3", "data_paths": []string{"/private", "/common"}})
	scope.specID = text(spec, "id")
	body := scope.jobBody("ボリューム", map[string]any{"kind": "manual"})
	body["cpu"], body["memory_mb"] = 0.5, 512
	body["volumes"] = map[string]any{"/private": "private", "/common": "common"}
	jobID := text(scope.user.must(http.StatusCreated, "POST", scope.base+"/jobs", body), "id")
	scope.runNow(test, jobID)
	sent := harness.fake.jobSpec(harness.fake.jobs()[0].ID)
	if len(sent.Mounts) != 1 || sent.Mounts[0].Volume != "common" || sent.Mounts[0].Path != "/common" || sent.Resources.MemoryMiB != 512 {
		test.Fatalf("共有のボリュームだけがつながり、選んだ大きさになるはずです: %+v", sent)
	}
}

// TestJobs_動いている実行を止められる は、止めると runtime の job が消え、cancelled で記録され、上限が空くことを確かめる。
func TestJobs_動いている実行を止められる(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-cancel")
	jobID := scope.create(test, "長い", map[string]any{"kind": "manual"})
	before := scope.usageCPU()
	runID := scope.runNow(test, jobID)
	cancelled := scope.user.must(http.StatusOK, "POST", scope.base+"/jobs/"+jobID+"/runs/"+runID+"/cancel", nil)
	if text(cancelled, "state") != "cancelled" || len(harness.fake.jobs()) != 0 || scope.usageCPU() != before {
		test.Fatalf("止められていません: %v", cancelled)
	}
	scope.user.must(http.StatusConflict, "POST", scope.base+"/jobs/"+jobID+"/runs/"+runID+"/cancel", nil)
}

// TestJobs_runtimeから消えた実行は失敗にする は、runtime の job が手で消されたとき、実行が failed になって上限が空くことを確かめる。
func TestJobs_runtimeから消えた実行は失敗にする(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-vanish")
	jobID := scope.create(test, "消える", map[string]any{"kind": "manual"})
	runID := scope.runNow(test, jobID)
	harness.fake.forget(harness.fake.jobs()[0].ID)
	run := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID, nil)
	if text(run, "state") != "failed" || text(run, "reason") == "" {
		test.Fatalf("消えた job が failed になりません: %v", run)
	}
}

// TestJobs_古い実行の記録は20回分だけ残す は、20 回を超えた古い実行が消えることを確かめる。
func TestJobs_古い実行の記録は20回分だけ残す(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-prune")
	jobID := scope.create(test, "たくさん", map[string]any{"kind": "manual"})
	for index := range 23 {
		runID := scope.runNow(test, jobID)
		harness.fake.finishJob(harness.fake.jobs()[0].ID, 0, fmt.Sprintf("line %d", index))
		scope.patrol(test)
		scope.settle(runID)
		scope.patrol(test)
	}
	if count := harness.count("SELECT count(*) FROM job_runs WHERE job_id = $1", jobID); count != 20 {
		test.Fatalf("残っている実行が 20 ではありません: %d", count)
	}
}

// TestJobs_runtimeがログを消した後も写したログは読める は、runtime のログが空になっても、PaaS に写したログが返ることを確かめる。
func TestJobs_runtimeがログを消した後も写したログは読める(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-logs")
	jobID := scope.create(test, "ログ", map[string]any{"kind": "manual"})
	runID := scope.runNow(test, jobID)
	big := strings.Repeat("x", 100)
	var lines []string
	for index := range 2500 {
		lines = append(lines, fmt.Sprintf("%04d %s", index, big))
	}
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 0, lines...)
	scope.patrol(test)
	scope.settle(runID)
	scope.patrol(test)
	harness.fake.mutex.Lock()
	harness.fake.logs = map[string][]runtime.LogEntry{}
	harness.fake.mutex.Unlock()
	logs := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID+"/logs", nil)
	got := items(logs)
	if text(logs, "source") != "saved" || logs["truncated"] != true || len(got) == 0 || len(got) > 2000 || !strings.HasPrefix(text(got[len(got)-1], "message"), "2499") {
		test.Fatalf("上限つきで、新しい方を写せていません: 件数 %d、%v", len(got), logs["truncated"])
	}
}

// TestJobs_他人のジョブはどのAPIでも404 は、他の利用者のプロジェクトとジョブが、全部の API で 404 になる(有無を教えない)ことを確かめる。
func TestJobs_他人のジョブはどのAPIでも404(test *testing.T) {
	harness := newHarness(test, "open")
	owner := newJobScope(test, harness, "jobs-owner2")
	other := harness.signup("jobs-other")
	jobID := owner.create(test, "mine", map[string]any{"kind": "manual"})
	runID := owner.runNow(test, jobID)
	jobPath := owner.base + "/jobs/" + jobID
	targets := []struct {
		method, path string
		body         any
	}{
		{"GET", owner.base + "/jobs", nil}, {"POST", owner.base + "/jobs", owner.jobBody("steal", map[string]any{"kind": "manual"})},
		{"GET", owner.base + "/job-runs", nil}, {"GET", jobPath, nil}, {"PUT", jobPath, owner.jobBody("steal", map[string]any{"kind": "manual"})}, {"DELETE", jobPath, nil},
		{"POST", jobPath + "/pause", nil}, {"POST", jobPath + "/resume", nil}, {"GET", jobPath + "/runs", nil}, {"POST", jobPath + "/runs", nil},
		{"GET", jobPath + "/runs/" + runID, nil}, {"POST", jobPath + "/runs/" + runID + "/cancel", nil}, {"GET", jobPath + "/runs/" + runID + "/logs", nil},
	}
	for _, target := range targets {
		if status, payload := other.call(target.method, target.path, target.body); status != http.StatusNotFound {
			test.Errorf("%s %s: 404 になりません: %d %s", target.method, target.path, status, payload)
		}
	}
	// 自分のプロジェクトから、他人のジョブや実行は見えない。
	mine := other.newProject("mine")
	other.must(http.StatusNotFound, "GET", "/api/v1/projects/"+mine+"/jobs/"+jobID, nil)
	other.must(http.StatusNotFound, "GET", "/api/v1/projects/"+mine+"/jobs/"+jobID+"/runs/"+runID, nil)
	body := owner.jobBody("steal", map[string]any{"kind": "manual"})
	other.must(http.StatusBadRequest, "POST", "/api/v1/projects/"+mine+"/jobs", body) // 他人のワークロードは、自分のプロジェクトには無い
	owner.user.must(http.StatusOK, "GET", jobPath, nil)
}

// checkJobSpec は、runtime に作られた job が、ワークロードの Spec を写したものであることを確かめる。
func checkJobSpec(test *testing.T, job runtime.Workload, spec runtime.SpecInput) {
	test.Helper()
	if job.Type != "job" || job.Count != nil || spec.Image != "python:3" || strings.Join(spec.Command, "|") != "python|send_digest.py|--to|a b" {
		test.Fatalf("job の中身が違います: %+v %+v", job, spec)
	}
	if len(spec.Ports) != 0 || spec.HealthCheck != nil || spec.Retries == nil || *spec.Retries != 0 || spec.TimeoutSeconds == nil || len(spec.Env) != 2 || !spec.Env[0].Secret || spec.Env[0].Value != "s3cret-value-for-test" {
		test.Fatalf("ワークロードの Spec を写せていません(ポートとヘルスチェックは外し、環境変数は秘密のまま写す): %+v", spec)
	}
}

// checkSavedLogs は、終わった実行のログが、PaaS に写されて読めることを確かめる。
func checkSavedLogs(test *testing.T, scope *jobScope, jobID string, runID string) {
	test.Helper()
	logs := scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID+"/logs", nil)
	lines := items(logs)
	if text(logs, "source") != "saved" || len(lines) != 2 || text(lines[0], "message") != "sent 3 mails" {
		test.Fatalf("ログを PaaS に写せていません: %v", logs)
	}
}

// TestJobs_動いている間の長いログは新しい行を古い順で返す は、runtime の 1 ページを超えるログを、写す前に読んだときの順番を確かめる。
func TestJobs_動いている間の長いログは新しい行を古い順で返す(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newJobScope(test, harness, "jobs-long")
	jobID := scope.create(test, "長いログ", map[string]any{"kind": "manual"})
	runID := scope.runNow(test, jobID)
	lines := make([]string, 1200)
	for index := range lines {
		lines[index] = fmt.Sprintf("%04d", index)
	}
	harness.fake.finishJob(harness.fake.jobs()[0].ID, 0, lines...)
	got := items(scope.user.must(http.StatusOK, "GET", scope.base+"/jobs/"+jobID+"/runs/"+runID+"/logs", nil))
	if len(got) != len(lines) {
		test.Fatalf("件数が違います: %d", len(got))
	}
	for index, line := range got {
		if text(line, "message") != lines[index] {
			test.Fatalf("%d 行目が違います: %s", index, text(line, "message"))
		}
	}
}
