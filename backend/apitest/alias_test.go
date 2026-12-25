//go:build apitest

package apitest

import (
	"net/http"
	"regexp"
	"testing"
)

// TestRouteAlias_自動の名前と追加の名前 は、名前を省くと自動で決まり、追加の URL にも同じパスの変更が反映されることを確かめる。
func TestRouteAlias_自動の名前と追加の名前(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	base := "/api/v1/projects/" + user.newProject("p")
	workloadID := text(user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("web")), "id")
	created := user.must(http.StatusAccepted, "POST", base+"/routes", map[string]any{"path": "/", "workload_id": workloadID, "port": "http", "alias": "mysite"})
	name := text(created, "name")
	if !regexp.MustCompile(`^[a-z]+-[a-z]+-[a-z2-9]{4}$`).MatchString(name) || text(created, "alias") != "mysite-run.apps.test" || text(created, "alias_url") == "" {
		test.Fatalf("自動の名前と追加の URL になっていません: %v", created)
	}
	path := base + "/routes/" + name
	user.must(http.StatusAccepted, "POST", path+"/paths", map[string]any{"path": "/api", "workload_id": workloadID, "port": "http"})
	// 追加の側にも path ができる(一覧には 1 件として出る)。
	listed := items(user.must(http.StatusOK, "GET", base+"/routes", nil))
	if len(listed) != 1 || len(items(map[string]any{"items": listed[0]["paths"]})) != 2 || harness.fake.routeCount() != 4 {
		test.Fatalf("追加の URL にも同じパスが要ります: %v(Route %d 件)", listed, harness.fake.routeCount())
	}
	user.must(http.StatusConflict, "PUT", path+"/alias", map[string]any{"alias": "other"})
	user.must(http.StatusAccepted, "DELETE", path+"/alias", nil)
	if got := user.must(http.StatusOK, "GET", path, nil); got["alias"] != "" || harness.fake.routeCount() != 2 {
		test.Fatalf("追加の URL が外れていません: %v", got)
	}
	user.must(http.StatusAccepted, "PUT", path+"/alias", map[string]any{"alias": "mysite"})
	user.must(http.StatusAccepted, "DELETE", path, nil)
	if harness.fake.routeCount() != 0 {
		test.Fatalf("公開 URL を消すと、追加の側も消えるはずです: %d 件", harness.fake.routeCount())
	}
}
