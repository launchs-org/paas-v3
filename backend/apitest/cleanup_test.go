//go:build apitest

package apitest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// fakeZot は、削除の要求だけを受け付ける偽のレジストリ。
type fakeZot struct {
	mutex   sync.Mutex
	deleted []string
}

func (zot *fakeZot) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	zot.mutex.Lock()
	defer zot.mutex.Unlock()
	zot.deleted = append(zot.deleted, request.Method+" "+request.URL.Path)
	writer.WriteHeader(http.StatusAccepted)
}

func (zot *fakeZot) calls() []string {
	zot.mutex.Lock()
	defer zot.mutex.Unlock()
	return append([]string{}, zot.deleted...)
}

// TestCleanup_使われているイメージは消さない は、実際の DB の内容(ビルドの結果、spec、実行中の登録、記録)から、消すものを決めることを確かめる。
func TestCleanup_使われているイメージは消さない(test *testing.T) {
	zot := &fakeZot{}
	zotServer := httptest.NewServer(zot)
	test.Cleanup(zotServer.Close)
	environment := buildEnvironment(test)
	environment["REGISTRY_API_URL"], environment["REGISTRY_KEEP"], environment["REGISTRY_CLEANUP_GRACE_SECONDS"] = zotServer.URL, "1", "1"
	harness := newHarnessWith(test, "open", environment)
	digest := func(letter string) string { return "sha256:" + strings.Repeat(letter, 64) }
	harness.fake.stepOutputs = map[string]string{"push": digest("a") + " " + strings.Repeat("0", 40)}
	user := harness.signup("cleanup-owner")
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	build, _ := created["build"].(map[string]any)
	repositoryName := projectID + "/" + text(build, "id")
	run, _ := created["run"].(map[string]any)
	for id := range harness.fake.pipelines {
		for range 3 {
			harness.fake.finishStep(id, 0)
		}
	}

	user.must(http.StatusOK, "GET", base+"/pipelines/"+text(build, "id")+"/runs/"+text(run, "id"), nil)
	harness.app.Builds.Publish(context.Background())
	specID := text(items(user.must(http.StatusOK, "GET", base+"/builds", nil))[0], "spec_id")
	if specID == "" {
		test.Fatal("spec ができません")
	}
	// 登録を解除しても、記録は残り、spec が指すイメージは残る。
	user.must(http.StatusNoContent, "DELETE", base+"/builds/"+text(build, "id"), nil)

	// 記録だけがあるイメージ(古いもの): b は runtime の巻き戻し先、c は runtime の今の版、d は誰も使っていない。
	for _, letter := range []string{"b", "c", "d"} {
		if _, insertError := harness.testDB.ExecContext(context.Background(), "INSERT INTO registry_images (repository, digest, pushed_at) VALUES ($1, $2, now() - interval '1 day')",
			repositoryName, digest(letter)); insertError != nil {
			test.Fatal(insertError)
		}
	}
	tenantID := harness.fake.tenantOf(projectID)
	harness.fake.addWorkload(tenantID, []runtime.SpecInput{{Image: "localhost:30501/" + repositoryName + "@" + digest("b")}, {Image: "localhost:30501/" + repositoryName + "@" + digest("c")}})
	time.Sleep(1500 * time.Millisecond)

	clean := func() int {
		deleted, cleanError := harness.app.Images.Clean(context.Background())
		if cleanError != nil {
			test.Fatal(cleanError)
		}
		return deleted
	}
	if deleted := clean(); deleted != 1 || zot.calls()[0] != "DELETE /v2/"+repositoryName+"/manifests/"+digest("d") {
		test.Fatalf("d だけを消すはずが %v でした", zot.calls())
	}
	// spec を消すと、spec だけが指していた a が消える。消したものは、もう一度は消さない。
	user.must(http.StatusNoContent, "DELETE", base+"/specs/"+specID, nil)
	if deleted := clean(); deleted != 1 || zot.calls()[1] != "DELETE /v2/"+repositoryName+"/manifests/"+digest("a") {
		test.Fatalf("a を消すはずが %v でした", zot.calls())
	}
	if deleted := clean(); deleted != 0 {
		test.Fatalf("何も消さないはずが %v でした", zot.calls())
	}
}

// TestCleanup_実行中の登録は残す は、ビルドが実行中の間、記録のイメージに触らないことを確かめる。
func TestCleanup_実行中の登録は残す(test *testing.T) {
	zot := &fakeZot{}
	zotServer := httptest.NewServer(zot)
	test.Cleanup(zotServer.Close)
	environment := buildEnvironment(test)
	environment["REGISTRY_API_URL"], environment["REGISTRY_KEEP"], environment["REGISTRY_CLEANUP_GRACE_SECONDS"] = zotServer.URL, "1", "1"
	harness := newHarnessWith(test, "open", environment)
	user := harness.signup("cleanup-busy")
	projectID := user.newProject("p")
	created := user.must(http.StatusCreated, "POST", "/api/v1/projects/"+projectID+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	build, _ := created["build"].(map[string]any)
	for _, letter := range []string{"a", "b"} {
		if _, insertError := harness.testDB.ExecContext(context.Background(), "INSERT INTO registry_images (repository, digest, pushed_at) VALUES ($1, $2, now() - interval '1 day')",
			projectID+"/"+text(build, "id"), "sha256:"+strings.Repeat(letter, 64)); insertError != nil {
			test.Fatal(insertError)
		}
	}
	deleted, cleanError := harness.app.Images.Clean(context.Background())
	if cleanError != nil || deleted != 0 {
		test.Fatalf("実行中は消さないはずが %v、%v でした", zot.calls(), cleanError)
	}
}

// TestCleanup_プロジェクトを消す前に記録する は、見回りがプロジェクトの行を消す前に、push したイメージを記録することを確かめる。
func TestCleanup_プロジェクトを消す前に記録する(test *testing.T) {
	harness := newHarnessWith(test, "open", buildEnvironment(test))
	digest := "sha256:" + strings.Repeat("a", 64)
	harness.fake.stepOutputs = map[string]string{"push": digest + " " + strings.Repeat("0", 40)}
	user := harness.signup("cleanup-project")
	projectID := user.newProject("p")
	base := "/api/v1/projects/" + projectID
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "web", "url": "https://github.com/octo/web"})
	build, _ := created["build"].(map[string]any)
	run, _ := created["run"].(map[string]any)
	for id := range harness.fake.pipelines {
		for range 3 {
			harness.fake.finishStep(id, 0)
		}
	}
	user.must(http.StatusOK, "GET", base+"/pipelines/"+text(build, "id")+"/runs/"+text(run, "id"), nil)

	user.must(http.StatusAccepted, "DELETE", base, nil)
	limitsFor := func(ctx context.Context, userID string) (quotamodel.Limits, error) {
		limits, _, readError := harness.app.Quotas.Read(ctx, userID)
		return limits, readError
	}
	for range 3 {
		if patrolError := harness.app.Projects.Patrol(context.Background(), limitsFor); patrolError != nil {
			test.Fatal(patrolError)
		}
	}
	var projects, images int
	row := harness.testDB.QueryRowContext(context.Background(), "SELECT (SELECT count(*) FROM projects WHERE id = $1), (SELECT count(*) FROM registry_images WHERE repository = $2 AND digest = $3)",
		projectID, projectID+"/"+text(build, "id"), digest)
	if scanError := row.Scan(&projects, &images); scanError != nil || projects != 0 || images != 1 {
		test.Fatalf("行が消えて記録が 1 件のはずが %d、%d、%v でした", projects, images, scanError)
	}
}
