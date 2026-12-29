package commands

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/dotenv"
)

// workloadColumns は、ワークロードの一覧の列。
func workloadColumns() []cli.Column {
	return []cli.Column{
		cli.Field("名前", "name"), cli.Field("状態", "status"), cli.Field("台数", "count"), cli.Field("準備完了", "ready_count"), cli.Field("イメージ", "image"),
	}
}

// workloadKeys は、詳細に出す項目。
func workloadKeys() []string {
	return []string{"id", "name", "status", "image", "count", "ready_count", "cpu", "memory_mb", "ports", "mounts", "command", "args",
		"env_names", "file_paths", "urls", "internal_address", "spec_version", "reflected", "problems"}
}

// onWorkload は、引数のワークロードに対する操作を組み立てる。
func onWorkload(action func(current *session, base string, path string) error) func(run *cli.Run) error {
	return scoped(func(current *session, base string) error {
		identifier, findError := current.id(base+"/workloads", "ワークロード", current.run.Args[0])
		if findError != nil {
			return findError
		}
		return action(current, base, base+"/workloads/"+identifier)
	})
}

// changed は、変えた後のワークロードを出す。--wait があれば、反映を待つ。
func changed(current *session, path string, view map[string]any) error {
	if current.run.Has("wait") {
		ready, waitError := waitWorkload(current, path)
		if waitError != nil {
			return waitError
		}
		view = ready
	}
	return current.run.Object(view, "id", "name", "status", "image", "count", "ready_count", "urls")
}

// action は、ワークロードの操作の定義。
type action struct {
	name, args, summary, method, suffix string
	// body は、送る内容を作る(nil なら送らない)。
	body func(run *cli.Run) (any, error)
	// flags は、--wait などのほかに受け付ける指定。
	flags []cli.Flag
}

// act は、ワークロードの操作(stop、restart など)のコマンドを作る。
func act(spec action) cli.Command {
	method, suffix, body := spec.method, spec.suffix, spec.body
	return cli.Command{Name: spec.name, Args: spec.args, Summary: spec.summary, Mutates: true, Flags: withFlags(append(spec.flags, waitFlags()...)...),
		Run: onWorkload(func(current *session, _ string, path string) error {
			var payload any
			if body != nil {
				built, buildError := body(current.run)
				if buildError != nil {
					return buildError
				}
				payload = built
			}
			view, sendError := current.send(method, path+suffix, payload)
			if sendError != nil {
				return sendError
			}
			if view["id"] == nil {
				got, getError := current.get(path)
				if getError != nil {
					return getError
				}
				view = got
			}
			return changed(current, path, view)
		})}
}

// parseCount は、台数の引数を読む。
func parseCount(text string) (int, error) {
	count, parseError := strconv.Atoi(text)
	if parseError != nil || count < 0 {
		return 0, cli.Usage("台数は 0 以上の数にしてください")
	}
	return count, nil
}

// parsePorts は、「番号」か「番号/protocol」か「名前:番号/protocol」を読む。
func parsePorts(specs []string) ([]map[string]any, error) {
	ports := []map[string]any{}
	for _, spec := range specs {
		rest, protocol, found := strings.Cut(spec, "/")
		if !found {
			protocol = "http"
		}
		name, number, named := strings.Cut(rest, ":")
		if !named {
			number, name = rest, ""
		}
		port, parseError := strconv.Atoi(number)
		if parseError != nil {
			return nil, cli.Usage("--port は 8080、8080/tcp、api:8080/http のように指定してください: %s", spec)
		}
		if name == "" {
			name = protocol
			if len(ports) > 0 {
				name = fmt.Sprintf("%s-%d", protocol, port)
			}
		}
		ports = append(ports, map[string]any{"name": name, "port": port, "protocol": protocol})
	}
	return ports, nil
}

// readEnv は、NAME=値 の引数と、--file の .env を読む。
func readEnv(run *cli.Run, pairs []string) ([]dotenv.Entry, error) {
	text := strings.Join(pairs, "\n")
	for _, path := range run.Strings("file") {
		data, readError := os.ReadFile(path) //nolint:gosec // 利用者が指定したファイル
		if readError != nil {
			return nil, cli.Usage("ファイルを読めません: %s", path)
		}
		// 引数の指定が、ファイルより後になるようにする(同じ名前は、引数が勝つ)。
		text = string(data) + "\n" + text
	}
	entries, parseError := dotenv.Parse(text)
	if parseError != nil {
		return nil, cli.Usage("%v", parseError)
	}
	return entries, nil
}

// sizeFlags は、大きさの指定。
func sizeFlags() []cli.Flag {
	return []cli.Flag{{Name: "size", Value: "small|medium|large", Help: "大きさ(既定 small)"}}
}

// sizeOf は、--size の名前を、CPU(コア)とメモリ(MB)にする。省くと small。
func sizeOf(run *cli.Run) (float64, int, error) {
	switch name := run.String("size"); name {
	case "", "small":
		return 0.25, 256, nil
	case "medium":
		return 0.5, 512, nil
	case "large":
		return 1, 1024, nil
	default:
		return 0, 0, cli.Usage("--size は small、medium、large のどれかです: %s", name)
	}
}

// workloadCommands は、ワークロードのコマンド。
func workloadCommands() []cli.Command {
	return append(workloadActions(), []cli.Command{
		{Name: "workloads ls", Summary: "ワークロードの一覧", Flags: withFlags(), Run: scoped(func(current *session, base string) error {
			list, listError := current.items(base + "/workloads")
			if listError != nil {
				return listError
			}
			return current.run.Table(list, list, workloadColumns())
		})},
		{Name: "workloads get", Args: "<ワークロード>", Summary: "ワークロードの詳細", Flags: withFlags(), Run: onWorkload(func(current *session, _ string, path string) error {
			view, getError := current.get(path)
			if getError != nil {
				return getError
			}
			return current.run.Object(view, workloadKeys()...)
		})},
		createCommand(),
		{Name: "workloads rm", Args: "<ワークロード>", Summary: "ワークロードを削除する", Destructive: true, Mutates: true, Flags: withFlags(),
			Run: onWorkload(func(current *session, _ string, path string) error {
				if _, removeError := current.send("DELETE", path, nil); removeError != nil {
					return removeError
				}
				return current.run.Done("削除を受け付けました")
			})},
		{Name: "workloads versions", Args: "<ワークロード>", Summary: "版の履歴", Flags: withFlags(), Run: onWorkload(listUnder("/versions"))},
		{Name: "workloads history", Args: "<ワークロード>", Summary: "状態の履歴", Flags: withFlags(), Run: onWorkload(listUnder("/history"))},
		{Name: "workloads usage", Args: "<ワークロード>", Summary: "CPU とメモリの使用量", Flags: withFlags(cli.Flag{Name: "range", Value: "期間", Help: "1h、6h、24h、7d"}),
			Run: onWorkload(func(current *session, _ string, path string) error {
				view, getError := current.get(path + "/usage?range=" + url.QueryEscape(current.run.String("range")))
				if getError != nil {
					return getError
				}
				return current.run.Object(view, "range", "points", "instances", "items")
			})},
		{Name: "workloads logs", Args: "<ワークロード>", Summary: "ログ", Flags: withFlags(
			cli.Flag{Name: "tail", Value: "行数", Help: "新しい方から何行か(既定 100)"},
			cli.Flag{Name: "since", Value: "時刻", Help: "この時刻から(RFC 3339)"},
			cli.Flag{Name: "stream", Value: "stdout|stderr", Help: "片方だけ"}),
			Run: onWorkload(workloadLogs)},
		{Name: "workloads mount", Args: "<ワークロード> <ボリューム> <パス>", Summary: "ボリュームをつなぐ", Mutates: true,
			Flags: withFlags(append([]cli.Flag{{Name: "read-only", Help: "読み取り専用"}}, waitFlags()...)...),
			Run: onWorkload(func(current *session, _ string, path string) error {
				view, mountError := current.send("PUT", path+"/mounts/"+url.PathEscape(current.run.Args[1]),
					map[string]any{"path": current.run.Args[2], "read_only": current.run.Has("read-only")})
				if mountError != nil {
					return mountError
				}
				return changed(current, path, view)
			})},
		{Name: "workloads unmount", Args: "<ワークロード> <ボリューム>", Summary: "ボリュームを外す", Mutates: true, Flags: withFlags(waitFlags()...),
			Run: onWorkload(func(current *session, _ string, path string) error {
				view, unmountError := current.send("DELETE", path+"/mounts/"+url.PathEscape(current.run.Args[1]), nil)
				if unmountError != nil {
					return unmountError
				}
				return changed(current, path, view)
			})},
	}...)
}

// workloadActions は、ワークロードの状態や大きさを変えるコマンド。
func workloadActions() []cli.Command {
	return []cli.Command{
		act(action{name: "workloads image", args: "<ワークロード> <イメージ>", summary: "イメージを変える", method: "PATCH", suffix: "", body: func(run *cli.Run) (any, error) {
			return map[string]any{"image": run.Args[1]}, nil
		}}),
		act(action{name: "workloads resize", args: "<ワークロード>", summary: "大きさ(--size)を変える", method: "PATCH", suffix: "", flags: sizeFlags(), body: func(run *cli.Run) (any, error) {
			if !run.Has("size") {
				return nil, cli.Usage("--size を指定してください(small、medium、large)")
			}
			cpu, memory, sizeError := sizeOf(run)
			return map[string]any{"cpu": cpu, "memory_mb": memory}, sizeError
		}}),
		act(action{name: "workloads scale", args: "<ワークロード> <台数>", summary: "台数を変える", method: "PUT", suffix: "/count", body: func(run *cli.Run) (any, error) {
			count, countError := parseCount(run.Args[1])
			return map[string]any{"count": count}, countError
		}}),
		act(action{name: "workloads stop", args: "<ワークロード>", summary: "止める", method: "POST", suffix: "/stop"}),
		act(action{name: "workloads start", args: "<ワークロード> [台数]", summary: "起動する", method: "POST", suffix: "/start", body: func(run *cli.Run) (any, error) {
			if len(run.Args) < 2 {
				return map[string]any{"count": 1}, nil
			}
			count, countError := parseCount(run.Args[1])
			return map[string]any{"count": count}, countError
		}}),
		act(action{name: "workloads restart", args: "<ワークロード>", summary: "入れ直す", method: "POST", suffix: "/restart"}),
		act(action{name: "workloads rollback", args: "<ワークロード> <版>", summary: "前の版に戻す", method: "POST", suffix: "/rollback", body: func(run *cli.Run) (any, error) {
			version, parseError := strconv.Atoi(run.Args[1])
			if parseError != nil {
				return nil, cli.Usage("版は数にしてください")
			}
			return map[string]any{"version": version}, nil
		}}),
	}
}

// listUnder は、ワークロードの下の一覧を出す。
func listUnder(suffix string) func(current *session, base string, path string) error {
	return func(current *session, _ string, path string) error {
		view, getError := current.get(path + suffix)
		if getError != nil {
			return getError
		}
		return current.run.Print(view, func(out io.Writer) {
			list, _ := view["items"].([]any)
			for _, item := range list {
				_, _ = fmt.Fprintln(out, cli.Text(item))
			}
		})
	}
}

// createCommand は、ワークロードを作るコマンドの定義。
func createCommand() cli.Command {
	return cli.Command{Name: "workloads create", Args: "<名前>", Summary: "イメージから、ワークロードを作って動かす", Mutates: true,
		Flags: withFlags(append(append([]cli.Flag{
			{Name: "image", Value: "イメージ", Help: "公開されたイメージ(必須)"},
			{Name: "port", Value: "番号[/protocol]", Help: "開くポート", Repeat: true},
			{Name: "env", Value: "NAME=値", Help: "環境変数", Repeat: true},
			{Name: "file", Value: ".env", Help: "環境変数のファイル", Repeat: true},
			{Name: "count", Value: "台数", Help: "台数(既定 1)"},
			{Name: "command", Value: "語", Help: "起動のコマンド(語ごとに指定)", Repeat: true},
			{Name: "arg", Value: "語", Help: "起動の引数(語ごとに指定)", Repeat: true},
		}, sizeFlags()...), waitFlags()...)...),
		Run: scoped(createWorkload)}
}

// createWorkload は、ワークロードを作る。
func createWorkload(current *session, base string) error {
	run := current.run
	if run.String("image") == "" {
		return cli.Usage("--image を指定してください")
	}
	cpu, memory, sizeError := sizeOf(run)
	count, countError := run.Int("count", 1)
	ports, portError := parsePorts(run.Strings("port"))
	entries, envError := readEnv(run, run.Strings("env"))
	for _, problem := range []error{sizeError, countError, portError, envError} {
		if problem != nil {
			return problem
		}
	}
	env := map[string]map[string]any{}
	order := []string{}
	for _, entry := range entries {
		if env[entry.Name] == nil {
			order = append(order, entry.Name)
		}
		env[entry.Name] = map[string]any{"name": entry.Name, "value": entry.Value, "secret": false}
	}
	variables := make([]any, 0, len(order))
	for _, name := range order {
		variables = append(variables, env[name])
	}
	body := map[string]any{"name": run.Args[0], "image": run.String("image"), "cpu": cpu, "memory_mb": memory, "count": count, "ports": ports, "env": variables}
	if run.Has("command") {
		body["command"] = run.Strings("command")
	}
	if run.Has("arg") {
		body["args"] = run.Strings("arg")
	}
	view, createError := current.send("POST", base+"/workloads", body)
	if createError != nil {
		return createError
	}
	return changed(current, base+"/workloads/"+escape(cli.Text(view["id"])), view)
}

// workloadLogs は、ログを出す。
func workloadLogs(current *session, _ string, path string) error {
	tail, numberError := current.run.Int("tail", 100)
	if numberError != nil {
		return numberError
	}
	query := url.Values{"limit": {strconv.Itoa(tail)}}
	for _, name := range []string{"since", "stream"} {
		if value := current.run.String(name); value != "" {
			query.Set(name, value)
		}
	}
	view, getError := current.get(path + "/logs?" + query.Encode())
	if getError != nil {
		return getError
	}
	return current.run.Print(view, func(out io.Writer) {
		list, _ := view["items"].([]any)
		for _, item := range list {
			line, _ := item.(map[string]any)
			_, _ = fmt.Fprintf(out, "%s %s\n", cli.Text(line["time"]), cli.Text(line["message"]))
		}
	})
}
