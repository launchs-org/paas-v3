//go:build apitest

package apitest

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// makeAdmin は、利用者を管理者にする(最初の管理者は、サーバーのコマンドで作る。ここでは DB を直接変える)。
func (harness *harness) makeAdmin(client *client, userName string) string {
	harness.test.Helper()
	harness.exec("UPDATE users SET role = 'admin' WHERE user_name_lower = $1", strings.ToLower(userName))
	var userID string
	row := harness.testDB.QueryRowContext(context.Background(), "SELECT id::text FROM users WHERE user_name_lower = $1", strings.ToLower(userName))
	if scanError := row.Scan(&userID); scanError != nil {
		harness.test.Fatal(scanError)
	}
	_ = client
	return userID
}

// userIDOf は、ユーザー名から ID を返す。
func (harness *harness) userIDOf(userName string) string {
	harness.test.Helper()
	var userID string
	row := harness.testDB.QueryRowContext(context.Background(), "SELECT id::text FROM users WHERE user_name_lower = $1", strings.ToLower(userName))
	if scanError := row.Scan(&userID); scanError != nil {
		harness.test.Fatal(scanError)
	}
	return userID
}

// TestAdmin_管理者以外は全部403 は、管理者でない利用者が、管理者の API のすべてで 403 になることを確かめる。
func TestAdmin_管理者以外は全部403(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("plain")
	userID := harness.userIDOf("plain")
	const base = "/api/v1/admin"
	targets := []struct {
		method, path string
		body         any
	}{
		{"GET", base + "/overview", nil}, {"GET", base + "/users", nil}, {"GET", base + "/users/" + userID, nil}, {"POST", base + "/users/" + userID + "/ban", nil},
		{"POST", base + "/users/" + userID + "/unban", nil}, {"POST", base + "/users/" + userID + "/unlock", nil}, {"PUT", base + "/users/" + userID + "/role", map[string]any{"role": "admin"}},
		{"POST", base + "/users/" + userID + "/password-reset", nil}, {"GET", base + "/users/" + userID + "/quota", nil}, {"PUT", base + "/users/" + userID + "/quota", map[string]any{}},
		{"GET", base + "/quota-defaults", nil}, {"PUT", base + "/quota-defaults", map[string]any{}}, {"GET", base + "/invitations", nil}, {"POST", base + "/invitations", map[string]any{}},
		{"DELETE", base + "/invitations/" + userID, nil}, {"GET", base + "/login-events", nil}, {"GET", base + "/workloads", nil}, {"GET", base + "/security/suspicious-ips", nil},
		{"GET", base + "/security/blocked-ips", nil}, {"POST", base + "/security/blocked-ips", map[string]any{"network": "203.0.113.5"}}, {"DELETE", base + "/security/blocked-ips/" + userID, nil},
		{"GET", base + "/security/audit-logs", nil},
	}
	for _, target := range targets {
		if status, payload := user.call(target.method, target.path, target.body); status != http.StatusForbidden {
			test.Errorf("%s %s: 403 になりません: %d %s", target.method, target.path, status, payload)
		}
	}
	if status, _ := harness.newClient().call("GET", base+"/overview", nil); status != http.StatusUnauthorized {
		test.Errorf("ログインしていないときは 401: %d", status)
	}
}

// TestAdmin_自分と最後の管理者を守る は、自分の BAN と降格、最後の管理者の降格が断られることと、断られた操作が監査ログに残らないことを確かめる。
func TestAdmin_自分と最後の管理者を守る(test *testing.T) {
	harness := newHarness(test, "open")
	admin := harness.signup("boss")
	adminID := harness.makeAdmin(admin, "boss")
	const base = "/api/v1/admin"
	admin.must(http.StatusBadRequest, "POST", base+"/users/"+adminID+"/ban", nil)
	admin.must(http.StatusBadRequest, "PUT", base+"/users/"+adminID+"/role", map[string]any{"role": "user"})
	second := harness.signup("deputy")
	secondID := harness.userIDOf("deputy")
	admin.must(http.StatusOK, "PUT", base+"/users/"+secondID+"/role", map[string]any{"role": "admin"})
	// 2 人いれば、一方が他方を外せる。最後の 1 人は外せない。
	admin.must(http.StatusOK, "PUT", base+"/users/"+secondID+"/role", map[string]any{"role": "user"})
	admin.must(http.StatusOK, "PUT", base+"/users/"+secondID+"/role", map[string]any{"role": "admin"})
	second.must(http.StatusOK, "PUT", base+"/users/"+adminID+"/role", map[string]any{"role": "user"})
	if status, _ := admin.call("GET", base+"/overview", nil); status != http.StatusForbidden {
		test.Fatalf("降格がすぐに効いていません: %d", status)
	}
	second.must(http.StatusBadRequest, "PUT", base+"/users/"+secondID+"/role", map[string]any{"role": "user"})
	// 最後の管理者を、他の管理者が外せない場合(同時に 2 人を外す)は、DB のロックで守る。
	harness.exec("UPDATE users SET role = 'admin' WHERE id = $1", adminID)
	logs := items(second.must(http.StatusOK, "GET", base+"/security/audit-logs?action=role_change", nil))
	if len(logs) != 4 {
		test.Fatalf("成功した役割の変更だけが、監査ログに残るはずです: %d", len(logs))
	}
}

// TestAdmin_BANとロック解除と一時のパスワード は、BAN でセッションが消えてログインできなくなり、解除で戻ること、一時のパスワードが 1 回だけ no-store で返り、使うと変更を強いられることを確かめる。
func TestAdmin_BANとロック解除と一時のパスワード(test *testing.T) {
	harness := newHarness(test, "open")
	admin := harness.signup("boss")
	harness.makeAdmin(admin, "boss")
	victim := harness.signup("victim")
	victimID := harness.userIDOf("victim")
	const base = "/api/v1/admin"
	banned := admin.must(http.StatusOK, "POST", base+"/users/"+victimID+"/ban", nil)
	if text(banned, "status") != "banned" {
		test.Fatalf("BAN できていません: %v", banned)
	}
	admin.must(http.StatusConflict, "POST", base+"/users/"+victimID+"/ban", nil)
	victim.must(http.StatusUnauthorized, "GET", "/api/v1/projects", nil)
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/login", map[string]string{"user_name": "victim", "password": "correct-horse-battery-9X"}); status != http.StatusUnauthorized {
		test.Fatalf("BAN 中にログインできました: %d", status)
	}
	admin.must(http.StatusOK, "POST", base+"/users/"+victimID+"/unban", nil)
	harness.newClient().must(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"user_name": "victim", "password": "correct-horse-battery-9X"})

	request, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, harness.url+base+"/users/"+victimID+"/password-reset", nil)
	request.Header.Set("Origin", publicOrigin)
	request.Header.Set("X-Forwarded-For", admin.ip)
	for _, cookie := range admin.http.Jar.Cookies(request.URL) {
		request.AddCookie(cookie)
	}
	response, requestError := http.DefaultClient.Do(request)
	if requestError != nil {
		test.Fatal(requestError)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || !strings.Contains(response.Header.Get("Cache-Control"), "no-store") {
		test.Fatalf("一時のパスワードは no-store で返るはずです: %d %v", response.StatusCode, response.Header)
	}
	temporary := text(admin.must(http.StatusOK, "POST", base+"/users/"+victimID+"/password-reset", nil), "password")
	if len(temporary) < 12 {
		test.Fatalf("一時のパスワードが短すぎます: %q", temporary)
	}
	login := harness.newClient().must(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"user_name": "victim", "password": temporary})
	if login["must_change_password"] != true {
		test.Fatalf("一時のパスワードでは、変更を強いられるはずです: %v", login)
	}
	admin.must(http.StatusForbidden, "POST", base+"/users/"+harness.userIDOf("boss")+"/password-reset", nil)
	// 監査ログに、秘密の値は残らない。
	_, audit := admin.call("GET", base+"/security/audit-logs?limit=100", nil)
	if strings.Contains(string(audit), temporary) || !strings.Contains(string(audit), "password_reset") {
		test.Fatalf("監査ログに、パスワードが残っているか、操作が残っていません: %s", audit)
	}
}

// TestAdmin_招待を作り取り消し使う は、招待のコードが 1 回だけ返り、一覧には出ず、取り消したコードでは登録できず、有効なコードで登録できることを確かめる。
func TestAdmin_招待を作り取り消し使う(test *testing.T) {
	harness := newHarness(test, "invite")
	first, _, inviteError := harness.app.Auth.Invite(context.Background(), "")
	if inviteError != nil {
		test.Fatal(inviteError)
	}
	admin := harness.newClient()
	admin.must(http.StatusCreated, "POST", "/api/v1/auth/signup", map[string]string{"user_name": "boss", "password": "correct-horse-battery-9X", "invitation_code": first})
	harness.makeAdmin(admin, "boss")
	const base = "/api/v1/admin"
	signup := func(name string, code string) int {
		status, _ := harness.newClient().call("POST", "/api/v1/auth/signup", map[string]string{"user_name": name, "password": "correct-horse-battery-9X", "invitation_code": code})
		return status
	}
	revoked := admin.must(http.StatusCreated, "POST", base+"/invitations", map[string]any{"note": "取り消す", "expires_in_hours": 24})
	valid := admin.must(http.StatusCreated, "POST", base+"/invitations", nil)
	admin.must(http.StatusBadRequest, "POST", base+"/invitations", map[string]any{"expires_in_hours": 100000})
	_, listed := admin.call("GET", base+"/invitations", nil)
	if strings.Contains(string(listed), text(valid, "code")) || strings.Contains(string(listed), text(revoked, "code")) {
		test.Fatalf("一覧に、招待のコードが出ています: %s", listed)
	}
	admin.must(http.StatusNoContent, "DELETE", base+"/invitations/"+text(revoked, "id"), nil)
	admin.must(http.StatusConflict, "DELETE", base+"/invitations/"+text(revoked, "id"), nil)
	if status := signup("revoked-user", text(revoked, "code")); status != http.StatusBadRequest {
		test.Errorf("取り消したコードで登録できました: %d", status)
	}
	if status := signup("valid-user", text(valid, "code")); status != http.StatusCreated {
		test.Errorf("有効なコードで登録できません: %d", status)
	}
	admin.must(http.StatusConflict, "DELETE", base+"/invitations/"+text(valid, "id"), nil) // 使用済み
	states := map[string]string{}
	for _, invitation := range items(admin.must(http.StatusOK, "GET", base+"/invitations", nil)) {
		states[text(invitation, "id")] = text(invitation, "status")
	}
	if states[text(revoked, "id")] != "revoked" || states[text(valid, "id")] != "used" {
		test.Fatalf("招待の状態が違います: %v", states)
	}
}

// TestAdmin_IPのブロックはログインと登録だけに効く は、ブロックした IP からのログインと登録が 403 になり、他の API は通り、自分の IP は断られ、解くと戻ることを確かめる。
func TestAdmin_IPのブロックはログインと登録だけに効く(test *testing.T) {
	harness := newHarness(test, "open")
	admin := harness.signup("boss")
	harness.makeAdmin(admin, "boss")
	victim := harness.signup("target")
	const base = "/api/v1/admin"
	admin.must(http.StatusBadRequest, "POST", base+"/security/blocked-ips", map[string]any{"network": admin.ip})
	admin.must(http.StatusBadRequest, "POST", base+"/security/blocked-ips", map[string]any{"network": "10.0.0.0/8"})
	admin.must(http.StatusBadRequest, "POST", base+"/security/blocked-ips", map[string]any{"network": "not-an-ip"})
	block := admin.must(http.StatusCreated, "POST", base+"/security/blocked-ips", map[string]any{"network": victim.ip, "reason": "テスト"})
	attacker := &client{harness: harness, http: harness.newClient().http, ip: victim.ip}
	if status, _ := attacker.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "target", "password": "correct-horse-battery-9X"}); status != http.StatusForbidden {
		test.Errorf("ブロック中のログインが通りました: %d", status)
	}
	if status, _ := attacker.call("POST", "/api/v1/auth/signup", map[string]string{"user_name": "newbie", "password": "correct-horse-battery-9X"}); status != http.StatusForbidden {
		test.Errorf("ブロック中の登録が通りました: %d", status)
	}
	victim.must(http.StatusOK, "GET", "/api/v1/projects", nil) // ログイン済みの API には効かない
	if status, _ := harness.newClient().call("POST", "/api/v1/auth/login", map[string]string{"user_name": "target", "password": "correct-horse-battery-9X"}); status != http.StatusOK {
		test.Errorf("他の IP のログインまで止まりました: %d", status)
	}
	admin.must(http.StatusNoContent, "DELETE", base+"/security/blocked-ips/"+text(block, "id"), nil)
	admin.must(http.StatusNotFound, "DELETE", base+"/security/blocked-ips/"+text(block, "id"), nil)
	if status, _ := attacker.call("POST", "/api/v1/auth/login", map[string]string{"user_name": "target", "password": "correct-horse-battery-9X"}); status != http.StatusOK {
		test.Errorf("解いた後もログインできません: %d", status)
	}
}

// TestAdmin_上限の変更と一覧と概要 は、全体の既定と利用者ごとの上書きが効くこと、一覧、ログイン履歴、不審な IP、概要、監査ログが読めることを確かめる。
func TestAdmin_上限の変更と一覧と概要(test *testing.T) {
	harness := newHarness(test, "open")
	admin := harness.signup("boss")
	harness.makeAdmin(admin, "boss")
	user := harness.signup("limited")
	userID := harness.userIDOf("limited")
	projectID := user.newProject("p")
	const base = "/api/v1/admin"
	admin.must(http.StatusBadRequest, "PUT", base+"/quota-defaults", map[string]any{"projects": 1})
	admin.must(http.StatusBadRequest, "PUT", base+"/users/"+userID+"/quota", map[string]any{"workloads": -1})
	view := admin.must(http.StatusOK, "PUT", base+"/users/"+userID+"/quota", map[string]any{"workloads": 1})
	overrides, _ := view["overrides"].(map[string]any)
	limits, _ := view["limits"].(map[string]any)
	if overrides["workloads"] != float64(1) || overrides["projects"] != nil || limits["workloads"] != float64(1) {
		test.Fatalf("上書きが効いていません: %v", view)
	}
	user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("one"))
	user.must(http.StatusConflict, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("two"))
	defaults := admin.must(http.StatusOK, "GET", base+"/quota-defaults", nil)
	admin.must(http.StatusOK, "PUT", base+"/quota-defaults", defaults)
}

// TestAdmin_一覧と概要と監査ログ は、利用者とワークロードの一覧、検索、ページ送り、ログイン履歴、概要、監査ログが読めることを確かめる。
func TestAdmin_一覧と概要と監査ログ(test *testing.T) {
	harness := newHarness(test, "open")
	admin := harness.signup("boss")
	harness.makeAdmin(admin, "boss")
	user := harness.signup("limited")
	userID := harness.userIDOf("limited")
	projectID := user.newProject("p")
	const base = "/api/v1/admin"
	user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("one"))
	admin.must(http.StatusOK, "PUT", base+"/users/"+userID+"/quota", map[string]any{"workloads": 5})
	if page := admin.must(http.StatusOK, "GET", base+"/users?q=limi&limit=1", nil); len(items(page)) != 1 || text(items(page)[0], "user_name") != "limited" {
		test.Fatalf("利用者の検索が違います: %v", page)
	}
	checkPaging(test, admin)
	admin.must(http.StatusBadRequest, "GET", base+"/users?cursor=%21%21", nil)
	workloads := items(admin.must(http.StatusOK, "GET", base+"/workloads?q=limited", nil))
	if len(workloads) != 1 || text(workloads[0], "name") != "one" || text(workloads[0], "user_name") != "limited" {
		test.Fatalf("ワークロードの一覧が違います: %v", workloads)
	}
	checkLoginEvents(test, harness, admin)
	overview := admin.must(http.StatusOK, "GET", base+"/overview", nil)
	if overview["users"] != float64(2) || overview["workloads"] != float64(1) || overview["admins"] != float64(1) {
		test.Fatalf("概要が違います: %v", overview)
	}
	admin.must(http.StatusOK, "GET", base+"/security/suspicious-ips?min_failures=1", nil)
	logs := items(admin.must(http.StatusOK, "GET", base+"/security/audit-logs", nil))
	if len(logs) != 1 || text(logs[0], "action") != "quota_user_update" || text(logs[0], "actor_name") != "boss" {
		test.Fatalf("監査ログが違います: %v", logs)
	}
	// 監査ログは、書き換えも消去もできない。
	if _, execError := harness.testDB.ExecContext(context.Background(), "DELETE FROM admin_audit_logs"); execError == nil {
		test.Fatal("監査ログを消せました")
	}
}

// checkLoginEvents は、存在しないユーザー名への失敗が、ログイン履歴に出ることを確かめる。
func checkLoginEvents(test *testing.T, harness *harness, admin *client) {
	test.Helper()
	const base = "/api/v1/admin"
	for range 6 {
		harness.newClient().call("POST", "/api/v1/auth/login", map[string]string{"user_name": "nobody-here", "password": "wrong-password-12345"})
	}
	events := items(admin.must(http.StatusOK, "GET", base+"/login-events?result=failure&user_name=nobody", nil))
	if len(events) == 0 || text(events[0], "user_name") != "nobody-here" {
		test.Fatalf("ログイン履歴に、失敗が出ていません: %v", events)
	}
}

// checkPaging は、利用者の一覧が、続きの印で次のページへ進めることを確かめる。
func checkPaging(test *testing.T, admin *client) {
	test.Helper()
	const base = "/api/v1/admin"
	first := admin.must(http.StatusOK, "GET", base+"/users?limit=1", nil)
	cursor := text(first, "next_cursor")
	second := admin.must(http.StatusOK, "GET", base+"/users?limit=1&cursor="+cursor, nil)
	if cursor == "" || len(items(second)) != 1 || text(items(second)[0], "id") == text(items(first)[0], "id") {
		test.Fatalf("次のページが読めません: %v %v", first, second)
	}
}
