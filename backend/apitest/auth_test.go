//go:build apitest

package apitest

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// TestAuth_ログインの失敗は理由によらず同じ は、間違ったパスワードと、存在しない利用者が、同じ 401 の本文になることを確かめる。
func TestAuth_ログインの失敗は理由によらず同じ(test *testing.T) {
	harness := newHarness(test, "open")
	harness.signup("alice")
	user := harness.newClient()
	wrongStatus, wrongBody := user.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "alice", "password": "wrong-password-12345"})
	unknownStatus, unknownBody := user.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "nobody", "password": "wrong-password-12345"})
	if wrongStatus != http.StatusUnauthorized || unknownStatus != http.StatusUnauthorized || string(wrongBody) != string(unknownBody) {
		test.Fatalf("失敗の応答が違います: %d %s / %d %s", wrongStatus, wrongBody, unknownStatus, unknownBody)
	}
}

// TestAuth_5回失敗するとロックされる は、5 回失敗した後は、正しいパスワードでも入れないことを確かめる。
func TestAuth_5回失敗するとロックされる(test *testing.T) {
	harness := newHarness(test, "open")
	harness.signup("bob")
	for attempt := 0; attempt < 5; attempt++ {
		user := harness.newClient()
		if status, _ := user.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "bob", "password": "wrong-password-12345"}); status != http.StatusUnauthorized {
			test.Fatalf("失敗が 401 になりません: %d", status)
		}
	}
	user := harness.newClient()
	status, body := user.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "bob", "password": "correct-horse-battery-9X"})
	if status != http.StatusUnauthorized || !strings.Contains(string(body), "unauthorized") {
		test.Fatalf("ロック中に入れました: %d %s", status, body)
	}
}

// TestAuth_Origin を確かめる は、変更の要求で Origin が無い、違うときに 403 になり、読む要求は通ることを確かめる。
func TestAuth_Originを確かめる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("carol")
	if status, _ := user.do("POST", "/api/v1/projects", map[string]string{"name": "x"}, ""); status != http.StatusForbidden {
		test.Errorf("Origin 無しが通りました: %d", status)
	}
	if status, _ := user.do("POST", "/api/v1/projects", map[string]string{"name": "x"}, "http://evil.test"); status != http.StatusForbidden {
		test.Errorf("違う Origin が通りました: %d", status)
	}
	if status, _ := user.do("GET", "/api/v1/projects", nil, ""); status != http.StatusOK {
		test.Errorf("読む要求に Origin は要りません: %d", status)
	}
}

// TestAuth_招待コードは1回だけ使える は、招待の方式で、コード無し、使い回しを断ることを確かめる。
func TestAuth_招待コードは1回だけ使える(test *testing.T) {
	harness := newHarness(test, "invite")
	code, _, inviteError := harness.app.Auth.Invite(context.Background(), "")
	if inviteError != nil {
		test.Fatal(inviteError)
	}
	credentials := func(name string, invitation string) map[string]string {
		return map[string]string{"user_name": name, "password": "correct-horse-battery-9X", "invitation_code": invitation}
	}
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/signup", credentials("dave", "")); status != http.StatusBadRequest {
		test.Errorf("コード無しが通りました: %d", status)
	}
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/signup", credentials("dave", "wrong-code")); status != http.StatusBadRequest {
		test.Errorf("間違ったコードが通りました: %d", status)
	}
	if status, body := harness.newClient().call("POST", "/api/v1/auth/signup", credentials("dave", code)); status != http.StatusCreated {
		test.Fatalf("正しいコードで登録できません: %d %s", status, body)
	}
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/signup", credentials("erin", code)); status != http.StatusBadRequest {
		test.Errorf("使用済みのコードが通りました: %d", status)
	}
}

// TestAuth_BANするとセッションが消える は、停止した利用者が、すぐに使えなくなり、ログインもできないことを確かめる。
func TestAuth_BANするとセッションが消える(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("frank")
	user.must(http.StatusOK, "GET", "/api/v1/auth/me", nil)
	if banError := harness.app.Auth.Ban(context.Background(), "frank", false); banError != nil {
		test.Fatal(banError)
	}
	if status, _ := user.call("GET", "/api/v1/auth/me", nil); status != http.StatusUnauthorized {
		test.Errorf("停止後も使えます: %d", status)
	}
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/login", map[string]string{"user_name": "frank", "password": "correct-horse-battery-9X"}); status != http.StatusUnauthorized {
		test.Errorf("停止後にログインできます: %d", status)
	}
}

// TestAuth_一時のパスワードは変更するまで他の操作ができない は、一時のパスワードでのログイン後、パスワードを変えるまで他の API が 403 になることを確かめる。
func TestAuth_一時のパスワードは変更するまで他の操作ができない(test *testing.T) {
	harness := newHarness(test, "open")
	old := harness.signup("grace")
	temporary, resetError := harness.app.Auth.ResetPassword(context.Background(), "grace")
	if resetError != nil {
		test.Fatal(resetError)
	}
	if status, _ := old.call("GET", "/api/v1/auth/me", nil); status != http.StatusUnauthorized {
		test.Errorf("元のセッションが残っています: %d", status)
	}
	user := harness.newClient()
	user.must(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"user_name": "grace", "password": temporary})
	if status, body := user.call("GET", "/api/v1/projects", nil); status != http.StatusForbidden || !strings.Contains(string(body), "password_change_required") {
		test.Fatalf("変更前に他の操作ができます: %d %s", status, body)
	}
	user.must(http.StatusNoContent, "POST", "/api/v1/auth/password", map[string]string{"current_password": temporary, "new_password": "another-correct-horse-77Z"})
	user.must(http.StatusOK, "GET", "/api/v1/projects", nil)
}
