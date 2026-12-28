package commands

import (
	"fmt"
	"io"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// templateCommands は、テンプレートのコマンド。
func templateCommands() []cli.Command {
	return []cli.Command{
		{Name: "templates ls", Summary: "テンプレートの一覧", Run: connected(func(current *session) error {
			list, listError := current.items("/templates")
			if listError != nil {
				return listError
			}
			return current.run.Table(list, list, []cli.Column{cli.Field("ID", "id"), cli.Field("名前", "name"), cli.Field("版", "version")})
		})},
		{Name: "templates get", Args: "<テンプレート ID>", Summary: "テンプレートの詳細と、入力する値", Run: connected(func(current *session) error {
			view, getError := current.get("/templates/" + escape(current.run.Args[0]))
			if getError != nil {
				return getError
			}
			return current.run.Object(view, "id", "name", "version", "variables", "workloads", "volumes", "notes")
		})},
		applyTemplate(),
		{Name: "templates status", Args: "<適用の ID>", Summary: "テンプレートの作成の状況", Flags: withFlags(), Run: scoped(func(current *session, base string) error {
			view, getError := current.get(base + "/template-applies/" + escape(current.run.Args[0]))
			if getError != nil {
				return getError
			}
			return current.run.Object(view, "id", "template_id", "name", "status", "done", "total", "error", "steps")
		})},
	}
}

// miscCommands は、ほかのコマンド。
func miscCommands() []cli.Command {
	return []cli.Command{
		{Name: "quota", Summary: "上限と使用量", Run: connected(func(current *session) error {
			view, getError := current.get("/quota")
			if getError != nil {
				return getError
			}
			return current.run.Print(view, func(out io.Writer) {
				limits, _ := view["limits"].(map[string]any)
				usage, _ := view["usage"].(map[string]any)
				// 順番を決めて出す。使用量の無いもの(1 つあたりの上限)は、上限だけを出す。
				for _, item := range [][2]string{{"projects", "プロジェクト"}, {"workloads", "ワークロード"}, {"volumes", "ボリューム"},
					{"volume_total_mb", "ボリュームの合計 MB"}, {"cpu_millis", "CPU の合計(1000 = 1 コア)"}, {"memory_mb", "メモリの合計 MB"}} {
					_, _ = fmt.Fprintf(out, "%s: %s / %s\n", item[1], cli.Text(usage[item[0]]), cli.Text(limits[item[0]]))
				}
				_, _ = fmt.Fprintf(out, "ボリューム 1 つの上限 MB: %s\n", cli.Text(limits["volume_mb"]))
			})
		})},
		{Name: "api", Args: "<METHOD> <パス>", Summary: "任意の API を呼ぶ(パスの /api/v1 は省く)", Mutates: true, Flags: []cli.Flag{dataFlag()},
			Run: connected(func(current *session) error {
				method := strings.ToUpper(current.run.Args[0])
				path := "/" + strings.TrimPrefix(strings.TrimPrefix(current.run.Args[1], "/"), "api/v1/")
				// DELETE は、専用のコマンドと同じく、--yes が要る。
				if method == "DELETE" && !current.run.Has("yes") {
					return &cli.Error{Kind: "confirmation_required", Message: "削除します。実行するなら --yes を付けてください", Code: cli.ExitUsage}
				}
				var body any
				if current.run.Has("data") {
					data, dataError := readData(current.run)
					if dataError != nil {
						return dataError
					}
					body = data
				}
				view, callError := current.api.Call(current.run.Context, method, path, body)
				if callError != nil {
					return callError
				}
				current.run.JSON = true
				return current.run.Print(view, nil)
			})},
		{Name: "help", Args: "[コマンド...]", Summary: "使い方", Run: func(run *cli.Run) error {
			cli.Help(run.Streams.Out, run.Commands, strings.Join(run.Args, " "))
			return nil
		}},
		{Name: "commands", Summary: "全部のコマンドを、機械が読める形で出す", Run: func(run *cli.Run) error {
			list := []map[string]any{}
			for _, command := range run.Commands {
				list = append(list, map[string]any{"name": command.Name, "args": command.Args, "summary": command.Summary,
					"flags": append(append([]cli.Flag{}, command.Flags...), cli.CommonFlags()...), "destructive": command.Destructive, "mutates": command.Mutates})
			}
			run.JSON = true
			return run.Print(map[string]any{"commands": list, "exit_codes": map[string]string{"0": "成功", "1": "その他の失敗", "2": "使い方の間違い",
				"3": "認証・権限", "4": "対象が無い", "5": "状態に合わない", "6": "つながらない", "7": "待っていた操作の失敗・時間切れ", "8": "入力が不正"}}, nil)
		}},
	}
}

// applyTemplate は、テンプレートから作るコマンド。
func applyTemplate() cli.Command {
	return cli.Command{Name: "templates apply", Args: "<テンプレート ID> [名前]", Summary: "テンプレートから作る", Mutates: true,
		Flags: withFlags(append([]cli.Flag{{Name: "set", Value: "名前=値", Help: "入力する値", Repeat: true}}, waitFlags()...)...),
		Run: scoped(func(current *session, base string) error {
			values := map[string]string{}
			for _, spec := range current.run.Strings("set") {
				name, value, found := strings.Cut(spec, "=")
				if !found {
					return cli.Usage("--set は 名前=値 の形にしてください")
				}
				values[name] = value
			}
			body := map[string]any{"template_id": current.run.Args[0], "values": values}
			if len(current.run.Args) > 1 {
				body["name"] = current.run.Args[1]
			}
			view, applyError := current.send("POST", base+"/template-applies", body)
			if applyError != nil {
				return applyError
			}
			if current.run.Has("wait") {
				path := base + "/template-applies/" + escape(cli.Text(view["id"]))
				finished, waitError := waitFor(current, "作成", func() (map[string]any, bool, error) {
					state, getError := current.get(path)
					if getError != nil {
						return nil, false, getError
					}
					if state["status"] == "failed" {
						return state, false, cli.Fail(cli.ExitWait, "wait_failed", "作成に失敗しました: %s", cli.Text(state["error"]))
					}
					return state, state["status"] == "succeeded", nil
				})
				if waitError != nil {
					return waitError
				}
				view = finished
			}
			return current.run.Object(view, "id", "template_id", "name", "status", "done", "total", "error")
		})}
}
