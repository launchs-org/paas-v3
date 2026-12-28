package commands

import (
	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/config"
)

// connected は、接続だけするコマンドの実行を組み立てる。
func connected(action func(current *session) error) func(run *cli.Run) error {
	return func(run *cli.Run) error {
		current, connectError := connect(run)
		if connectError != nil {
			return connectError
		}
		return action(current)
	}
}

// onProject は、引数のプロジェクトに対する操作を組み立てる。
func onProject(action func(current *session, path string) error) func(run *cli.Run) error {
	return connected(func(current *session) error {
		identifier, findError := current.id("/projects", "プロジェクト", current.run.Args[0])
		if findError != nil {
			return findError
		}
		return action(current, "/projects/"+identifier)
	})
}

// projectCommands は、プロジェクトのコマンド。
func projectCommands() []cli.Command {
	return []cli.Command{
		{Name: "projects ls", Summary: "プロジェクトの一覧", Run: connected(func(current *session) error {
			list, listError := current.items("/projects")
			if listError != nil {
				return listError
			}
			return current.run.Table(list, list, []cli.Column{cli.Field("名前", "name"), cli.Field("状態", "status"), cli.Field("ID", "id")})
		})},
		{Name: "projects get", Args: "<プロジェクト>", Summary: "プロジェクトの詳細", Run: onProject(func(current *session, path string) error {
			view, getError := current.get(path)
			if getError != nil {
				return getError
			}
			return current.run.Object(view, "id", "name", "status", "created_at")
		})},
		{Name: "projects create", Args: "<名前>", Summary: "プロジェクトを作る", Mutates: true, Flags: waitFlags(), Run: connected(func(current *session) error {
			view, createError := current.send("POST", "/projects", map[string]any{"name": current.run.Args[0]})
			if createError != nil {
				return createError
			}
			if current.run.Has("wait") {
				path := "/projects/" + cli.Text(view["id"])
				ready, waitError := waitFor(current, "プロジェクトの準備", func() (map[string]any, bool, error) {
					state, getError := current.get(path)
					return state, getError == nil && state["status"] == "active", getError
				})
				if waitError != nil {
					return waitError
				}
				view = ready
			}
			return current.run.Object(view, "id", "name", "status")
		})},
		{Name: "projects rename", Args: "<プロジェクト> <新しい名前>", Summary: "名前を変える", Mutates: true, Run: onProject(func(current *session, path string) error {
			view, renameError := current.send("PATCH", path, map[string]any{"name": current.run.Args[1]})
			if renameError != nil {
				return renameError
			}
			return current.run.Object(view, "id", "name", "status")
		})},
		{Name: "projects rm", Args: "<プロジェクト>", Summary: "プロジェクトを中身ごと削除する", Destructive: true, Mutates: true, Run: onProject(func(current *session, path string) error {
			if _, removeError := current.send("DELETE", path, nil); removeError != nil {
				return removeError
			}
			return current.run.Done("削除を受け付けました")
		})},
		{Name: "projects use", Args: "<プロジェクト>", Summary: "以後、--project を省いたときのプロジェクトを決める", Run: onProject(func(current *session, path string) error {
			current.config.Project = path[len("/projects/"):]
			current.config.URL, current.config.Token = current.url, current.token
			// 環境変数のトークンは、ファイルに残さない。
			if current.run.Getenv("LAUNCHS_TOKEN") != "" {
				current.config.Token = ""
			}
			if saveError := config.Write(current.path, current.config); saveError != nil {
				return saveError
			}
			return current.run.Done("このプロジェクトを使います: %s", current.run.Args[0])
		})},
	}
}
