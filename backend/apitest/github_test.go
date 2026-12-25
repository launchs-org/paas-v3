//go:build apitest

package apitest

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/launchs-org/paas-v3/githubfake"
)

// linksPath は、プロジェクトの結び付けの API のパス。
func linksPath(projectID string) string { return "/api/v1/projects/" + projectID + "/github/links" }

// workloadNamed は、プロジェクトの、名前で探したワークロードを返す(無ければ nil)。
func workloadNamed(user *client, projectID string, name string) map[string]any {
	for _, item := range items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/workloads", nil)) {
		if text(item, "name") == name {
			return item
		}
	}
	return nil
}

// TestGitHub_設定が無ければ機能だけが止まる は、GitHub の設定が無くても backend は動き、接続の状態で「使えない」と分かり、ほかの API は 503 になることを確かめる。
func TestGitHub_設定が無ければ機能だけが止まる(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("nogithub")
	status := user.must(http.StatusOK, "GET", "/api/v1/github/connection", nil)
	if status["available"] != false || status["connected"] != false {
		test.Fatalf("使えないと分かるはずです: %v", status)
	}
	user.must(http.StatusServiceUnavailable, "POST", "/api/v1/github/connection/authorize", nil)
	user.must(http.StatusServiceUnavailable, "GET", "/api/v1/github/repositories", nil)
	user.must(http.StatusServiceUnavailable, "DELETE", "/api/v1/github/connection", nil)
	projectID := user.newProject("p")
	user.must(http.StatusNotFound, "GET", linksPath(projectID)+"/00000000-0000-0000-0000-000000000000", nil)
	user.must(http.StatusOK, "GET", linksPath(projectID), nil)
	if tickError := harness.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
		test.Fatalf("設定が無くても、見回りは何もせず終わります: %v", tickError)
	}
	// 設定が片方だけのときも、止まる。
	partial := newHarnessWith(test, "open", map[string]string{"GITHUB_CLIENT_ID": "only-id"})
	if partial.signup("partial").must(http.StatusOK, "GET", "/api/v1/github/connection", nil)["available"] != false {
		test.Fatal("ID だけでは使えないはずです")
	}
}

// TestGitHub_接続とリポジトリの一覧 は、許可の往復、書き込める公開リポジトリだけの一覧、構成の読み取り、接続の解除を確かめる。
func TestGitHub_接続とリポジトリの一覧(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("yui-user")
	status := user.must(http.StatusOK, "GET", "/api/v1/github/connection", nil)
	if status["available"] != true || status["connected"] != false {
		test.Fatalf("つないでいない状態のはずです: %v", status)
	}
	user.must(http.StatusConflict, "GET", "/api/v1/github/repositories", nil)
	harness.connect(user, githubLogin)
	status = user.must(http.StatusOK, "GET", "/api/v1/github/connection", nil)
	if status["connected"] != true || status["login"] != githubLogin || !strings.Contains(text(status, "permissions_url"), "/settings/connections/applications/"+githubClientID) {
		test.Fatalf("つないだ状態のはずです: %v", status)
	}
	repositories := items(user.must(http.StatusOK, "GET", "/api/v1/github/repositories", nil))
	if len(repositories) != 1 || text(repositories[0], "full_name") != githubRepository {
		test.Fatalf("書き込める公開リポジトリだけのはずです(非公開、アーカイブ、読み取り専用、他人のものを除く): %v", repositories)
	}
	checkSource(test, user)
	checkDisconnect(test, harness, user)
}

// checkSource は、リポジトリの構成の読み取りと、読めないものが 404 になることを確かめる。
func checkSource(test *testing.T, user *client) {
	test.Helper()
	source := user.must(http.StatusOK, "GET", "/api/v1/github/repositories/source?repository="+githubRepository, nil)
	if text(source, "branch") != "main" || text(source, "image") != "ghcr.io/yui/recipe-note/4242" {
		test.Fatalf("構成の読み取り: %v", source)
	}
	ports, _ := source["ports"].(map[string]any)
	if ports["Dockerfile"] != float64(8000) || ports["frontend/Dockerfile"] != float64(3000) {
		test.Fatalf("EXPOSE から推測したポート: %v", ports)
	}
	folders, _ := source["folders"].([]any)
	if len(folders) != 2 {
		test.Fatalf("フォルダー: %v", folders)
	}
	if branches, _ := source["branches"].([]any); len(branches) != 2 {
		test.Fatalf("ブランチ: %v", branches)
	}
	devSource := user.must(http.StatusOK, "GET", "/api/v1/github/repositories/source?repository="+githubRepository+"&branch=dev", nil)
	if text(devSource, "branch") != "dev" {
		test.Fatalf("ブランチを指定して読めるはずです: %v", devSource)
	}
	user.must(http.StatusNotFound, "GET", "/api/v1/github/repositories/source?repository="+githubRepository+"&branch=nothing", nil)
	user.must(http.StatusNotFound, "GET", "/api/v1/github/repositories/source?repository=other/theirs", nil)
	user.must(http.StatusNotFound, "GET", "/api/v1/github/repositories/source?repository=yui/secret-diary", nil)
	user.must(http.StatusNotFound, "GET", "/api/v1/github/repositories/source?repository=../etc/passwd", nil)
}

// checkDisconnect は、接続の解除で、GitHub の側の許可も取り消し、トークンがログに出ないことを確かめる。
func checkDisconnect(test *testing.T, harness *githubHarness, user *client) {
	test.Helper()
	user.must(http.StatusNoContent, "DELETE", "/api/v1/github/connection", nil)
	if !harness.github.Revoked() {
		test.Fatal("GitHub の側の許可も取り消すはずです")
	}
	if user.must(http.StatusOK, "GET", "/api/v1/github/connection", nil)["connected"] != false {
		test.Fatal("解除したら、つないでいない状態に戻るはずです")
	}
	user.must(http.StatusConflict, "DELETE", "/api/v1/github/connection", nil)
	if strings.Contains(harness.logs.String(), "gho_") {
		test.Fatal("GitHub のトークンがログに出ています")
	}
}

// TestGitHub_stateは1回だけでセッションに結び付く は、OAuth の state の使い回し、期限切れ、別の利用者、別のセッション、でたらめな値を断ることを確かめる。
func TestGitHub_stateは1回だけでセッションに結び付く(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("state-user")
	state := harness.authorizeState(user)
	var storedHash string
	if scanError := harness.adminDBFor().QueryRowContext(context.Background(), "SELECT state_hash FROM github_oauth_states").Scan(&storedHash); scanError != nil || storedHash == state {
		test.Fatalf("state は、ハッシュにして持つはずです: %v", scanError)
	}
	if location := harness.callback(user, harness.github.IssueCode(githubLogin), state); !strings.Contains(location, "github=connected") {
		test.Fatalf("1 回目は通るはずです: %s", location)
	}
	if location := harness.callback(user, harness.github.IssueCode(githubLogin), state); !strings.Contains(location, "github=error") {
		test.Fatalf("同じ state の 2 回目は断るはずです: %s", location)
	}
	// 期限切れ。
	expired := harness.authorizeState(user)
	if _, execError := harness.adminDBFor().ExecContext(context.Background(), "UPDATE github_oauth_states SET expires_at = now() - interval '1 minute'"); execError != nil {
		test.Fatal(execError)
	}
	if location := harness.callback(user, harness.github.IssueCode(githubLogin), expired); !strings.Contains(location, "github=error") {
		test.Fatalf("期限切れは断るはずです: %s", location)
	}
	// 別の利用者のセッションで使う(URL を他人に踏ませる)。
	victimState := harness.authorizeState(user)
	attacker := harness.signup("attacker")
	if location := harness.callback(attacker, harness.github.IssueCode("attacker-login"), victimState); !strings.Contains(location, "github=error") {
		test.Fatalf("別の利用者は断るはずです: %s", location)
	}
	if attacker.must(http.StatusOK, "GET", "/api/v1/github/connection", nil)["connected"] != false {
		test.Fatal("他人の state で、つながってはいけません")
	}
	// 同じ利用者の別のセッション(別のブラウザ)で使う。
	sameUserState := harness.authorizeState(user)
	otherBrowser := harness.newClient()
	otherBrowser.must(http.StatusOK, "POST", "/api/v1/auth/login", map[string]string{"user_name": "state-user", "password": "correct-horse-battery-9X"})
	if location := harness.callback(otherBrowser, harness.github.IssueCode(githubLogin), sameUserState); !strings.Contains(location, "github=error") {
		test.Fatalf("別のセッションは断るはずです: %s", location)
	}
	// でたらめな state、コードが空、許可しなかった。
	for _, bad := range []string{"", "x", strings.Repeat("a", 43)} {
		if location := harness.callback(user, harness.github.IssueCode(githubLogin), bad); !strings.Contains(location, "github=error") {
			test.Fatalf("でたらめな state は断るはずです: %q %s", bad, location)
		}
	}
	if location := harness.callback(user, "wrong-code", harness.authorizeState(user)); !strings.Contains(location, "github=error") {
		test.Fatalf("認可コードが無効なら失敗です: %s", location)
	}
}

// flowState は、最初のビルドから入れ替えまでの通しの確認で、段階をまたいで使う値。
type flowState struct {
	// test と harness と user は、試験の道具。projectID と linkID は、作ったもの。
	test      *testing.T
	harness   *githubHarness
	user      *client
	projectID string
	linkID    string
	// token は、正しい知らせの token。secondSHA と thirdSHA は、2 回目と 3 回目のビルドの commit。
	token     string
	secondSHA string
	thirdSHA  string
}

// link は、結び付けの今の姿を読む。
func (state *flowState) link() map[string]any {
	state.test.Helper()
	return state.user.must(http.StatusOK, "GET", linksPath(state.projectID)+"/"+state.linkID, nil)
}

// image は、ワークロードの今のイメージを返す。
func (state *flowState) image() string {
	state.test.Helper()
	return text(workloadNamed(state.user, state.projectID, "diary"), "image")
}

// tickOnce は、見回りを、時刻を変えずに 1 回動かす。
func (state *flowState) tickOnce() {
	state.test.Helper()
	if tickError := state.harness.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
		state.test.Fatal(tickError)
	}
}

// TestGitHub_最初のビルドから入れ替えまで は、作成(workflow の commit)、ビルドの成功と失敗とやり直し、ワークロードの起動、2 回目の push での入れ替え、
// 自動更新の切り替え、新しい版のビルドの失敗、結び付けの解除を、通しで確かめる。
func TestGitHub_最初のビルドから入れ替えまで(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("flow-user")
	state := &flowState{test: test, harness: harness, user: user, projectID: user.newProject("p")}
	harness.connect(user, githubLogin)
	state.create()
	state.waitAndFail()
	state.retryAndStart()
	state.swapOnSecondPush()
	state.toggleAutoUpdate()
	state.failedNewVersion()
	state.unlink()
}

// create は、結び付けを作ると、workflow が 1 つ commit され、ワークロードはまだ無いことを確かめる。
func (state *flowState) create() {
	test, harness := state.test, state.harness
	link := state.user.must(http.StatusCreated, "POST", linksPath(state.projectID), linkBody(nil))
	state.linkID = text(link, "id")
	if text(link, "status") != "building" || link["workload_id"] != nil || text(link, "branch") != "main" || text(link, "workload_name") != "diary" {
		test.Fatalf("作った直後はビルド待ちのはずです: %v", link)
	}
	commits := harness.github.Commits()
	if len(commits) != 1 || commits[0].Path != ".github/workflows/"+githubInstance+"-launchs.yml" || commits[0].Branch != "main" || commits[0].Author != "launchs-bot" {
		test.Fatalf("workflow を 1 つ commit するはずです: %+v", commits)
	}
	if !strings.HasPrefix(commits[0].Content, "# launchs-managed:") || !strings.Contains(commits[0].Content, "LAUNCHS_URL: '"+githubNotifyURL+"'") || strings.Contains(commits[0].Content, githubSecretEnv) {
		test.Fatalf("workflow の中身が違います(.env の値を含めてはいけません):\n%s", commits[0].Content)
	}
	if workloadNamed(state.user, state.projectID, "diary") != nil {
		test.Fatal("最初のビルドが終わるまで、ワークロードは作りません")
	}
}

// waitAndFail は、実行がまだ無い間と、ビルド中は待ち続け、失敗したら、失敗した工程の名前が読めることを確かめる。
func (state *flowState) waitAndFail() {
	test, harness := state.test, state.harness
	harness.tick()
	if got := state.link(); text(got, "status") != "building" || text(got, "build_status") != "" {
		test.Fatalf("実行がまだ無ければ、待ち続けます: %v", got)
	}
	harness.github.StartBuild(githubRepository, "main", harness.github.NextSHA())
	harness.tick()
	if got := state.link(); text(got, "status") != "building" || text(got, "build_status") != "running" {
		test.Fatalf("ビルド中の状態が読めるはずです: %v", got)
	}
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), false, "build")
	harness.tick()
	failed := state.link()
	if text(failed, "status") != "failed" || text(failed, "failed_stage") != "build" || text(failed, "failed_step") != "build" || !strings.Contains(text(failed, "message"), "ビルドに失敗") {
		test.Fatalf("ビルドの失敗と、失敗した手順の名前が読めるはずです: %v", failed)
	}
	if workloadNamed(state.user, state.projectID, "diary") != nil {
		test.Fatal("ビルドに失敗したら、ワークロードを作りません")
	}
}

// retryAndStart は、やり直すと workflow を入れ直し、ビルドが成功するとワークロードとルートができて、秘密が正しく扱われることを確かめる。
func (state *flowState) retryAndStart() {
	test, harness, user := state.test, state.harness, state.user
	retried := user.must(http.StatusOK, "POST", linksPath(state.projectID)+"/"+state.linkID+"/retry", nil)
	if text(retried, "status") != "building" || len(harness.github.Commits()) != 2 || harness.github.Commits()[0].Content == harness.github.Commits()[1].Content {
		test.Fatalf("やり直すと、内容の違う commit が増えるはずです: %v", retried)
	}
	user.must(http.StatusConflict, "POST", linksPath(state.projectID)+"/"+state.linkID+"/retry", nil)
	firstSHA := harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", firstSHA, true, "")
	harness.tick()
	live := state.link()
	workload := workloadNamed(user, state.projectID, "diary")
	if workload == nil || text(live, "status") != "live" || live["workload_id"] != text(workload, "id") || text(live, "commit") != firstSHA {
		test.Fatalf("最初のビルドの後に、ワークロードができるはずです: %v / %v", live, workload)
	}
	if origin, _ := workload["origin"].(map[string]any); text(origin, "kind") != "github" || text(origin, "repository") != githubRepository || workload["database"] != false {
		test.Fatalf("GitHub から作ったものと分かるはずです: %v", workload["origin"])
	}
	if text(workload, "image") != "ghcr.io/yui/recipe-note/4242:"+firstSHA {
		test.Fatalf("イメージは、commit のタグのはずです: %v", workload["image"])
	}
	if cpu, _ := workload["cpu"].(float64); cpu != 0.25 || workload["memory_mb"] != float64(256) || workload["count"] != float64(1) {
		test.Fatalf("大きさ: %v", workload)
	}
	state.checkSecrets(workload)
}

// checkSecrets は、環境変数が名前だけで読めること、秘密として runtime に送ったこと、作る内容を消したこと、ルートができたことを確かめる。
func (state *flowState) checkSecrets(workload map[string]any) {
	test, harness, user := state.test, state.harness, state.user
	if names, _ := workload["env_names"].([]any); len(names) != 1 || names[0] != "SECRET_KEY" {
		test.Fatalf("環境変数は名前だけのはずです: %v", workload["env_names"])
	}
	routes := items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+state.projectID+"/routes", nil))
	if len(routes) != 1 || text(routes[0], "host") != "diary-run.apps.test" {
		test.Fatalf("公開 URL のルートができるはずです: %v", routes)
	}
	if harness.linkColumn("setup_ciphertext", state.linkID) != "<null>" {
		test.Fatal("ワークロードを作ったら、作る内容(環境変数の値)は消すはずです")
	}
	received := harness.fake.receivedSpecs()
	if len(received) != 1 || !strings.Contains(received[0], githubSecretEnv) || !strings.Contains(received[0], `"secret":true`) {
		test.Fatalf("環境変数は、秘密として runtime に送るはずです: %v", received)
	}
	values := user.must(http.StatusOK, "GET", "/api/v1/projects/"+state.projectID+"/workloads/"+text(workload, "id")+"/values", nil)
	if !strings.Contains(toJSON(values), githubSecretEnv) {
		test.Fatalf("値を読む専用の API は、値を返すはずです: %v", values)
	}
}

// swapOnSecondPush は、2 回目の push の知らせで、すぐ見回り、イメージだけを入れ替えることを確かめる。
func (state *flowState) swapOnSecondPush() {
	test, harness := state.test, state.harness
	state.secondSHA = harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", state.secondSHA, true, "")
	state.token = harness.github.SignToken(harness.claims("main"))
	if status := harness.hook("Bearer " + state.token); status != http.StatusAccepted {
		test.Fatalf("正しい知らせは 202 のはずです: %d", status)
	}
	if dueNow := harness.linkColumn("next_check_at <= now()", state.linkID); dueNow != "true" {
		test.Fatalf("知らせが届いたら、すぐ見回る対象になるはずです: %s", dueNow)
	}
	state.tickOnce()
	replaced := workloadNamed(state.user, state.projectID, "diary")
	if text(replaced, "image") != "ghcr.io/yui/recipe-note/4242:"+state.secondSHA || replaced["spec_version"] != float64(2) {
		test.Fatalf("2 回目の push で、イメージだけが入れ替わるはずです: %v", replaced)
	}
	specs := items(state.user.must(http.StatusOK, "GET", "/api/v1/projects/"+state.projectID+"/specs", nil))
	if len(specs) != 1 || specs[0]["image"] != replaced["image"] || specs[0]["version"] != float64(2) {
		test.Fatalf("push で、spec も新しい版になるはずです: %v", specs)
	}
	if names, _ := replaced["env_names"].([]any); len(names) != 1 {
		test.Fatalf("イメージ以外(環境変数)は変わらないはずです: %v", replaced)
	}
	if got := state.link(); text(got, "commit") != state.secondSHA || text(got, "status") != "live" {
		test.Fatalf("反映した commit が読めるはずです: %v", got)
	}
}

// toggleAutoUpdate は、自動更新を切ると入れ替わらず、入れ直すとすぐ入れ替わることを確かめる。
func (state *flowState) toggleAutoUpdate() {
	test, harness, user := state.test, state.harness, state.user
	linkPath := linksPath(state.projectID) + "/" + state.linkID
	if off := user.must(http.StatusOK, "PATCH", linkPath, map[string]any{"auto_update": false}); off["auto_update"] != false {
		test.Fatalf("自動更新を切れるはずです: %v", off)
	}
	state.thirdSHA = harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", state.thirdSHA, true, "")
	harness.tick()
	if state.image() != "ghcr.io/yui/recipe-note/4242:"+state.secondSHA {
		test.Fatal("自動更新が切れているときは、入れ替えてはいけません")
	}
	user.must(http.StatusOK, "PATCH", linkPath, map[string]any{"auto_update": true})
	state.tickOnce()
	if state.image() != "ghcr.io/yui/recipe-note/4242:"+state.thirdSHA {
		test.Fatal("自動更新を入れ直したら、すぐ入れ替わるはずです")
	}
	user.must(http.StatusBadRequest, "PATCH", linkPath, map[string]any{})
}

// failedNewVersion は、新しい版のビルドが失敗しても、前の版が動き続け、理由が読めることを確かめる。
func (state *flowState) failedNewVersion() {
	test, harness := state.test, state.harness
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), false, "push")
	harness.tick()
	got := state.link()
	if text(got, "status") != "live" || !strings.Contains(text(got, "message"), "前の版が動いています") || state.image() != "ghcr.io/yui/recipe-note/4242:"+state.thirdSHA {
		test.Fatalf("新しい版が失敗しても、前の版が動き続けるはずです: %v", got)
	}
}

// unlink は、解除してもワークロードが残り、これからの知らせは断ることと、秘密がログに出ていないことを確かめる。
func (state *flowState) unlink() {
	test, harness := state.test, state.harness
	state.user.must(http.StatusNoContent, "DELETE", linksPath(state.projectID)+"/"+state.linkID, nil)
	state.user.must(http.StatusNotFound, "GET", linksPath(state.projectID)+"/"+state.linkID, nil)
	if workloadNamed(state.user, state.projectID, "diary") == nil {
		test.Fatal("解除しても、ワークロードは残るはずです")
	}
	if status := harness.hook("Bearer " + state.token); status != http.StatusUnauthorized {
		test.Fatalf("結び付けが無い知らせは 401 のはずです: %d", status)
	}
	for _, secret := range []string{githubSecretEnv, "gho_", githubClientSecret} {
		if strings.Contains(harness.logs.String(), secret) {
			test.Fatalf("秘密の値がログに出ています: %s", secret)
		}
	}
}

// TestGitHub_知らせの検証 は、偽の署名、別のリポジトリ、別の workflow、別のブランチ、期限切れ、別の宛先を断り、正しいものだけを受けることを確かめる。
func TestGitHub_知らせの検証(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("hook-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(map[string]any{"public": nil}))
	linkID := text(link, "id")
	// 知らせの前の、見回りの時刻(まだ先)。
	if _, execError := harness.adminDBFor().ExecContext(context.Background(), "UPDATE github_links SET next_check_at = now() + interval '1 hour'"); execError != nil {
		test.Fatal(execError)
	}
	notDue := func() {
		test.Helper()
		if harness.linkColumn("next_check_at > now() + interval '30 minutes'", linkID) != "true" {
			test.Fatal("断った知らせで、見回りの時刻が変わってはいけません")
		}
	}
	good := harness.claims("main")
	with := func(change func(claims *githubClaims)) string {
		claims := good
		change(&claims)
		return "Bearer " + harness.github.SignToken(claims)
	}
	cases := []struct {
		name          string
		authorization string
	}{
		{"Authorization が無い", ""},
		{"Bearer ではない", "Basic abc"},
		{"token が空", "Bearer "},
		{"token ではない文字列", "Bearer not-a-token"},
		{"偽の署名(別の鍵)", "Bearer " + harness.github.SignTokenWithOtherKey(good)},
		{"別のリポジトリ", with(func(claims *githubClaims) { claims.RepositoryID = 9999 })},
		{"別の workflow", with(func(claims *githubClaims) {
			claims.WorkflowRef = githubRepository + "/.github/workflows/ci.yml@refs/heads/main"
		})},
		{"別の PaaS の workflow", with(func(claims *githubClaims) {
			claims.WorkflowRef = githubRepository + "/.github/workflows/other-launchs.yml@refs/heads/main"
		})},
		{"別のブランチ", with(func(claims *githubClaims) {
			claims.WorkflowRef = githubRepository + "/.github/workflows/" + githubInstance + "-launchs.yml@refs/heads/dev"
			claims.Ref = "refs/heads/dev"
		})},
		{"ref が workflow の ref と違う", with(func(claims *githubClaims) { claims.Ref = "refs/heads/dev" })},
		{"タグ", with(func(claims *githubClaims) {
			claims.WorkflowRef = githubRepository + "/.github/workflows/" + githubInstance + "-launchs.yml@refs/tags/v1"
			claims.Ref = "refs/tags/v1"
		})},
		{"期限切れ", with(func(claims *githubClaims) { claims.Expires = time.Now().Add(-time.Hour) })},
		{"別の宛先(audience)", with(func(claims *githubClaims) { claims.Audience = "https://other-paas.test" })},
		{"別の発行元", with(func(claims *githubClaims) { claims.Issuer = "https://evil.test" })},
	}
	for _, testCase := range cases {
		if status := harness.hook(testCase.authorization); status != http.StatusUnauthorized {
			test.Errorf("%s: 401 のはずが %d でした", testCase.name, status)
		}
		notDue()
	}
	if status := harness.hook("Bearer " + harness.github.SignToken(good)); status != http.StatusAccepted {
		test.Fatalf("正しい知らせは通るはずです: %d", status)
	}
	if harness.linkColumn("next_check_at <= now()", linkID) != "true" || harness.linkColumn("notified_at IS NOT NULL", linkID) != "true" {
		test.Fatal("正しい知らせで、すぐ見回る対象になるはずです")
	}
	if got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+linkID, nil); text(got, "status") != "building" {
		test.Fatalf("知らせは、状態を書き換えてはいけません: %v", got)
	}
}

// githubClaims は、偽の token の中身の別名(テストを短く書くため)。
type githubClaims = githubfake.ActionsClaims

// TestGitHub_作る前の確認 は、何かを作る前に、入力、構成、名前、公開名、上限、ほかの workflow を確かめて断り、commit も記録も残さないことを確かめる。
func TestGitHub_作る前の確認(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("check-user")
	projectID := user.newProject("p")
	user.must(http.StatusConflict, "POST", linksPath(projectID), linkBody(nil))
	harness.connect(user, githubLogin)
	base := "/api/v1/projects/" + projectID
	user.must(http.StatusAccepted, "POST", base+"/workloads", workloadBody("taken"))
	other := harness.signup("check-other")
	otherProject := other.newProject("p")
	other.must(http.StatusAccepted, "POST", "/api/v1/projects/"+otherProject+"/workloads", workloadBody("web"))
	other.must(http.StatusAccepted, "POST", "/api/v1/projects/"+otherProject+"/routes",
		map[string]any{"name": "popular", "path": "/", "workload_id": text(items(other.must(http.StatusOK, "GET", "/api/v1/projects/"+otherProject+"/workloads", nil))[0], "id"), "port": "http"})
	volume := user.must(http.StatusAccepted, "POST", base+"/volumes", map[string]any{"name": "diary-data", "size_mb": 1024})
	_ = volume
	cases := []struct {
		name      string
		overrides map[string]any
		want      int
	}{
		{"名前が大文字", map[string]any{"name": "Diary"}, http.StatusBadRequest},
		{"名前がすでにある", map[string]any{"name": "taken"}, http.StatusConflict},
		{"ボリュームの名前がすでにある", map[string]any{"data": []map[string]any{{"path": "/data", "size_mb": 1024}}}, http.StatusConflict},
		{"公開 URL の名前を、ほかの人が使っている", map[string]any{"public": map[string]any{"port": 80, "host": "popular"}}, http.StatusConflict},
		{"公開 URL の名前が不正", map[string]any{"public": map[string]any{"port": 80, "host": "A_B"}}, http.StatusBadRequest},
		{"ポートが範囲外", map[string]any{"public": map[string]any{"port": 99999}}, http.StatusBadRequest},
		{"CPU が範囲外", map[string]any{"cpu": 9}, http.StatusBadRequest},
		{"メモリが範囲外", map[string]any{"memory_mb": 10}, http.StatusBadRequest},
		{"環境変数の名前が不正", map[string]any{"env": []map[string]string{{"name": "1BAD", "value": "x"}}}, http.StatusBadRequest},
		{"ボリュームが 1024 の倍数でない", map[string]any{"name": "other", "data": []map[string]any{{"path": "/data", "size_mb": 1500}}}, http.StatusBadRequest},
		{"ボリュームが 1 つの上限を超える", map[string]any{"name": "other", "data": []map[string]any{{"path": "/data", "size_mb": 6144}}}, http.StatusConflict},
		{"ない既存のボリューム", map[string]any{"name": "other", "data": []map[string]any{{"path": "/data", "volume_id": "00000000-0000-0000-0000-000000000000"}}}, http.StatusNotFound},
		{"他人のリポジトリ", map[string]any{"repository": "other/theirs"}, http.StatusNotFound},
		{"非公開のリポジトリ", map[string]any{"repository": "yui/secret-diary"}, http.StatusNotFound},
		{"ないブランチ", map[string]any{"branch": "nothing"}, http.StatusNotFound},
		{"危ない名前のブランチ", map[string]any{"branch": "main\"; run: id"}, http.StatusBadRequest},
		{"ブランチにワイルドカード", map[string]any{"branch": "*"}, http.StatusBadRequest},
		{"構成に無いフォルダー", map[string]any{"folder": "backend"}, http.StatusBadRequest},
		{"危ない名前のフォルダー", map[string]any{"folder": "$(id)"}, http.StatusBadRequest},
		{"構成に無い Dockerfile", map[string]any{"dockerfile": "Dockerfile.prod"}, http.StatusBadRequest},
		{"知らない組み立て方", map[string]any{"method": "magic"}, http.StatusBadRequest},
		{"知らない項目", map[string]any{"token": "x"}, http.StatusBadRequest},
	}
	for _, testCase := range cases {
		status, payload := user.call("POST", linksPath(projectID), linkBody(testCase.overrides))
		if status != testCase.want {
			test.Errorf("%s: %d を期待しましたが %d でした: %s", testCase.name, testCase.want, status, payload)
		}
	}
	if len(harness.github.Commits()) != 0 {
		test.Fatalf("断ったものは、workflow を commit してはいけません: %+v", harness.github.Commits())
	}
	checkPreflight(test, harness, user, projectID)
}

// checkPreflight は、上限、ほかの人の workflow、GitHub が書き込みを断ったとき、同じリポジトリの二重の結び付けを、何も残さずに断ることを確かめる。
func checkPreflight(test *testing.T, harness *githubHarness, user *client, projectID string) {
	test.Helper()
	if items(user.must(http.StatusOK, "GET", linksPath(projectID), nil)) == nil || len(items(user.must(http.StatusOK, "GET", linksPath(projectID), nil))) != 0 {
		test.Fatal("断ったものは、記録を残してはいけません")
	}
	// 上限。
	harness.setLimit("max_cpu_millis", 100)
	if status, payload := user.call("POST", linksPath(projectID), linkBody(nil)); status != http.StatusConflict || !strings.Contains(string(payload), "quota_exceeded") {
		test.Fatalf("上限を超えるときは、作る前に 409 のはずです: %d %s", status, payload)
	}
	harness.setLimit("max_cpu_millis", 10000)
	if len(harness.github.Commits()) != 0 {
		test.Fatal("上限で断ったものは、commit してはいけません")
	}
	// ほかの人の workflow があれば、上書きしない。
	harness.github.AddRepo(harness.repo)
	repo := harness.repo
	repo.Branches = map[string]map[string]string{"main": {"Dockerfile": "FROM x", ".github/workflows/" + githubInstance + "-launchs.yml": "name: mine\n"}}
	harness.github.AddRepo(repo)
	if status, payload := user.call("POST", linksPath(projectID), linkBody(nil)); status != http.StatusConflict || !strings.Contains(string(payload), "workflow_exists") {
		test.Fatalf("印の無い workflow は、上書きしません: %d %s", status, payload)
	}
	if len(harness.github.Commits()) != 0 || len(items(user.must(http.StatusOK, "GET", linksPath(projectID), nil))) != 0 {
		test.Fatal("上書きを断ったときは、記録を残してはいけません")
	}
	// 書き込みを GitHub が断ったとき。
	harness.github.AddRepo(harness.repo)
	harness.github.Fail("PUT /repos/", http.StatusForbidden)
	if status, payload := user.call("POST", linksPath(projectID), linkBody(nil)); status != http.StatusConflict || !strings.Contains(string(payload), "github_forbidden") {
		test.Fatalf("GitHub が書き込みを断ったら 409 のはずです: %d %s", status, payload)
	}
	if len(items(user.must(http.StatusOK, "GET", linksPath(projectID), nil))) != 0 {
		test.Fatal("commit できなかったときは、記録を残してはいけません")
	}
	harness.github.Fail("PUT /repos/", 0)
	checkSharedRepository(test, harness, user, projectID)
}

// checkSharedRepository は、同じリポジトリを何件でも結び付けられることと、workflow のファイルを共有することを確かめる。
func checkSharedRepository(test *testing.T, harness *githubHarness, user *client, projectID string) {
	test.Helper()
	// 同じリポジトリは、組み立て方が同じなら何件でも結び付けられる。workflow のファイルは 1 つなので、違う組み立て方は断る。
	user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	different := linkBody(map[string]any{"name": "different", "method": "railpack", "dockerfile": nil})
	if status, payload := user.call("POST", linksPath(projectID), different); status != http.StatusConflict || !strings.Contains(string(payload), "build_settings_differ") {
		test.Fatalf("違う組み立て方は断るはずです: %d %s", status, payload)
	}
	// ビルドが成功した後は、同じ中身のファイルがあるので、commit を増やさずに、そのビルドを使う。
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	commits := len(harness.github.Commits())
	again := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(map[string]any{"name": "again"}))
	if len(harness.github.Commits()) != commits {
		test.Fatal("同じ中身のファイルがあるときは、commit しないはずです")
	}
	harness.tick()
	if got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(again, "id"), nil); text(got, "status") == "building" {
		test.Fatalf("すでにあるビルドを使うはずです: %v", got)
	}
}

// TestGitHub_データと内部の通信 は、ボリュームの作成とつなぎ、設定ファイル、内部の通信のポートまでを、最初のビルドの後に作ることを確かめる。
func TestGitHub_データと内部の通信(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("data-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	base := "/api/v1/projects/" + projectID
	existing := user.must(http.StatusAccepted, "POST", base+"/volumes", map[string]any{"name": "shared-files", "size_mb": 2048})
	body := linkBody(map[string]any{"public": nil, "internal": map[string]any{"port": 5432, "protocol": "tcp"}, "cpu": 0.5, "memory_mb": 512,
		"files":  []map[string]string{{"path": "/etc/app/app.conf", "content": "key=file-secret-content"}},
		"method": "railpack", "dockerfile": nil, "folder": "frontend",
		"data": []map[string]any{{"path": "/app/uploads", "size_mb": 1024}, {"path": "/app/shared", "volume_id": text(existing, "id")}}})
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), body)
	if !strings.Contains(harness.github.Commits()[0].Content, "BUILD_CONTEXT: './frontend'") || !strings.Contains(harness.github.Commits()[0].Content, "BUILD_METHOD: 'railpack'") {
		test.Fatalf("フォルダーと Railpack が workflow に入るはずです: %s", harness.github.Commits()[0].Content)
	}
	if len(items(user.must(http.StatusOK, "GET", base+"/volumes", nil))) != 1 {
		test.Fatal("ボリュームも、最初のビルドが終わってから作ります")
	}
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	harness.tick()
	if got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(link, "id"), nil); text(got, "status") != "live" {
		test.Fatalf("起動するはずです: %v", got)
	}
	checkDeployedData(test, harness, user, projectID)
}

// checkDeployedData は、ボリューム 2 つ、内部のポート、設定ファイルができ、ルートが無いことを確かめる。
func checkDeployedData(test *testing.T, harness *githubHarness, user *client, projectID string) {
	test.Helper()
	base := "/api/v1/projects/" + projectID
	workload := workloadNamed(user, projectID, "diary")
	mounts, _ := workload["mounts"].([]any)
	ports, _ := workload["ports"].([]any)
	if len(mounts) != 2 || len(ports) != 1 || items(user.must(http.StatusOK, "GET", base+"/volumes", nil))[0] == nil || len(items(user.must(http.StatusOK, "GET", base+"/volumes", nil))) != 2 {
		test.Fatalf("ボリューム 2 つをつなぎ、内部のポートを持つはずです: %v", workload)
	}
	if len(items(user.must(http.StatusOK, "GET", base+"/routes", nil))) != 0 {
		test.Fatal("公開しないなら、ルートは作りません")
	}
	var found bool
	for _, volume := range items(user.must(http.StatusOK, "GET", base+"/volumes", nil)) {
		if text(volume, "name") == "diary-data" && volume["size_mb"] == float64(1024) {
			found = true
		}
	}
	if !found {
		test.Fatal("新しいボリューム(ワークロードの名前-data)ができるはずです")
	}
	if paths, _ := workload["file_paths"].([]any); len(paths) != 1 {
		test.Fatalf("設定ファイル: %v", workload["file_paths"])
	}
	if strings.Contains(harness.github.Commits()[0].Content, "file-secret-content") {
		test.Fatal("設定ファイルの中身を commit してはいけません")
	}
}

// TestGitHub_作る段階の失敗とやり直し は、ビルドの後に上限を超えていたとき、作る段階で失敗し、上限を直してからやり直すと、ビルドをやり直さずに起動することを確かめる。
func TestGitHub_作る段階の失敗とやり直し(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("deploy-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(map[string]any{"data": []map[string]any{{"path": "/data", "size_mb": 1024}}}))
	linkID := text(link, "id")
	// ビルドの間に、ほかのもので、上限を使い切った。
	harness.setLimit("max_workloads", 0)
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	harness.tick()
	failed := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+linkID, nil)
	if text(failed, "status") != "failed" || text(failed, "failed_stage") != "deploy" || !strings.Contains(text(failed, "message"), "上限") || workloadNamed(user, projectID, "diary") != nil {
		test.Fatalf("作る段階の失敗と理由が読めるはずです: %v", failed)
	}
	commitsBefore := len(harness.github.Commits())
	harness.setLimit("max_workloads", 20)
	retried := user.must(http.StatusOK, "POST", linksPath(projectID)+"/"+linkID+"/retry", nil)
	if text(retried, "status") != "deploying" || len(harness.github.Commits()) != commitsBefore {
		test.Fatalf("作る段階のやり直しは、ビルドをやり直しません: %v", retried)
	}
	if tickError := harness.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
		test.Fatal(tickError)
	}
	if got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+linkID, nil); text(got, "status") != "live" || workloadNamed(user, projectID, "diary") == nil {
		test.Fatalf("やり直しで起動するはずです: %v", got)
	}
	volumes := items(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID+"/volumes", nil))
	if len(volumes) != 1 {
		test.Fatalf("ボリュームは 1 つだけのはずです(やり直しで増やさない): %v", volumes)
	}
}

// TestGitHub_公開されないイメージは待つ は、ビルドが成功しても、イメージが公開されるまでは起動しないことを確かめる。
func TestGitHub_公開されないイメージは待つ(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("pull-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	sha := harness.github.NextSHA()
	harness.github.Build(githubRepository, "main", sha, true, "")
	harness.github.HideImage("yui/recipe-note/4242:" + sha)
	harness.tick()
	if got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(link, "id"), nil); text(got, "status") != "building" || workloadNamed(user, projectID, "diary") != nil {
		test.Fatalf("取得できないイメージでは、起動しないはずです: %v", got)
	}
}

// TestGitHub_見回りは1つだけが動く は、同時に見回りを動かしても、ワークロードを 1 つしか作らないことを確かめる(DB のロックで 1 つに決める)。
func TestGitHub_見回りは1つだけが動く(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("lock-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	harness.makeDue()
	var group sync.WaitGroup
	for range 6 {
		group.Add(1)
		go func() {
			defer group.Done()
			if tickError := harness.app.GitHub.Patrol.Tick(context.Background()); tickError != nil {
				test.Errorf("見回りが失敗しました: %v", tickError)
			}
		}()
	}
	group.Wait()
	if harness.fake.workloadCount() != 1 {
		test.Fatalf("ワークロードは 1 つだけのはずです: %d", harness.fake.workloadCount())
	}
}

// TestGitHub_他人のものは404 は、他の利用者が、結び付けを、どの API からも触れず 404 になることと、他人のプロジェクトには作れないことを確かめる。
func TestGitHub_他人のものは404(test *testing.T) {
	harness := newGitHubHarness(test)
	owner := harness.signup("owner-user")
	projectID := owner.newProject("p")
	harness.connect(owner, githubLogin)
	link := owner.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	linkPath := linksPath(projectID) + "/" + text(link, "id")
	other := harness.signup("other-user")
	otherProject := other.newProject("p")
	harness.connect(other, "other-person")
	targets := []struct {
		method, path string
		body         any
	}{
		{"GET", linksPath(projectID), nil}, {"POST", linksPath(projectID), linkBody(map[string]any{"repository": "other/theirs", "dockerfile": "Dockerfile"})},
		{"GET", linkPath, nil}, {"PATCH", linkPath, map[string]any{"auto_update": false}}, {"POST", linkPath + "/retry", nil}, {"DELETE", linkPath, nil},
		// 自分のプロジェクトの下で、他人の結び付けの ID を指す。
		{"GET", linksPath(otherProject) + "/" + text(link, "id"), nil}, {"PATCH", linksPath(otherProject) + "/" + text(link, "id"), map[string]any{"auto_update": false}},
		{"POST", linksPath(otherProject) + "/" + text(link, "id") + "/retry", nil}, {"DELETE", linksPath(otherProject) + "/" + text(link, "id"), nil},
	}
	for _, target := range targets {
		if status, payload := other.call(target.method, target.path, target.body); status != http.StatusNotFound {
			test.Errorf("%s %s: 404 のはずが %d でした: %s", target.method, target.path, status, payload)
		}
	}
	if got := owner.must(http.StatusOK, "GET", linkPath, nil); got["auto_update"] != true {
		test.Fatalf("他人の操作で変わってはいけません: %v", got)
	}
	// ログインしていなければ 401。
	anonymous := harness.newClient()
	for _, path := range []string{"/api/v1/github/connection", "/api/v1/github/repositories", linkPath} {
		if status, _ := anonymous.call("GET", path, nil); status != http.StatusUnauthorized {
			test.Errorf("%s: 401 のはずが %d でした", path, status)
		}
	}
	// Origin の無い変更の要求は、知らせ以外は断る。
	if status, _ := owner.do("POST", linksPath(projectID), linkBody(nil), ""); status != http.StatusForbidden {
		test.Errorf("Origin が無い要求は 403 のはずが %d でした", status)
	}
}

// TestGitHub_結び付けはspecに付く は、ワークロードを消しても結び付けは spec に残り、spec を消すと、見回りが結び付けも片付けることを確かめる。
func TestGitHub_結び付けはspecに付く(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("gone-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	harness.tick()
	base := "/api/v1/projects/" + projectID
	workload := workloadNamed(user, projectID, "diary")
	user.must(http.StatusAccepted, "DELETE", base+"/workloads/"+text(workload, "id"), nil)
	harness.tick()
	linkPath := linksPath(projectID) + "/" + text(link, "id")
	kept := user.must(http.StatusOK, "GET", linkPath, nil)
	user.must(http.StatusNoContent, "DELETE", base+"/specs/"+text(kept, "spec_id"), nil)
	harness.tick()
	user.must(http.StatusNotFound, "GET", linkPath, nil)
}

// TestGitHub_GitHubの接続が切れたら理由を出す は、GitHub の許可が取り消されたとき、見回りが理由を残し、つなぎ直すと続きから進むことを確かめる。
func TestGitHub_GitHubの接続が切れたら理由を出す(test *testing.T) {
	harness := newGitHubHarness(test)
	user := harness.signup("revoked-user")
	projectID := user.newProject("p")
	harness.connect(user, githubLogin)
	link := user.must(http.StatusCreated, "POST", linksPath(projectID), linkBody(nil))
	user.must(http.StatusNoContent, "DELETE", "/api/v1/github/connection", nil)
	harness.tick()
	got := user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(link, "id"), nil)
	if text(got, "status") != "failed" || text(got, "failed_stage") != "build" || !strings.Contains(text(got, "message"), "つなぎ直して") {
		test.Fatalf("接続が切れた理由が読めるはずです: %v", got)
	}
	harness.connect(user, githubLogin)
	harness.github.Build(githubRepository, "main", harness.github.NextSHA(), true, "")
	harness.tick()
	if got = user.must(http.StatusOK, "GET", linksPath(projectID)+"/"+text(link, "id"), nil); text(got, "status") != "live" {
		test.Fatalf("つなぎ直して、新しいビルドがあれば、続きから進むはずです: %v", got)
	}
}
