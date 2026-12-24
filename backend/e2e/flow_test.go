//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// workloadByName は、プロジェクトの中のワークロードを名前で探す。
func workloadByName(test *testing.T, user *session, projectID string, name string) map[string]any {
	test.Helper()
	for _, item := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads", nil)) {
		if text(item, "name") == name {
			return item
		}
	}
	return nil
}

// waitReflected は、ワークロードが、送った Spec のとおり動くまで待つ。
func waitReflected(test *testing.T, user *session, projectID string, name string) map[string]any {
	test.Helper()
	var found map[string]any
	waitFor(test, 6*time.Minute, name+" が動く", func() bool {
		found = workloadByName(test, user, projectID, name)
		reflected, _ := found["reflected"].(bool)
		return found != nil && reflected && text(found, "status") == "running"
	})
	return found
}

// TestWordPress は、登録、プロジェクト、WordPress の公開、設定の変更、巻き戻し、ボリュームの拡大、他人からの隔離、削除を通す。
func TestWordPress(test *testing.T) {
	alice := signup(test, "e2e-alice")
	bob := signup(test, "e2e-bob")
	if status, _ := newSession(test).call("GET", "/api/v1/projects", nil); status != http.StatusUnauthorized {
		test.Fatalf("ログインせずに一覧を読めました: %d", status)
	}

	project := alice.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "e2e-blog"})
	projectID := text(project, "id")
	test.Cleanup(func() { _, _ = alice.call("DELETE", "/api/v1/projects/"+projectID, nil) })
	waitFor(test, 2*time.Minute, "プロジェクトが使える", func() bool {
		return text(alice.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") == "active"
	})

	name := "e2e-" + strings.ToLower(text(project, "id"))[27:]
	apply := alice.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/template-applies", map[string]any{"template_id": "wordpress", "name": name})
	applyID := text(apply, "id")
	waitFor(test, 3*time.Minute, "適用が終わる", func() bool {
		progress := alice.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/template-applies/"+applyID, nil)
		if text(progress, "status") == "failed" {
			test.Fatalf("適用が失敗しました: %v", progress)
		}
		return text(progress, "status") == "succeeded"
	})
	web := waitReflected(test, alice, projectID, "web")
	waitReflected(test, alice, projectID, "db")

	urls, _ := web["urls"].([]any)
	if len(urls) == 0 {
		test.Fatalf("公開 URL がありません: %v", web)
	}
	host := hostOf(urls[0].(string))
	waitFor(test, 3*time.Minute, "公開 URL が応える", func() bool {
		status := publicStatus(host)
		return status >= 200 && status < 400
	})

	checkSecretsStayHidden(test, alice, projectID, applyID)
	checkChangeAndRollback(test, alice, projectID, text(web, "id"))
	checkVolumeResize(test, alice, projectID)
	checkIsolation(test, bob, projectID, text(web, "id"), applyID)

	alice.must(http.StatusAccepted, "DELETE", "/api/v1/projects/"+projectID, nil)
	waitFor(test, 3*time.Minute, "プロジェクトが消える", func() bool {
		status, _ := alice.call("GET", "/api/v1/projects/"+projectID, nil)
		return status == http.StatusNotFound
	})
}

// checkSecretsStayHidden は、自動で作ったパスワードが、専用の API だけから読めて、一覧と詳細に出ないことを確かめる。
func checkSecretsStayHidden(test *testing.T, user *session, projectID string, applyID string) {
	test.Helper()
	values := user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/template-applies/"+applyID+"/values", nil)
	passwords := map[string]string{}
	if entries, ok := values["values"].(map[string]any); ok {
		for key, value := range entries {
			if strings.Contains(strings.ToLower(key), "password") {
				passwords[key], _ = value.(string)
			}
		}
	}
	if len(passwords) == 0 {
		test.Fatalf("自動で作ったパスワードを読めません: %v", values)
	}
	for _, path := range []string{"/workloads", "/template-applies", "/template-applies/" + applyID} {
		_, payload := user.call("GET", "/api/v1/projects/"+projectID+path, nil)
		for key, password := range passwords {
			if password != "" && strings.Contains(string(payload), password) {
				test.Errorf("%s の応答に %s の値が出ています", path, key)
			}
		}
	}
}

// checkChangeAndRollback は、環境変数を変えて反映され、前の版に戻せることを確かめる。
func checkChangeAndRollback(test *testing.T, user *session, projectID string, workloadID string) {
	test.Helper()
	base := "/api/v1/projects/" + projectID + "/workloads/" + workloadID
	before := user.must(http.StatusOK, "GET", base, nil)
	user.must(http.StatusAccepted, "PATCH", base, map[string]any{"env": []map[string]any{{"name": "E2E_MARK", "value": "one", "secret": false}}})
	waitFor(test, 4*time.Minute, "変更が反映される", func() bool {
		view := user.must(http.StatusOK, "GET", base, nil)
		reflected, _ := view["reflected"].(bool)
		return reflected && view["spec_version"] != before["spec_version"]
	})
	versions := items(user.must(http.StatusOK, "GET", base+"/versions", nil))
	if len(versions) < 2 {
		test.Fatalf("版が増えていません: %v", versions)
	}
	user.must(http.StatusAccepted, "POST", base+"/rollback", map[string]int{"version": int(before["spec_version"].(float64))})
	waitFor(test, 4*time.Minute, "巻き戻しが反映される", func() bool {
		view := user.must(http.StatusOK, "GET", base, nil)
		reflected, _ := view["reflected"].(bool)
		return reflected && text(view, "status") == "running"
	})
}

// checkVolumeResize は、ボリュームを拡大でき、1024 の倍数でない大きさは断られることを確かめる。
func checkVolumeResize(test *testing.T, user *session, projectID string) {
	test.Helper()
	list := items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/volumes", nil))
	if len(list) == 0 {
		test.Fatal("ボリュームがありません")
	}
	path := "/api/v1/projects/" + projectID + "/volumes/" + text(list[0], "id")
	user.must(http.StatusBadRequest, "PATCH", path, map[string]int{"size_mb": 1500})
	user.must(http.StatusAccepted, "PATCH", path, map[string]int{"size_mb": 4096})
	for _, volume := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/volumes", nil)) {
		if text(volume, "id") == text(list[0], "id") && volume["size_mb"] != float64(4096) {
			test.Fatalf("容量が変わっていません: %v", volume)
		}
	}
}

// checkIsolation は、他の利用者が、どの API からも、存在の有無に関わらず 404 を受け取ることを確かめる。
func checkIsolation(test *testing.T, other *session, projectID string, workloadID string, applyID string) {
	test.Helper()
	base := "/api/v1/projects/" + projectID
	for _, target := range []struct{ method, path string }{
		{"GET", base}, {"DELETE", base},
		{"GET", base + "/workloads"}, {"POST", base + "/workloads"},
		{"GET", base + "/workloads/" + workloadID}, {"PATCH", base + "/workloads/" + workloadID}, {"DELETE", base + "/workloads/" + workloadID},
		{"GET", base + "/workloads/" + workloadID + "/values"}, {"POST", base + "/workloads/" + workloadID + "/restart"},
		{"POST", base + "/workloads/" + workloadID + "/stop"}, {"GET", base + "/workloads/" + workloadID + "/logs"},
		{"GET", base + "/workloads/" + workloadID + "/versions"}, {"GET", base + "/workloads/" + workloadID + "/history"},
		{"GET", base + "/volumes"}, {"POST", base + "/volumes"}, {"GET", base + "/services"}, {"GET", base + "/routes"}, {"POST", base + "/routes"},
		{"GET", base + "/logs"}, {"GET", base + "/template-applies"}, {"POST", base + "/template-applies"},
		{"GET", base + "/template-applies/" + applyID}, {"GET", base + "/template-applies/" + applyID + "/values"},
	} {
		var body any
		if target.method == "POST" || target.method == "PATCH" {
			body = map[string]any{}
		}
		if status, payload := other.call(target.method, target.path, body); status != http.StatusNotFound {
			test.Errorf("%s %s: 他人の持ち物が 404 になりません: %d %s", target.method, target.path, status, payload)
		}
	}
}
