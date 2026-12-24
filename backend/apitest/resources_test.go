//go:build apitest

package apitest

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// workloadBody は、ワークロードを作る本文。
func workloadBody(name string) map[string]any {
	return map[string]any{"name": name, "image": "nginx:1", "cpu": 0.25, "memory_mb": 256, "count": 1,
		"ports": []map[string]any{{"name": "http", "port": 80, "protocol": "http"}}}
}

// setLimit は、利用者の上限を、DB の上書きで変える。
func (harness *harness) setLimit(column string, value int) {
	harness.test.Helper()
	ensure := "INSERT INTO account_quotas (user_id, updated_at) SELECT id, now() FROM users ON CONFLICT (user_id) DO NOTHING"
	if _, ensureError := harness.adminDBFor().ExecContext(context.Background(), ensure); ensureError != nil {
		harness.test.Fatal(ensureError)
	}
	if _, execError := harness.adminDBFor().ExecContext(context.Background(), fmt.Sprintf("UPDATE account_quotas SET %s = %d", column, value)); execError != nil {
		harness.test.Fatal(execError)
	}
}

// TestQuota_同時に作っても上限を超えない は、上限 3 のとき、8 つ同時に作っても、ちょうど 3 つだけできることを確かめる。
func TestQuota_同時に作っても上限を超えない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("quota-user")
	projectID := user.newProject("p")
	harness.setLimit("max_workloads", 3)
	var group sync.WaitGroup
	var mutex sync.Mutex
	created, refused := 0, 0
	for index := 0; index < 8; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			status, _ := user.call("POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody(fmt.Sprintf("web-%d", index)))
			mutex.Lock()
			defer mutex.Unlock()
			switch status {
			case http.StatusAccepted, http.StatusCreated:
				created++
			case http.StatusConflict:
				refused++
			default:
				test.Errorf("想定外の状態: %d", status)
			}
		}()
	}
	group.Wait()
	if created != 3 || refused != 5 || harness.fake.workloadCount() != 3 {
		test.Fatalf("作れた数が違います: 作成 %d、拒否 %d、runtime の数 %d", created, refused, harness.fake.workloadCount())
	}
}

// TestQuota_ボリュームの合計も同時に超えない は、ボリュームの合計の上限でも同じことを確かめる。
func TestQuota_ボリュームの合計も同時に超えない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("volume-user")
	projectID := user.newProject("p")
	harness.setLimit("max_volume_total_mb", 3072)
	var group sync.WaitGroup
	var mutex sync.Mutex
	created := 0
	for index := 0; index < 6; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			status, _ := user.call("POST", "/api/v1/projects/"+projectID+"/volumes", map[string]any{"name": fmt.Sprintf("data-%d", index), "size_mb": 1024})
			mutex.Lock()
			defer mutex.Unlock()
			if status == http.StatusAccepted || status == http.StatusCreated {
				created++
			}
		}()
	}
	group.Wait()
	if created != 3 {
		test.Fatalf("合計の上限を超えました: %d 個できた", created)
	}
}

// TestWorkload_同時の変更が消し合わない は、環境変数の変更とポートの変更を同時に行っても、両方が残ることを確かめる。
func TestWorkload_同時の変更が消し合わない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("race-user")
	projectID := user.newProject("p")
	workload := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("web"))
	path := "/api/v1/projects/" + projectID + "/workloads/" + text(workload, "id")
	var group sync.WaitGroup
	for _, change := range []map[string]any{
		{"env": []map[string]any{{"name": "MODE", "value": "one"}}},
		{"ports": []map[string]any{{"name": "http", "port": 80, "protocol": "http"}, {"name": "metrics", "port": 9100, "protocol": "tcp"}}},
	} {
		group.Add(1)
		go func() {
			defer group.Done()
			if status, body := user.call("PATCH", path, change); status != http.StatusAccepted {
				test.Errorf("変更できません: %d %s", status, body)
			}
		}()
	}
	group.Wait()
	values := user.must(http.StatusOK, "GET", path+"/values", nil)
	view := user.must(http.StatusOK, "GET", path, nil)
	if !strings.Contains(fmt.Sprint(values["env"]), "MODE") || !strings.Contains(fmt.Sprint(view["ports"]), "metrics") {
		test.Fatalf("先の変更が消えました: env=%v ports=%v", values["env"], view["ports"])
	}
}

// TestWorkload_すべての値が秘密として送られ応答とログに出ない は、環境変数と設定ファイルが、秘密として runtime に送られ、一覧、詳細、履歴、ログに値が出ないことを確かめる。
func TestWorkload_すべての値が秘密として送られ応答とログに出ない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("secret-user")
	projectID := user.newProject("p")
	body := workloadBody("web")
	body["env"] = []map[string]any{{"name": "DB_PASSWORD", "value": "s3cr3t-env-value"}, {"name": "MODE", "value": "plain-mode-value", "secret": false}}
	body["files"] = []map[string]any{{"path": "/etc/app.conf", "content": "token=s3cr3t-file-value"}}
	workload := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", body)
	path := "/api/v1/projects/" + projectID + "/workloads/" + text(workload, "id")
	user.must(http.StatusAccepted, "PATCH", path, map[string]any{"image": "nginx:2"})
	for _, received := range harness.fake.receivedSpecs() {
		if strings.Count(received, `"secret":true`) < 3 {
			test.Errorf("すべての値が秘密として送られていません: %s", received)
		}
	}
	for _, target := range []string{"/workloads", "/workloads/" + text(workload, "id"), "/workloads/" + text(workload, "id") + "/versions", "/workloads/" + text(workload, "id") + "/history", "/quota", "/logs"} {
		prefix := "/api/v1/projects/" + projectID
		if target == "/quota" {
			prefix = "/api/v1"
		}
		_, payload := user.call("GET", prefix+target, nil)
		for _, secret := range []string{"s3cr3t-env-value", "s3cr3t-file-value", "plain-mode-value"} {
			if strings.Contains(string(payload), secret) {
				test.Errorf("%s の応答に値が出ています: %s", target, secret)
			}
		}
	}
	view := user.must(http.StatusOK, "GET", path, nil)
	if !strings.Contains(fmt.Sprint(view["env_names"]), "DB_PASSWORD") || !strings.Contains(fmt.Sprint(view["file_paths"]), "/etc/app.conf") {
		test.Errorf("名前が返っていません: %v %v", view["env_names"], view["file_paths"])
	}
	values := user.must(http.StatusOK, "GET", path+"/values", nil)
	if !strings.Contains(fmt.Sprint(values), "s3cr3t-env-value") {
		test.Error("専用の API で値を読めません")
	}
	if strings.Contains(harness.logs.String(), "s3cr3t") {
		test.Error("ログに秘密の値が出ています")
	}
}

// TestLedger_runtime から消えたものは台帳からも消える は、runtime が 404 と答えたワークロードが、読んだときに台帳から消えて、上限を使い続けないことを確かめる。
func TestLedger_runtimeから消えたものは台帳からも消える(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("ledger-user")
	projectID := user.newProject("p")
	workload := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("web"))
	if usage := user.must(http.StatusOK, "GET", "/api/v1/quota", nil)["usage"].(map[string]any); usage["workloads"] != float64(1) {
		test.Fatalf("使用量が足されていません: %v", usage)
	}
	harness.fake.forget(text(workload, "id"))
	user.must(http.StatusNotFound, "GET", "/api/v1/projects/"+projectID+"/workloads/"+text(workload, "id"), nil)
	if usage := user.must(http.StatusOK, "GET", "/api/v1/quota", nil)["usage"].(map[string]any); usage["workloads"] != float64(0) {
		test.Fatalf("消えたものが上限を使い続けています: %v", usage)
	}
}

// TestLedger_通信の失敗では台帳から消さない は、runtime が 500 を返したときは、台帳から消さないことを確かめる。
func TestLedger_通信の失敗では台帳から消さない(test *testing.T) {
	harness := newHarness(test, "open")
	user := harness.signup("ledger-user2")
	projectID := user.newProject("p")
	workload := user.must(http.StatusAccepted, "POST", "/api/v1/projects/"+projectID+"/workloads", workloadBody("web"))
	harness.fake.mutex.Lock()
	harness.fake.failures["/api/v1/workloads/"+text(workload, "id")] = http.StatusInternalServerError
	harness.fake.mutex.Unlock()
	if status, _ := user.call("GET", "/api/v1/projects/"+projectID+"/workloads/"+text(workload, "id"), nil); status == http.StatusNotFound {
		test.Fatal("通信の失敗が 404 になりました")
	}
	if usage := user.must(http.StatusOK, "GET", "/api/v1/quota", nil)["usage"].(map[string]any); usage["workloads"] != float64(1) {
		test.Fatalf("通信の失敗で台帳から消えました: %v", usage)
	}
}
