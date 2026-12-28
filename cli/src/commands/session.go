package commands

import (
	"net/url"
	"os"
	"strings"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/client"
	"github.com/launchs-org/paas-v3/cli/src/config"
)

// userAgent は、要求に付ける名前。
const userAgent = "launchs-cli"

// session は、接続した状態。
type session struct {
	run    *cli.Run
	api    *client.Client
	url    string
	token  string
	path   string
	config config.Config
}

// loadConfig は、保存した設定を読む。
func loadConfig(run *cli.Run) (string, config.Config, error) {
	path, pathError := config.Path(run.Getenv)
	if pathError != nil {
		return "", config.Config{}, pathError
	}
	saved, loadError := config.Load(path)
	return path, saved, loadError
}

// newClient は、接続先とトークンから、クライアントを作る。
func newClient(run *cli.Run, target string, token string) *client.Client {
	return client.New(client.Options{URL: target, Token: token, Agent: userAgent,
		AccessID: run.Getenv("CF_ACCESS_CLIENT_ID"), AccessSecret: run.Getenv("CF_ACCESS_CLIENT_SECRET")})
}

// connect は、環境変数か保存した設定で、接続する。
func connect(run *cli.Run) (*session, error) {
	path, saved, loadError := loadConfig(run)
	if loadError != nil {
		return nil, loadError
	}
	target, token := saved.URL, saved.Token
	if fromEnv := run.Getenv("LAUNCHS_URL"); fromEnv != "" {
		normalized, urlError := config.NormalizeURL(fromEnv)
		if urlError != nil {
			return nil, cli.Usage("LAUNCHS_URL: %v", urlError)
		}
		// 保存したトークンは、保存したときの接続先にだけ送る。
		if normalized != saved.URL {
			token, saved.Project = "", ""
		}
		target = normalized
	}
	if fromEnv := run.Getenv("LAUNCHS_TOKEN"); fromEnv != "" {
		token = strings.TrimSpace(fromEnv)
	}
	if target == "" || token == "" {
		return nil, cli.Fail(cli.ExitAuth, "not_logged_in", "ログインしていません。launchs login <URL> を実行するか、LAUNCHS_URL と LAUNCHS_TOKEN を設定してください")
	}
	return &session{run: run, api: newClient(run, target, token), url: target, token: token, path: path, config: saved}, nil
}

// get は、GET して、オブジェクトを返す。
func (current *session) get(path string) (map[string]any, error) {
	return current.send("GET", path, nil)
}

// send は、呼んで、オブジェクトを返す(本文が無ければ空)。
func (current *session) send(method string, path string, body any) (map[string]any, error) {
	response, callError := current.api.Call(current.run.Context, method, path, body)
	if callError != nil {
		return nil, callError
	}
	object, _ := response.(map[string]any)
	if object == nil {
		object = map[string]any{}
	}
	return object, nil
}

// items は、一覧の API の items を返す。
func (current *session) items(path string) ([]any, error) {
	object, getError := current.get(path)
	if getError != nil {
		return nil, getError
	}
	list, _ := object["items"].([]any)
	if list == nil {
		list = []any{}
	}
	return list, nil
}

// find は、一覧の中から、ID か名前が一致する 1 つを返す。kind は、エラーの文に使う呼び名。
func (current *session) find(listPath string, kind string, ref string) (map[string]any, error) {
	list, listError := current.items(listPath)
	if listError != nil {
		return nil, listError
	}
	named := []map[string]any{}
	for _, item := range list {
		object, _ := item.(map[string]any)
		if object["id"] == ref {
			return object, nil
		}
		if object["name"] == ref {
			named = append(named, object)
		}
	}
	switch len(named) {
	case 1:
		return named[0], nil
	case 0:
		return nil, cli.Fail(cli.ExitNotFound, "not_found", "%s が見つかりません: %s", kind, ref)
	default:
		return nil, cli.Fail(cli.ExitConflict, "ambiguous", "%s「%s」は %d 個あります。ID で指定してください", kind, ref, len(named))
	}
}

// id は、名前か ID から、ID を返す。
func (current *session) id(listPath string, kind string, ref string) (string, error) {
	object, findError := current.find(listPath, kind, ref)
	if findError != nil {
		return "", findError
	}
	identifier, _ := object["id"].(string)
	return url.PathEscape(identifier), nil
}

// project は、対象のプロジェクトのパス(/projects/{id})を返す。
// --project、LAUNCHS_PROJECT、projects use の順で決める。どれも無く、1 つしか無ければ、それにする。
func (current *session) project() (string, error) {
	ref := current.run.String("project")
	for _, fallback := range []string{os.Getenv("LAUNCHS_PROJECT"), current.config.Project} {
		if ref == "" {
			ref = fallback
		}
	}
	if ref == "" {
		list, listError := current.items("/projects")
		if listError != nil {
			return "", listError
		}
		if len(list) != 1 {
			return "", cli.Usage("プロジェクトを指定してください(--project <名前> か launchs projects use <名前>)")
		}
		only, _ := list[0].(map[string]any)
		ref, _ = only["id"].(string)
	}
	identifier, findError := current.id("/projects", "プロジェクト", ref)
	if findError != nil {
		return "", findError
	}
	return "/projects/" + identifier, nil
}

// projectFlag は、プロジェクトを選ぶオプション。
func projectFlag() cli.Flag {
	return cli.Flag{Name: "project", Value: "名前", Help: "対象のプロジェクト"}
}

// scoped は、プロジェクトの中のコマンドの実行を組み立てる。
func scoped(action func(current *session, base string) error) func(run *cli.Run) error {
	return func(run *cli.Run) error {
		current, connectError := connect(run)
		if connectError != nil {
			return connectError
		}
		base, projectError := current.project()
		if projectError != nil {
			return projectError
		}
		return action(current, base)
	}
}

// withFlags は、--project を足したオプションの一覧を作る。
func withFlags(flags ...cli.Flag) []cli.Flag { return append([]cli.Flag{projectFlag()}, flags...) }
