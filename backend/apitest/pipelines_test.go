//go:build apitest

package apitest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// pipelineScope は、パイプラインのテストの 1 人分の道具。
type pipelineScope struct {
	*jobScope
}

// newPipelineScope は、利用者、プロジェクト、秘密の値を持つ spec を用意する。
func newPipelineScope(test *testing.T, harness *harness, userName string) *pipelineScope {
	test.Helper()
	return &pipelineScope{newJobScope(test, harness, userName)}
}

// body は、2 step の定義の本文。
func (scope *pipelineScope) body(name string) map[string]any {
	return map[string]any{"name": name, "workspace": map[string]any{"size_mb": 1024, "path": "/workspace"}, "steps": []map[string]any{
		{"name": "first", "spec_id": scope.specID, "command": "sh -c 'echo 1'", "cpu": 0.5, "memory_mb": 512},
		{"name": "second", "spec_id": scope.specID, "command": "echo 2", "retries": 2, "timeout_seconds": 60},
	}}
}

// create は、定義を作って ID を返す。
func (scope *pipelineScope) create(name string) string {
	scope.harness.test.Helper()
	return text(scope.user.must(http.StatusCreated, "POST", scope.base+"/pipelines", scope.body(name)), "id")
}

// start は、実行して、応答を返す。
func (scope *pipelineScope) start(pipelineID string) map[string]any {
	scope.harness.test.Helper()
	return scope.user.must(http.StatusAccepted, "POST", scope.base+"/pipelines/"+pipelineID+"/runs", nil)
}

// run は、実行を読む。
func (scope *pipelineScope) run(pipelineID string, runID string) map[string]any {
	scope.harness.test.Helper()
	return scope.user.must(http.StatusOK, "GET", scope.base+"/pipelines/"+pipelineID+"/runs/"+runID, nil)
}

// sweep は、パイプラインの見回りを 1 回行う。
func (scope *pipelineScope) sweep(test *testing.T) {
	test.Helper()
	if patrolError := scope.harness.app.Pipelines.Patrol(context.Background()); patrolError != nil {
		test.Fatalf("見回りに失敗しました: %v", patrolError)
	}
}

// states は、実行の step の状態をつなげて返す。
func states(run map[string]any) string {
	steps, _ := run["steps"].([]any)
	var found []string
	for _, step := range steps {
		entry, _ := step.(map[string]any)
		found = append(found, text(entry, "state"))
	}
	return strings.Join(found, ",")
}

// TestPipelines_順に実行して結果を記録してから消す は、実行の流れと、上限、秘密の値の扱いを通す。
func TestPipelines_順に実行して結果を記録してから消す(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-owner")
	pipelineID := scope.create("report")
	before := scope.usageCPU()

	started := scope.start(pipelineID)
	runID := text(started, "id")
	if text(started, "state") != "running" || started["number"] != float64(1) || states(started) != "running,pending" {
		test.Fatalf("実行の記録が違います: %v", started)
	}
	live := harness.fake.livePipelines()
	if len(live) != 1 || live[0].Name != "report-1" {
		test.Fatalf("runtime のパイプラインが違います: %v", live)
	}
	checkSentPipeline(test, harness.fake.pipelineRequests[0])
	// 確保するのは、step の最大(0.5 コア)。
	if scope.usageCPU() != before+500 {
		test.Fatalf("確保した量が違います: %d → %d", before, scope.usageCPU())
	}
	if harness.count("SELECT count(*) FROM pipeline_runs WHERE request IS NOT NULL") != 0 {
		test.Fatal("runtime に作った後も、送る内容が残っています")
	}
	scope.user.must(http.StatusConflict, "POST", scope.base+"/pipelines/"+pipelineID+"/runs", nil)
	scope.user.must(http.StatusConflict, "DELETE", scope.base+"/pipelines/"+pipelineID, nil)
	scope.user.must(http.StatusConflict, "DELETE", scope.base+"/specs/"+scope.specID, nil)

	harness.fake.finishStep(live[0].ID, 0, "hello")
	if run := scope.run(pipelineID, runID); states(run) != "succeeded,running" {
		test.Fatalf("1 つ目の step の結果がありません: %v", run)
	}
	harness.fake.finishStep(live[0].ID, 0, "bye")
	run := scope.run(pipelineID, runID)
	if text(run, "state") != "succeeded" || states(run) != "succeeded,succeeded" || text(run, "finished_at") == "" {
		test.Fatalf("成功を記録できていません: %v", run)
	}
	if scope.usageCPU() != before {
		test.Fatal("終わったのに、CPU が空いていません")
	}
	scope.sweep(test)
	if len(harness.fake.livePipelines()) != 1 {
		test.Fatal("ログの収集を待たずに、runtime の側を消しました")
	}
	harness.exec("UPDATE pipeline_runs SET finished_at = now() - interval '5 minutes'")
	scope.sweep(test)
	if len(harness.fake.livePipelines()) != 0 {
		test.Fatal("runtime の側が残っています")
	}
	checkKeptRecord(test, scope, pipelineID, runID)
	checkNumbering(test, scope, pipelineID)
}

// checkSentPipeline は、runtime に送った内容を確かめる。
func checkSentPipeline(test *testing.T, sent runtime.CreatePipelineRequest) {
	test.Helper()
	if sent.Workspace == nil || sent.Workspace.SizeGiB != 1 || sent.Steps[0].Spec.Resources.CPUMillis != 500 || *sent.Steps[1].Spec.Retries != 2 || *sent.Steps[1].Spec.TimeoutSeconds != 60 {
		test.Fatalf("runtime に送った内容が違います: %+v", sent)
	}
}

// checkKeptRecord は、runtime の側を消した後も、記録とログが読めることを確かめる。
func checkKeptRecord(test *testing.T, scope *pipelineScope, pipelineID string, runID string) {
	test.Helper()
	after := scope.run(pipelineID, runID)
	first, _ := after["steps"].([]any)[0].(map[string]any)
	if text(first, "output") != "out-first" || first["exit_code"] != float64(0) {
		test.Fatalf("結果が残っていません: %v", after)
	}
	logs := items(scope.user.must(http.StatusOK, "GET", scope.base+"/pipelines/"+pipelineID+"/runs/"+runID+"/steps/1/logs", nil))
	if len(logs) != 1 || text(logs[0], "message") != "bye" {
		test.Fatalf("ログが違います: %v", logs)
	}
	scope.user.must(http.StatusNotFound, "GET", scope.base+"/pipelines/"+pipelineID+"/runs/"+runID+"/steps/2/logs", nil)
}

// checkNumbering は、番号が戻らないことと、秘密の値が応答とログに出ないことを確かめる。
func checkNumbering(test *testing.T, scope *pipelineScope, pipelineID string) {
	test.Helper()
	harness := scope.harness
	// 2 回目は番号が進む。定義を作り直しても、番号は戻らない。
	second := scope.start(pipelineID)
	scope.user.must(http.StatusOK, "POST", scope.base+"/pipelines/"+pipelineID+"/runs/"+text(second, "id")+"/cancel", nil)
	scope.user.must(http.StatusNoContent, "DELETE", scope.base+"/pipelines/"+pipelineID, nil)
	again := scope.create("report")
	if third := scope.start(again); third["number"] != float64(3) {
		test.Fatalf("番号が戻りました: %v", third["number"])
	}
	for _, payload := range []any{scope.run(again, text(items(scope.user.must(http.StatusOK, "GET", scope.base+"/pipelines/"+again+"/runs", nil))[0], "id"))} {
		encoded, _ := json.Marshal(payload)
		if strings.Contains(string(encoded), "s3cret-value-for-test") {
			test.Fatal("秘密の値が応答に出ています")
		}
	}
	if strings.Contains(harness.logs.String(), "s3cret-value-for-test") {
		test.Fatal("秘密の値がログに出ています")
	}
}

// TestPipelines_失敗と中止 は、途中の失敗と中止の記録を確かめる。
func TestPipelines_失敗と中止(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-fail")
	pipelineID := scope.create("broken")
	runID := text(scope.start(pipelineID), "id")
	harness.fake.finishStep(harness.fake.livePipelines()[0].ID, 3, "boom")
	scope.sweep(test)
	run := scope.run(pipelineID, runID)
	if text(run, "state") != "failed" || states(run) != "failed,skipped" || !strings.Contains(text(run, "reason"), "first") {
		test.Fatalf("失敗を記録できていません: %v", run)
	}
	scope.user.must(http.StatusConflict, "POST", scope.base+"/pipelines/"+pipelineID+"/runs/"+runID+"/cancel", nil)
	harness.exec("UPDATE pipeline_runs SET finished_at = now() - interval '5 minutes'")
	scope.sweep(test)

	cancelled := scope.start(pipelineID)
	stopped := scope.user.must(http.StatusOK, "POST", scope.base+"/pipelines/"+pipelineID+"/runs/"+text(cancelled, "id")+"/cancel", nil)
	if text(stopped, "state") != "cancelled" || states(stopped) != "cancelled,skipped" {
		test.Fatalf("中止を記録できていません: %v", stopped)
	}
	if len(harness.fake.livePipelines()) != 0 {
		test.Fatal("中止したのに、runtime の側が残っています")
	}
}

// TestPipelines_作れなかった回は続きから進める は、runtime に届かなかった回を見回りがやり直し、二重に作らないことを確かめる。
func TestPipelines_作れなかった回は続きから進める(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-retry")
	pipelineID := scope.create("retry")
	path := "/api/v1/tenants/" + harness.fake.tenantOf(scope.projectID) + "/pipelines"
	harness.fake.force(path, http.StatusInternalServerError)
	started := scope.start(pipelineID)
	if text(started, "state") != "starting" {
		test.Fatalf("starting で待つはずです: %v", started)
	}
	harness.fake.force(path, 0)
	harness.exec("UPDATE pipeline_runs SET updated_at = now() - interval '1 minute'")
	var group sync.WaitGroup
	for range 3 {
		group.Add(1)
		go func() {
			defer group.Done()
			scope.sweep(test)
		}()
	}
	group.Wait()
	if run := scope.run(pipelineID, text(started, "id")); text(run, "state") != "running" {
		test.Fatalf("続きから進んでいません: %v", run)
	}
	if len(harness.fake.livePipelines()) != 1 {
		test.Fatalf("runtime に 1 つだけできるはずです: %v", harness.fake.livePipelines())
	}
}

// TestPipelines_同時に押しても同じ回は1つ は、同時の実行のうち 1 つだけが通ることを確かめる。
func TestPipelines_同時に押しても同じ回は1つ(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-race")
	pipelineID := scope.create("race")
	var group sync.WaitGroup
	statuses := make([]int, 5)
	for index := range statuses {
		group.Add(1)
		go func() {
			defer group.Done()
			statuses[index], _ = scope.user.call("POST", scope.base+"/pipelines/"+pipelineID+"/runs", nil)
		}()
	}
	group.Wait()
	if fmt.Sprint(countOf(statuses, http.StatusAccepted), countOf(statuses, http.StatusConflict)) != "1 4" {
		test.Fatalf("1 つだけ通るはずです: %v", statuses)
	}
	if len(harness.fake.livePipelines()) != 1 {
		test.Fatal("runtime に 2 つできました")
	}
}

// countOf は、値の数を数える。
func countOf(values []int, want int) int {
	count := 0
	for _, value := range values {
		if value == want {
			count++
		}
	}
	return count
}

// TestPipelines_他人のものは404で上限を超えたら残さない は、持ち主の確認と、上限を超える回を残さないことを確かめる。
func TestPipelines_他人のものは404で上限を超えたら残さない(test *testing.T) {
	harness := newHarness(test, "open")
	owner := newPipelineScope(test, harness, "pipe-a")
	other := newPipelineScope(test, harness, "pipe-b")
	pipelineID := owner.create("mine")
	runID := text(owner.start(pipelineID), "id")
	// 他人のプロジェクトの URL と、自分のプロジェクトの URL の両方で、404。
	for _, base := range []string{owner.base, other.base} {
		path := base + "/pipelines/" + pipelineID
		other.user.must(http.StatusNotFound, "GET", path, nil)
		other.user.must(http.StatusNotFound, "PUT", path, other.body("x"))
		other.user.must(http.StatusNotFound, "DELETE", path, nil)
		other.user.must(http.StatusNotFound, "POST", path+"/runs", nil)
		other.user.must(http.StatusNotFound, "GET", path+"/runs", nil)
		other.user.must(http.StatusNotFound, "GET", path+"/runs/"+runID, nil)
		other.user.must(http.StatusNotFound, "POST", path+"/runs/"+runID+"/cancel", nil)
		other.user.must(http.StatusNotFound, "GET", path+"/runs/"+runID+"/steps/0/logs", nil)
	}
	// 他人の spec は使えない。
	other.user.must(http.StatusNotFound, "POST", other.base+"/pipelines", owner.body("stolen"))
	// 自分の別の定義の実行は、指せない。
	otherPipeline := owner.create("another")
	owner.user.must(http.StatusNotFound, "GET", owner.base+"/pipelines/"+otherPipeline+"/runs/"+runID, nil)

	harness.setLimit("max_cpu_millis", 800)
	status, payload := owner.user.call("POST", owner.base+"/pipelines/"+otherPipeline+"/runs", nil)
	if status != http.StatusConflict || !strings.Contains(string(payload), "quota_exceeded") {
		test.Fatalf("上限で断るはずです: %d %s", status, payload)
	}
	if runs := items(owner.user.must(http.StatusOK, "GET", owner.base+"/pipelines/"+otherPipeline+"/runs", nil)); len(runs) != 0 {
		test.Fatalf("断った回が残っています: %v", runs)
	}
}

// TestPipelines_定義があってもプロジェクトを消せる は、step が spec を参照していても、プロジェクトの削除が最後まで進むことを確かめる
// (project からの連鎖で spec が先に消えると、外部キーの違反で消せなかった)。
func TestPipelines_定義があってもプロジェクトを消せる(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-project-delete")
	scope.create("leftover")
	projectPath := "/api/v1/projects/" + scope.projectID
	scope.user.must(http.StatusAccepted, "DELETE", projectPath, nil)
	for range 3 {
		limitsFor := func(ctx context.Context, userID string) (quotamodel.Limits, error) {
			limits, _, readError := harness.app.Quotas.Read(ctx, userID)
			return limits, readError
		}
		if patrolError := harness.app.Projects.Patrol(context.Background(), limitsFor); patrolError != nil {
			test.Fatal(patrolError)
		}
	}
	scope.user.must(http.StatusNotFound, "GET", projectPath, nil)
}

// TestPipelines_長いログは新しい行を古い順で返す は、runtime の 1 ページ(500 行)を超えるログが、順番どおりで、上限を超えたら新しい方が残ることを確かめる。
func TestPipelines_長いログは新しい行を古い順で返す(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-long")
	pipelineID := scope.create("long")
	runID := text(scope.start(pipelineID), "id")
	lines := make([]string, 2500)
	for index := range lines {
		lines[index] = fmt.Sprintf("%04d", index)
	}
	harness.fake.finishStep(harness.fake.livePipelines()[0].ID, 0, lines...)
	scope.sweep(test)
	response := scope.user.must(http.StatusOK, "GET", scope.base+"/pipelines/"+pipelineID+"/runs/"+runID+"/steps/0/logs", nil)
	got := items(response)
	if len(got) != 2000 || response["truncated"] != true {
		test.Fatalf("上限で削れていません: %d %v", len(got), response["truncated"])
	}
	for index, line := range got {
		if want := fmt.Sprintf("%04d", index+500); text(line, "message") != want {
			test.Fatalf("%d 行目が違います: %s(%s のはず)", index, text(line, "message"), want)
		}
	}
}

// TestPipelines_作っている最中に中止して定義を消してもruntimeに残らない は、runtime に作る要求が処理中の実行を中止した場合を確かめる。
func TestPipelines_作っている最中に中止して定義を消してもruntimeに残らない(test *testing.T) {
	harness := newHarness(test, "open")
	scope := newPipelineScope(test, harness, "pipe-slow")
	pipelineID := scope.create("slow")
	entered, release := make(chan struct{}), make(chan struct{})
	// 途中で失敗しても、止めた要求を必ず進める(偽の runtime が閉じられなくなるため)。
	var once sync.Once
	resume := func() { once.Do(func() { close(release) }) }
	test.Cleanup(resume)
	harness.fake.mutex.Lock()
	harness.fake.beforeCreatePipeline = func() {
		close(entered)
		<-release
	}
	harness.fake.mutex.Unlock()
	path := scope.base + "/pipelines/" + pipelineID
	started := make(chan int, 1)
	go func() {
		status, _ := scope.user.call("POST", path+"/runs", nil)
		started <- status
	}()
	<-entered
	runID := text(items(scope.user.must(http.StatusOK, "GET", path+"/runs", nil))[0], "id")
	scope.user.must(http.StatusOK, "POST", path+"/runs/"+runID+"/cancel", nil)
	// runtime の ID が分からない間は、定義を消せない(消すと、後から作られたものを消す手がかりが無くなる)。
	scope.user.must(http.StatusConflict, "DELETE", path, nil)
	// 待つ時間が過ぎた後に消され、その後で作り終わっても、作ったものは残さない。
	harness.exec("UPDATE pipeline_runs SET finished_at = now() - interval '5 minutes'")
	scope.user.must(http.StatusNoContent, "DELETE", path, nil)
	resume()
	<-started
	if left := harness.fake.livePipelines(); len(left) != 0 {
		test.Fatalf("runtime に残っています: %v", left)
	}
}
