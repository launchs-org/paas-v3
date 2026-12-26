//go:build e2e

package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestBuild は、公開のリポジトリを本物の runtime でビルドし、できた spec を起動する。
// レジストリ(deploy/registry)の用意と、GitHub につながることが要るので、E2E_BUILD_REPOSITORY があるときだけ動かす。
func TestBuild(test *testing.T) {
	repository := settingOr("E2E_BUILD_REPOSITORY", "")
	if repository == "" {
		test.Skip("E2E_BUILD_REPOSITORY(公開のリポジトリの URL)が無いので、飛ばします")
	}
	user := signup(test, "e2e-build")
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "e2e-build"})
	projectID := text(project, "id")
	test.Cleanup(func() { _, _ = user.call("DELETE", "/api/v1/projects/"+projectID, nil) })
	waitFor(test, 2*time.Minute, "プロジェクトが使える", func() bool {
		return text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") == "active"
	})
	base := "/api/v1/projects/" + projectID
	created := user.must(http.StatusCreated, "POST", base+"/builds", map[string]any{"name": "hello", "url": repository,
		"branch": settingOr("E2E_BUILD_BRANCH", "master"), "port": 8000})
	build, _ := created["build"].(map[string]any)
	run, _ := created["run"].(map[string]any)
	pipeline := base + "/pipelines/" + text(build, "id")
	finished := waitPipeline(user, pipeline, text(run, "id"), "succeeded")
	steps := stepsOf(finished)
	if !strings.HasPrefix(text(steps[2], "output"), "sha256:") {
		test.Fatalf("digest がありません: %v", finished)
	}
	// 組み込みは、変更も削除もできない。
	user.must(http.StatusConflict, "DELETE", pipeline, nil)

	var specID string
	waitFor(test, time.Minute, "spec ができる", func() bool {
		for _, item := range items(user.must(http.StatusOK, "GET", base+"/builds", nil)) {
			specID = text(item, "spec_id")
		}
		return specID != ""
	})
	spec := user.must(http.StatusOK, "GET", base+"/specs/"+specID, nil)
	if !strings.Contains(text(spec, "image"), "/"+projectID+"/") {
		test.Fatalf("spec のイメージが違います: %v", spec)
	}
	workload := user.must(http.StatusAccepted, "POST", base+"/specs/"+specID+"/launch", map[string]any{"name": "hello", "cpu": 0.1, "memory_mb": 64, "count": 1})
	waitFor(test, 4*time.Minute, "ビルドしたイメージが動く", func() bool {
		current := user.must(http.StatusOK, "GET", base+"/workloads/"+text(workload, "id"), nil)
		return text(current, "status") == "running"
	})
	user.must(http.StatusNoContent, "DELETE", base+"/builds/"+text(build, "id"), nil)
}
