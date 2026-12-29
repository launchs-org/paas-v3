//go:build apitest

package apitest

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// buildEnvironment は、基盤でのビルドを使える設定。
func buildEnvironment(test *testing.T) map[string]string {
	test.Helper()
	key, keyError := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if keyError != nil {
		test.Fatal(keyError)
	}
	encoded, marshalError := x509.MarshalPKCS8PrivateKey(key)
	if marshalError != nil {
		test.Fatal(marshalError)
	}
	return map[string]string{"REGISTRY_PUSH_HOST": "registry.svc:5000", "REGISTRY_PULL_HOST": "localhost:30501", "REGISTRY_INSECURE": "true",
		"REGISTRY_TOKEN_KEY": base64.StdEncoding.EncodeToString(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: encoded}))}
}

// TestBuilds_ビルドしてspecを作り認証情報を付けて起動する は、秘密が push の step にだけ渡ることと、結果が spec になることを確かめる。
func TestBuilds_ビルドしてspecを作り認証情報を付けて起動する(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	digest := "sha256:" + strings.Repeat("a", 64)
	harness.fake.stepOutputs = map[string]string{"push": digest + " " + strings.Repeat("b", 40)}
	user := harness.signup("build-owner")
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web",
		"ports": []map[string]any{{"name": "http", "port": 8080, "protocol": "http"}}})
	build, _ := created["build"].(map[string]any)
	run, _ := created["run"].(map[string]any)
	buildID := text(build, "id")

	checkBuildSteps(test, harness.fake.pipelineRequests[0])

	// 組み込みは、変えることも消すこともできない。
	pipeline := base + "/pipelines/" + buildID
	user.must(http.StatusConflict, "DELETE", pipeline, nil)
	user.must(http.StatusConflict, "PUT", pipeline, map[string]any{"name": "x", "steps": []any{}})

	// 他人には、登録も実行も見えない。
	other := harness.signup("build-other")
	other.must(http.StatusNotFound, "GET", base+"/builds", nil)
	other.must(http.StatusNotFound, "DELETE", base+"/builds/"+buildID, nil)
	other.must(http.StatusNotFound, "GET", pipeline+"/runs/"+text(run, "id"), nil)

	// 3 つの step を終わらせると、spec ができる。
	runtimeID := ""
	for id := range harness.fake.pipelines {
		runtimeID = id
	}
	for range 3 {
		harness.fake.finishStep(runtimeID, 0)
	}
	user.must(http.StatusOK, "GET", pipeline+"/runs/"+text(run, "id"), nil)
	harness.app.Builds.Publish(context.Background())
	listed := items(user.must(http.StatusOK, "GET", base+"/builds", nil))
	specID := text(listed[0], "spec_id")
	spec := user.must(http.StatusOK, "GET", base+"/specs/"+specID, nil)
	want := "localhost:30501/" + projectID + "/" + buildID + "@" + digest
	if text(spec, "image") != want || text(spec, "name") != "web" {
		test.Fatalf("spec が違います: %v", spec)
	}

	// 起動すると、そのプロジェクトの pull の認証情報が付く。応答には出ない。
	workload := user.must(http.StatusAccepted, "POST", base+"/specs/"+specID+"/launch", map[string]any{"name": "web", "count": 1})
	auth := harness.fake.pullAuth
	if auth == nil || auth.Username != "p-"+projectID || auth.Password == "" {
		test.Fatal("認証情報が付いていません")
	}
	if encoded, _ := json.Marshal(workload); strings.Contains(string(encoded), auth.Password) || strings.Contains(harness.logs.String(), auth.Password) {
		test.Fatal("パスワードが漏れています")
	}
	checkTokenEndpoint(test, harness, projectID+"/"+buildID, auth)

	user.must(http.StatusNoContent, "DELETE", base+"/builds/"+buildID, nil)
	user.must(http.StatusOK, "GET", base+"/specs/"+specID, nil)
}

// checkBuildSteps は、profile と秘密が、決まった step にだけ付くことを確かめる。
func checkBuildSteps(test *testing.T, sent runtime.CreatePipelineRequest) {
	test.Helper()
	if len(sent.Steps) != 3 || sent.Steps[1].Spec.Profile != "rootless_build" || sent.Steps[0].Spec.Profile != "" || sent.Steps[2].Spec.Profile != "" {
		test.Fatalf("step が違います: %+v", sent.Steps)
	}
	// 利用者のコードが動く build と、fetch には、ファイル(秘密)を渡さない。
	if len(sent.Steps[0].Spec.Files)+len(sent.Steps[1].Spec.Files) != 0 || len(sent.Steps[2].Spec.Files) != 1 || !sent.Steps[2].Spec.Files[0].Secret {
		test.Fatalf("秘密の渡し方が違います: %+v", sent.Steps)
	}
	for _, step := range sent.Steps {
		if step.Spec.Retries == nil || *step.Spec.Retries != 0 {
			test.Fatalf("やり直さないはずです: %+v", step)
		}
	}
}

// checkTokenEndpoint は、token の口が、正しいパスワードにだけ、自分のリポジトリの pull を返すことを確かめる。
func checkTokenEndpoint(test *testing.T, harness *harness, own string, auth *runtime.ImagePullAuth) {
	test.Helper()
	ask := func(method string, secret string, repository string) (int, string) {
		request, requestError := http.NewRequestWithContext(context.Background(), method, harness.server.URL+"/api/v1/registry/token?service=paas-registry&scope=repository:"+repository+":pull,push", nil)
		if requestError != nil {
			test.Fatal(requestError)
		}
		request.SetBasicAuth(auth.Username, secret)
		response, doError := http.DefaultClient.Do(request)
		if doError != nil {
			test.Fatal(doError)
		}
		defer func() { _ = response.Body.Close() }()
		payload, _ := io.ReadAll(response.Body)
		return response.StatusCode, string(payload)
	}
	claimsOf := func(payload string) string {
		var body struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal([]byte(payload), &body)
		parts := strings.Split(body.Token, ".")
		if len(parts) != 3 {
			test.Fatalf("token の形が違います: %s", payload)
		}
		claims, _ := base64.RawURLEncoding.DecodeString(parts[1])
		return string(claims)
	}
	if status, _ := ask("GET", "wrong", own); status != http.StatusUnauthorized {
		test.Fatalf("誤ったパスワードが通りました: %d", status)
	}
	// containerd は先に POST を試すので、403 ではなく 405 を返す。
	if status, _ := ask("POST", auth.Password, own); status != http.StatusMethodNotAllowed {
		test.Fatalf("POST は 405 のはずです: %d", status)
	}
	status, payload := ask("GET", auth.Password, own)
	if claims := claimsOf(payload); status != http.StatusOK || !strings.Contains(claims, `"actions":["pull"]`) || strings.Contains(claims, "push") {
		test.Fatalf("自分の pull が違います: %d %s", status, claims)
	}
	if _, payload := ask("GET", auth.Password, "someone/else"); !strings.Contains(claimsOf(payload), `"access":[]`) {
		test.Fatal("他のプロジェクトの権限が出ました")
	}
}

// TestBuilds_設定が無ければ使えない は、レジストリの設定が無い PaaS では、登録できないことを確かめる。
func TestBuilds_設定が無ければ使えない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("build-none")
	base := "/api/v1/projects/" + user.newProject("p")
	if user.must(http.StatusOK, "GET", base+"/builds", nil)["available"] != false {
		test.Fatal("使えないはずです")
	}
	user.must(http.StatusConflict, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	user.must(http.StatusNotFound, "GET", "/api/v1/registry/token", nil)
}

// TestBuilds_入れ替えに失敗したら間隔を空けて回数まで試して理由を出す は、反映の失敗が画面に出て、成功済みのワークロードに重ねて送らず、
// 決まった回数であきらめることを確かめる。
func TestBuilds_入れ替えに失敗したら間隔を空けて回数まで試して理由を出す(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	user := harness.signup("build-retry")
	base := "/api/v1/projects/" + user.newProject("p")
	// buildOnce は、実行中の回の 3 つの step を成功で終わらせて、結果を記録する。
	buildOnce := func(buildID string, runID string, digit string) {
		harness.fake.stepOutputs = map[string]string{"push": "sha256:" + strings.Repeat(digit, 64) + " " + strings.Repeat("b", 40)}
		runtimeID := harness.fake.livePipelines()[0].ID
		for range 3 {
			harness.fake.finishStep(runtimeID, 0)
		}
		user.must(http.StatusOK, "GET", base+"/pipelines/"+buildID+"/runs/"+runID, nil)
		harness.app.Builds.Publish(context.Background())
	}
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	build, _ := created["build"].(map[string]any)
	run, _ := created["run"].(map[string]any)
	buildID := text(build, "id")
	buildOnce(buildID, text(run, "id"), "a")
	specID := text(items(user.must(http.StatusOK, "GET", base+"/builds", nil))[0], "spec_id")
	broken := text(user.must(http.StatusAccepted, "POST", base+"/specs/"+specID+"/launch", map[string]any{"name": "a-broken", "count": 1}), "id")
	healthy := text(user.must(http.StatusAccepted, "POST", base+"/specs/"+specID+"/launch", map[string]any{"name": "b-healthy", "count": 1}), "id")
	sent := func(workloadID string) int {
		harness.fake.mutex.Lock()
		defer harness.fake.mutex.Unlock()
		return len(harness.fake.specs[workloadID])
	}
	before := sent(healthy)

	// 前の回の runtime の側を片付けてから、次のビルドをする。
	harness.exec("UPDATE pipeline_runs SET finished_at = now() - interval '5 minutes'")
	if patrolError := harness.app.Pipelines.Patrol(context.Background()); patrolError != nil {
		test.Fatal(patrolError)
	}
	harness.fake.force("/api/v1/workloads/"+broken+"/specs", http.StatusInternalServerError)
	second := user.must(http.StatusAccepted, "POST", base+"/pipelines/"+buildID+"/runs", nil)
	buildOnce(buildID, text(second, "id"), "c")
	publishError := func() string {
		return text(items(user.must(http.StatusOK, "GET", base+"/builds", nil))[0], "publish_error")
	}
	if publishError() == "" || sent(healthy) != before+1 {
		test.Fatalf("失敗が出ていないか、他のワークロードが入れ替わっていません: %q %d", publishError(), sent(healthy)-before)
	}
	// 間隔を空ける前は、試さない。
	harness.app.Builds.Publish(context.Background())
	if attempts := harness.count("SELECT publish_attempts FROM builds"); attempts != 1 {
		test.Fatalf("すぐにやり直しています: %d", attempts)
	}
	for range 10 {
		harness.exec("UPDATE builds SET publish_retry_at = now() - interval '1 second'")
		harness.app.Builds.Publish(context.Background())
	}
	if attempts := harness.count("SELECT publish_attempts FROM builds"); attempts != 5 {
		test.Fatalf("回数の上限で止まっていません: %d", attempts)
	}
	if sent(healthy) != before+1 || !strings.Contains(publishError(), "あきらめました") {
		test.Fatalf("成功済みに重ねて送ったか、あきらめた理由が出ていません: %d %q", sent(healthy)-before, publishError())
	}
}

// TestBuilds_Railpackを選ぶと判定のstepが入る は、4 つの step になり、秘密が push の step にだけ渡り、build のディスクが増えることを確かめる。
func TestBuilds_Railpackを選ぶと判定のstepが入る(test *testing.T) {
	environment := buildEnvironment(test)
	environment["BUILDER_RAILPACK_FRONTEND"] = "registry.example/frontend:test"
	harness := newHarnessWith(test, "open", environment)
	user := harness.signup("railpack-owner")
	base := "/api/v1/projects/" + user.newProject("p")
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web", "method": "railpack"})
	if build, _ := created["build"].(map[string]any); text(build, "method") != "railpack" {
		test.Fatalf("組み立て方が違います: %v", created)
	}
	steps := harness.fake.pipelineRequests[0].Steps
	names := []string{}
	for _, step := range steps {
		names = append(names, step.Name)
		if step.Name != "push" && len(step.Spec.Files) != 0 {
			test.Fatalf("秘密のファイルは push の step だけです: %s", step.Name)
		}
		if (step.Spec.Profile == "rootless_build") != (step.Name == "build") {
			test.Fatalf("権限を緩めるのは build だけです: %s", step.Name)
		}
	}
	if strings.Join(names, ",") != "fetch,plan,build,push" || steps[2].Spec.Resources.EphemeralStorageMiB != 6144 {
		test.Fatalf("step が違います: %v %+v", names, steps[2].Spec.Resources)
	}
	// 設定した frontend と、ビルドする場所が、step の環境変数で渡る。
	values := func(index int) map[string]string {
		result := map[string]string{}
		for _, env := range steps[index].Spec.Env {
			result[env.Name] = env.Value
		}
		return result
	}
	if values(0)["REPOSITORY_URL"] != "https://github.com/octo/web.git" || values(1)["BUILD_CONTEXT"] != "." ||
		values(2)["RAILPACK_FRONTEND"] != "registry.example/frontend:test" || values(2)["BUILD_CONTEXT"] != "." {
		test.Fatalf("環境変数が違います: %v %v %v", values(0), values(1), values(2))
	}
}

// TestBuilds_Railpackでは公開するポートをPORTで知らせる は、spec に PORT が入ることを確かめる。
func TestBuilds_Railpackでは公開するポートをPORTで知らせる(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	harness.fake.stepOutputs = map[string]string{"push": "sha256:" + strings.Repeat("a", 64) + " " + strings.Repeat("b", 40)}
	user := harness.signup("port-owner")
	base := "/api/v1/projects/" + user.newProject("p")
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web", "method": "railpack",
		"publish": true, "ports": []map[string]any{{"name": "web", "port": 3000, "protocol": "http"}}})
	finishBuild(harness, user, base, created, 4)
	harness.app.Builds.Publish(context.Background())
	for _, versions := range harness.fake.specs {
		if len(versions[0].Env) != 1 || versions[0].Env[0].Name != "PORT" || versions[0].Env[0].Value != "3000" {
			test.Fatalf("PORT が違います: %+v", versions[0].Env)
		}
	}
	if len(harness.fake.specs) != 1 {
		test.Fatalf("起動していません: %d", len(harness.fake.specs))
	}
}

// finishBuild は、始めたビルドの step をすべて成功で終わらせて、結果を記録する。
func finishBuild(harness *harness, user *client, base string, created map[string]any, steps int) {
	build, _ := created["build"].(map[string]any)
	run, _ := created["run"].(map[string]any)
	runtimeID := harness.fake.livePipelines()[0].ID
	for range steps {
		harness.fake.finishStep(runtimeID, 0)
	}
	user.must(http.StatusOK, "GET", base+"/pipelines/"+text(build, "id")+"/runs/"+text(run, "id"), nil)
}

// TestBuilds_公開の途中で止まっても続きを行う は、spec を作った後に記録できずに止まった回を、次の回が引き継いで、
// 起動と公開を 1 回だけ行うことを確かめる。追加の名前だけが使えないときは、そのことを伝える。
func TestBuilds_公開の途中で止まっても続きを行う(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	digest := "sha256:" + strings.Repeat("a", 64)
	harness.fake.stepOutputs = map[string]string{"push": digest + " " + strings.Repeat("b", 40)}
	user := harness.signup("resume-owner")
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web", "publish": true,
		"alias": "taken", "ports": []map[string]any{{"name": "web", "port": 3000, "protocol": "http"}}})
	build, _ := created["build"].(map[string]any)
	finishBuild(harness, user, base, created, 3)
	// 前の回が、spec を作った所で止まった形にする。追加の名前は、他で使われている。
	user.must(http.StatusCreated, "POST", base+"/specs", map[string]any{"name": "web",
		"image": "localhost:30501/" + projectID + "/" + text(build, "id") + "@" + digest, "ports": []map[string]any{{"name": "web", "port": 3000, "protocol": "http"}}})
	harness.exec("INSERT INTO public_hosts (host, project_id, created_at) VALUES ('taken-run.apps.test', '" + projectID + "', now())")
	harness.app.Builds.Publish(context.Background())

	check := func() {
		listed := items(user.must(http.StatusOK, "GET", base+"/builds", nil))
		if workloads := items(user.must(http.StatusOK, "GET", base+"/workloads", nil)); len(workloads) != 1 {
			test.Fatalf("ワークロードは 1 つのはずです: %v %v", workloads, listed[0])
		}
		if len(harness.fake.routes) != 1 {
			test.Fatalf("公開 URL は 1 つのはずです: %v %v", harness.fake.routes, listed[0])
		}
		if message := text(listed[0], "publish_error"); !strings.HasPrefix(message, "公開しましたが、追加の名前(taken)は付けられませんでした") {
			test.Fatalf("理由が違います: %q", message)
		}
	}
	check()
	// 起動と公開の後で記録できなかった形にしても、二重には作らない。
	harness.exec("UPDATE builds SET spec_id = NULL, published_run_id = NULL")
	harness.app.Builds.Publish(context.Background())
	check()
}

// TestBuilds_公開を頼むとできたら起動して公開する は、最初の成功で、ワークロードと公開 URL が 1 回だけできることと、
// spec から起動するときに、サービスを変えられることを確かめる。
func TestBuilds_公開を頼むとできたら起動して公開する(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	harness.fake.stepOutputs = map[string]string{"push": "sha256:" + strings.Repeat("a", 64) + " " + strings.Repeat("b", 40)}
	user := harness.signup("publish-owner")
	base := "/api/v1/projects/" + user.newProject("p")
	// http のサービスが無ければ、公開は頼めない。
	user.must(http.StatusBadRequest, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web", "publish": true})
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web", "publish": true,
		"ports": []map[string]any{{"name": "web", "port": 3000, "protocol": "http"}, {"name": "metrics", "port": 9100, "protocol": "tcp"}}})
	run, _ := created["run"].(map[string]any)
	build, _ := created["build"].(map[string]any)
	runtimeID := ""
	for id := range harness.fake.pipelines {
		runtimeID = id
	}
	for range 3 {
		harness.fake.finishStep(runtimeID, 0)
	}
	user.must(http.StatusOK, "GET", base+"/pipelines/"+text(build, "id")+"/runs/"+text(run, "id"), nil)
	harness.app.Builds.Publish(context.Background())
	harness.app.Builds.Publish(context.Background())

	listed := items(user.must(http.StatusOK, "GET", base+"/builds", nil))
	if text(listed[0], "publish_error") != "" {
		test.Fatalf("公開できていません: %v", listed[0])
	}
	if workloads := items(user.must(http.StatusOK, "GET", base+"/workloads", nil)); len(workloads) != 1 || text(workloads[0], "name") != "web" {
		test.Fatalf("ワークロードは 1 つのはずです: %v", workloads)
	}
	if len(harness.fake.routes) != 1 {
		test.Fatalf("公開 URL は 1 つのはずです: %v", harness.fake.routes)
	}
	for _, route := range harness.fake.routes {
		if route.Port != "web" {
			test.Fatalf("http のサービスに届けるはずです: %+v", route)
		}
	}

	launched := user.must(http.StatusAccepted, "POST", base+"/specs/"+text(listed[0], "spec_id")+"/launch",
		map[string]any{"name": "other", "cpu": 0.5, "memory_mb": 512, "count": 1, "ports": []map[string]any{{"name": "api", "port": 4000, "protocol": "http"}}})
	// 起動で指定したサービスが、runtime に送られる。
	sent := false
	for _, versions := range harness.fake.specs {
		sent = sent || (len(versions[0].Ports) == 1 && versions[0].Ports[0] == runtime.Port{Name: "api", Port: 4000, Protocol: "http"})
	}
	if !sent {
		test.Fatalf("サービスが変わっていません: %v", launched)
	}
}

// TestBuilds_消えたイメージはもう一度ビルドで同じ版に入る は、大きさの記録、削除した版の適用の拒否、同じ commit での作り直し、容量の上限を確かめる。
func TestBuilds_消えたイメージはもう一度ビルドで同じ版に入る(test *testing.T) {
	environment := buildEnvironment(test)
	environment["REGISTRY_PROJECT_LIMIT_MB"] = "1000"
	harness := newHarnessWith(test, "open", environment)
	first, commit := "sha256:"+strings.Repeat("a", 64), strings.Repeat("b", 40)
	harness.fake.stepOutputs = map[string]string{"push": first + " " + commit + " 104857600"}
	user := harness.signup("rebuild-owner")
	base := "/api/v1/projects/" + user.newProject("p")
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	buildID := text(created["build"].(map[string]any), "id")
	finishRunning(harness, user, base, buildID, text(created["run"].(map[string]any), "id"))
	specPath := base + "/specs/" + text(items(user.must(http.StatusOK, "GET", base+"/builds", nil))[0], "spec_id")
	workload := user.must(http.StatusAccepted, "POST", specPath+"/launch", map[string]any{"name": "web-1"})

	harness.fake.stepOutputs = map[string]string{"push": "sha256:" + strings.Repeat("c", 64) + " " + strings.Repeat("d", 40) + " 104857600"}
	run := user.must(http.StatusAccepted, "POST", base+"/pipelines/"+buildID+"/runs", nil)
	finishRunning(harness, user, base, buildID, text(run, "id"))
	if usage := user.must(http.StatusOK, "GET", base+"/image-usage", nil); usage["used_bytes"] != float64(209715200) {
		test.Fatalf("使用量が違います: %v", usage)
	}
	harness.exec("UPDATE registry_images SET deleted_at = now() WHERE digest = '" + first + "'")
	user.must(http.StatusConflict, "POST", specPath+"/apply", map[string]any{"workload_id": text(workload, "id"), "version": 1})

	rebuilt := "sha256:" + strings.Repeat("e", 64)
	harness.fake.stepOutputs = map[string]string{"push": rebuilt + " " + commit + " 104857600"}
	user.must(http.StatusAccepted, "POST", specPath+"/versions/1/rebuild", nil)
	sent := harness.fake.pipelineRequests[len(harness.fake.pipelineRequests)-1]
	if encoded, _ := json.Marshal(sent.Steps[0].Spec.Env); !strings.Contains(string(encoded), commit) {
		test.Fatalf("同じ commit を取っていません: %s", encoded)
	}
	runs := items(user.must(http.StatusOK, "GET", base+"/pipelines/"+buildID+"/runs", nil))
	finishRunning(harness, user, base, buildID, text(runs[0], "id"))
	versions := items(user.must(http.StatusOK, "GET", specPath+"/versions", nil))
	if len(versions) != 2 || !strings.HasSuffix(text(versions[1], "image"), rebuilt) || versions[1]["image_deleted"] != false {
		test.Fatalf("同じ版に入っていません: %v", versions)
	}

	// 上限に近いと、使っているものしか無いので、ビルドを断る。
	harness.exec("UPDATE registry_images SET size_bytes = 900000000")
	user.must(http.StatusConflict, "POST", base+"/pipelines/"+buildID+"/runs", nil)
}

// finishRunning は、動いているビルドの step を成功で終わらせて、spec に反映する。
func finishRunning(harness *harness, user *client, base string, buildID string, runID string) {
	for _, pipeline := range harness.fake.livePipelines() {
		if pipeline.Status == "running" {
			for range 3 {
				harness.fake.finishStep(pipeline.ID, 0)
			}
		}
	}
	user.must(http.StatusOK, "GET", base+"/pipelines/"+buildID+"/runs/"+runID, nil)
	harness.app.Builds.Publish(context.Background())
}
