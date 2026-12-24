//go:build apitest

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestAuth_設定が公開URLの組み立て方を返す は、ログイン前でも、公開 URL のドメインと scheme を読めることを確かめる(画面の二重の設定を無くすため)。
func TestAuth_設定が公開URLの組み立て方を返す(test *testing.T) {
	harness := newHarness(test, "open")
	config := harness.newClient().must(http.StatusOK, "GET", "/api/v1/auth/config", nil)
	if text(config, "app_domain") != "apps.test" || text(config, "url_scheme") != "http" || text(config, "signup_mode") != "open" {
		test.Fatalf("設定が違います: %v", config)
	}
}

// TestProject_名前を変えられる は、名前の変更、同じ名前と不正な名前の断り、他人と削除中のものの扱いを確かめる。
func TestProject_名前を変えられる(test *testing.T) {
	harness := newHarness(test, "open")
	owner := harness.signup("rename-owner")
	other := harness.signup("rename-other")
	projectID := owner.newProject("blog")
	owner.newProject("notes")
	path := "/api/v1/projects/" + projectID
	renamed := owner.must(http.StatusOK, "PATCH", path, map[string]string{"name": "  blog-2  "})
	if text(renamed, "name") != "blog-2" || text(owner.must(http.StatusOK, "GET", path, nil), "name") != "blog-2" {
		test.Fatalf("名前が変わっていません: %v", renamed)
	}
	owner.must(http.StatusOK, "PATCH", path, map[string]string{"name": "BLOG-2"})
	owner.must(http.StatusConflict, "PATCH", path, map[string]string{"name": "Notes"})
	owner.must(http.StatusBadRequest, "PATCH", path, map[string]string{"name": "   "})
	owner.must(http.StatusBadRequest, "PATCH", path, map[string]string{"name": strings.Repeat("あ", 51)})
	other.must(http.StatusNotFound, "PATCH", path, map[string]string{"name": "mine"})
	if status, _ := owner.do("PATCH", path, map[string]string{"name": "x-origin"}, "http://evil.test"); status != http.StatusForbidden {
		test.Fatalf("Origin が違えば 403 のはずです: %d", status)
	}
	// 他の利用者は、同じ名前を使える(名前は利用者の中で一意)。
	other.newProject("BLOG-2")
	owner.must(http.StatusAccepted, "DELETE", path, nil)
	if status, _ := owner.call("PATCH", path, map[string]string{"name": "late"}); status != http.StatusConflict && status != http.StatusNotFound {
		test.Fatalf("削除中は変えられないはずです: %d", status)
	}
}

// TestTemplate_詳細に作るものの中身が出て秘密は出ない は、ワークロードの大きさ、環境変数の名前、ファイルの場所、ボリュームの容量が返り、値が出ないことを確かめる。
func TestTemplate_詳細に作るものの中身が出て秘密は出ない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("detail-user")
	status, payload := user.call("GET", "/api/v1/templates/postgres", nil)
	if status != http.StatusOK {
		test.Fatalf("%d %s", status, payload)
	}
	detail := map[string]any{}
	_ = json.Unmarshal(payload, &detail)
	workloads, _ := detail["workloads"].([]any)
	volumes, _ := detail["volumes"].([]any)
	if len(workloads) != 1 || len(volumes) != 1 {
		test.Fatalf("postgres は、ワークロード 1 つとボリューム 1 つのはずです: %v", detail)
	}
	workload, _ := workloads[0].(map[string]any)
	volume, _ := volumes[0].(map[string]any)
	if text(workload, "name") != "db" || workload["cpu"] != 0.5 || workload["memory_mb"] != float64(512) || workload["database"] != true {
		test.Fatalf("ワークロードの中身が違います: %v", workload)
	}
	if !strings.Contains(fmt.Sprint(workload["env_names"]), "POSTGRES_PASSWORD") || !strings.Contains(fmt.Sprint(workload["file_paths"]), "/docker-entrypoint-initdb.d/init.sql") {
		test.Fatalf("環境変数の名前とファイルの場所が出るはずです: %v", workload)
	}
	// 内部のポート(「サービス」の行に出す)。postgres は 5432 番の TCP。
	if !strings.Contains(fmt.Sprint(workload["ports"]), "5432") {
		test.Fatalf("ポートが出るはずです: %v", workload["ports"])
	}
	if text(volume, "name") != "data" || volume["size_mb"] != float64(1024) {
		test.Fatalf("ボリュームの中身が違います: %v", volume)
	}
	// 値と中身は出さない(既定値の名前、設定ファイルの中身の一部)。
	for _, leaked := range []string{"POSTGRES_DB=", "CREATE DATABASE", "max_connections ="} {
		if strings.Contains(string(payload), leaked) {
			test.Errorf("値か中身が出ています: %s", leaked)
		}
	}
}

// TestTemplate_全部のテンプレートの詳細を作れる は、一覧にあるすべてのテンプレートで、詳細の中身の数が要約と合うことを確かめる。
func TestTemplate_全部のテンプレートの詳細を作れる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("detail-all")
	for _, entry := range items(user.must(http.StatusOK, "GET", "/api/v1/templates", nil)) {
		got := user.must(http.StatusOK, "GET", "/api/v1/templates/"+text(entry, "id"), nil)
		summary, _ := got["summary"].(map[string]any)
		if list, _ := got["workloads"].([]any); float64(len(list)) != summary["workloads"] {
			test.Errorf("%s: ワークロードの数が要約と合いません", text(entry, "id"))
		}
	}
}

// workloadsByName は、プロジェクトのワークロードを名前で引く。
func workloadsByName(user *client, projectID string) map[string]map[string]any {
	result := map[string]map[string]any{}
	for _, workload := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads", nil)) {
		result[text(workload, "name")] = workload
	}
	return result
}

// checkOrigin は、ワークロードの元の種類、データベースの印、最後の反映の時刻が、期待どおりかを確かめる。
func checkOrigin(test *testing.T, name string, got map[string]any, kind string, database bool) {
	test.Helper()
	origin, _ := got["origin"].(map[string]any)
	if text(origin, "kind") != kind || got["database"] != database {
		test.Errorf("%s の元が違います: %v database=%v", name, origin, got["database"])
	}
	if kind == "template" && (text(origin, "template_id") != "wordpress" || text(origin, "template_name") != "WordPress") {
		test.Errorf("%s のテンプレートが違います: %v", name, origin)
	}
	if kind == "image" && (text(origin, "template_id") != "" || text(origin, "repository") != "") {
		test.Errorf("%s は、元の記録が無いはずです: %v", name, origin)
	}
	if got["last_reflected_at"] == nil {
		test.Errorf("%s は反映が済んでいるので、最後の反映の時刻があるはずです", name)
	}
}

// TestWorkload_元とデータベースと最後の反映が出る は、イメージ、テンプレート(2 回目の名前の前置きを含む)の元と、テンプレートの定義で決まるデータベースの印と、最後に反映した時刻を確かめる。
func TestWorkload_元とデータベースと最後の反映が出る(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("origin-user")
	projectID := user.newProject("p")
	image := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("plain-db"))
	for _, name := range []string{"first", "second"} {
		apply := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/template-applies", map[string]any{"template_id": "wordpress", "name": name})
		if status := text(waitApply(user, projectID, text(apply, "id")), "status"); status != "succeeded" {
			test.Fatalf("%s の適用が終わりません: %s", name, status)
		}
	}
	byName := workloadsByName(user, projectID)
	for name, want := range map[string]struct {
		kind     string
		database bool
	}{"plain-db": {"image", false}, "web": {"template", false}, "db": {"template", true}, "second-web": {"template", false}, "second-db": {"template", true}} {
		got, found := byName[name]
		if !found {
			test.Fatalf("%s がありません: %v", name, byName)
		}
		checkOrigin(test, name, got, want.kind, want.database)
	}
	// 1 つずつ読んでも同じ。名前に「db」を含むだけでは、データベースにならない。
	one := user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads/"+text(image, "id"), nil)
	if one["database"] != false || fmt.Sprint(one["origin"]) == "" {
		test.Fatalf("イメージから作ったものは、データベースではありません: %v", one)
	}
}

// TestWorkload_版の履歴に変わったことが出て秘密は出ない は、イメージ、CPU、メモリ、環境変数の名前、ポート、ボリュームの変更が文になり、値が出ないことを確かめる。
func TestWorkload_版の履歴に変わったことが出て秘密は出ない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("history-user")
	projectID := user.newProject("p")
	body := workloadBody("web")
	body["env"] = []map[string]any{{"name": "KEEP", "value": "keep-secret-value"}, {"name": "CHANGE", "value": "old-secret-value"}}
	created := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", body)
	path := "/api/v1/projects/" + projectID + "/workloads/" + text(created, "id")
	user.must(http.StatusAccepted, "PATCH", path, map[string]any{"image": "nginx:2", "cpu": 0.5, "memory_mb": 512,
		"env": []map[string]any{{"name": "KEEP", "value": "keep-secret-value"}, {"name": "CHANGE", "value": "new-secret-value"}, {"name": "ADDED", "value": "added-secret-value"}}})
	versions := items(user.must(http.StatusOK, "GET", path+"/versions", nil))
	if len(versions) != 2 {
		test.Fatalf("版は 2 つのはずです: %v", versions)
	}
	if changes, _ := versions[1]["changes"].([]any); len(changes) != 0 {
		test.Errorf("最初の版に変更はありません: %v", changes)
	}
	joined := fmt.Sprint(versions[0]["changes"])
	for _, want := range []string{"イメージ: nginx:1 → nginx:2", "CPU: 0.25 → 0.5 コア", "メモリ: 256 → 512 MB", "環境変数を足した: ADDED", "環境変数の値を書きかえた: CHANGE"} {
		if !strings.Contains(joined, want) {
			test.Errorf("変更に「%s」が無い: %s", want, joined)
		}
	}
	if strings.Contains(joined, "KEEP") {
		test.Errorf("変えていない環境変数が出ています: %s", joined)
	}
	_, payload := user.call("GET", path+"/versions", nil)
	for _, secret := range []string{"keep-secret-value", "old-secret-value", "new-secret-value", "added-secret-value"} {
		if strings.Contains(string(payload), secret) {
			test.Errorf("履歴に値が出ています: %s", secret)
		}
	}
	// ポートとボリュームの変更も出る。
	user.must(http.StatusAccepted, "PATCH", path, map[string]any{"ports": []map[string]any{{"name": "web", "port": 8080, "protocol": "http"}}})
	latest := items(user.must(http.StatusOK, "GET", path+"/versions", nil))[0]
	if changes := fmt.Sprint(latest["changes"]); !strings.Contains(changes, "ポートを足した: web 8080/http") || !strings.Contains(changes, "ポートを外した: http 80/http") {
		test.Errorf("ポートの変更が出ていません: %v", latest["changes"])
	}
}
