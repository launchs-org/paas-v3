package commands

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/config"
)

// authCommands は、接続のコマンド。
func authCommands(version string) []cli.Command {
	return []cli.Command{
		{Name: "login", Args: "[URL]", Summary: "ブラウザで許可して、ログインする", Run: login, Flags: []cli.Flag{
			{Name: "token-stdin", Help: "画面で発行したトークンを、標準入力から読む"},
		}},
		{Name: "logout", Summary: "保存したトークンを消す", Run: logout},
		{Name: "whoami", Summary: "接続先と、トークンの権限を確かめる", Run: whoami},
		{Name: "version", Summary: "CLI の版", Run: func(run *cli.Run) error {
			return run.Print(map[string]any{"version": version}, func(out io.Writer) { _, _ = fmt.Fprintln(out, "launchs "+version) })
		}},
	}
}

// login は、ブラウザでの許可を待って、トークンを保存する。
func login(run *cli.Run) error {
	path, saved, loadError := loadConfig(run)
	if loadError != nil {
		return loadError
	}
	raw := saved.URL
	if fromEnv := run.Getenv("LAUNCHS_URL"); fromEnv != "" {
		raw = fromEnv
	}
	if len(run.Args) > 0 {
		raw = run.Args[0]
	}
	if raw == "" {
		return cli.Usage("接続先を指定してください: launchs login https://www.example.com")
	}
	target, urlError := config.NormalizeURL(raw)
	if urlError != nil {
		return cli.Usage("%v", urlError)
	}
	var token string
	if run.Has("token-stdin") {
		line, readError := bufio.NewReader(run.Streams.In).ReadString('\n')
		if readError != nil && line == "" {
			return cli.Usage("標準入力にトークンがありません")
		}
		token = strings.TrimSpace(line)
	} else {
		received, authorizeError := authorize(run, target)
		if authorizeError != nil {
			return authorizeError
		}
		token = received
	}
	current := &session{run: run, api: newClient(run, target, token), url: target}
	me, meError := current.get("/auth/me")
	if meError != nil {
		return meError
	}
	if target != saved.URL {
		saved.Project = ""
	}
	saved.URL, saved.Token = target, token
	if saveError := config.Write(path, saved); saveError != nil {
		return saveError
	}
	return run.Done("%s に %s としてログインしました", target, cli.Text(me["user_name"]))
}

// authorize は、認可を始めて、ブラウザで許可されるのを待つ。
func authorize(run *cli.Run, target string) (string, error) {
	current := &session{run: run, api: newClient(run, target, ""), url: target}
	host, _ := os.Hostname()
	started, startError := current.send("POST", "/cli/authorizations", map[string]any{"client_name": host})
	if startError != nil {
		return "", startError
	}
	// リンクは --json でも標準エラーに出す(人が開かないと、先に進まないため)。
	_, _ = fmt.Fprintf(run.Streams.Err, "次のリンクをブラウザで開いて、許可してください。\n\n  %s\n\n確認コード: %s\n\n許可を待っています...\n",
		cli.Text(started["verification_url"]), cli.Text(started["user_code"]))
	interval, _ := started["interval"].(float64)
	lifetime, _ := started["expires_in"].(float64)
	expired := time.After(time.Duration(lifetime) * time.Second)
	for {
		select {
		case <-run.Context.Done():
			return "", run.Context.Err()
		case <-expired:
			return "", cli.Fail(cli.ExitWait, "expired_token", "認可の期限が切れました。もう一度ログインしてください")
		case <-time.After(time.Duration(interval) * time.Second):
		}
		issued, exchangeError := current.send("POST", "/cli/authorizations/token", map[string]any{"device_code": started["device_code"]})
		if exchangeError == nil {
			token, _ := issued["token"].(string)
			return token, nil
		}
		var failure *cli.Error
		if !errors.As(exchangeError, &failure) || failure.Kind != "authorization_pending" {
			return "", exchangeError
		}
	}
}

// logout は、保存したトークンを消す(トークンの失効は、画面でする)。
func logout(run *cli.Run) error {
	path, saved, loadError := loadConfig(run)
	if loadError != nil {
		return loadError
	}
	saved.Token = ""
	if saveError := config.Write(path, saved); saveError != nil {
		return saveError
	}
	return run.Done("保存したトークンを消しました。使わなくなったトークンは、画面のアカウントで失効させてください")
}

// whoami は、接続先と、利用者と、トークンの範囲を出す。
func whoami(run *cli.Run) error {
	current, connectError := connect(run)
	if connectError != nil {
		return connectError
	}
	me, meError := current.get("/auth/me")
	if meError != nil {
		return meError
	}
	me["url"] = current.url
	return run.Print(me, func(out io.Writer) {
		_, _ = fmt.Fprintf(out, "接続先: %s\nユーザー: %s\n", current.url, cli.Text(me["user_name"]))
		token, _ := me["token"].(map[string]any)
		expires := cli.Text(token["expires_at"])
		if expires == "" {
			expires = "無期限"
		}
		projects := cli.Text(token["project_ids"])
		if projects == "" {
			projects = "すべて"
		}
		_, _ = fmt.Fprintf(out, "トークン: %s\n権限: %s\n対象のプロジェクト: %s\n期限: %s\n", cli.Text(token["name"]), cli.Text(token["scope"]), projects, expires)
	})
}
