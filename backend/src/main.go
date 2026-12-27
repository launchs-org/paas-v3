// launchs PaaS の backend。サブコマンド: (なし)= API サーバー、migrate = マイグレーション、admin create/invite = 管理者の操作、healthcheck。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/launchs-org/paas-v3/migration"
	appwire "github.com/launchs-org/paas-v3/src/app"
	"github.com/launchs-org/paas-v3/src/base/database"
	"github.com/launchs-org/paas-v3/src/config"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
)

// patrolInterval は、作りかけと消しかけのプロジェクトの見回りの間隔。
const patrolInterval = 10 * time.Second

// jobPatrolInterval は、ジョブの予定と実行の見回りの間隔(短いジョブの結果を、早く記録するため)。
const jobPatrolInterval = 5 * time.Second

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if runError := run(command, os.Args[1:]); runError != nil {
		slog.Error("終了します", "error", runError.Error())
		os.Exit(1)
	}
}

// run は、サブコマンドを動かす。
func run(command string, arguments []string) error {
	clock := func() time.Time { return time.Now().UTC() }
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	switch command {
	case "healthcheck":
		return healthcheck(ctx)
	case "migrate":
		return runMigrate(ctx, clock)
	case "admin":
		return runAdmin(ctx, clock, arguments[1:])
	case "":
		return serve(ctx, clock)
	default:
		return fmt.Errorf("知らないサブコマンドです: %s", command)
	}
}

// load は、環境変数から設定を読む。
func load() (config.Config, error) {
	return config.Load(os.Getenv)
}

// runMigrate は、マイグレーションを適用する。
func runMigrate(ctx context.Context, clock func() time.Time) error {
	settings, loadError := load()
	if loadError != nil {
		return loadError
	}
	connection, openError := database.Open(settings.DatabaseURL, clock)
	if openError != nil {
		return openError
	}
	if upError := migration.Up(ctx, connection); upError != nil {
		return upError
	}
	slog.InfoContext(ctx, "マイグレーションを適用しました")
	return nil
}

// serve は、API サーバーと見回りを動かす。
func serve(ctx context.Context, clock func() time.Time) error {
	settings, loadError := load()
	if loadError != nil {
		return loadError
	}
	connection, openError := database.Open(settings.DatabaseURL, clock)
	if openError != nil {
		return openError
	}
	app, wireError := appwire.Wire(ctx, settings, connection, clock)
	if wireError != nil {
		return wireError
	}
	limitsFor := func(ctx context.Context, userID string) (quotamodel.Limits, error) {
		limits, _, readError := app.Quotas.Read(ctx, userID)
		return limits, readError
	}
	go app.Projects.Run(ctx, patrolInterval, limitsFor)
	go app.Jobs.Run(ctx, jobPatrolInterval)
	go app.Pipelines.Run(ctx, jobPatrolInterval)
	go app.Builds.Run(ctx, jobPatrolInterval)
	go app.Specs.Run(ctx)
	if app.Images != nil {
		go app.Images.Run(ctx)
	}
	go runCleanup(ctx, app)
	go app.GitHub.Patrol.Run(ctx)
	go runApplyPatrol(ctx, app)
	httpServer := &http.Server{Addr: settings.ListenAddress, Handler: app.Handler, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownContext) // 止めるときの失敗は、打つ手が無い
	}()
	slog.InfoContext(ctx, "API サーバーを起動します", "address", settings.ListenAddress)
	if serveError := httpServer.ListenAndServe(); serveError != nil && !errors.Is(serveError, http.ErrServerClosed) {
		return serveError
	}
	return nil
}

// runCleanup は、期限切れのセッションなどを、1 時間ごとに消す。
func runCleanup(ctx context.Context, app *appwire.App) {
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if cleanError := app.Auth.Cleanup(ctx); cleanError != nil {
				slog.WarnContext(ctx, "期限切れの片付けに失敗しました", "error", cleanError.Error())
			}
			timer.Reset(time.Hour)
		}
	}
}

// healthcheck は、自分の /healthz を呼ぶ(distroless にはシェルが無いので、Docker の HEALTHCHECK が使う)。
func healthcheck(ctx context.Context) error {
	request, requestError := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/healthz", nil)
	if requestError != nil {
		return requestError
	}
	response, getError := http.DefaultClient.Do(request)
	if getError != nil {
		return getError
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz が %d を返しました", response.StatusCode)
	}
	return nil
}

// applyStaleAfter は、適用の記録が、これだけ更新されなければ、止まったものとみなす時間。
const applyStaleAfter = 3 * time.Minute

// runApplyPatrol は、起動のときと、その後 10 秒ごとに、止まった適用の記録を見つけて、中断として終わらせる。
func runApplyPatrol(ctx context.Context, app *appwire.App) {
	ticker := time.NewTicker(patrolInterval)
	defer ticker.Stop()
	for {
		if failed, failError := app.Applies.FailStale(ctx, applyStaleAfter); failError != nil {
			slog.WarnContext(ctx, "止まった適用を終わらせられませんでした", "error", failError.Error())
		} else if failed > 0 {
			slog.InfoContext(ctx, "止まった適用を中断として終わらせました", "count", failed)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
