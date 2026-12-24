//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// exampleValue は、必須の変数に入れる、型に合う値。
func exampleValue(variable map[string]any) string {
	switch text(variable, "type") {
	case "integer":
		if minimum, ok := variable["min"].(float64); ok {
			return fmt.Sprint(int(minimum))
		}
		return "1"
	case "choice":
		if options, ok := variable["options"].([]any); ok && len(options) > 0 {
			return text(options[0].(map[string]any), "value")
		}
	case "boolean":
		return "true"
	}
	return "example-value"
}

// requiredValues は、既定値も自動生成も無い変数に、値を入れる。
func requiredValues(detail map[string]any) map[string]string {
	values := map[string]string{}
	variables, _ := detail["variables"].([]any)
	for _, entry := range variables {
		variable, _ := entry.(map[string]any)
		generated, _ := variable["generate"].(bool)
		if variable["default"] == nil && !generated {
			values[text(variable, "name")] = exampleValue(variable)
		}
	}
	return values
}

// waitGone は、プロジェクトが消えるまで待つ(消えなくても、次へ進む)。
func waitGone(user *session, projectID string) {
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		if status, _ := user.call("GET", "/api/v1/projects/"+projectID, nil); status == http.StatusNotFound {
			return
		}
		time.Sleep(3 * time.Second)
	}
}

// runTemplate は、テンプレート 1 つを、プロジェクトを作って適用し、全部が running になり、公開 URL が応えるまで確かめる。失敗の理由を返す(成功なら空)。
func runTemplate(test *testing.T, user *session, templateID string) string {
	test.Helper()
	detail := user.must(http.StatusOK, "GET", "/api/v1/templates/"+templateID, nil)
	suffix := fmt.Sprint(time.Now().UnixNano() % 1_000_000)
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": "t-" + templateID + "-" + suffix})
	projectID := text(project, "id")
	defer func() {
		_, _ = user.call("DELETE", "/api/v1/projects/"+projectID, nil)
		waitGone(user, projectID)
	}()
	deadline := time.Now().Add(2 * time.Minute)
	for text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+projectID, nil), "status") != "active" {
		if time.Now().After(deadline) {
			return "プロジェクトが使えるようになりません"
		}
		time.Sleep(2 * time.Second)
	}
	name := strings.TrimRight(("e" + suffix + "-" + templateID)[:min(30, len(templateID)+len(suffix)+2)], "-")
	status, payload := user.call("POST", "/api/v1/projects/"+projectID+"/template-applies", map[string]any{"template_id": templateID, "name": name, "values": requiredValues(detail)})
	if status != http.StatusAccepted {
		return fmt.Sprintf("適用を受け付けられません: %d %s", status, payload)
	}
	var applied map[string]any
	_ = json.Unmarshal(payload, &applied)
	applyID := text(applied, "id")
	return waitTemplate(user, projectID, applyID, name, text(detail, "id") != "" && detail["needs_name"] == true)
}

// waitTemplate は、適用が終わり、ワークロードが全部 running になり、公開 URL が応えるのを待つ。
func waitTemplate(user *session, projectID string, applyID string, name string, publishes bool) string {
	base := "/api/v1/projects/" + projectID
	deadline := time.Now().Add(8 * time.Minute)
	for {
		progress := mustJSON(user, "GET", base+"/template-applies/"+applyID)
		if text(progress, "status") == "failed" {
			return "適用が失敗: " + text(progress, "error")
		}
		workloads := items(mustJSON(user, "GET", base+"/workloads"))
		allRunning := text(progress, "status") == "succeeded" && len(workloads) > 0
		for _, workload := range workloads {
			reflected, _ := workload["reflected"].(bool)
			if text(workload, "status") != "running" || !reflected {
				allRunning = false
			}
			if text(workload, "status") == "problem" {
				return "ワークロード " + text(workload, "name") + " がうまく動きません: " + problemTitles(workload)
			}
		}
		if allRunning {
			break
		}
		if time.Now().After(deadline) {
			return "時間内に running になりません: " + summarize(workloads)
		}
		time.Sleep(5 * time.Second)
	}
	if !publishes {
		return ""
	}
	host := name + "-run." + settingOr("E2E_APP_DOMAIN", "localtest.me")
	until := time.Now().Add(3 * time.Minute)
	last := 0
	for time.Now().Before(until) {
		last = publicStatus(host)
		if (last >= 200 && last < 400) || last == 401 {
			return ""
		}
		time.Sleep(4 * time.Second)
	}
	return fmt.Sprintf("公開 URL が応えません(最後の状態 %d)", last)
}

// mustJSON は、200 の応答を JSON として読む(失敗は空)。
func mustJSON(user *session, method string, path string) map[string]any {
	_, payload := user.call(method, path, nil)
	result := map[string]any{}
	_ = json.Unmarshal(payload, &result)
	return result
}

// problemTitles は、ワークロードの problems の見出しを並べる。
func problemTitles(workload map[string]any) string {
	var titles []string
	problems, _ := workload["problems"].([]any)
	for _, entry := range problems {
		problem, _ := entry.(map[string]any)
		titles = append(titles, text(problem, "title"))
	}
	return strings.Join(titles, ", ")
}

// summarize は、ワークロードの状態を 1 行にする。
func summarize(workloads []map[string]any) string {
	var parts []string
	for _, workload := range workloads {
		parts = append(parts, text(workload, "name")+"="+text(workload, "status")+" "+problemTitles(workload))
	}
	return strings.Join(parts, "; ")
}

// TestTemplates は、使えるテンプレートを 1 つずつ、本物の runtime で作って消し、結果を表にする。E2E_TEMPLATES で対象を絞れる(カンマ区切り)。
func TestTemplates(test *testing.T) {
	user := signup(test, "e2e-tpl")
	only := map[string]bool{}
	for _, id := range strings.Split(os.Getenv("E2E_TEMPLATES"), ",") {
		if id != "" {
			only[id] = true
		}
	}
	var report []string
	for _, item := range items(user.must(http.StatusOK, "GET", "/api/v1/templates", nil)) {
		id := text(item, "id")
		if len(only) > 0 && !only[id] {
			continue
		}
		started := time.Now()
		reason := runTemplate(test, user, id)
		result := "OK"
		if reason != "" {
			result = "NG: " + reason
			test.Errorf("%s: %s", id, reason)
		}
		report = append(report, fmt.Sprintf("| %s | %s | %ds |", id, result, int(time.Since(started).Seconds())))
	}
	test.Logf("テンプレートごとの結果\n| テンプレート | 結果 | 時間 |\n|---|---|---|\n%s", strings.Join(report, "\n"))
}
