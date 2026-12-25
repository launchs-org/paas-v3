//go:build apitest

package apitest

import (
	"net/http"
	"testing"
)

// TestIsolation_他人のものはどの APIでも404 は、他の利用者が、プロジェクト、ワークロード、ボリューム、ルート、適用のどれにも、どの API からも触れず、必ず 404 になることを確かめる。
func TestIsolation_他人のものはどのAPIでも404(test *testing.T) {
	harness := newHarness(test, "open")
	owner := harness.signup("owner")
	other := harness.signup("other")
	projectID := owner.newProject("p")
	base := "/api/v1/projects/" + projectID
	workload := owner.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web"))
	workloadID := text(workload, "id")
	specID := text(items(owner.must(http.StatusOK, "GET", base+"/specs", nil))[0], "id")
	volume := owner.must(http.StatusAccepted, "POST", base+"/volumes", map[string]any{"name": "data", "size_mb": 1024})
	volumeID := text(volume, "id")
	owner.must(http.StatusAccepted, "POST", base+"/routes", map[string]any{"name": "mine", "path": "/", "workload_id": workloadID, "port": "http"})
	route := items(owner.must(http.StatusOK, "GET", base+"/routes", nil))[0]
	pathID := text(items(map[string]any{"items": route["paths"]})[0], "id")
	apply := owner.must(http.StatusAccepted, "POST", base+"/template-applies", map[string]any{"template_id": "redis", "name": "cache"})
	applyID := text(apply, "id")
	workloadPath := base + "/workloads/" + workloadID
	workloadRef := map[string]any{"workload_id": workloadID, "port": "http"}
	targets := []struct {
		method, path string
		body         any
	}{
		{"GET", base, nil}, {"DELETE", base, nil},
		{"GET", base + "/workloads", nil}, {"POST", base + "/workloads", workloadBody("x")},
		{"GET", workloadPath, nil}, {"PATCH", workloadPath, map[string]any{"image": "nginx:2"}}, {"DELETE", workloadPath, nil},
		{"GET", workloadPath + "/values", nil}, {"PUT", workloadPath + "/count", map[string]any{"count": 2}}, {"POST", workloadPath + "/stop", nil}, {"POST", workloadPath + "/start", nil},
		{"POST", workloadPath + "/restart", nil}, {"GET", workloadPath + "/versions", nil}, {"POST", workloadPath + "/rollback", map[string]any{"version": 1}},
		{"GET", workloadPath + "/instances", nil}, {"GET", workloadPath + "/history", nil}, {"GET", workloadPath + "/usage", nil}, {"GET", workloadPath + "/logs", nil}, {"GET", workloadPath + "/logs?follow=true", nil},
		{"GET", base + "/logs", nil},
		{"GET", base + "/volumes", nil}, {"POST", base + "/volumes", map[string]any{"name": "x", "size_mb": 1024}},
		{"PATCH", base + "/volumes/" + volumeID, map[string]any{"size_mb": 2048}}, {"DELETE", base + "/volumes/" + volumeID, nil},
		{"PUT", base + "/workloads/" + workloadID + "/mounts/data", map[string]any{"path": "/data"}}, {"DELETE", base + "/workloads/" + workloadID + "/mounts/data", nil},
		{"GET", base + "/services", nil}, {"POST", base + "/services", map[string]any{"workload_id": workloadID, "name": "m", "port": 9100, "protocol": "tcp"}},
		{"DELETE", base + "/services/" + workloadID + "/http", nil},
		{"GET", base + "/drafts", nil}, {"POST", base + "/drafts", map[string]any{"title": "x", "state": map[string]any{}}},
		{"GET", base + "/specs", nil}, {"POST", base + "/specs", map[string]any{"name": "x", "image": "nginx:1"}},
		{"GET", base + "/specs/" + specID, nil}, {"PATCH", base + "/specs/" + specID, map[string]any{"image": "nginx:2"}}, {"DELETE", base + "/specs/" + specID, nil},
		{"GET", base + "/specs/" + specID + "/values", nil}, {"POST", base + "/specs/" + specID + "/launch", map[string]any{"name": "x"}}, {"POST", base + "/specs/" + specID + "/apply", map[string]any{"workload_id": workloadID}},
		{"GET", base + "/routes", nil}, {"POST", base + "/routes", map[string]any{"name": "steal", "path": "/", "workload_id": workloadID, "port": "http"}},
		{"GET", base + "/routes/mine", nil}, {"DELETE", base + "/routes/mine", nil},
		{"POST", base + "/routes/mine/paths", map[string]any{"path": "/x", "workload_id": workloadID, "port": "http"}},
		{"PATCH", base + "/routes/mine/paths/" + pathID, workloadRef}, {"DELETE", base + "/routes/mine/paths/" + pathID, nil},
		{"GET", base + "/routes/mine/access-logs", nil}, {"PUT", base + "/routes/mine/alias", map[string]any{"alias": "x"}}, {"DELETE", base + "/routes/mine/alias", nil},
		{"GET", base + "/template-applies", nil}, {"POST", base + "/template-applies", map[string]any{"template_id": "redis", "name": "x"}},
		{"GET", base + "/template-applies/" + applyID, nil}, {"GET", base + "/template-applies/" + applyID + "/values", nil},
	}
	for _, target := range targets {
		if status, payload := other.call(target.method, target.path, target.body); status != http.StatusNotFound {
			test.Errorf("%s %s: 他人の持ち物が 404 になりません: %d %s", target.method, target.path, status, payload)
		}
	}
	// 持ち主からは、同じ API が通る(404 が「どこでも 404」ではないことの確認)。
	owner.must(http.StatusOK, "GET", workloadPath, nil)
	owner.must(http.StatusOK, "GET", base+"/template-applies/"+applyID, nil)
	// 他人のプロジェクトの ID を使った作成も、自分のプロジェクトの中に紛れ込まない。
	otherProject := other.newProject("mine")
	otherBase := "/api/v1/projects/" + otherProject
	other.must(http.StatusNotFound, "GET", otherBase+"/workloads/"+workloadID, nil)
	other.must(http.StatusNotFound, "POST", otherBase+"/routes", map[string]any{"name": "steal", "path": "/", "workload_id": workloadID, "port": "http"})
}
