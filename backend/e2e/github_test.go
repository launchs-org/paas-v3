//go:build e2e

package e2e

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // 使い捨ての DB を作る管理用の接続に使う

	"github.com/launchs-org/paas-v3/githubfake"
	"github.com/launchs-org/paas-v3/migration"
	appwire "github.com/launchs-org/paas-v3/src/app"
	"github.com/launchs-org/paas-v3/src/base/database"
	"github.com/launchs-org/paas-v3/src/config"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
)

// GitHub の E2E で使う、本物の runtime が取得できる公開イメージ(ビルドの代わり)。1 つ目と 2 つ目で、版が違う。
const (
	firstImage  = "nginxinc/nginx-unprivileged:1.27-alpine"
	secondImage = "nginxinc/nginx-unprivileged:1.26-alpine"
)

// githubStack は、E2E のために、このテストの中で起動する backend と、偽の GitHub。runtime だけが本物。
type githubStack struct {
	// github は、偽の GitHub。app は、組み立てた backend。url は、その接続先。
	github *githubfake.Fake
	app    *appwire.App
	url    string
	// testDB は、使い捨ての DB への接続(見回りの時刻を今にするために使う)。
	testDB *sql.DB
	// second は、真なら、ビルドしたイメージを 2 つ目の版にする(2 回目の push を表す)。
	second *atomic.Bool
}

// startGitHubStack は、使い捨ての DB を作り、本物の runtime につないだ backend を、偽の GitHub といっしょに起動する。
// 本物の GitHub には何も送らない。ビルドしたイメージの参照だけを、本物の runtime が取得できる公開イメージに差し替える。
func startGitHubStack(test *testing.T) *githubStack {
	test.Helper()
	adminURL, runtimeURL, runtimeKey := settingOr("E2E_DATABASE_URL", ""), settingOr("E2E_RUNTIME_URL", "http://127.0.0.1:18080"), settingOr("E2E_RUNTIME_API_KEY", "")
	if adminURL == "" || runtimeKey == "" {
		test.Skip("E2E_DATABASE_URL と E2E_RUNTIME_API_KEY が無いので、GitHub の E2E は動かしません")
	}
	adminDB, openError := sql.Open("pgx", adminURL)
	if openError != nil {
		test.Fatal(openError)
	}
	name := fmt.Sprintf("e2e_github_%d", time.Now().UnixNano())
	if _, createError := adminDB.ExecContext(context.Background(), "CREATE DATABASE "+name); createError != nil {
		test.Fatalf("DB を作れません: %v", createError)
	}
	testURL := strings.Replace(adminURL, "/paas?", "/"+name+"?", 1)
	fake := githubfake.New("e2e-client-id", "e2e-client-secret")
	clock := func() time.Time { return time.Now().UTC() }
	connection, connectError := database.Open(testURL, clock)
	if connectError != nil {
		test.Fatal(connectError)
	}
	if upError := migration.Up(context.Background(), connection); upError != nil {
		test.Fatal(upError)
	}
	//nolint:gosec // 検証用の使い捨ての値
	values := map[string]string{"DATABASE_URL": testURL, "RUNTIME_URL": runtimeURL, "RUNTIME_API_KEY": runtimeKey, "APP_DOMAIN": "localtest.me", "PUBLIC_ORIGIN": origin,
		"APP_URL_SCHEME": "http", "SIGNUP_MODE": "open", "SECRET_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		"GITHUB_CLIENT_ID": "e2e-client-id", "GITHUB_CLIENT_SECRET": "e2e-client-secret", "GITHUB_REDIRECT_URL": origin + "/api/v1/github/callback",
		"GITHUB_WEB_BASE_URL": fake.URL(), "GITHUB_API_BASE_URL": fake.URL(), "GITHUB_REGISTRY_BASE_URL": fake.URL(), "GITHUB_JWKS_URL": fake.JWKSURL(),
		"GITHUB_NOTIFY_URL": "https://paas.e2e.test", "GITHUB_INSTANCE_ID": "e2e"}
	settings, configError := config.Load(func(key string) string { return values[key] })
	if configError != nil {
		test.Fatal(configError)
	}
	second := &atomic.Bool{}
	settings.GitHub.ImageRef = func(string, string) string {
		if second.Load() {
			return secondImage
		}
		return firstImage
	}
	background, cancel := context.WithCancel(context.Background())
	app, wireError := appwire.Wire(background, settings, connection, clock)
	if wireError != nil {
		test.Fatal(wireError)
	}
	limitsFor := func(ctx context.Context, userID string) (quotamodel.Limits, error) {
		limits, _, readError := app.Quotas.Read(ctx, userID)
		return limits, readError
	}
	go app.Projects.Run(background, 5*time.Second, limitsFor)
	server := httptest.NewServer(app.Handler)
	testDB, testOpenError := sql.Open("pgx", testURL)
	if testOpenError != nil {
		test.Fatal(testOpenError)
	}
	test.Cleanup(func() {
		_ = testDB.Close()
		server.Close()
		cancel()
		fake.Close()
		if sqlDB, dbError := connection.DB(); dbError == nil {
			_ = sqlDB.Close()
		}
		_, _ = adminDB.ExecContext(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		_ = adminDB.Close()
	})
	return &githubStack{github: fake, app: app, url: server.URL, testDB: testDB, second: second}
}

// connectGitHub は、許可の往復を通して、利用者を偽の GitHub につなぐ。
func connectGitHub(test *testing.T, stack *githubStack, user *session) {
	test.Helper()
	authorize := user.must(http.StatusOK, "POST", "/api/v1/github/connection/authorize", nil)
	parsed, parseError := url.Parse(text(authorize, "authorize_url"))
	if parseError != nil {
		test.Fatal(parseError)
	}
	noRedirect := &http.Client{Jar: user.client.Jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	target := user.base + "/api/v1/github/callback?code=" + url.QueryEscape(stack.github.IssueCode("e2e-owner")) + "&state=" + url.QueryEscape(parsed.Query().Get("state"))
	request, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	response, doError := noRedirect.Do(request)
	if doError != nil {
		test.Fatal(doError)
	}
	_ = response.Body.Close()
	if !strings.Contains(response.Header.Get("Location"), "github=connected") {
		test.Fatalf("GitHub につなげませんでした: %s", response.Header.Get("Location"))
	}
}

// runPatrol は、条件が満たされるまで、見回りを(すぐ見回る時刻にして)動かし続ける。
func runPatrol(test *testing.T, stack *githubStack, limit time.Duration, description string, condition func() bool) {
	test.Helper()
	waitFor(test, limit, description, func() bool {
		if _, execError := stack.testDB.ExecContext(context.Background(), "UPDATE github_links SET next_check_at = now() - interval '1 second'"); execError != nil {
			test.Fatal(execError)
		}
		if tickError := stack.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
			test.Fatalf("見回りに失敗しました: %v", tickError)
		}
		return condition()
	})
}

// TestGitHub_本物のruntimeで起動して入れ替える は、偽の GitHub のビルドの結果から、本物の runtime でワークロードが動き、公開 URL が応え、
// 2 回目の push でイメージが入れ替わり、解除してもワークロードが残ることを確かめる。後片付けは、このテストが作ったプロジェクトだけ。
func TestGitHub_本物のruntimeで起動して入れ替える(test *testing.T) {
	stack := startGitHubStack(test)
	stack.github.AddRepo(githubfake.Repo{ID: 8800, FullName: "e2e-owner/site", DefaultBranch: "main", Logins: []string{"e2e-owner"},
		Branches: map[string]map[string]string{"main": {"Dockerfile": "FROM nginx\nEXPOSE 8080\n"}}})
	user := newSession(test)
	user.base = stack.url
	user.must(http.StatusCreated, "POST", "/api/v1/auth/signup", map[string]string{"user_name": fmt.Sprintf("e2e-gh-%d", time.Now().UnixNano()%1_000_000_000), "password": testPassword})
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "e2e-github"})
	projectID := text(project, "id")
	test.Cleanup(func() { _, _ = user.call("DELETE", "/api/v1/projects/"+projectID, nil) })
	waitFor(test, 2*time.Minute, "プロジェクトが使える", func() bool {
		return text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") == "active"
	})
	connectGitHub(test, stack, user)

	name := "gh-" + strings.ToLower(projectID)[27:]
	link := user.must(http.StatusCreated, "POST", "/api/v1/projects/"+projectID+"/github/links", map[string]any{"repository": "e2e-owner/site", "name": name, "folder": ".",
		"method": "dockerfile", "dockerfile": "Dockerfile", "env": []map[string]string{{"name": "GREETING", "value": "hello"}}, "public": map[string]any{"port": 8080, "host": name}, "cpu": 0.1, "memory_mb": 128})
	linkPath := "/api/v1/projects/" + projectID + "/github/links/" + text(link, "id")

	stack.github.Build("e2e-owner/site", "main", stack.github.NextSHA(), true, "")
	runPatrol(test, stack, 2*time.Minute, "結び付けが live になる", func() bool {
		got := user.must(http.StatusOK, "GET", linkPath, nil)
		if text(got, "status") == "failed" {
			test.Fatalf("失敗しました: %v", got)
		}
		return text(got, "status") == "live"
	})
	web := waitReflected(test, user, projectID, name)
	if text(web, "image") != firstImage {
		test.Fatalf("最初のイメージが違います: %v", web["image"])
	}
	host := name + "-run.localtest.me"
	waitFor(test, 3*time.Minute, "公開 URL が応える", func() bool {
		status := publicStatus(host)
		return status >= 200 && status < 400
	})

	stack.second.Store(true)
	stack.github.Build("e2e-owner/site", "main", stack.github.NextSHA(), true, "")
	runPatrol(test, stack, 2*time.Minute, "イメージが入れ替わる", func() bool {
		return text(workloadByName(test, user, projectID, name), "image") == secondImage
	})
	waitReflected(test, user, projectID, name)
	waitFor(test, 3*time.Minute, "入れ替えの後も公開 URL が応える", func() bool {
		status := publicStatus(host)
		return status >= 200 && status < 400
	})

	user.must(http.StatusNoContent, "DELETE", linkPath, nil)
	if workloadByName(test, user, projectID, name) == nil {
		test.Fatal("結び付けを解除しても、ワークロードは残るはずです")
	}
	user.must(http.StatusAccepted, "DELETE", "/api/v1/projects/"+projectID, nil)
	waitFor(test, 3*time.Minute, "プロジェクトが消える", func() bool {
		status, _ := user.call("GET", "/api/v1/projects/"+projectID, nil)
		return status == http.StatusNotFound
	})
}
