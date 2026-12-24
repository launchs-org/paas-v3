// Package githubfake は、試験用の偽の GitHub(OAuth、REST API、ghcr.io、OIDC の公開鍵)。手書きの fake で、本物の GitHub には何も送らない。
// backend の本体には入らない(apitest と e2e だけが使う)。
package githubfake

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Issuer は、偽の OIDC token の発行者(本物と同じ値)。
const Issuer = "https://token.actions.githubusercontent.com"

// File は、リポジトリのファイル 1 つ。
type File struct {
	// Content は、中身。
	Content string
}

// Repo は、偽のリポジトリ 1 つ。
type Repo struct {
	// ID と FullName と DefaultBranch は、GitHub の応答になる値。Private と Archived と ReadOnly は、一覧と書き込みの条件。
	ID            int64
	FullName      string
	DefaultBranch string
	Private       bool
	Archived      bool
	ReadOnly      bool
	// Logins は、見える(書ける)利用者の GitHub アカウント名。
	Logins []string
	// Branches は、ブランチごとのファイル(パス → 中身)。
	Branches map[string]map[string]string
}

// Run は、偽の Actions の実行 1 回。
type Run struct {
	// ID と Branch と SHA は、実行の番号とブランチと commit。Status と Conclusion は、状態と結果。Steps は、工程。
	ID         int64
	Branch     string
	SHA        string
	Status     string
	Conclusion string
	Steps      []map[string]string
	CreatedAt  time.Time
}

// Commit は、workflow の書き込み 1 回。
type Commit struct {
	// Repo と Branch と Path と Content は、書き込んだ先と中身。Author は、作成者の名前。
	Repo    string
	Branch  string
	Path    string
	Content string
	Author  string
}

// Fake は、偽の GitHub。
type Fake struct {
	// Server は、起動したサーバー。URL は、その接続先(WEB、API、レジストリ、公開鍵が同じ所にある)。
	Server *httptest.Server
	// key は、OIDC token の署名の鍵(秘密鍵は、偽の GitHub だけが持つ)。
	key *rsa.PrivateKey

	// mutex は、下の値を守る。
	mutex sync.Mutex
	// clientID と clientSecret は、OAuth App の設定。codes は、発行した認可コード(→ アカウント名)。tokens は、発行した access token(→ アカウント名)。
	clientID     string
	clientSecret string
	codes        map[string]string
	tokens       map[string]string
	revoked      map[string]bool
	// repos は、リポジトリ。runs は、実行。images は、取得できるイメージ(名前:タグ)。commits は、workflow の書き込み。
	repos   map[string]*Repo
	runs    map[string][]Run
	images  map[string]bool
	commits []Commit
	// nextRun は、次の実行の番号。nextSHA は、次の commit の番号。
	nextRun int64
	nextSHA int
	// calls は、受けた要求の記録(「何も送っていない」ことの確認に使う)。
	calls []string
	// clock は、今の時刻(偽の実行の作成時刻と、token の発行時刻になる)。
	clock func() time.Time
	// failures は、API ごとに、決まった状態コードを返させる(例: "PUT contents" → 403)。
	failures map[string]int
}

// New は、偽の GitHub を起動する。clientID と clientSecret は、OAuth App の設定。
func New(clientID string, clientSecret string) *Fake {
	key, keyError := rsa.GenerateKey(rand.Reader, 2048)
	if keyError != nil {
		panic(keyError)
	}
	fake := &Fake{key: key, clientID: clientID, clientSecret: clientSecret, codes: map[string]string{}, tokens: map[string]string{}, revoked: map[string]bool{},
		repos: map[string]*Repo{}, runs: map[string][]Run{}, images: map[string]bool{}, failures: map[string]int{}, nextRun: 1000, nextSHA: 1,
		clock: time.Now} //nolint:forbidigo // 試験用の偽物の、時計の既定(本体のコードではない)
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.serve))
	return fake
}

// Close は、サーバーを止める。
func (fake *Fake) Close() { fake.Server.Close() }

// URL は、偽の GitHub の接続先。
func (fake *Fake) URL() string { return fake.Server.URL }

// JWKSURL は、偽の OIDC の公開鍵の取得先。
func (fake *Fake) JWKSURL() string { return fake.Server.URL + "/jwks" }

// AddRepo は、リポジトリを足す。
func (fake *Fake) AddRepo(repo Repo) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	copied := repo
	fake.repos[repo.FullName] = &copied
}

// IssueCode は、利用者が許可したことにして、認可コードを発行する。
func (fake *Fake) IssueCode(login string) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	code := "code-" + randomText()
	fake.codes[code] = login
	return code
}

// Revoked は、許可の取り消しを受けた token があるか。
func (fake *Fake) Revoked() bool {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.revoked) > 0
}

// Commits は、workflow の書き込みの記録を返す。
func (fake *Fake) Commits() []Commit {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]Commit(nil), fake.commits...)
}

// Calls は、受けた要求の記録を返す。
func (fake *Fake) Calls() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string(nil), fake.calls...)
}

// Fail は、「メソッド パス」の接頭辞に合う要求に、決まった状態コードを返させる(0 で解除)。
func (fake *Fake) Fail(match string, status int) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if status == 0 {
		delete(fake.failures, match)
		return
	}
	fake.failures[match] = status
}

// Build は、ビルドの実行を 1 回、終わった状態で足す。成功なら、イメージも取得できるようにする。失敗なら、failedStep の工程が失敗する。
func (fake *Fake) Build(fullName string, branch string, sha string, success bool, failedStep string) Run {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.nextRun++
	run := Run{ID: fake.nextRun, Branch: branch, SHA: sha, Status: "completed", Conclusion: "success", CreatedAt: fake.clock().UTC()}
	steps := []string{"checkout", "login", "build", "push"}
	for _, name := range steps {
		conclusion := "success"
		if !success && name == failedStep {
			conclusion = "failure"
		}
		run.Steps = append(run.Steps, map[string]string{"name": name, "status": "completed", "conclusion": conclusion})
	}
	if !success {
		run.Conclusion = "failure"
	}
	fake.runs[fullName] = append([]Run{run}, fake.runs[fullName]...)
	if success {
		fake.images[strings.ToLower(fullName)+"/"+strconv.FormatInt(fake.repos[fullName].ID, 10)+":"+sha] = true
	}
	return run
}

// StartBuild は、ビルドが動いている実行を足す(まだ終わっていない)。
func (fake *Fake) StartBuild(fullName string, branch string, sha string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.nextRun++
	run := Run{ID: fake.nextRun, Branch: branch, SHA: sha, Status: "in_progress", CreatedAt: fake.clock().UTC(),
		Steps: []map[string]string{{"name": "checkout", "status": "completed", "conclusion": "success"}, {"name": "build", "status": "in_progress", "conclusion": ""}}}
	fake.runs[fullName] = append([]Run{run}, fake.runs[fullName]...)
}

// NextSHA は、新しい commit の ID(40 文字の 16 進)を作る。
func (fake *Fake) NextSHA() string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.nextSHA++
	return fmt.Sprintf("%040x", fake.nextSHA)
}

// HideImage は、イメージを取得できない状態にする(公開範囲が Public でない場合)。
func (fake *Fake) HideImage(imageWithTag string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	delete(fake.images, imageWithTag)
}

// ActionsClaims は、偽の OIDC token に入れる内容。
type ActionsClaims struct {
	// Audience は宛先、Subject は主体。RepositoryID は番号(文字列)。WorkflowRef と Ref は、実行した workflow とブランチ。Expires は期限。
	Audience     string
	RepositoryID int64
	WorkflowRef  string
	Ref          string
	Expires      time.Time
	// Issuer は、空なら本物と同じ発行者。
	Issuer string
}

// SignToken は、偽の鍵で OIDC token に署名する。
func (fake *Fake) SignToken(claims ActionsClaims) string {
	return fake.signWith(fake.key, "test-key", claims)
}

// SignTokenWithOtherKey は、公開されていない別の鍵で署名した token を作る(偽の署名を断ることの確認に使う)。
func (fake *Fake) SignTokenWithOtherKey(claims ActionsClaims) string {
	other, keyError := rsa.GenerateKey(rand.Reader, 2048)
	if keyError != nil {
		panic(keyError)
	}
	return fake.signWith(other, "test-key", claims)
}

// signWith は、鍵と kid を指定して署名する。
func (fake *Fake) signWith(key *rsa.PrivateKey, keyID string, claims ActionsClaims) string {
	issuer := claims.Issuer
	if issuer == "" {
		issuer = Issuer
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{"iss": issuer, "aud": claims.Audience, "sub": "repo:x", "exp": claims.Expires.Unix(), "iat": fake.clock().Add(-time.Minute).Unix(),
		"repository_id": strconv.FormatInt(claims.RepositoryID, 10), "workflow_ref": claims.WorkflowRef, "ref": claims.Ref})
	token.Header["kid"] = keyID
	signed, signError := token.SignedString(key)
	if signError != nil {
		panic(signError)
	}
	return signed
}

// randomText は、推測できない文字列。
func randomText() string {
	raw := make([]byte, 12)
	_, _ = rand.Read(raw) // 乱数が尽きることは無い
	return base64.RawURLEncoding.EncodeToString(raw)
}

// serve は、すべての要求をさばく。
func (fake *Fake) serve(writer http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	fake.calls = append(fake.calls, request.Method+" "+request.URL.Path)
	for match, status := range fake.failures {
		if strings.HasPrefix(request.Method+" "+request.URL.Path, match) {
			fake.mutex.Unlock()
			writer.WriteHeader(status)
			return
		}
	}
	fake.mutex.Unlock()
	path := request.URL.Path
	switch {
	case path == "/jwks":
		fake.jwks(writer)
	case path == "/login/oauth/access_token":
		fake.accessToken(writer, request)
	case path == "/token":
		fake.registryToken(writer, request)
	case strings.HasPrefix(path, "/v2/"):
		fake.manifest(writer, request)
	default:
		fake.api(writer, request)
	}
}

// writeJSON は、JSON を返す。
func writeJSON(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(body) // 試験用で、書き込みの失敗は打つ手が無い
}

// jwks は、OIDC の公開鍵の一覧を返す。
func (fake *Fake) jwks(writer http.ResponseWriter) {
	public := fake.key.PublicKey
	writeJSON(writer, http.StatusOK, map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "test-key", "use": "sig", "alg": "RS256",
		"n": base64.RawURLEncoding.EncodeToString(public.N.Bytes()), "e": base64.RawURLEncoding.EncodeToString(big(public.E))}}})
}

// big は、整数を、先頭の 0 を除いたバイト列にする。
func big(number int) []byte {
	var bytes []byte
	for number > 0 {
		bytes = append([]byte{byte(number & 0xff)}, bytes...)
		number >>= 8
	}
	return bytes
}

// accessToken は、認可コードを access token に交換する(コードは 1 回だけ使える)。
func (fake *Fake) accessToken(writer http.ResponseWriter, request *http.Request) {
	body, _ := io.ReadAll(request.Body)
	form, _ := url.ParseQuery(string(body))
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	login, valid := fake.codes[form.Get("code")]
	if form.Get("client_id") != fake.clientID || form.Get("client_secret") != fake.clientSecret || !valid {
		writeJSON(writer, http.StatusOK, map[string]string{"error": "bad_verification_code"})
		return
	}
	delete(fake.codes, form.Get("code"))
	token := "gho_" + randomText()
	fake.tokens[token] = login
	writeJSON(writer, http.StatusOK, map[string]string{"access_token": token, "token_type": "bearer"})
}

// registryToken は、イメージが公開されていれば、取得用の token を返す。
func (fake *Fake) registryToken(writer http.ResponseWriter, request *http.Request) {
	name := strings.TrimSuffix(strings.TrimPrefix(request.URL.Query().Get("scope"), "repository:"), ":pull")
	fake.mutex.Lock()
	known := false
	for image := range fake.images {
		if strings.HasPrefix(image, name+":") {
			known = true
		}
	}
	fake.mutex.Unlock()
	if !known {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"token": "anonymous"})
}

// manifest は、イメージの manifest があるかを返す。
func (fake *Fake) manifest(writer http.ResponseWriter, request *http.Request) {
	rest := strings.TrimPrefix(request.URL.Path, "/v2/")
	name, tag, found := strings.Cut(rest, "/manifests/")
	fake.mutex.Lock()
	exists := found && fake.images[name+":"+tag]
	fake.mutex.Unlock()
	if !exists || request.Header.Get("Authorization") != "Bearer anonymous" {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	writer.WriteHeader(http.StatusOK)
}
