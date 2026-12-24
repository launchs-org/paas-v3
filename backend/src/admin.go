package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	appwire "github.com/launchs-org/paas-v3/src/app"
	"github.com/launchs-org/paas-v3/src/base/database"
)

// runAdmin は、管理者の操作(admin create <名前>、admin invite)を行う。パスワードは、引数に書くと履歴に残るので、標準入力か環境変数 ADMIN_PASSWORD で渡す。
func runAdmin(ctx context.Context, clock func() time.Time, arguments []string) error {
	if len(arguments) == 0 {
		return fmt.Errorf("使い方: admin create <名前> / invite / ban <名前> / unban <名前> / reset-password <名前>")
	}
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
	return dispatchAdmin(ctx, app, arguments)
}

// dispatchAdmin は、操作の名前に合う処理を呼ぶ。
func dispatchAdmin(ctx context.Context, app *appwire.App, arguments []string) error {
	switch arguments[0] {
	case "create":
		return adminCreate(ctx, app, arguments)
	case "invite":
		return adminInvite(ctx, app)
	case "ban", "unban":
		if len(arguments) < 2 {
			return fmt.Errorf("使い方: admin %s <名前>", arguments[0])
		}
		return app.Auth.Ban(ctx, arguments[1], arguments[0] == "unban")
	case "reset-password":
		if len(arguments) < 2 {
			return fmt.Errorf("使い方: admin reset-password <名前>")
		}
		temporary, resetError := app.Auth.ResetPassword(ctx, arguments[1])
		if resetError != nil {
			return resetError
		}
		_, printError := fmt.Fprintf(os.Stdout, "一時のパスワード(次のログインの後、変更するまで他の操作ができません): %s\n", temporary)
		return printError
	default:
		return fmt.Errorf("知らない操作です: %s", arguments[0])
	}
}

// adminCreate は、管理者を作る。パスワードは環境変数か標準入力から読む。
func adminCreate(ctx context.Context, app *appwire.App, arguments []string) error {
	if len(arguments) < 2 {
		return fmt.Errorf("使い方: admin create <名前>(パスワードは標準入力)")
	}
	password := os.Getenv("ADMIN_PASSWORD")
	if password == "" {
		line, readError := bufio.NewReader(os.Stdin).ReadString('\n')
		if readError != nil && line == "" {
			return fmt.Errorf("パスワードを標準入力から読めません: %w", readError)
		}
		password = strings.TrimRight(line, "\r\n")
	}
	user, createError := app.Auth.CreateAdmin(ctx, arguments[1], password)
	if createError != nil {
		return createError
	}
	_, printError := fmt.Fprintf(os.Stdout, "管理者を作りました: %s\n", user.UserName)
	return printError
}

// adminInvite は、招待コードを 1 つ作って表示する。
func adminInvite(ctx context.Context, app *appwire.App) error {
	code, expiresAt, inviteError := app.Auth.Invite(ctx, "")
	if inviteError != nil {
		return inviteError
	}
	_, printError := fmt.Fprintf(os.Stdout, "招待コード(1 回だけ使えます。%s まで): %s\n", expiresAt.Format(time.RFC3339), code)
	return printError
}
