package commands

import (
	"strconv"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// volumeChoices は、--volume パス=ボリューム名 を読む。
func volumeChoices(specs []string) (map[string]string, error) {
	choices := map[string]string{}
	for _, spec := range specs {
		path, name, found := strings.Cut(spec, "=")
		if !found || path == "" || name == "" {
			return nil, cli.Usage("--volume は /data=ボリューム名 の形にしてください")
		}
		choices[path] = name
	}
	return choices, nil
}

// specCommands は、spec のコマンド。
func specCommands() []cli.Command {
	res := resource{name: "specs", kind: "spec", path: "/specs",
		columns: []cli.Column{cli.Field("名前", "name"), cli.Field("版", "version"), cli.Field("イメージ", "image"), cli.Field("ID", "id")},
		keys:    []string{"id", "name", "version", "image", "ports", "data_paths", "command", "args", "env_names", "file_paths", "workloads", "updated_at"}}
	save := func(current *session, method string, path string, body map[string]any) error {
		view, saveError := current.send(method, path, body)
		if saveError != nil {
			return saveError
		}
		return current.run.Object(view, res.keys...)
	}
	return append(specRollout(res), []cli.Command{
		res.list(), res.show(), res.remove(),
		{Name: "specs create", Args: "<名前>", Summary: "spec を作る", Mutates: true,
			Flags: withFlags(cli.Flag{Name: "image", Value: "イメージ", Help: "イメージ"}, cli.Flag{Name: "port", Value: "番号[/protocol]", Help: "開くポート", Repeat: true}, dataFlag()),
			Run: scoped(func(current *session, base string) error {
				body, dataError := readData(current.run)
				if dataError != nil {
					return dataError
				}
				body["name"] = current.run.Args[0]
				if current.run.Has("image") {
					body["image"] = current.run.String("image")
				}
				if current.run.Has("port") {
					ports, portError := parsePorts(current.run.Strings("port"))
					if portError != nil {
						return portError
					}
					body["ports"] = ports
				}
				return save(current, "POST", base+"/specs", body)
			})},
		specUpdate(res, save),
		{Name: "specs versions", Args: "<spec>", Summary: "版の一覧", Flags: withFlags(), Run: res.on(func(current *session, _ string, path string) error {
			view, getError := current.get(path + "/versions")
			if getError != nil {
				return getError
			}
			list, _ := view["items"].([]any)
			return current.run.Table(view, list, []cli.Column{cli.Field("版", "version"), cli.Field("イメージ", "image"), cli.Field("作った時刻", "created_at")})
		})},
		{Name: "specs restore", Args: "<spec> <版>", Summary: "前の版の内容で、新しい版を作る", Mutates: true, Flags: withFlags(), Run: res.on(func(current *session, _ string, path string) error {
			if _, parseError := strconv.Atoi(current.run.Args[1]); parseError != nil {
				return cli.Usage("版は数にしてください")
			}
			return save(current, "POST", path+"/versions/"+current.run.Args[1]+"/restore", map[string]any{})
		})},
	}...)
}

// specRollout は、spec をワークロードにするコマンド。
func specRollout(res resource) []cli.Command {
	return []cli.Command{
		{Name: "specs launch", Args: "<spec> <名前>", Summary: "spec からワークロードを作って動かす", Mutates: true,
			Flags: withFlags(append(append([]cli.Flag{{Name: "count", Value: "台数", Help: "台数(既定 1)"}, {Name: "volume", Value: "パス=名前", Help: "使うボリューム", Repeat: true}}, sizeFlags()...), waitFlags()...)...),
			Run: res.on(func(current *session, base string, path string) error {
				cpu, cpuError := current.run.Float("cpu", 0.25)
				memory, memoryError := current.run.Int("memory", 256)
				count, countError := current.run.Int("count", 1)
				volumes, volumeError := volumeChoices(current.run.Strings("volume"))
				for _, problem := range []error{cpuError, memoryError, countError, volumeError} {
					if problem != nil {
						return problem
					}
				}
				view, launchError := current.send("POST", path+"/launch", map[string]any{"name": current.run.Args[1], "cpu": cpu, "memory_mb": memory, "count": count, "volumes": volumes})
				if launchError != nil {
					return launchError
				}
				return changed(current, base+"/workloads/"+escape(cli.Text(view["id"])), view)
			})},
		{Name: "specs apply", Args: "<spec> <ワークロード>", Summary: "spec の版をワークロードに当てる", Mutates: true,
			Flags: withFlags(append([]cli.Flag{{Name: "version", Value: "版", Help: "版(省くと最新)"}, {Name: "reset", Help: "ワークロードで変えた内容を捨てる"}}, waitFlags()...)...),
			Run: res.on(func(current *session, base string, path string) error {
				workload, findError := current.find(base+"/workloads", "ワークロード", current.run.Args[1])
				if findError != nil {
					return findError
				}
				version, numberError := current.run.Int("version", 0)
				if numberError != nil {
					return numberError
				}
				view, applyError := current.send("POST", path+"/apply", map[string]any{"workload_id": workload["id"], "version": version, "reset": current.run.Has("reset")})
				if applyError != nil {
					return applyError
				}
				workloadPath := base + "/workloads/" + escape(cli.Text(workload["id"]))
				if current.run.Has("wait") {
					return changed(current, workloadPath, view)
				}
				return current.run.Print(view, printDone("反映を受け付けました"))
			})},
	}
}

// specUpdate は、spec を変えるコマンド。
func specUpdate(res resource, save func(current *session, method string, path string, body map[string]any) error) cli.Command {
	return cli.Command{Name: "specs update", Args: "<spec>", Summary: "spec を変えて、新しい版にする", Mutates: true,
		Flags: withFlags(cli.Flag{Name: "image", Value: "イメージ", Help: "イメージ"}, dataFlag()),
		Run: res.on(func(current *session, _ string, path string) error {
			body, dataError := readData(current.run)
			if dataError != nil {
				return dataError
			}
			if current.run.Has("image") {
				body["image"] = current.run.String("image")
			}
			if len(body) == 0 {
				return cli.Usage("--image か --data を指定してください")
			}
			return save(current, "PATCH", path, body)
		})}
}
