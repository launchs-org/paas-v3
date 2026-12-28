package commands

import (
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// routeColumns は、ルートの一覧の列。
func routeColumns() []cli.Column {
	return []cli.Column{
		cli.Field("名前", "name"), cli.Field("URL", "url"), cli.Field("追加の URL", "alias_url"),
		{Title: "パス", Value: func(row map[string]any) string {
			paths, _ := row["paths"].([]any)
			parts := []string{}
			for _, item := range paths {
				path, _ := item.(map[string]any)
				parts = append(parts, fmt.Sprintf("%s → %s:%s", cli.Text(path["path"]), cli.Text(path["workload_name"]), cli.Text(path["port"])))
			}
			return strings.Join(parts, ", ")
		}},
	}
}

// showRoute は、ルート 1 つを出す。
func showRoute(current *session, view map[string]any) error {
	return current.run.Table(view, []any{view}, routeColumns())
}

// target は、ワークロードの名前と --port から、届け先を作る。--port が無ければ、最初の HTTP のポート。
func target(current *session, base string, workload string) (string, string, error) {
	found, findError := current.find(base+"/workloads", "ワークロード", workload)
	if findError != nil {
		return "", "", findError
	}
	port := current.run.String("port")
	ports, _ := found["ports"].([]any)
	for _, item := range ports {
		entry, _ := item.(map[string]any)
		if port != "" && (entry["name"] == port || cli.Text(entry["port"]) == port) {
			return cli.Text(found["id"]), cli.Text(entry["name"]), nil
		}
		if port == "" && entry["protocol"] == "http" {
			return cli.Text(found["id"]), cli.Text(entry["name"]), nil
		}
	}
	return "", "", cli.Fail(cli.ExitInvalid, "no_port", "公開できる HTTP のポートがありません。ポートを足すか、--port で指定してください")
}

// routePortFlag は、届け先のポートを選ぶオプション。
func routePortFlag() cli.Flag {
	return cli.Flag{Name: "port", Value: "名前か番号", Help: "届け先のポート(省くと最初の HTTP)"}
}

// onRoute は、引数のルートに対する操作を組み立てる。
func onRoute(action func(current *session, base string, path string) error) func(run *cli.Run) error {
	return scoped(func(current *session, base string) error {
		return action(current, base, base+"/routes/"+escape(current.run.Args[0]))
	})
}

// pathID は、パス(/ など)か ID から、そのルートのパスの ID を返す。
func pathID(current *session, path string, ref string) (string, error) {
	view, getError := current.get(path)
	if getError != nil {
		return "", getError
	}
	paths, _ := view["paths"].([]any)
	for _, item := range paths {
		entry, _ := item.(map[string]any)
		if entry["id"] == ref || entry["path"] == ref {
			return escape(cli.Text(entry["id"])), nil
		}
	}
	return "", cli.Fail(cli.ExitNotFound, "not_found", "パスが見つかりません: %s", ref)
}

// pathCommands は、ルートのパスのコマンド。
func pathCommands() []cli.Command {
	return []cli.Command{
		{Name: "routes add-path", Args: "<ルート> <パス> <ワークロード>", Summary: "パスを足す", Mutates: true, Flags: withFlags(routePortFlag()),
			Run: onRoute(func(current *session, base string, path string) error {
				workloadID, port, targetError := target(current, base, current.run.Args[2])
				if targetError != nil {
					return targetError
				}
				view, addError := current.send("POST", path+"/paths", map[string]any{"path": current.run.Args[1], "workload_id": workloadID, "port": port})
				if addError != nil {
					return addError
				}
				return current.run.Print(view, func(out io.Writer) { _, _ = fmt.Fprintln(out, "パスを足しました") })
			})},
		{Name: "routes rm-path", Args: "<ルート> <パス>", Summary: "パスを消す", Destructive: true, Mutates: true, Flags: withFlags(),
			Run: onRoute(func(current *session, _ string, path string) error {
				identifier, findError := pathID(current, path, current.run.Args[1])
				if findError != nil {
					return findError
				}
				if _, removeError := current.send("DELETE", path+"/paths/"+identifier, nil); removeError != nil {
					return removeError
				}
				return current.run.Done("削除を受け付けました")
			})},
		{Name: "routes rm", Args: "<ルート>", Summary: "公開 URL を削除する", Destructive: true, Mutates: true, Flags: withFlags(),
			Run: onRoute(func(current *session, _ string, path string) error {
				if _, removeError := current.send("DELETE", path, nil); removeError != nil {
					return removeError
				}
				return current.run.Done("削除を受け付けました")
			})},
	}
}

// routeCommands は、ルートのコマンド。
func routeCommands() []cli.Command {
	return append(pathCommands(), []cli.Command{
		{Name: "routes ls", Summary: "公開 URL の一覧", Flags: withFlags(), Run: scoped(func(current *session, base string) error {
			list, listError := current.items(base + "/routes")
			if listError != nil {
				return listError
			}
			return current.run.Table(list, list, routeColumns())
		})},
		{Name: "routes get", Args: "<ルート>", Summary: "公開 URL の詳細", Flags: withFlags(), Run: onRoute(func(current *session, _ string, path string) error {
			view, getError := current.get(path)
			if getError != nil {
				return getError
			}
			return showRoute(current, view)
		})},
		{Name: "routes create", Args: "<ルート> <ワークロード> [パス]", Summary: "公開 URL を作る", Mutates: true, Flags: withFlags(routePortFlag()),
			Run: scoped(func(current *session, base string) error {
				workloadID, port, targetError := target(current, base, current.run.Args[1])
				if targetError != nil {
					return targetError
				}
				path := "/"
				if len(current.run.Args) > 2 {
					path = current.run.Args[2]
				}
				view, createError := current.send("POST", base+"/routes", map[string]any{"name": current.run.Args[0], "path": path, "workload_id": workloadID, "port": port})
				if createError != nil {
					return createError
				}
				return showRoute(current, view)
			})},
		{Name: "routes alias", Args: "<ルート> [名前]", Summary: "好きな名前の URL を足す(名前を省くと外す)", Mutates: true, Flags: withFlags(),
			Run: onRoute(func(current *session, _ string, path string) error {
				method, body := "DELETE", any(nil)
				if len(current.run.Args) > 1 {
					method, body = "PUT", map[string]any{"alias": current.run.Args[1]}
				}
				view, aliasError := current.send(method, path+"/alias", body)
				if aliasError != nil {
					return aliasError
				}
				return current.run.Print(view, func(out io.Writer) {
					_, _ = fmt.Fprintln(out, "反映を受け付けました "+cli.Text(view["alias_url"]))
				})
			})},
		accessLogs(),
		{Name: "publish", Args: "<ワークロード> [ルート]", Summary: "ワークロードをインターネットに公開する", Mutates: true,
			Flags: withFlags(cli.Flag{Name: "port", Value: "番号", Help: "公開する HTTP のポート(無ければ足す)"}),
			Run:   scoped(publish)},
	}...)
}

// publish は、ポートが無ければ足してから、ワークロード向けのルートを作る。
func publish(current *session, base string) error {
	found, findError := current.find(base+"/workloads", "ワークロード", current.run.Args[0])
	if findError != nil {
		return findError
	}
	workloadID, name := cli.Text(found["id"]), cli.Text(found["name"])
	port, numberError := current.run.Int("port", 0)
	if numberError != nil {
		return numberError
	}
	ports, _ := found["ports"].([]any)
	portName := ""
	for _, item := range ports {
		entry, _ := item.(map[string]any)
		if entry["protocol"] == "http" && portName == "" && (port == 0 || cli.Text(entry["port"]) == cli.Text(float64(port))) {
			portName = cli.Text(entry["name"])
		}
	}
	if portName == "" {
		if port == 0 {
			return cli.Usage("HTTP のポートがありません。--port <番号> で、アプリが待っている番号を指定してください")
		}
		portName = fmt.Sprintf("http-%d", port)
		if _, addError := current.send("POST", base+"/services", map[string]any{"workload_id": workloadID, "name": portName, "port": port, "protocol": "http"}); addError != nil {
			return addError
		}
	}
	routeName := name
	if len(current.run.Args) > 1 {
		routeName = current.run.Args[1]
	}
	view, createError := current.send("POST", base+"/routes", map[string]any{"name": routeName, "path": "/", "workload_id": workloadID, "port": portName})
	if createError != nil {
		return createError
	}
	return showRoute(current, view)
}

// accessLogs は、アクセスログのコマンド。
func accessLogs() cli.Command {
	return cli.Command{Name: "routes access-logs", Args: "<ルート>", Summary: "アクセスログ", Flags: withFlags(
		cli.Flag{Name: "range", Value: "期間", Help: "1h、6h、24h、7d(既定 24h)"},
		cli.Flag{Name: "status", Value: "404|4xx", Help: "状態で絞る"},
		cli.Flag{Name: "path", Value: "/api", Help: "パスの先頭で絞る"},
		cli.Flag{Name: "limit", Value: "件", Help: "新しい方から何件か(既定 100)"}),
		Run: onRoute(func(current *session, _ string, path string) error {
			query := url.Values{"range": {"24h"}, "limit": {"100"}}
			for _, name := range []string{"range", "status", "path", "limit"} {
				if value := current.run.String(name); value != "" {
					query.Set(name, value)
				}
			}
			view, getError := current.get(path + "/access-logs?" + query.Encode())
			if getError != nil {
				return getError
			}
			list, _ := view["items"].([]any)
			return current.run.Table(view, list, []cli.Column{cli.Field("時刻", "time"), cli.Field("方法", "method"), cli.Field("パス", "path"), cli.Field("状態", "status"), cli.Field("ms", "duration_ms")})
		})}
}
