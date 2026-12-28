package commands

import (
	"encoding/json"
	"io"
	"os"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// dataFlag は、細かい指定を JSON で渡すオプション。
func dataFlag() cli.Flag {
	return cli.Flag{Name: "data", Value: "JSON|@ファイル|-", Help: "送る内容(API の形の JSON)"}
}

// readData は、--data を読む。@ファイル と -(標準入力)も使える。
func readData(run *cli.Run) (map[string]any, error) {
	text := run.String("data")
	switch {
	case text == "":
		return map[string]any{}, nil
	case text == "-":
		data, readError := io.ReadAll(run.Streams.In)
		if readError != nil {
			return nil, cli.Usage("標準入力を読めません")
		}
		text = string(data)
	case strings.HasPrefix(text, "@"):
		data, readError := os.ReadFile(text[1:])
		if readError != nil {
			return nil, cli.Usage("ファイルを読めません: %s", text[1:])
		}
		text = string(data)
	}
	body := map[string]any{}
	if decodeError := json.Unmarshal([]byte(text), &body); decodeError != nil {
		return nil, cli.Usage("--data は JSON のオブジェクトにしてください")
	}
	return body, nil
}

// resource は、ls、get、rm が同じ形の部品。
type resource struct {
	// name は、コマンドの名前。kind は、呼び名。path は、API のプロジェクトの下のパス。
	name, kind, path string
	// columns は、一覧の列。keys は、詳細の項目。
	columns []cli.Column
	keys    []string
}

// on は、引数の 1 つに対する操作を組み立てる。
func (res resource) on(action func(current *session, base string, path string) error) func(run *cli.Run) error {
	return scoped(func(current *session, base string) error {
		identifier, findError := current.id(base+res.path, res.kind, current.run.Args[0])
		if findError != nil {
			return findError
		}
		return action(current, base, base+res.path+"/"+identifier)
	})
}

// list は、一覧のコマンド。
func (res resource) list() cli.Command {
	return cli.Command{Name: res.name + " ls", Summary: res.kind + "の一覧", Flags: withFlags(), Run: scoped(func(current *session, base string) error {
		list, listError := current.items(base + res.path)
		if listError != nil {
			return listError
		}
		return current.run.Table(list, list, res.columns)
	})}
}

// show は、詳細のコマンド。
func (res resource) show() cli.Command {
	return cli.Command{Name: res.name + " get", Args: "<" + res.kind + ">", Summary: res.kind + "の詳細", Flags: withFlags(),
		Run: res.on(func(current *session, _ string, path string) error {
			view, getError := current.get(path)
			if getError != nil {
				return getError
			}
			return current.run.Object(view, res.keys...)
		})}
}

// remove は、削除のコマンド。
func (res resource) remove() cli.Command {
	return cli.Command{Name: res.name + " rm", Args: "<" + res.kind + ">", Summary: res.kind + "を削除する", Destructive: true, Mutates: true, Flags: withFlags(),
		Run: res.on(func(current *session, _ string, path string) error {
			if _, removeError := current.send("DELETE", path, nil); removeError != nil {
				return removeError
			}
			return current.run.Done("削除しました")
		})}
}
