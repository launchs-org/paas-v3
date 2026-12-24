//go:build e2e

// Package e2e は、起動した backend と、本物の runtime に対して、登録から公開までを通して確かめる。
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"testing"
	"time"
)

// origin は、backend が受け付ける Origin(compose の PUBLIC_ORIGIN の既定)。
const origin = "http://127.0.0.1:13000"

// testPassword は、E2E が作る使い捨ての利用者のパスワード(検証用の値)。
const testPassword = "e2e-correct-horse-battery-9X" //nolint:gosec // 検証用の使い捨ての値

// settingOr は、環境変数か既定値を返す。
func settingOr(name string, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// session は、ログインした利用者 1 人分の HTTP クライアント。
type session struct {
	// test は、失敗を報告する先。client は、Cookie を持つ HTTP クライアント。base は、backend の URL。
	test   *testing.T
	client *http.Client
	base   string
}

// newSession は、Cookie を持つクライアントを作る。
func newSession(test *testing.T) *session {
	test.Helper()
	jar, jarError := cookiejar.New(nil)
	if jarError != nil {
		test.Fatal(jarError)
	}
	return &session{test: test, client: &http.Client{Jar: jar, Timeout: 60 * time.Second}, base: settingOr("E2E_BACKEND_URL", "http://127.0.0.1:18190")}
}

// call は、API を呼び、状態コードと本文を返す。
func (user *session) call(method string, path string, body any) (int, []byte) {
	user.test.Helper()
	var reader io.Reader
	if body != nil {
		encoded, marshalError := json.Marshal(body)
		if marshalError != nil {
			user.test.Fatal(marshalError)
		}
		reader = bytes.NewReader(encoded)
	}
	request, requestError := http.NewRequestWithContext(context.Background(), method, user.base+path, reader)
	if requestError != nil {
		user.test.Fatal(requestError)
	}
	request.Header.Set("Origin", origin)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, doError := user.client.Do(request)
	if doError != nil {
		user.test.Fatalf("%s %s: %v", method, path, doError)
	}
	defer func() { _ = response.Body.Close() }()
	payload, _ := io.ReadAll(response.Body)
	return response.StatusCode, payload
}

// must は、期待する状態コードで返ることを確かめ、本文を JSON として読む。
func (user *session) must(want int, method string, path string, body any) map[string]any {
	user.test.Helper()
	status, payload := user.call(method, path, body)
	if status != want {
		user.test.Fatalf("%s %s: %d を期待しましたが %d でした: %s", method, path, want, status, payload)
	}
	result := map[string]any{}
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &result)
	}
	return result
}

// text は、JSON の文字列の項目を返す。
func text(value map[string]any, key string) string {
	result, _ := value[key].(string)
	return result
}

// items は、一覧の応答の項目を返す。
func items(value map[string]any) []map[string]any {
	list, _ := value["items"].([]any)
	result := make([]map[string]any, 0, len(list))
	for _, entry := range list {
		if item, ok := entry.(map[string]any); ok {
			result = append(result, item)
		}
	}
	return result
}

// signup は、新しい利用者を登録する(名前は実行ごとに変える)。
func signup(test *testing.T, prefix string) *session {
	test.Helper()
	user := newSession(test)
	name := fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()%1_000_000_000)
	user.must(http.StatusCreated, "POST", "/api/v1/auth/signup", map[string]string{"user_name": name, "password": testPassword})
	return user
}

// waitFor は、条件が満たされるまで待つ。
func waitFor(test *testing.T, limit time.Duration, description string, condition func() bool) {
	test.Helper()
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(3 * time.Second)
	}
	test.Fatalf("時間内に満たされませんでした: %s", description)
}

// publicStatus は、公開 URL の入口(Host 名で振り分ける)の状態コードを返す。リダイレクトは追わない。
func publicStatus(host string) int {
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, requestError := http.NewRequestWithContext(context.Background(), http.MethodGet, settingOr("E2E_APP_BASE", "http://127.0.0.1:18084")+"/", nil)
	if requestError != nil {
		return 0
	}
	request.Host = host
	response, doError := client.Do(request)
	if doError != nil {
		return 0
	}
	defer func() { _ = response.Body.Close() }()
	return response.StatusCode
}

// hostOf は、URL からホスト名を取り出す。
func hostOf(url string) string {
	trimmed := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	return strings.SplitN(trimmed, "/", 2)[0]
}
