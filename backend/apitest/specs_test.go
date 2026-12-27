//go:build apitest

package apitest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestSpecs_作って起動して直すと入れ替わる は、spec の作成から、起動、新しい版の反映、使っている間は消せないことまでを確かめる。
func TestSpecs_作って起動して直すと入れ替わる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	spec := user.must(http.StatusCreated, "POST", base+"/specs", map[string]any{"name": "api", "image": "nginx:1",
		"env": []map[string]any{{"name": "TOKEN", "value": "spec-secret-value"}}, "ports": []map[string]any{{"name": "http", "port": 80, "protocol": "http"}}})
	specPath := base + "/specs/" + text(spec, "id")
	if fmt.Sprint(spec) == "" || strings.Contains(fmt.Sprint(spec), "spec-secret-value") {
		test.Fatalf("秘密の値が、応答に出ています: %v", spec)
	}
	user.must(http.StatusConflict, "POST", base+"/specs", map[string]any{"name": "api", "image": "nginx:1"})

	launched := user.must(http.StatusAccepted, "POST", specPath+"/launch", map[string]any{"name": "api-1", "cpu": 0.5, "memory_mb": 512, "count": 2})
	if launched["memory_mb"] != float64(512) || launched["count"] != float64(2) || launched["image"] != "nginx:1" {
		test.Fatalf("決めた大きさで起動していません: %v", launched)
	}
	workloadPath := base + "/workloads/" + text(launched, "id")

	updated := user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:2"})
	if failed, _ := updated["failed"].([]any); len(failed) != 0 {
		test.Fatalf("入れ替えに失敗しました: %v", updated)
	}
	after := user.must(http.StatusOK, "GET", workloadPath, nil)
	if after["image"] != "nginx:2" || after["memory_mb"] != float64(512) || after["count"] != float64(2) {
		test.Fatalf("新しい版にならないか、大きさが変わりました: %v", after)
	}
	user.must(http.StatusConflict, "DELETE", specPath, nil)

	// 古い版に戻したものは、次の版で入れ替えない。
	user.must(http.StatusAccepted, "POST", workloadPath+"/rollback", map[string]any{"version": 1})
	user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:3"})
	if kept := user.must(http.StatusOK, "GET", workloadPath, nil); kept["image"] != "nginx:1" {
		test.Fatalf("戻した版が、入れ替わりました: %v", kept["image"])
	}
	// 適用すると、また新しい版になる。
	if applied := user.must(http.StatusAccepted, "POST", specPath+"/apply", map[string]any{"workload_id": text(launched, "id")}); applied["image"] != "nginx:3" {
		test.Fatalf("適用されません: %v", applied)
	}
	user.must(http.StatusOK, "GET", specPath, nil)
	user.must(http.StatusOK, "GET", specPath+"/values", nil)
	user.must(http.StatusAccepted, "DELETE", workloadPath, nil)
	user.must(http.StatusNoContent, "DELETE", specPath, nil)
}

// TestSpecs_ワークロードを作るとspecができる は、直接作ったワークロードにも spec が付き、ボリュームを使う spec は選ばないと起動できないことを確かめる。
func TestSpecs_ワークロードを作るとspecができる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web"))
	specs := items(user.must(http.StatusOK, "GET", base+"/specs", nil))
	if len(specs) != 1 || text(specs[0], "name") != "web" || len(specs[0]["workloads"].([]any)) != 1 {
		test.Fatalf("ワークロードの spec がありません: %v", specs)
	}
	stateful := user.must(http.StatusCreated, "POST", base+"/specs", map[string]any{"name": "db", "image": "redis:7", "data_paths": []string{"/data"}})
	user.must(http.StatusBadRequest, "POST", base+"/specs/"+text(stateful, "id")+"/launch", map[string]any{"name": "db-1"})
}

// TestSpecs_版と上書きと失敗時の戻し は、版の一覧、上書きが版を替えても残ること、起動に失敗した版を戻して試し直さないことを確かめる。
func TestSpecs_版と上書きと失敗時の戻し(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	env := func(name string, value string) map[string]any { return map[string]any{"name": name, "value": value} }
	spec := user.must(http.StatusCreated, "POST", base+"/specs", map[string]any{"name": "api", "image": "nginx:1", "env": []map[string]any{env("LOG", "info")}})
	specPath := base + "/specs/" + text(spec, "id")
	launched := user.must(http.StatusAccepted, "POST", specPath+"/launch", map[string]any{"name": "api-1"})
	workloadPath := base + "/workloads/" + text(launched, "id")
	user.must(http.StatusAccepted, "PATCH", workloadPath, map[string]any{"env": []map[string]any{env("MINE", "1")}})
	harness.app.Specs.Reconcile(context.Background())

	user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:2"})
	state := user.must(http.StatusOK, "GET", workloadPath+"/spec", nil)
	if state["applied_version"] != float64(2) || state["latest_version"] != float64(2) || !strings.Contains(fmt.Sprint(state["overrides"]), "MINE") {
		test.Fatalf("版か上書きが違います: %v", state)
	}

	// 起動に失敗した版は戻して、自動では試し直さない。
	harness.app.Specs.Reconcile(context.Background())
	user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:broken"})
	harness.app.Specs.Reconcile(context.Background())
	harness.app.Specs.Reconcile(context.Background())
	state = user.must(http.StatusOK, "GET", workloadPath+"/spec", nil)
	after := user.must(http.StatusOK, "GET", workloadPath, nil)
	if after["image"] != "nginx:2" || state["failed_version"] != float64(3) || state["auto_update"] != true {
		test.Fatalf("戻っていません: %v %v", after["image"], state)
	}
	// 直した版が出たら、進む。
	user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:4"})
	if fixed := user.must(http.StatusOK, "GET", workloadPath, nil); fixed["image"] != "nginx:4" {
		test.Fatalf("次の版に進みません: %v", fixed["image"])
	}

	restoreAndReject(test, harness, user, target{spec: specPath, workload: workloadPath, workloadID: text(launched, "id")})
}

// target は、確かめる spec とワークロード。
type target struct{ spec, workload, workloadID string }

// restoreAndReject は、古い版の復元と適用、runtime に断られた版の扱いを確かめる。
func restoreAndReject(test *testing.T, harness *harness, user *client, at target) {
	test.Helper()
	specPath, workloadPath, workloadID := at.spec, at.workload, at.workloadID
	// 古い版を元に新しい版を作る。古い版を選んで適用すると、自動更新は止まる。
	user.must(http.StatusAccepted, "POST", specPath+"/versions/1/restore", nil)
	versions := items(user.must(http.StatusOK, "GET", specPath+"/versions", nil))
	if len(versions) != 5 || versions[0]["from_version"] != float64(1) || versions[0]["image"] != "nginx:1" {
		test.Fatalf("版の一覧が違います: %v", versions)
	}
	user.must(http.StatusAccepted, "POST", specPath+"/apply", map[string]any{"workload_id": workloadID, "version": 2, "reset": true})
	state := user.must(http.StatusOK, "GET", workloadPath+"/spec", nil)
	if state["applied_version"] != float64(2) || state["auto_update"] != false || strings.Contains(fmt.Sprint(state["overrides"]), "MINE") {
		test.Fatalf("古い版の適用が違います: %v", state)
	}
	user.must(http.StatusNoContent, "PUT", workloadPath+"/spec/auto-update", map[string]any{"enabled": true})
	harness.app.Specs.Reconcile(context.Background())
	if latest := user.must(http.StatusOK, "GET", workloadPath, nil); latest["image"] != "nginx:1" {
		test.Fatalf("自動更新で最新になりません: %v", latest["image"])
	}

	// runtime に断られた版は、失敗として記録して、送り直さない。
	refused := user.must(http.StatusAccepted, "PATCH", specPath, map[string]any{"image": "nginx:rejected"})
	state = user.must(http.StatusOK, "GET", workloadPath+"/spec", nil)
	if failed, _ := refused["failed"].([]any); len(failed) != 1 || state["failed_version"] != float64(6) {
		test.Fatalf("断られた版が記録されません: %v %v", refused["failed"], state)
	}
}
