package commands

import (
	"fmt"
	"io"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// envCommands は、環境変数のコマンド。
func envCommands() []cli.Command {
	return []cli.Command{
		{Name: "workloads env ls", Args: "<ワークロード>", Summary: "環境変数の名前(--show で値も)", Flags: withFlags(cli.Flag{Name: "show", Help: "値も出す(秘密の値を含む)"}),
			Run: onWorkload(func(current *session, _ string, path string) error {
				values, getError := current.get(path + "/values")
				if getError != nil {
					return getError
				}
				variables, _ := values["env"].([]any)
				// 値は、--show を付けたときだけ出す(画面の共有や、AI との会話に残さないため)。
				shown := []any{}
				for _, item := range variables {
					variable, _ := item.(map[string]any)
					entry := map[string]any{"name": variable["name"], "secret": variable["secret"]}
					if current.run.Has("show") {
						entry["value"] = variable["value"]
					}
					shown = append(shown, entry)
				}
				return current.run.Print(shown, func(out io.Writer) {
					for _, item := range shown {
						entry, _ := item.(map[string]any)
						if current.run.Has("show") {
							_, _ = fmt.Fprintf(out, "%s=%s\n", cli.Text(entry["name"]), cli.Text(entry["value"]))
							continue
						}
						_, _ = fmt.Fprintln(out, cli.Text(entry["name"]))
					}
				})
			})},
		{Name: "workloads env set", Args: "<ワークロード> [NAME=値...]", Summary: "環境変数を足す、変える", Mutates: true,
			Flags: withFlags(append([]cli.Flag{{Name: "file", Value: ".env", Help: "環境変数のファイル", Repeat: true}, {Name: "secret", Help: "秘密として保存する"}}, waitFlags()...)...),
			Run:   onWorkload(setEnv)},
		{Name: "workloads env unset", Args: "<ワークロード> <NAME...>", Summary: "環境変数を消す", Mutates: true, Flags: withFlags(waitFlags()...), Run: onWorkload(unsetEnv)},
	}
}

// currentEnv は、今の環境変数を、「値は変えない」の形で返す(秘密の値を、読み書きしないため)。
func currentEnv(current *session, path string) ([]map[string]any, error) {
	view, getError := current.get(path)
	if getError != nil {
		return nil, getError
	}
	names, _ := view["env_names"].([]any)
	values, valuesError := current.get(path + "/values")
	if valuesError != nil {
		return nil, valuesError
	}
	secret := map[string]bool{}
	variables, _ := values["env"].([]any)
	for _, item := range variables {
		variable, _ := item.(map[string]any)
		secret[cli.Text(variable["name"])] = variable["secret"] == true
	}
	kept := make([]map[string]any, 0, len(names))
	for _, name := range names {
		kept = append(kept, map[string]any{"name": name, "value": nil, "secret": secret[cli.Text(name)]})
	}
	return kept, nil
}

// patchEnv は、環境変数の全体を送る。
func patchEnv(current *session, path string, variables []map[string]any) error {
	view, patchError := current.send("PATCH", path, map[string]any{"env": variables})
	if patchError != nil {
		return patchError
	}
	return changed(current, path, view)
}

// setEnv は、指定した環境変数を足すか、変える。ほかは残す。
func setEnv(current *session, _ string, path string) error {
	entries, readError := readEnv(current.run, current.run.Args[1:])
	if readError != nil {
		return readError
	}
	if len(entries) == 0 {
		return cli.Usage("NAME=値 か --file を指定してください")
	}
	variables, currentError := currentEnv(current, path)
	if currentError != nil {
		return currentError
	}
	index := map[string]int{}
	for position, variable := range variables {
		index[cli.Text(variable["name"])] = position
	}
	for _, entry := range entries {
		position, found := index[entry.Name]
		if !found {
			index[entry.Name] = len(variables)
			position = len(variables)
			variables = append(variables, map[string]any{"name": entry.Name, "secret": false})
		}
		variables[position]["value"] = entry.Value
		// すでに秘密のものは、--secret が無くても、秘密のままにする。
		if current.run.Has("secret") {
			variables[position]["secret"] = true
		}
	}
	return patchEnv(current, path, variables)
}

// unsetEnv は、指定した環境変数を消す。
func unsetEnv(current *session, _ string, path string) error {
	variables, currentError := currentEnv(current, path)
	if currentError != nil {
		return currentError
	}
	remove := map[string]bool{}
	for _, name := range current.run.Args[1:] {
		remove[name] = true
	}
	kept := []map[string]any{}
	for _, variable := range variables {
		name := cli.Text(variable["name"])
		if remove[name] {
			delete(remove, name)
			continue
		}
		kept = append(kept, variable)
	}
	for name := range remove {
		return cli.Fail(cli.ExitNotFound, "not_found", "環境変数がありません: %s", name)
	}
	return patchEnv(current, path, kept)
}
