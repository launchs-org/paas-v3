//go:build apitest

package apitest

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // 使い捨ての DB を作る管理用の接続に使う

	"github.com/launchs-org/paas-v3/migration"
	appwire "github.com/launchs-org/paas-v3/src/app"
	"github.com/launchs-org/paas-v3/src/base/database"
	"github.com/launchs-org/paas-v3/src/config"
)

// publicOrigin は、テストの画面の origin。
const publicOrigin = "http://app.test"

// logBuffer は、ログを集める(秘密の値が出ていないことを確かめる)。
type logBuffer struct {
	// mutex は、書き込みを守る。buffer は、集めたログ。
	mutex  sync.Mutex
	buffer bytes.Buffer
}

// Write は、ログを足す。
func (logs *logBuffer) Write(data []byte) (int, error) {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()
	return logs.buffer.Write(data)
}

// String は、集めたログを返す。
func (logs *logBuffer) String() string {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()
	return logs.buffer.String()
}

// harness は、1 つのテストの、DB、偽の runtime、起動した backend の入れ物。
type harness struct {
	test    *testing.T
	doc     *openAPIDocument
	fake    *fakeRuntime
	server  *httptest.Server
	app     *appwire.App
	logs    *logBuffer
	adminDB *sql.DB
	testDB  *sql.DB
	dbName  string
	url     string
	// databaseURL は、このテストの DB の接続先(repository を直接使うテストが開く)。
	databaseURL string
	ipSeed      atomic.Int32
}

// newHarness は、使い捨ての DB を作って migrate し、偽の runtime と backend を起動する。終わったら、全部を片付ける。
func newHarness(test *testing.T, signupMode string) *harness {
	test.Helper()
	return newHarnessWith(test, signupMode, nil)
}

// newHarnessWith は、newHarness に、追加の環境変数(GitHub 連携の設定など)を足せるようにしたもの。
func newHarnessWith(test *testing.T, signupMode string, extra map[string]string) *harness {
	test.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		test.Skip("TEST_DATABASE_URL が無いので、API のテストは動かしません(task test:api で動かします)")
	}
	adminDB, openError := sql.Open("pgx", adminURL)
	if openError != nil {
		test.Fatal(openError)
	}
	name := fmt.Sprintf("apitest_%d", time.Now().UnixNano())
	if _, createError := adminDB.ExecContext(context.Background(), "CREATE DATABASE "+name); createError != nil {
		test.Fatalf("DB を作れません: %v", createError)
	}
	testURL := strings.Replace(adminURL, "/paas?", "/"+name+"?", 1)
	logs := &logBuffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	fake := newFakeRuntime()
	clock := func() time.Time { return time.Now().UTC() }
	connection, connectError := database.Open(testURL, clock)
	if connectError != nil {
		test.Fatal(connectError)
	}
	if upError := migration.Up(context.Background(), connection); upError != nil {
		test.Fatal(upError)
	}
	settings, configError := config.Load(func(key string) string {
		if value, found := extra[key]; found {
			return value
		}
		//nolint:gosec // 検証用の使い捨ての鍵
		return map[string]string{"DATABASE_URL": testURL, "RUNTIME_URL": fake.server.URL, "RUNTIME_API_KEY": "test-key", "APP_DOMAIN": "apps.test",
			"PUBLIC_ORIGIN": publicOrigin, "APP_URL_SCHEME": "http", "SIGNUP_MODE": signupMode, "TRUSTED_PROXY_CIDRS": "127.0.0.0/8",
			"SECRET_ENCRYPTION_KEY": "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="}[key]
	})
	if configError != nil {
		test.Fatal(configError)
	}
	background, cancel := context.WithCancel(context.Background())
	app, wireError := appwire.Wire(background, settings, connection, clock)
	if wireError != nil {
		test.Fatal(wireError)
	}
	server := httptest.NewServer(app.Handler)
	doc, docError := loadDocument()
	if docError != nil {
		test.Fatalf("docs/openapi.yaml を読めません: %v", docError)
	}
	harnessValue := &harness{doc: doc, test: test, fake: fake, server: server, app: app, logs: logs, adminDB: adminDB, dbName: name, url: server.URL, databaseURL: testURL}
	testDB, testOpenError := sql.Open("pgx", testURL)
	if testOpenError != nil {
		test.Fatal(testOpenError)
	}
	harnessValue.testDB = testDB
	test.Cleanup(func() {
		_ = testDB.Close()
		server.Close()
		cancel()
		fake.server.Close()
		slog.SetDefault(previous)
		if sqlDB, dbError := connection.DB(); dbError == nil {
			_ = sqlDB.Close()
		}
		_, _ = adminDB.ExecContext(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		_ = adminDB.Close()
	})
	return harnessValue
}

// client は、Cookie を持つ利用者 1 人分の HTTP クライアント。
type client struct {
	// harness は、つなぐ先。http は、Cookie を持つクライアント。ip は、偽の接続元。
	harness *harness
	http    *http.Client
	ip      string
	// token は、空でなければ Authorization: Bearer で送る。
	token string
}

// newClient は、ログインしていないクライアントを作る(接続元の IP は、クライアントごとに変える)。
func (harness *harness) newClient() *client {
	jar, _ := cookiejar.New(nil)
	number := harness.ipSeed.Add(1)
	return &client{harness: harness, http: &http.Client{Jar: jar, Timeout: 30 * time.Second}, ip: fmt.Sprintf("10.0.%d.%d", number/250, number%250+1)}
}

// do は、API を呼ぶ。origin が空なら Origin を付けない。
func (user *client) do(method string, path string, body any, origin string) (int, []byte) {
	user.harness.test.Helper()
	var reader io.Reader
	if body != nil {
		encoded, _ := json.Marshal(body)
		reader = bytes.NewReader(encoded)
	}
	request, _ := http.NewRequestWithContext(context.Background(), method, user.harness.url+path, reader)
	request.Header.Set("X-Forwarded-For", user.ip)
	if user.token != "" {
		request.Header.Set("Authorization", "Bearer "+user.token)
	}
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, doError := user.http.Do(request)
	if doError != nil {
		user.harness.test.Fatalf("%s %s: %v", method, path, doError)
	}
	defer func() { _ = response.Body.Close() }()
	payload, _ := io.ReadAll(response.Body)
	// すべての応答を、docs/openapi.yaml と突き合わせる(文書の食い違いは、そのままテストの失敗にする)。
	for _, problem := range user.harness.doc.verifyResponse(method, path, response.StatusCode, payload) {
		user.harness.test.Errorf("文書と違います: %s", problem)
	}
	return response.StatusCode, payload
}

// call は、正しい Origin で API を呼ぶ。
func (user *client) call(method string, path string, body any) (int, []byte) {
	user.harness.test.Helper()
	return user.do(method, path, body, publicOrigin)
}

// must は、期待する状態で返ることを確かめ、本文を JSON として返す。
func (user *client) must(want int, method string, path string, body any) map[string]any {
	user.harness.test.Helper()
	status, payload := user.call(method, path, body)
	if status != want {
		user.harness.test.Fatalf("%s %s: %d を期待しましたが %d でした: %s", method, path, want, status, payload)
	}
	result := map[string]any{}
	_ = json.Unmarshal(payload, &result)
	return result
}

// signup は、登録して、ログインした状態のクライアントを返す。
func (harness *harness) signup(name string) *client {
	harness.test.Helper()
	user := harness.newClient()
	user.must(http.StatusCreated, "POST", "/api/v1/auth/signup", map[string]string{"user_name": name, "password": "correct-horse-battery-9X"})
	return user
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

// newProject は、プロジェクトを作り、使える状態になるまで待って、ID を返す。
func (user *client) newProject(name string) string {
	user.harness.test.Helper()
	project := user.must(http.StatusAccepted, "POST", "/api/v1/projects", map[string]string{"name": name})
	id := text(project, "id")
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if text(user.must(http.StatusOK, "GET", "/api/v1/projects/"+id, nil), "status") == "active" {
			return id
		}
		time.Sleep(200 * time.Millisecond)
	}
	user.harness.test.Fatal("プロジェクトが使えるようになりません")
	return ""
}

// adminDBFor は、このテストの DB への直接の接続を返す(上限の上書きなど、テストの準備に使う)。
func (harness *harness) adminDBFor() *sql.DB { return harness.testDB }
