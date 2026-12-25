//go:build apitest

package apitest

import (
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
