package commands

import (
	"net/url"
	"strconv"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// sizeMB は、MB の引数を読む。
func sizeMB(text string) (int, error) {
	size, parseError := strconv.Atoi(text)
	if parseError != nil || size <= 0 {
		return 0, cli.Usage("大きさは MB の数にしてください")
	}
	return size, nil
}

// volumeCommands は、ボリュームのコマンド。
func volumeCommands() []cli.Command {
	onVolume := func(action func(current *session, path string) error) func(run *cli.Run) error {
		return scoped(func(current *session, base string) error {
			identifier, findError := current.id(base+"/volumes", "ボリューム", current.run.Args[0])
			if findError != nil {
				return findError
			}
			return action(current, base+"/volumes/"+identifier)
		})
	}
	return []cli.Command{
		{Name: "volumes ls", Summary: "ボリュームの一覧", Flags: withFlags(), Run: scoped(func(current *session, base string) error {
			list, listError := current.items(base + "/volumes")
			if listError != nil {
				return listError
			}
			return current.run.Table(list, list, []cli.Column{cli.Field("名前", "name"), cli.Field("状態", "status"), cli.Field("MB", "size_mb"), cli.Field("共有", "shared"), cli.Field("ID", "id")})
		})},
		{Name: "volumes create", Args: "<名前> <MB>", Summary: "ボリュームを作る", Mutates: true,
			Flags: withFlags(cli.Flag{Name: "shared", Help: "複数のワークロードから書き込めるようにする"}),
			Run: scoped(func(current *session, base string) error {
				size, sizeError := sizeMB(current.run.Args[1])
				if sizeError != nil {
					return sizeError
				}
				view, createError := current.send("POST", base+"/volumes", map[string]any{"name": current.run.Args[0], "size_mb": size, "shared": current.run.Has("shared")})
				if createError != nil {
					return createError
				}
				return current.run.Object(view, "id", "name", "status", "size_mb", "shared")
			})},
		{Name: "volumes resize", Args: "<ボリューム> <MB>", Summary: "容量を増やす", Mutates: true, Flags: withFlags(), Run: onVolume(func(current *session, path string) error {
			size, sizeError := sizeMB(current.run.Args[1])
			if sizeError != nil {
				return sizeError
			}
			view, resizeError := current.send("PATCH", path, map[string]any{"size_mb": size})
			if resizeError != nil {
				return resizeError
			}
			return current.run.Object(view, "id", "name", "status", "size_mb")
		})},
		{Name: "volumes rm", Args: "<ボリューム>", Summary: "ボリュームをデータごと削除する", Destructive: true, Mutates: true, Flags: withFlags(), Run: onVolume(func(current *session, path string) error {
			if _, removeError := current.send("DELETE", path, nil); removeError != nil {
				return removeError
			}
			return current.run.Done("削除を受け付けました")
		})},
	}
}

// escape は、パスに入れる名前を整える。
func escape(text string) string { return url.PathEscape(text) }
