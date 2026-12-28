package commands

import (
	"fmt"
	"io"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// printDone は、決まった文を出す。
func printDone(message string) func(out io.Writer) {
	return func(out io.Writer) { _, _ = fmt.Fprintln(out, message) }
}

// printLines は、ログの行を出す。
func printLines(current *session, view map[string]any) error {
	return current.run.Print(view, func(out io.Writer) {
		list, _ := view["items"].([]any)
		for _, item := range list {
			line, _ := item.(map[string]any)
			_, _ = fmt.Fprintf(out, "%s %s\n", cli.Text(line["time"]), cli.Text(line["message"]))
		}
	})
}

// runColumns は、実行の一覧の列。
func runColumns() []cli.Column {
	return []cli.Column{cli.Field("状態", "state"), cli.Field("理由", "reason"), cli.Field("開始", "started_at"), cli.Field("終了", "finished_at"), cli.Field("ID", "id")}
}

// started は、始めた実行を出す。--wait があれば終わりを待つ。
func started(current *session, runsPath string, view map[string]any) error {
	if current.run.Has("wait") {
		finished, waitError := waitRun(current, runsPath+"/"+escape(cli.Text(view["id"])))
		if waitError != nil {
			return waitError
		}
		view = finished
	}
	return current.run.Object(view, "id", "state", "reason", "started_at", "finished_at")
}

// latestRun は、引数の実行の ID か、無ければ最新の実行の ID を返す。
func latestRun(current *session, runsPath string, position int) (string, error) {
	if len(current.run.Args) > position {
		return escape(current.run.Args[position]), nil
	}
	list, listError := current.items(runsPath)
	if listError != nil {
		return "", listError
	}
	if len(list) == 0 {
		return "", cli.Fail(cli.ExitNotFound, "not_found", "まだ実行がありません")
	}
	first, _ := list[0].(map[string]any)
	return escape(cli.Text(first["id"])), nil
}

// runHistory は、実行の一覧のコマンド。
func runHistory(res resource) cli.Command {
	return cli.Command{Name: res.name + " runs", Args: "<" + res.kind + ">", Summary: "実行の一覧", Flags: withFlags(),
		Run: res.on(func(current *session, _ string, path string) error {
			list, listError := current.items(path + "/runs")
			if listError != nil {
				return listError
			}
			return current.run.Table(map[string]any{"items": list}, list, runColumns())
		})}
}

// startRun は、今すぐ実行するコマンド。
func startRun(res resource) cli.Command {
	return cli.Command{Name: res.name + " run", Args: "<" + res.kind + ">", Summary: "今すぐ実行する", Mutates: true, Flags: withFlags(waitFlags()...),
		Run: res.on(func(current *session, _ string, path string) error {
			view, startError := current.send("POST", path+"/runs", map[string]any{})
			if startError != nil {
				return startError
			}
			return started(current, path+"/runs", view)
		})}
}

// cancelRun は、実行を止めるコマンド。
func cancelRun(res resource) cli.Command {
	return cli.Command{Name: res.name + " cancel", Args: "<" + res.kind + "> [実行 ID]", Summary: "実行を止める(省くと最新)", Mutates: true, Flags: withFlags(),
		Run: res.on(func(current *session, _ string, path string) error {
			runID, findError := latestRun(current, path+"/runs", 1)
			if findError != nil {
				return findError
			}
			if _, cancelError := current.send("POST", path+"/runs/"+runID+"/cancel", map[string]any{}); cancelError != nil {
				return cancelError
			}
			return current.run.Done("停止を受け付けました")
		})}
}

// jobCommands は、ジョブのコマンド。
func jobCommands() []cli.Command {
	res := resource{name: "jobs", kind: "ジョブ", path: "/jobs",
		columns: []cli.Column{cli.Field("名前", "name"), cli.Field("spec", "spec_name"), cli.Field("有効", "enabled"), cli.Field("次の実行", "next_run_at"), cli.Field("ID", "id")},
		keys:    []string{"id", "name", "spec_name", "command", "cpu", "memory_mb", "volumes", "schedule", "enabled", "next_run_at", "last_run"}}
	toggle := func(name string, summary string) cli.Command {
		return cli.Command{Name: "jobs " + name, Args: "<ジョブ>", Summary: summary, Mutates: true, Flags: withFlags(), Run: res.on(func(current *session, _ string, path string) error {
			if _, toggleError := current.send("POST", path+"/"+name, map[string]any{}); toggleError != nil {
				return toggleError
			}
			return current.run.Done("%sました", map[string]string{"pause": "予定を休みにし", "resume": "予定を再開し"}[name])
		})}
	}
	return []cli.Command{
		res.list(), res.show(), res.remove(), startRun(res), runHistory(res), cancelRun(res),
		toggle("pause", "予定の実行を休む"), toggle("resume", "予定の実行を再開する"),
		createJob(res),
		{Name: "jobs logs", Args: "<ジョブ> [実行 ID]", Summary: "実行のログ(省くと最新)", Flags: withFlags(), Run: res.on(func(current *session, _ string, path string) error {
			runID, findError := latestRun(current, path+"/runs", 1)
			if findError != nil {
				return findError
			}
			view, getError := current.get(path + "/runs/" + runID + "/logs")
			if getError != nil {
				return getError
			}
			return printLines(current, view)
		})},
	}
}

// createJob は、ジョブを作るコマンド。
func createJob(res resource) cli.Command {
	return cli.Command{Name: "jobs create", Args: "<名前> <spec>", Summary: "spec を使うジョブを作る", Mutates: true,
		Flags: withFlags(append([]cli.Flag{{Name: "command", Value: "コマンド", Help: "実行するコマンド"}, {Name: "cron", Value: "式", Help: "くり返し(cron)。省くと手で実行"},
			{Name: "volume", Value: "パス=名前", Help: "使うボリューム", Repeat: true}, dataFlag()}, sizeFlags()...)...),
		Run: scoped(func(current *session, base string) error {
			body, dataError := readData(current.run)
			if dataError != nil {
				return dataError
			}
			spec, findError := current.find(base+"/specs", "spec", current.run.Args[1])
			if findError != nil {
				return findError
			}
			cpu, cpuError := current.run.Float("cpu", 0.25)
			memory, memoryError := current.run.Int("memory", 256)
			volumes, volumeError := volumeChoices(current.run.Strings("volume"))
			for _, problem := range []error{cpuError, memoryError, volumeError} {
				if problem != nil {
					return problem
				}
			}
			body["name"], body["spec_id"], body["cpu"], body["memory_mb"] = current.run.Args[0], spec["id"], cpu, memory
			if current.run.Has("command") {
				body["command"] = current.run.String("command")
			}
			if current.run.Has("volume") {
				body["volumes"] = volumes
			}
			if current.run.Has("cron") {
				body["schedule"] = map[string]any{"kind": "cron", "cron": current.run.String("cron")}
			} else if body["schedule"] == nil {
				body["schedule"] = map[string]any{"kind": "manual"}
			}
			view, createError := current.send("POST", base+"/jobs", body)
			if createError != nil {
				return createError
			}
			return current.run.Object(view, res.keys...)
		})}
}
