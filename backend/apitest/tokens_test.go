//go:build apitest

package apitest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// decodeBody は、応答の本文を読む。
func decodeBody(payload []byte) map[string]any {
	result := map[string]any{}
	_ = json.Unmarshal(payload, &result)
	return result
}

// issueToken は、画面からトークンを発行して、値と ID を返す。
func issueToken(user *client, grant map[string]any) (string, string) {
	body := map[string]any{"name": "test", "scope": "write"}
	for key, value := range grant {
		body[key] = value
	}
	issued := user.must(http.StatusCreated, "POST", "/api/v1/api-tokens", body)
	return text(issued, "token"), text(issued, "id")
}

// bearer は、Cookie も Origin も持たず、トークンだけで呼ぶクライアントを作る。
func (harness *harness) bearer(token string) *client {
	user := harness.newClient()
	user.http.Jar = nil
	user.token = token
	return user
}

// status は、Origin を付けずに呼んで、状態だけを返す。
func status(user *client, method string, path string, body any) int {
	code, _ := user.do(method, path, body, "")
	return code
}

// TestTokens_権限と対象 は、読み取り、全操作、プロジェクトの絞り込みで、呼べる口が変わることを確かめる。
func TestTokens_権限と対象(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("token-owner")
	first, second := user.newProject("first"), user.newProject("second")
	workload := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+first+"/workloads", workloadBody("web"))
	workloadPath := "/api/v1/projects/" + first + "/workloads/" + text(workload, "id")

	write, _ := issueToken(user, nil)
	writer := harness.bearer(write)
	for _, check := range []struct {
		method, path string
		body         any
		want         int
	}{
		{"GET", "/api/v1/auth/me", nil, http.StatusOK},
		{"GET", workloadPath + "/values", nil, http.StatusOK},
		{"PUT", workloadPath + "/count", map[string]any{"count": 2}, http.StatusAccepted},
		{"GET", "/api/v1/api-tokens", nil, http.StatusForbidden},
		{"POST", "/api/v1/api-tokens", map[string]any{"name": "more", "scope": "write"}, http.StatusForbidden},
		{"POST", "/api/v1/auth/password", map[string]any{"current_password": "a", "new_password": "b"}, http.StatusForbidden},
		{"GET", "/api/v1/auth/login-history", nil, http.StatusForbidden},
		{"GET", "/api/v1/admin/users", nil, http.StatusForbidden},
	} {
		if got := status(writer, check.method, check.path, check.body); got != check.want {
			test.Errorf("全操作 %s %s: %d を期待しましたが %d", check.method, check.path, check.want, got)
		}
	}

	read, _ := issueToken(user, map[string]any{"scope": "read"})
	reader := harness.bearer(read)
	for _, check := range []struct {
		method, path string
		want         int
	}{
		{"GET", workloadPath, http.StatusOK},
		{"GET", workloadPath + "/values", http.StatusForbidden},
		{"GET", "/api/v1/projects/" + first + "/drafts", http.StatusForbidden},
		{"DELETE", workloadPath, http.StatusForbidden},
	} {
		if got := status(reader, check.method, check.path, nil); got != check.want {
			test.Errorf("読み取り %s %s: %d を期待しましたが %d", check.method, check.path, check.want, got)
		}
	}

	narrow, _ := issueToken(user, map[string]any{"project_ids": []string{first}})
	limited := harness.bearer(narrow)
	listed := limited.must(http.StatusOK, "GET", "/api/v1/projects", nil)
	if found := items(listed); len(found) != 1 || text(found[0], "id") != first {
		test.Errorf("対象のプロジェクトだけが出るはずです: %v", found)
	}
	if got := status(limited, "GET", "/api/v1/projects/"+second, nil); got != http.StatusNotFound {
		test.Errorf("対象でないプロジェクトは 404 のはずです: %d", got)
	}
	if got := status(limited, "POST", "/api/v1/projects", map[string]any{"name": "third"}); got != http.StatusForbidden {
		test.Errorf("絞ったトークンは作れないはずです: %d", got)
	}

	other := harness.signup("token-other")
	if got, _ := other.call("POST", "/api/v1/api-tokens", map[string]any{"name": "steal", "scope": "read", "project_ids": []string{first}}); got != http.StatusNotFound {
		test.Errorf("他人のプロジェクトは対象にできないはずです: %d", got)
	}
}

// TestTokens_失効と期限 は、失効、期限切れ、再設定の後は 401 になり、無期限は期限を持たないことを確かめる。
func TestTokens_失効と期限(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("token-life")
	forever, foreverID := issueToken(user, map[string]any{"expires_in_days": 0})
	listed := items(user.must(http.StatusOK, "GET", "/api/v1/api-tokens", nil))
	if len(listed) != 1 || listed[0]["expires_at"] != nil || listed[0]["token"] != nil {
		test.Fatalf("無期限で、値は出ないはずです: %v", listed)
	}
	short, _ := issueToken(user, map[string]any{"expires_in_days": 30})
	if _, updateError := harness.testDB.ExecContext(context.Background(), "UPDATE api_tokens SET expires_at = now() - interval '1 second' WHERE expires_at IS NOT NULL"); updateError != nil {
		test.Fatal(updateError)
	}
	if got := status(harness.bearer(short), "GET", "/api/v1/projects", nil); got != http.StatusUnauthorized {
		test.Errorf("期限切れは 401 のはずです: %d", got)
	}
	user.must(http.StatusNoContent, "DELETE", "/api/v1/api-tokens/"+foreverID, nil)
	if got := status(harness.bearer(forever), "GET", "/api/v1/projects", nil); got != http.StatusUnauthorized {
		test.Errorf("失効は 401 のはずです: %d", got)
	}
	// ヘッダーがあるときは Cookie を見ないので、Cookie を持つ利用者でも、間違ったトークンは 401 になる。
	user.token = "lkt_wrong"
	if got := status(user, "POST", "/api/v1/projects", map[string]any{"name": "x"}); got != http.StatusUnauthorized {
		test.Errorf("間違ったトークンは 401 のはずです: %d", got)
	}
	if strings.Contains(harness.logs.String(), forever) || strings.Contains(harness.logs.String(), short) {
		test.Error("トークンがログに出ています")
	}
}

// TestCLI_認可 は、CLI が始めて、画面で許可すると、CLI がトークンを 1 回だけ受け取れることを確かめる。
func TestCLI_認可(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("cli-user")
	// CLI は、Cookie も Origin も持たない。
	cli := harness.bearer("")
	start := func() (string, string) {
		code, payload := cli.do("POST", "/api/v1/cli/authorizations", map[string]any{"client_name": "laptop\u0007"}, "")
		if code != http.StatusCreated {
			test.Fatalf("始められません: %d %s", code, payload)
		}
		started := decodeBody(payload)
		if !strings.HasPrefix(text(started, "verification_url"), publicOrigin+"/cli-login?code=") {
			test.Fatalf("リンクが違います: %v", started)
		}
		return text(started, "device_code"), text(started, "user_code")
	}
	exchange := func(device string) (int, map[string]any) {
		code, payload := cli.do("POST", "/api/v1/cli/authorizations/token", map[string]any{"device_code": device}, "")
		return code, decodeBody(payload)
	}

	device, userCode := start()
	if code, payload := exchange(device); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(payload), "authorization_pending") {
		test.Fatalf("待ちのはずです: %d %v", code, payload)
	}
	pending := user.must(http.StatusOK, "GET", "/api/v1/cli/authorizations/"+userCode, nil)
	if text(pending, "client_name") != "laptop" {
		test.Errorf("制御文字は除くはずです: %q", text(pending, "client_name"))
	}
	// 許可は、画面(Cookie と Origin)からだけ。
	if code, _ := user.do("POST", "/api/v1/cli/authorizations/"+userCode+"/approve", map[string]any{"scope": "write"}, "http://evil.test"); code != http.StatusForbidden {
		test.Errorf("違う Origin の許可が通りました: %d", code)
	}
	user.must(http.StatusNoContent, "POST", "/api/v1/cli/authorizations/"+userCode+"/approve", map[string]any{"scope": "write", "expires_in_days": 0})
	user.must(http.StatusNotFound, "POST", "/api/v1/cli/authorizations/"+userCode+"/approve", map[string]any{"scope": "write"})
	code, issued := exchange(device)
	if code != http.StatusOK || issued["expires_at"] != nil || text(issued, "name") != "CLI: laptop" {
		test.Fatalf("無期限のトークンを受け取れるはずです: %d %v", code, issued)
	}
	if got := status(harness.bearer(text(issued, "token")), "GET", "/api/v1/projects", nil); got != http.StatusOK {
		test.Errorf("受け取ったトークンが使えません: %d", got)
	}
	if code, payload := exchange(device); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(payload), "expired_token") {
		test.Errorf("受け取りは 1 回だけのはずです: %d %v", code, payload)
	}

	device, userCode = start()
	user.must(http.StatusNoContent, "POST", "/api/v1/cli/authorizations/"+userCode+"/deny", nil)
	if code, payload := exchange(device); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(payload), "access_denied") {
		test.Errorf("拒否のはずです: %d %v", code, payload)
	}
}
