//go:build apitest

package apitest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestDocs_文書のとおりに応える は、ほとんどの API を、持ち主として呼び、応答が docs/openapi.yaml と合うことを確かめる(応答の検査は、通信の窓口で、毎回行っている)。
func TestDocs_文書のとおりに応える(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("docs-user")
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	workload := user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web"))
	workloadPath := base + "/workloads/" + text(workload, "id")
	labelled := user.must(http.StatusOK, "PUT", workloadPath+"/labels", map[string]any{"labels": []string{"本番"}})
	if !strings.Contains(fmt.Sprint(labelled["labels"]), "本番") || !strings.Contains(fmt.Sprint(labelled["labels"]), "イメージ") {
		test.Fatalf("利用者のラベルと、システムのラベルが付くはずです: %v", labelled["labels"])
	}
	if status, payload := user.call("PUT", workloadPath+"/labels", map[string]any{"labels": []string{"GitHub"}}); status != http.StatusBadRequest {
		test.Fatalf("システムの名前は断るはずです: %d %s", status, payload)
	}
	user.must(http.StatusAccepted, "POST", base+"/volumes", map[string]any{"name": "data", "size_mb": 1024})
	user.must(http.StatusAccepted, "POST", base+"/routes", map[string]any{"name": "site", "path": "/", "workload_id": text(workload, "id"), "port": "http"})
	user.must(http.StatusAccepted, "PUT", workloadPath+"/count", map[string]any{"count": 2})
	user.must(http.StatusAccepted, "POST", workloadPath+"/restart", nil)
	user.must(http.StatusAccepted, "POST", workloadPath+"/stop", nil)
	user.must(http.StatusAccepted, "POST", workloadPath+"/start", map[string]any{"count": 1})
	user.must(http.StatusAccepted, "PATCH", workloadPath, map[string]any{"image": "nginx:2", "health_check": map[string]any{"readiness": map[string]any{"type": "tcp", "port": "http"}}})
	user.must(http.StatusAccepted, "POST", workloadPath+"/rollback", map[string]any{"version": 1})
	for _, path := range []string{
		"/api/v1/auth/config", "/api/v1/auth/me", "/api/v1/auth/login-history", "/api/v1/quota", "/api/v1/projects", base,
		base + "/workloads", workloadPath, workloadPath + "/values", workloadPath + "/versions", workloadPath + "/instances", workloadPath + "/history",
		workloadPath + "/logs", base + "/logs", base + "/volumes", base + "/services", base + "/routes", base + "/routes/site", base + "/routes/site/access-logs", workloadPath + "/usage",
		"/api/v1/templates", "/api/v1/templates/wordpress", "/api/v1/templates/redis", base + "/template-applies",
	} {
		user.must(http.StatusOK, "GET", path, nil)
	}
	user.must(http.StatusAccepted, "POST", base+"/services", map[string]any{"workload_id": text(workload, "id"), "name": "metrics", "port": 9100, "protocol": "tcp"})
	user.must(http.StatusAccepted, "DELETE", base+"/services/"+text(workload, "id")+"/metrics", nil)
	user.must(http.StatusAccepted, "PUT", workloadPath+"/mounts/data", map[string]any{"path": "/data"})
	user.must(http.StatusAccepted, "DELETE", workloadPath+"/mounts/data", nil)
	user.must(http.StatusNoContent, "POST", "/api/v1/auth/logout", nil)
}
