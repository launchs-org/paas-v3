//go:build apitest

package apitest

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// waitApply は、適用が終わるまで待ち、最後の状態を返す。
func waitApply(user *client, projectID string, applyID string) map[string]any {
	user.harness.test.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		progress := user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/template-applies/"+applyID, nil)
		if text(progress, "status") != "running" {
			return progress
		}
		time.Sleep(200 * time.Millisecond)
	}
	user.harness.test.Fatal("適用が終わりません")
	return nil
}

// TestTemplate_適用の前に名前と上限を確かめて409で断る は、公開名の重なり、上限の超過を、何も作る前に 409 で断ることを確かめる。
func TestTemplate_適用の前に名前と上限を確かめて409で断る(test *testing.T) {
	harness := newHarness(test, "open")
	first := harness.signup("tpl-one")
	second := harness.signup("tpl-two")
	firstProject := first.newProject("p")
	secondProject := second.newProject("p")
	apply := first.must(http.StatusAccepted, "POST", "/api/v1/projects/"+firstProject+"/template-applies", map[string]any{"template_id": "wordpress", "name": "blog"})
	if status := text(waitApply(first, firstProject, text(apply, "id")), "status"); status != "succeeded" {
		test.Fatalf("最初の適用が終わりません: %s", status)
	}
	before := harness.fake.workloadCount()
	// 他の利用者が、同じ公開名を使えない。
	if status, body := second.call("POST", "/api/v1/projects/"+secondProject+"/template-applies", map[string]any{"template_id": "wordpress", "name": "blog"}); status != http.StatusConflict {
		test.Errorf("公開名の重なりが 409 になりません: %d %s", status, body)
	}
	// 上限を超える計画は、何も作らずに断る(ワークロード 2 つに対して、上限は 1 つ)。
	harness.setLimit("max_workloads", 1)
	if status, body := second.call("POST", "/api/v1/projects/"+secondProject+"/template-applies", map[string]any{"template_id": "wordpress", "name": "other"}); status != http.StatusConflict {
		test.Errorf("上限の超過が 409 になりません: %d %s", status, body)
	}
	if harness.fake.workloadCount() != before {
		test.Errorf("断ったのに、何かが作られました: %d → %d", before, harness.fake.workloadCount())
	}
}

// TestTemplate_同じテンプレートを2回入れられる は、同じプロジェクトに同じテンプレートを 2 回入れると、2 回目は名前の前に公開名が付いて重ならないことを確かめる。
func TestTemplate_同じテンプレートを2回入れられる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("tpl-twice")
	projectID := user.newProject("p")
	for _, name := range []string{"first", "second"} {
		apply := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/template-applies", map[string]any{"template_id": "wordpress", "name": name})
		if status := text(waitApply(user, projectID, text(apply, "id")), "status"); status != "succeeded" {
			test.Fatalf("%s の適用が終わりません: %s", name, status)
		}
	}
	names := ""
	for _, workload := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads", nil)) {
		names += text(workload, "name") + " "
	}
	if !strings.Contains(names, "second-web") || !strings.Contains(names, "second-db") || !strings.Contains(names, "web ") {
		test.Fatalf("名前の付き方が違います: %s", names)
	}
}

// TestTemplate_詳しい設定を受けられる は、ワークロードごとの CPU、メモリ、環境変数、設定ファイル、ボリュームの容量が、反映されることを確かめる。
func TestTemplate_詳しい設定を受けられる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("tpl-more")
	projectID := user.newProject("p")
	body := map[string]any{"template_id": "wordpress", "name": "tuned", "overrides": map[string]any{
		"workloads": map[string]any{"web": map[string]any{"cpu": 1.0, "memory_mb": 1024, "env": []map[string]any{{"name": "EXTRA", "value": "1"}}, "files": []map[string]any{{"path": "/etc/extra.conf", "content": "x"}}}},
		"volumes":   map[string]any{"content": map[string]any{"size_mb": 3072}},
	}}
	apply := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/template-applies", body)
	if status := text(waitApply(user, projectID, text(apply, "id")), "status"); status != "succeeded" {
		test.Fatalf("適用が終わりません: %s", status)
	}
	for _, workload := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads", nil)) {
		if text(workload, "name") == "web" && (workload["cpu"] != float64(1) || workload["memory_mb"] != float64(1024) || !strings.Contains(strings.Join(toStrings(workload["env_names"]), ","), "EXTRA")) {
			test.Errorf("詳しい設定が反映されていません: %v", workload)
		}
	}
	for _, volume := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/volumes", nil)) {
		if text(volume, "name") == "content" && volume["size_mb"] != float64(3072) {
			test.Errorf("ボリュームの容量が反映されていません: %v", volume)
		}
	}
	bad := map[string]any{"template_id": "redis", "name": "bad", "overrides": map[string]any{"workloads": map[string]any{"nothing": map[string]any{"cpu": 1.0}}}}
	if status, _ := user.call("POST", "/api/v1/projects/"+projectID+"/template-applies", bad); status != http.StatusBadRequest {
		test.Errorf("知らないワークロードの上書きが通りました: %d", status)
	}
}

// toStrings は、JSON の配列を、文字列の一覧にする。
func toStrings(value any) []string {
	var result []string
	list, _ := value.([]any)
	for _, entry := range list {
		if item, ok := entry.(string); ok {
			result = append(result, item)
		}
	}
	return result
}

// TestTemplate_止まった適用は中断として終わる は、更新が止まったまま running の記録が、中断として終わり、進行中のものは壊されないことを確かめる。
func TestTemplate_止まった適用は中断として終わる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("tpl-stale")
	projectID := user.newProject("p")
	insert := func(id string, age string) {
		statement := "INSERT INTO template_applies (id, project_id, template_id, template_version, name, status, steps, error, values_ciphertext, created_at, updated_at) " +
			"VALUES ($1, $2, 'redis', '1.0.0', 'x', 'running', '[{\"kind\":\"volume\",\"name\":\"a\",\"status\":\"done\"},{\"kind\":\"workload\",\"name\":\"b\",\"status\":\"running\"}]', '', '\\x00', now(), now() - $3::interval)"
		if _, execError := harness.adminDBFor().ExecContext(context.Background(), statement, id, projectID, age); execError != nil {
			test.Fatal(execError)
		}
	}
	insert("00000000-0000-7000-8000-0000000000a1", "10 minutes")
	insert("00000000-0000-7000-8000-0000000000a2", "5 seconds")
	failed, failError := harness.app.Applies.FailStale(context.Background(), 3*time.Minute)
	if failError != nil || failed != 1 {
		test.Fatalf("止まったものだけが終わるはずです: %d %v", failed, failError)
	}
	stale := user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/template-applies/00000000-0000-7000-8000-0000000000a1", nil)
	live := user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/template-applies/00000000-0000-7000-8000-0000000000a2", nil)
	if text(stale, "status") != "failed" || !strings.Contains(text(stale, "error"), "止まりました") || text(live, "status") != "running" {
		test.Fatalf("状態が違います: %v / %v", stale, live)
	}
	if again, _ := harness.app.Applies.FailStale(context.Background(), 3*time.Minute); again != 0 {
		test.Errorf("二重に終わらせました: %d", again)
	}
}
