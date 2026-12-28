package commands

import (
	"net/url"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// pipelineCommands は、パイプラインのコマンド。
func pipelineCommands() []cli.Command {
	res := resource{name: "pipelines", kind: "パイプライン", path: "/pipelines",
		columns: []cli.Column{cli.Field("名前", "name"), cli.Field("最新の実行", "last_run"), cli.Field("ID", "id")},
		keys:    []string{"id", "name", "timeout_seconds", "workspace", "steps", "last_run"}}
	res.columns[1] = cli.Column{Title: "最新の実行", Value: func(row map[string]any) string {
		last, _ := row["last_run"].(map[string]any)
		return cli.Text(last["state"])
	}}
	return []cli.Command{
		res.list(), res.show(), res.remove(), startRun(res), runHistory(res), cancelRun(res),
		{Name: "pipelines create", Args: "<名前>", Summary: "パイプラインを作る(step は --data)", Mutates: true, Flags: withFlags(dataFlag()),
			Run: scoped(func(current *session, base string) error {
				body, dataError := readData(current.run)
				if dataError != nil {
					return dataError
				}
				body["name"] = current.run.Args[0]
				view, createError := current.send("POST", base+"/pipelines", body)
				if createError != nil {
					return createError
				}
				return current.run.Object(view, res.keys...)
			})},
		{Name: "pipelines logs", Args: "<パイプライン> <step> [実行 ID]", Summary: "step のログ(省くと最新の実行)", Flags: withFlags(), Run: res.on(func(current *session, _ string, path string) error {
			runID, findError := latestRun(current, path+"/runs", 2)
			if findError != nil {
				return findError
			}
			view, getError := current.get(path + "/runs/" + runID + "/steps/" + escape(current.run.Args[1]) + "/logs")
			if getError != nil {
				return getError
			}
			return printLines(current, view)
		})},
	}
}

// buildCommands は、リポジトリからのビルドのコマンド。
func buildCommands() []cli.Command {
	res := resource{name: "builds", kind: "ビルド", path: "/builds",
		columns: []cli.Column{cli.Field("名前", "name"), cli.Field("リポジトリ", "repository"), cli.Field("ブランチ", "branch"), cli.Field("ID", "id")}}
	return []cli.Command{
		res.list(), res.remove(),
		{Name: "builds create", Args: "<名前> <GitHub の URL>", Summary: "公開のリポジトリを登録して、ビルドする", Mutates: true,
			Flags: withFlags(append([]cli.Flag{{Name: "branch", Value: "名前", Help: "ブランチ(既定 main)"}, {Name: "method", Value: "dockerfile|railpack", Help: "組み立て方"},
				{Name: "dockerfile", Value: "パス", Help: "Dockerfile の場所"}, {Name: "context", Value: "パス", Help: "ビルドの場所"},
				{Name: "port", Value: "番号", Help: "開くポート", Repeat: true}, {Name: "publish", Help: "できたら公開する"}}, waitFlags()...)...),
			Run: scoped(func(current *session, base string) error {
				ports, portError := parsePorts(current.run.Strings("port"))
				if portError != nil {
					return portError
				}
				body := map[string]any{"name": current.run.Args[0], "url": strings.TrimSuffix(current.run.Args[1], "/"), "branch": "main", "ports": ports, "publish": current.run.Has("publish")}
				for _, name := range []string{"branch", "method", "dockerfile", "context"} {
					if current.run.Has(name) {
						body[name] = current.run.String(name)
					}
				}
				view, createError := current.send("POST", base+"/builds", body)
				if createError != nil {
					return createError
				}
				build, _ := view["build"].(map[string]any)
				first, _ := view["run"].(map[string]any)
				// 登録と同じ ID のパイプラインが、ビルドを実行する。
				runs := base + "/pipelines/" + url.PathEscape(cli.Text(build["id"])) + "/runs"
				if current.run.Has("wait") {
					if _, waitError := waitRun(current, runs+"/"+escape(cli.Text(first["id"]))); waitError != nil {
						return waitError
					}
				}
				return current.run.Print(view, printDone("登録しました: "+cli.Text(build["name"])+"(状況は launchs pipelines logs)"))
			})},
	}
}
