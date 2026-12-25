//go:build apitest

package apitest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestDrafts_保存して続きから読めて消せる は、ウィザードの下書きの保存と読み出しを確かめる。一覧には中身を出さない。
func TestDrafts_保存して続きから読めて消せる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("owner")
	other := harness.signup("other")
	base := "/api/v1/projects/" + user.newProject("p") + "/drafts"
	draft := user.must(http.StatusCreated, "POST", base, map[string]any{"title": "diary", "state": map[string]any{"step": 4, "env": "TOKEN=draft-secret-value"}})
	path := base + "/" + text(draft, "id")
	user.must(http.StatusNoContent, "PUT", path, map[string]any{"title": "diary", "state": map[string]any{"step": 5, "env": "TOKEN=draft-secret-value"}})
	if listed := user.must(http.StatusOK, "GET", base, nil); len(items(listed)) != 1 || strings.Contains(fmt.Sprint(listed), "draft-secret-value") {
		test.Fatalf("一覧は 1 件で、中身を出しません: %v", listed)
	}
	if state, _ := user.must(http.StatusOK, "GET", path, nil)["state"].(map[string]any); state["step"] != float64(5) {
		test.Fatalf("保存した内容が読めません: %v", state)
	}
	if harness.count("SELECT count(*) FROM wizard_drafts WHERE position(convert_to('draft-secret-value', 'UTF8') in ciphertext) > 0") != 0 {
		test.Fatal("下書きが暗号化されていません")
	}
	for _, method := range []string{"GET", "DELETE"} {
		if status, payload := other.call(method, path, nil); status != http.StatusNotFound {
			test.Errorf("%s: 他人の下書きが 404 になりません: %d %s", method, status, payload)
		}
	}
	user.must(http.StatusNoContent, "DELETE", path, nil)
	user.must(http.StatusNotFound, "GET", path, nil)
}

// TestGitHub_起動せずにspecとジョブを作る は、ビルドの後に起動しないことを選ぶと、spec(とジョブ)だけができ、push で spec が新しい版になることを確かめる。
func TestGitHub_起動せずにspecとジョブを作る(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("owner")
	harness.connect(user, githubLogin)
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	body := linkBody(map[string]any{"launch": "job", "command": "echo hi", "public": nil})
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), body)
	firstSHA := harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", firstSHA, true, "")
	harness.tick()
	live := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(link, "id"), nil)
	specs := items(user.must(http.StatusOK, "GET", base+"/specs", nil))
	jobs := items(user.must(http.StatusOK, "GET", base+"/jobs", nil))
	if text(live, "status") != "live" || live["workload_id"] != nil || len(specs) != 1 || live["spec_id"] != specs[0]["id"] || len(jobs) != 1 || jobs[0]["spec_id"] != specs[0]["id"] {
		test.Fatalf("spec とジョブができるはずです: %v / %v / %v", live, specs, jobs)
	}
	if len(items(user.must(http.StatusOK, "GET", base+"/workloads", nil))) != 0 {
		test.Fatal("ワークロードは作らないはずです")
	}
	secondSHA := harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", secondSHA, true, "")
	harness.tick()
	after := items(user.must(http.StatusOK, "GET", base+"/specs", nil))
	if after[0]["version"] != float64(2) || after[0]["image"] != "ghcr.io/yui/recipe-note/4242:"+secondSHA {
		test.Fatalf("push で spec が新しい版になるはずです: %v", after[0])
	}
}
