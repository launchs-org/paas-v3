//go:build apitest

package apitest

import (
	"net/http"
	"testing"
	"time"
)

// TestAccessLogs_パスをまたいでまとめる は、公開 URL の path ごとの記録が、新しい順の 1 つの一覧になり、件数の上限で切れることを確かめる。
func TestAccessLogs_パスをまたいでまとめる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	workloadID := text(user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web")), "id")
	user.must(http.StatusAccepted, "POST", base+"/routes", map[string]any{"name": "site", "path": "/", "workload_id": workloadID, "port": "http"})
	user.must(http.StatusAccepted, "POST", base+"/routes/site/paths", map[string]any{"path": "/api", "workload_id": workloadID, "port": "http"})
	path := base + "/routes/site/access-logs"

	all := user.must(http.StatusOK, "GET", path, nil)
	if got := items(all); len(got) != 6 || all["has_more"] != false {
		test.Fatalf("2 つの path の 6 件がそろいません: %v", all)
	}
	var before time.Time
	for index, item := range items(all) {
		at, parseError := time.Parse(time.RFC3339Nano, text(item, "time"))
		if parseError != nil || (index > 0 && at.After(before)) {
			test.Errorf("%d 件目が新しい順ではありません: %v(%v)", index, item, parseError)
		}
		before = at
	}
	// 1 つの Route では足りる件数でも、まとめて上限を超えれば、続きがあると伝える。
	if cut := user.must(http.StatusOK, "GET", path+"?limit=4&range=7d&status=2xx", nil); len(items(cut)) != 4 || cut["has_more"] != true {
		test.Errorf("4 件で切れません: %v", cut)
	}
}

// TestObserve_条件の間違いは400 は、使用量とアクセスログの、期間と件数の間違いを断ることを確かめる。
func TestObserve_条件の間違いは400(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	workloadID := text(user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web")), "id")
	user.must(http.StatusAccepted, "POST", base+"/routes", map[string]any{"name": "site", "path": "/", "workload_id": workloadID, "port": "http"})
	for _, path := range []string{"/workloads/" + workloadID + "/usage?range=2h", "/routes/site/access-logs?range=x", "/routes/site/access-logs?limit=0", "/routes/site/access-logs?limit=10001"} {
		user.must(http.StatusBadRequest, "GET", base+path, nil)
	}
}
