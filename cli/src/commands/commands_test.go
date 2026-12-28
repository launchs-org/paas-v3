package commands_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/cli/src/cli"
	"github.com/launchs-org/paas-v3/cli/src/commands"
)

// fakeAPI は、受けた要求を記録して、決めた応答を返す偽の launchs。
type fakeAPI struct {
	server *httptest.Server
	// calls は、「メソッド パス」と本文。
	calls []string
	// routes は、「メソッド パス」ごとの、状態と本文。
	routes map[string][2]string
}

func newFakeAPI(test *testing.T) *fakeAPI {
	test.Helper()
	fake := &fakeAPI{routes: map[string][2]string{}}
	fake.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(request.Body)
		key := request.Method + " " + request.URL.Path
		fake.calls = append(fake.calls, key+" "+string(body))
		response, found := fake.routes[key]
		if !found {
			response = [2]string{"404", `{"error":{"code":"not_found","message":"無い"}}`}
		}
		status := map[string]int{"200": 200, "201": 201, "202": 202, "400": 400, "401": 401, "404": 404, "409": 409, "302": 302}[response[0]]
		if status == http.StatusFound {
			writer.Header().Set("Location", "https://example.cloudflareaccess.com/cdn-cgi/access/login")
		}
		writer.WriteHeader(status)
		_, _ = io.WriteString(writer, response[1])
	}))
	test.Cleanup(fake.server.Close)
	fake.routes["GET /api/v1/projects"] = [2]string{"200", `{"items":[{"id":"p1","name":"demo","status":"active"}]}`}
	fake.routes["GET /api/v1/projects/p1/workloads"] = [2]string{"200", `{"items":[{"id":"w1","name":"web","ports":[]}]}`}
	return fake
}

// launchs は、環境変数の接続先で、コマンドを 1 回実行する。
func (fake *fakeAPI) launchs(test *testing.T, env map[string]string, args ...string) (int, string, string) {
	test.Helper()
	values := map[string]string{"LAUNCHS_URL": fake.server.URL, "LAUNCHS_TOKEN": "lkt_test", "LAUNCHS_CONFIG": filepath.Join(test.TempDir(), "paas.json")}
	for key, value := range env {
		values[key] = value
	}
	var out, errOut bytes.Buffer
	code := cli.Execute(context.Background(), commands.All("test"), args, cli.Streams{In: strings.NewReader(""), Out: &out, Err: &errOut}, func(key string) string { return values[key] })
	return code, out.String(), errOut.String()
}

func TestDestructiveNeedsYes(test *testing.T) {
	fake := newFakeAPI(test)
	code, _, errOut := fake.launchs(test, nil, "workloads", "rm", "web", "--json")
	if code != cli.ExitUsage || !strings.Contains(errOut, "confirmation_required") || len(fake.calls) != 0 {
		test.Fatalf("--yes が無ければ何も送らないはず: %d %s %v", code, errOut, fake.calls)
	}
	code, _, errOut = fake.launchs(test, nil, "api", "DELETE", "/projects/p1")
	if code != cli.ExitUsage || len(fake.calls) != 0 {
		test.Fatalf("api の DELETE も --yes が要るはず: %d %s", code, errOut)
	}
	fake.routes["DELETE /api/v1/projects/p1/workloads/w1"] = [2]string{"202", ""}
	if code, _, errOut = fake.launchs(test, nil, "workloads", "rm", "web", "--yes"); code != cli.ExitOK {
		test.Fatalf("削除できるはず: %d %s", code, errOut)
	}
}

func TestExitCodesAndJSON(test *testing.T) {
	fake := newFakeAPI(test)
	code, out, _ := fake.launchs(test, nil, "workloads", "ls", "--json")
	var list []map[string]any
	if code != cli.ExitOK || json.Unmarshal([]byte(out), &list) != nil || list[0]["name"] != "web" {
		test.Fatalf("JSON で一覧が出るはず: %d %s", code, out)
	}
	for response, want := range map[string]int{"401": cli.ExitAuth, "404": cli.ExitNotFound, "409": cli.ExitConflict, "400": cli.ExitInvalid} {
		fake.routes["GET /api/v1/quota"] = [2]string{response, `{"error":{"code":"c","message":"m"}}`}
		if code, _, errOut := fake.launchs(test, nil, "quota", "--json"); code != want || !strings.Contains(errOut, `"kind":"c"`) {
			test.Errorf("%s は終了コード %d のはず: %d %s", response, want, code, errOut)
		}
	}
	fake.routes["GET /api/v1/quota"] = [2]string{"302", ""}
	if code, _, errOut := fake.launchs(test, nil, "quota", "--json"); code != cli.ExitAuth || !strings.Contains(errOut, "cloudflare_access") {
		test.Errorf("Access に止められたと分かるはず: %d %s", code, errOut)
	}
	if code, _, _ := fake.launchs(test, nil, "nope"); code != cli.ExitUsage {
		test.Error("知らないコマンドは 2 のはず")
	}
}

func TestEnvSetKeepsOthers(test *testing.T) {
	fake := newFakeAPI(test)
	view := `{"id":"w1","name":"web","env_names":["KEEP","SECRET"]}`
	fake.routes["GET /api/v1/projects/p1/workloads/w1"] = [2]string{"200", view}
	fake.routes["GET /api/v1/projects/p1/workloads/w1/values"] = [2]string{"200", `{"env":[{"name":"KEEP","value":"1","secret":false},{"name":"SECRET","value":"hidden-value","secret":true}]}`}
	fake.routes["PATCH /api/v1/projects/p1/workloads/w1"] = [2]string{"202", view}
	code, _, errOut := fake.launchs(test, nil, "workloads", "env", "set", "web", "NEW=2")
	if code != cli.ExitOK {
		test.Fatalf("失敗: %d %s", code, errOut)
	}
	sent := fake.calls[len(fake.calls)-1]
	want := `{"env":[{"name":"KEEP","secret":false,"value":null},{"name":"SECRET","secret":true,"value":null},{"name":"NEW","secret":false,"value":"2"}]}`
	if !strings.HasSuffix(sent, want) {
		test.Fatalf("ほかの変数は値を送らず残すはず: %s", sent)
	}
	code, out, _ := fake.launchs(test, nil, "workloads", "env", "ls", "web")
	if code != cli.ExitOK || strings.Contains(out, "hidden-value") {
		test.Fatalf("--show が無ければ値を出さないはず: %s", out)
	}
}

func TestSavedTokenStaysWithItsURL(test *testing.T) {
	fake, other := newFakeAPI(test), newFakeAPI(test)
	path := filepath.Join(test.TempDir(), "paas.json")
	if writeError := os.WriteFile(path, []byte(`{"url":"`+fake.server.URL+`","token":"lkt_saved"}`), 0o600); writeError != nil {
		test.Fatal(writeError)
	}
	code, _, errOut := other.launchs(test, map[string]string{"LAUNCHS_CONFIG": path, "LAUNCHS_TOKEN": ""}, "quota", "--json")
	if code != cli.ExitAuth || len(other.calls) != 0 {
		test.Fatalf("保存したトークンを、別の接続先に送ってはいけない: %d %s %v", code, errOut, other.calls)
	}
}

func TestLoginWaitsForApproval(test *testing.T) {
	fake := newFakeAPI(test)
	fake.routes["POST /api/v1/cli/authorizations"] = [2]string{"201", `{"device_code":"d","user_code":"ABCD-EFGH","verification_url":"http://x/cli-login?code=ABCD-EFGH","expires_in":60,"interval":0}`}
	fake.routes["POST /api/v1/cli/authorizations/token"] = [2]string{"200", `{"token":"lkt_issued"}`}
	fake.routes["GET /api/v1/auth/me"] = [2]string{"200", `{"user_name":"alice"}`}
	path := filepath.Join(test.TempDir(), "paas.json")
	code, out, errOut := fake.launchs(test, map[string]string{"LAUNCHS_CONFIG": path}, "login")
	if code != cli.ExitOK || !strings.Contains(errOut, "ABCD-EFGH") || strings.Contains(out+errOut, "lkt_issued") {
		test.Fatalf("ログインできて、トークンは出さないはず: %d %s %s", code, out, errOut)
	}
	info, statError := os.Stat(path)
	data, _ := os.ReadFile(path) //nolint:gosec // テストが作った一時ファイル
	if statError != nil || info.Mode().Perm() != 0o600 || !strings.Contains(string(data), "lkt_issued") {
		test.Fatalf("本人だけが読める形で保存するはず: %v %s", statError, data)
	}
}

func TestEveryDeleteIsMarkedDestructive(test *testing.T) {
	for _, command := range commands.All("test") {
		words := strings.Fields(command.Name)
		last := words[len(words)-1]
		if (last == "rm" || last == "rm-path") && !command.Destructive {
			test.Errorf("%s に Destructive が要ります", command.Name)
		}
	}
}
