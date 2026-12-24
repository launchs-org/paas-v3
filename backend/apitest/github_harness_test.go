//go:build apitest

package apitest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/githubfake"
)

// 偽の GitHub に使う値。
const (
	githubClientID     = "client-id-test"
	githubClientSecret = "client-secret-test"
	githubInstance     = "ptest"
	githubNotifyURL    = "https://paas.test"
	githubSecretEnv    = "env-secret-value-98765"
	githubLogin        = "yui"
	githubRepository   = "yui/recipe-note"
)

// githubHarness は、偽の GitHub をつないだ harness。
type githubHarness struct {
	*harness
	github *githubfake.Fake
	repo   githubfake.Repo
}

// newGitHubHarness は、偽の GitHub を起動して、GitHub 連携を有効にした backend を起動する。
func newGitHubHarness(test *testing.T) *githubHarness {
	test.Helper()
	fake := githubfake.New(githubClientID, githubClientSecret)
	test.Cleanup(fake.Close)
	repo := githubfake.Repo{ID: 4242, FullName: githubRepository, DefaultBranch: "main", Logins: []string{githubLogin}, Branches: map[string]map[string]string{
		"main": {"Dockerfile": "FROM python:3\nEXPOSE 8000\n", "main.py": "print(1)", "frontend/Dockerfile": "FROM node\nEXPOSE 3000/tcp\n", "frontend/package.json": "{}", "README.md": "x"},
		"dev":  {"Dockerfile": "FROM python:3\n", "main.py": "print(2)"},
	}}
	fake.AddRepo(repo)
	fake.AddRepo(githubfake.Repo{ID: 1, FullName: "yui/secret-diary", DefaultBranch: "main", Private: true, Logins: []string{githubLogin}, Branches: map[string]map[string]string{"main": {}}})
	fake.AddRepo(githubfake.Repo{ID: 2, FullName: "yui/old", DefaultBranch: "main", Archived: true, Logins: []string{githubLogin}, Branches: map[string]map[string]string{"main": {}}})
	fake.AddRepo(githubfake.Repo{ID: 3, FullName: "someone/readonly", DefaultBranch: "main", ReadOnly: true, Logins: []string{githubLogin}, Branches: map[string]map[string]string{"main": {}}})
	fake.AddRepo(githubfake.Repo{ID: 5, FullName: "other/theirs", DefaultBranch: "main", Logins: []string{"other-person"}, Branches: map[string]map[string]string{"main": {"Dockerfile": "FROM x"}}})
	extra := map[string]string{"GITHUB_CLIENT_ID": githubClientID, "GITHUB_CLIENT_SECRET": githubClientSecret, "GITHUB_REDIRECT_URL": publicOrigin + "/api/v1/github/callback",
		"GITHUB_WEB_BASE_URL": fake.URL(), "GITHUB_API_BASE_URL": fake.URL(), "GITHUB_REGISTRY_BASE_URL": fake.URL(), "GITHUB_JWKS_URL": fake.JWKSURL(),
		"GITHUB_NOTIFY_URL": githubNotifyURL, "GITHUB_INSTANCE_ID": githubInstance}
	return &githubHarness{harness: newHarnessWith(test, "open", extra), github: fake, repo: repo}
}

// connect は、利用者を GitHub につなぐ(許可の URL を作り、偽の GitHub が認可コードを発行し、戻り先を呼ぶ)。
func (gh *githubHarness) connect(user *client, login string) {
	gh.test.Helper()
	state := gh.authorizeState(user)
	location := gh.callback(user, gh.github.IssueCode(login), state)
	if !strings.Contains(location, "github=connected") {
		gh.test.Fatalf("つなげませんでした: %s", location)
	}
}

// authorizeState は、許可の URL を作り、その state を返す(URL の形も確かめる)。
func (gh *githubHarness) authorizeState(user *client) string {
	gh.test.Helper()
	response := user.must(http.StatusOK, "POST", "/api/v1/github/connection/authorize", nil)
	parsed, parseError := url.Parse(text(response, "authorize_url"))
	if parseError != nil || !strings.HasPrefix(text(response, "authorize_url"), gh.github.URL()+"/login/oauth/authorize?") {
		gh.test.Fatalf("許可の URL が違います: %v", response)
	}
	query := parsed.Query()
	if query.Get("client_id") != githubClientID || query.Get("redirect_uri") != publicOrigin+"/api/v1/github/callback" || query.Get("scope") != "public_repo workflow" || len(query.Get("state")) < 40 {
		gh.test.Fatalf("許可の URL の項目が違います: %s", parsed.RawQuery)
	}
	return query.Get("state")
}

// callback は、戻り先を、リダイレクトを辿らずに呼び、移動先を返す。
func (gh *githubHarness) callback(user *client, code string, state string) string {
	gh.test.Helper()
	noRedirect := &http.Client{Jar: user.http.Jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	target := gh.url + "/api/v1/github/callback?code=" + url.QueryEscape(code) + "&state=" + url.QueryEscape(state)
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	request.Header.Set("X-Forwarded-For", user.ip)
	response, doError := noRedirect.Do(request)
	if doError != nil {
		gh.test.Fatal(doError)
	}
	defer func() { _ = response.Body.Close() }()
	payload, _ := io.ReadAll(response.Body)
	for _, problem := range gh.doc.verifyResponse(http.MethodGet, "/api/v1/github/callback", response.StatusCode, payload) {
		gh.test.Errorf("文書と違います: %s", problem)
	}
	if response.StatusCode != http.StatusFound {
		return "status:" + response.Status + " " + string(payload)
	}
	return response.Header.Get("Location")
}

// hook は、workflow からの知らせを、Cookie も Origin も無しで送り、状態を返す。
func (gh *githubHarness) hook(authorization string) int {
	gh.test.Helper()
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, gh.url+"/api/v1/github/hooks/build", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	response, doError := http.DefaultClient.Do(request)
	if doError != nil {
		gh.test.Fatal(doError)
	}
	defer func() { _ = response.Body.Close() }()
	payload, _ := io.ReadAll(response.Body)
	for _, problem := range gh.doc.verifyResponse(http.MethodPost, "/api/v1/github/hooks/build", response.StatusCode, payload) {
		gh.test.Errorf("文書と違います: %s", problem)
	}
	return response.StatusCode
}

// claims は、この PaaS の workflow から、指定のブランチで実行されたときの token の中身。
func (gh *githubHarness) claims(branch string) githubfake.ActionsClaims {
	return githubfake.ActionsClaims{Audience: githubNotifyURL, RepositoryID: gh.repo.ID, Expires: time.Now().Add(10 * time.Minute),
		WorkflowRef: githubRepository + "/.github/workflows/" + githubInstance + "-launchs.yml@refs/heads/" + branch, Ref: "refs/heads/" + branch}
}

// tick は、見回る時刻を今にして、見回りを 1 回動かす。
func (gh *githubHarness) tick() {
	gh.test.Helper()
	gh.makeDue()
	if tickError := gh.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
		gh.test.Fatalf("見回りに失敗しました: %v", tickError)
	}
}

// makeDue は、すべての結び付けを、すぐ見回る対象にする。
func (gh *githubHarness) makeDue() {
	gh.test.Helper()
	if _, execError := gh.adminDBFor().ExecContext(context.Background(), "UPDATE github_links SET next_check_at = now() - interval '1 second'"); execError != nil {
		gh.test.Fatal(execError)
	}
}

// linkBody は、結び付けを作る本文(画面の 9 つの質問の答え)。overrides で項目を変えるか、nil で消す。
func linkBody(overrides map[string]any) map[string]any {
	body := map[string]any{"repository": githubRepository, "name": "diary", "folder": ".", "method": "dockerfile", "dockerfile": "Dockerfile",
		"env": []map[string]string{{"name": "SECRET_KEY", "value": githubSecretEnv}}, "public": map[string]any{"port": 8000}, "cpu": 0.25, "memory_mb": 256}
	for key, value := range overrides {
		if value == nil {
			delete(body, key)
		} else {
			body[key] = value
		}
	}
	return body
}

// linkRow は、結び付けの DB の行から、いくつかの列を読む。
func (gh *githubHarness) linkColumn(column string, linkID string) (value string) {
	gh.test.Helper()
	query := "SELECT COALESCE((" + column + ")::text, '<null>') FROM github_links WHERE id = $1"
	if scanError := gh.adminDBFor().QueryRowContext(context.Background(), query, linkID).Scan(&value); scanError != nil {
		gh.test.Fatal(scanError)
	}
	return value
}

// toJSON は、値を JSON の文字列にする(含まれる文字の確認に使う)。
func toJSON(value any) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
