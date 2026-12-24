//go:build e2e

// Command stack は、画面の Playwright(GitHub の通し)のために、偽の GitHub と、それにつないだ backend を 1 つ起動する。
// runtime だけが本物で、本物の GitHub には何も送らない。使い捨ての DB を作り、止めるときに消す。
// 127.0.0.1 にだけ待ち受ける。ビルドの結果と 2 回目の push は、制御用の HTTP(/control/...)で操る。
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // 使い捨ての DB を作る管理用の接続に使う

	"github.com/launchs-org/paas-v3/githubfake"
	"github.com/launchs-org/paas-v3/migration"
	appwire "github.com/launchs-org/paas-v3/src/app"
	"github.com/launchs-org/paas-v3/src/base/database"
	"github.com/launchs-org/paas-v3/src/config"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
)

// 本物の runtime が取得できる公開イメージ(ビルドの代わり)。1 つ目と 2 つ目で、版が違う。
const (
	firstImage  = "nginxinc/nginx-unprivileged:1.27-alpine"
	secondImage = "nginxinc/nginx-unprivileged:1.26-alpine"
	// repository は、偽の GitHub に置くリポジトリ。
	repository = "e2e-owner/site"
)

// main は、起動して、止められるまで動かす。
func main() {
	if runError := run(); runError != nil {
		slog.Error("終了します", "error", runError.Error())
		os.Exit(1)
	}
}

// settingOr は、環境変数を返す(無ければ既定の値)。
func settingOr(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// run は、DB、偽の GitHub、backend を組み立てて、待ち受ける。
func run() error {
	adminURL, runtimeKey := os.Getenv("E2E_DATABASE_URL"), os.Getenv("E2E_RUNTIME_API_KEY")
	if adminURL == "" || runtimeKey == "" {
		return fmt.Errorf("E2E_DATABASE_URL と E2E_RUNTIME_API_KEY が要ります")
	}
	backendAddress, controlAddress := settingOr("STACK_BACKEND_ADDRESS", "127.0.0.1:18195"), settingOr("STACK_CONTROL_ADDRESS", "127.0.0.1:18196")
	frontOrigin := settingOr("STACK_FRONT_ORIGIN", "http://127.0.0.1:13001")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	testURL, dropDatabase, databaseError := createDatabase(ctx, adminURL)
	if databaseError != nil {
		return databaseError
	}
	defer dropDatabase()
	clock := func() time.Time { return time.Now().UTC() }
	connection, connectError := database.Open(testURL, clock)
	if connectError != nil {
		return connectError
	}
	if upError := migration.Up(ctx, connection); upError != nil {
		return upError
	}

	fake := newFake()
	defer fake.Close()
	webAddress := settingOr("STACK_WEB_ADDRESS", "127.0.0.1:18197")
	var deny atomic.Bool
	web := http.NewServeMux()
	web.Handle("/login/oauth/authorize", authorizeHandler(fake, frontOrigin, &deny))
	web.Handle("/", fake.Server.Config.Handler)

	settings, configError := loadSettings(testURL, runtimeKey, frontOrigin, webAddress, fake)
	if configError != nil {
		return configError
	}
	var second atomic.Bool
	settings.GitHub.ImageRef = func(string, string) string {
		if second.Load() {
			return secondImage
		}
		return firstImage
	}
	app, wireError := appwire.Wire(ctx, settings, connection, clock)
	if wireError != nil {
		return wireError
	}
	closeLoops, loopsError := startLoops(ctx, app, testURL)
	if loopsError != nil {
		return loopsError
	}
	defer closeLoops()
	servers := []*http.Server{
		{Addr: backendAddress, Handler: app.Handler, ReadHeaderTimeout: 10 * time.Second},
		{Addr: controlAddress, Handler: controlHandler(fake, &second, &deny), ReadHeaderTimeout: 10 * time.Second},
		{Addr: webAddress, Handler: web, ReadHeaderTimeout: 10 * time.Second},
	}
	slog.InfoContext(ctx, "GitHub の画面確認用の backend を起動しました", "backend", backendAddress, "control", controlAddress, "origin", frontOrigin)
	listen(ctx, servers)
	return nil
}

// authorizeHandler は、ブラウザが開く「許可の画面」の代わり。許可を押したことにして、認可コードをつけて戻す(deny が真なら、拒否したことにする)。
// 戻り先は、この画面の origin の中だけに限る。
func authorizeHandler(fake *githubfake.Fake, frontOrigin string, deny *atomic.Bool) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		redirect, parseError := url.Parse(request.URL.Query().Get("redirect_uri"))
		if parseError != nil || !strings.HasPrefix(redirect.String(), frontOrigin+"/") {
			http.Error(writer, "redirect_uri が不正です", http.StatusBadRequest)
			return
		}
		query := redirect.Query()
		query.Set("state", request.URL.Query().Get("state"))
		if deny.Load() {
			query.Set("error", "access_denied")
		} else {
			query.Set("code", fake.IssueCode("e2e-owner"))
		}
		redirect.RawQuery = query.Encode()
		http.Redirect(writer, request, redirect.String(), http.StatusFound) //nolint:gosec // 戻り先は、上で、この画面の origin の中だけに限っている
	})
}

// controlHandler は、制御用の HTTP: ビルドの結果を足す、2 回目の push にする、許可を拒否する。
func controlHandler(fake *githubfake.Fake, second *atomic.Bool, deny *atomic.Bool) http.Handler {
	control := http.NewServeMux()
	control.HandleFunc("/control/build", func(writer http.ResponseWriter, request *http.Request) {
		success := request.URL.Query().Get("success") != "0"
		step := request.URL.Query().Get("step")
		if step == "" {
			step = "build"
		}
		fake.Build(repository, "main", fake.NextSHA(), success, step)
		writer.WriteHeader(http.StatusNoContent)
	})
	control.HandleFunc("/control/second", func(writer http.ResponseWriter, _ *http.Request) {
		second.Store(true)
		writer.WriteHeader(http.StatusNoContent)
	})
	control.HandleFunc("/control/deny", func(writer http.ResponseWriter, request *http.Request) {
		deny.Store(request.URL.Query().Get("on") == "1")
		writer.WriteHeader(http.StatusNoContent)
	})
	return control
}

// patrolLoop は、GitHub の見回りを 2 秒ごとに回す(待たずにすぐ回すために、見回りの時刻を今にしてから動かす)。
func patrolLoop(ctx context.Context, testDB *sql.DB, app *appwire.App) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = testDB.ExecContext(ctx, "UPDATE github_links SET next_check_at = now() - interval '1 second'")
			_ = app.GitHub.Patrol.Tick(ctx)
		}
	}
}

// createDatabase は、使い捨ての DB を作って、その接続先と、消す関数を返す。
func createDatabase(ctx context.Context, adminURL string) (string, func(), error) {
	adminDB, openError := sql.Open("pgx", adminURL)
	if openError != nil {
		return "", nil, openError
	}
	name := fmt.Sprintf("e2e_stack_%d", time.Now().UnixNano())
	if _, createError := adminDB.ExecContext(ctx, "CREATE DATABASE "+name); createError != nil {
		_ = adminDB.Close()
		return "", nil, fmt.Errorf("DB を作れません: %w", createError)
	}
	drop := func() {
		_, _ = adminDB.ExecContext(context.WithoutCancel(ctx), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		_ = adminDB.Close()
	}
	return strings.Replace(adminURL, "/paas?", "/"+name+"?", 1), drop, nil
}

// loadSettings は、偽の GitHub につないだ backend の設定を、環境変数の代わりの値から読む。
func loadSettings(testURL string, runtimeKey string, frontOrigin string, webAddress string, fake *githubfake.Fake) (config.Config, error) {
	//nolint:gosec // 検証用の使い捨ての値
	values := map[string]string{"DATABASE_URL": testURL, "RUNTIME_URL": settingOr("E2E_RUNTIME_URL", "http://127.0.0.1:18080"), "RUNTIME_API_KEY": runtimeKey,
		"APP_DOMAIN": "localtest.me", "PUBLIC_ORIGIN": frontOrigin, "APP_URL_SCHEME": "http", "SIGNUP_MODE": "open",
		"SECRET_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		"GITHUB_CLIENT_ID":      "e2e-client-id", "GITHUB_CLIENT_SECRET": "e2e-client-secret", "GITHUB_REDIRECT_URL": frontOrigin + "/api/v1/github/callback",
		"GITHUB_WEB_BASE_URL": "http://" + webAddress, "GITHUB_API_BASE_URL": fake.URL(), "GITHUB_REGISTRY_BASE_URL": fake.URL(), "GITHUB_JWKS_URL": fake.JWKSURL(),
		"GITHUB_NOTIFY_URL": "https://paas.e2e.test", "GITHUB_INSTANCE_ID": "e2e"}
	return config.Load(func(key string) string { return values[key] })
}

// newFake は、偽の GitHub を起動して、リポジトリを 1 つ置く。
func newFake() *githubfake.Fake {
	fake := githubfake.New("e2e-client-id", "e2e-client-secret")
	fake.AddRepo(githubfake.Repo{ID: 8800, FullName: repository, DefaultBranch: "main", Logins: []string{"e2e-owner"},
		Branches: map[string]map[string]string{"main": {"Dockerfile": "FROM nginx\nEXPOSE 8080\n", "README.md": "# site\n"}, "dev": {"Dockerfile": "FROM nginx\nEXPOSE 8080\n"}}})
	return fake
}

// startLoops は、プロジェクトの見回りと、GitHub の見回りを動かす。返す関数で、見回りの DB への接続を閉じる。
func startLoops(ctx context.Context, app *appwire.App, testURL string) (func(), error) {
	limitsFor := func(callContext context.Context, userID string) (quotamodel.Limits, error) {
		limits, _, readError := app.Quotas.Read(callContext, userID)
		return limits, readError
	}
	go app.Projects.Run(ctx, 5*time.Second, limitsFor)
	testDB, testOpenError := sql.Open("pgx", testURL)
	if testOpenError != nil {
		return nil, testOpenError
	}
	go patrolLoop(ctx, testDB, app)
	return func() { _ = testDB.Close() }, nil
}

// listen は、サーバーを待ち受けさせて、止められるまで待つ。
func listen(ctx context.Context, servers []*http.Server) {
	for _, server := range servers {
		go func() { _ = server.ListenAndServe() }()
	}
	<-ctx.Done()
	for _, server := range servers {
		_ = server.Close()
	}
}
