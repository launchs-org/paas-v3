// Package client は、GitHub を呼ぶクライアント(OAuth、REST API、ghcr.io の確認)と、GitHub Actions の OIDC token の確認を持つ。
// access token と client secret は、ログにもエラーにも含めない。
package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/github/model"
)

// Scope は、利用者に求める権限(公開リポジトリの読み書きと、workflow ファイルの変更)。
const Scope = "public_repo workflow"

// requestTimeout は、GitHub への 1 回の通信の上限。
const requestTimeout = 20 * time.Second

// maxResponseBytes は、応答として読む大きさの上限(構成の一覧が大きいことがあるので広めに取る)。
const maxResponseBytes = 16 << 20

// pageLimit は、一覧を読むページ数の上限(1 ページ 100 件)。
const pageLimit = 3

// GitHub の操作の失敗の種類。
var (
	// ErrNotManaged は、同じ場所に、この PaaS が作っていない workflow があるとき。
	ErrNotManaged = errors.New("この PaaS が作っていない workflow が、すでにあります")
	// ErrNotFound は、対象が無いとき。
	ErrNotFound = errors.New("GitHub に、対象がありません")
	// ErrForbidden は、操作が許されていないとき(organization が許可していない、ブランチの保護など)。
	ErrForbidden = errors.New("GitHub が、この操作を許可しませんでした")
	// ErrUnauthorized は、許可が取り消された、または期限が切れたとき。
	ErrUnauthorized = errors.New("GitHub の許可が、無効になっています")
)

// repositoryNamePattern は、「所有者/名前」の形だけを認める(API のパスに埋め込むため)。
var repositoryNamePattern = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`)

// Config は、OAuth App の設定と、接続先。
type Config struct {
	// ClientID と ClientSecret は、OAuth App の ID と秘密。RedirectURL は、許可のあとの戻り先。
	ClientID     string
	ClientSecret string
	RedirectURL  string
	// WebBaseURL、APIBaseURL、RegistryBaseURL は、接続先(空なら本物の GitHub。試験で偽の GitHub に差し替える)。
	WebBaseURL      string
	APIBaseURL      string
	RegistryBaseURL string
	// InstanceID は、workflow のファイル名(<ID>-launchs.yml)に使う、この PaaS の ID。
	InstanceID string
}

// Client は、GitHub の API を呼ぶ。
type Client struct {
	// config は、設定と接続先。httpClient は、時間の上限つきの通信。
	config     Config
	httpClient *http.Client
}

// New は、Client を作る。接続先が空なら、本物の GitHub にする。
func New(config Config) *Client {
	if config.WebBaseURL == "" {
		config.WebBaseURL = "https://github.com"
	}
	if config.APIBaseURL == "" {
		config.APIBaseURL = "https://api.github.com"
	}
	if config.RegistryBaseURL == "" {
		config.RegistryBaseURL = "https://" + model.ImageHost
	}
	return &Client{config: config, httpClient: &http.Client{Timeout: requestTimeout}}
}

// PermissionsURL は、利用者が organization の許可を与える GitHub の画面の URL(OAuth App の ID は公開してよい値)。
func (client *Client) PermissionsURL() string {
	return client.config.WebBaseURL + "/settings/connections/applications/" + url.PathEscape(client.config.ClientID)
}

// AuthorizeURL は、利用者に許可を求める画面の URL を作る。
// GitHub にログインしたままでも、どのアカウントで許可するかを選び直させる(prompt=select_account)。
func (client *Client) AuthorizeURL(state string) string {
	query := url.Values{"client_id": {client.config.ClientID}, "redirect_uri": {client.config.RedirectURL}, "scope": {Scope}, "state": {state}, "prompt": {"select_account"}}
	return client.config.WebBaseURL + "/login/oauth/authorize?" + query.Encode()
}

// ExchangeCode は、認可コードを access token に交換する。
func (client *Client) ExchangeCode(ctx context.Context, code string) (string, error) {
	form := url.Values{"client_id": {client.config.ClientID}, "client_secret": {client.config.ClientSecret}, "code": {code}, "redirect_uri": {client.config.RedirectURL}}
	request, requestError := http.NewRequestWithContext(ctx, http.MethodPost, client.config.WebBaseURL+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	if requestError != nil {
		return "", errors.New("access token の要求を作れません")
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	response, responseError := client.httpClient.Do(request)
	if responseError != nil {
		return "", errors.New("GitHub に届きませんでした")
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	// GitHub は、失敗も 200 で返すことがあるので、本文を見る。
	var result struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if decodeError := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&result); decodeError != nil {
		return "", errors.New("GitHub の応答を読めませんでした")
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("access token を取得できませんでした: %s", result.Error)
	}
	return result.AccessToken, nil
}

// apiRequest は、REST API への 1 回の要求。
type apiRequest struct {
	// method と path は、呼び先。token は、利用者の access token。body は、JSON にして送る本文(無ければ nil)。
	method string
	path   string
	token  string
	body   any
}

// call は、REST API を 1 回呼ぶ。404 は ErrNotFound、401 は ErrUnauthorized、ほかの失敗は状態コードだけを含むエラーにする(token も応答の本文も含めない)。
func (client *Client) call(ctx context.Context, call apiRequest, result any) error {
	var reader io.Reader
	if call.body != nil {
		encoded, encodeError := json.Marshal(call.body)
		if encodeError != nil {
			return encodeError
		}
		reader = bytes.NewReader(encoded)
	}
	request, requestError := http.NewRequestWithContext(ctx, call.method, client.config.APIBaseURL+call.path, reader)
	if requestError != nil {
		return errors.New("GitHub の要求を作れません")
	}
	request.Header.Set("Authorization", "Bearer "+call.token)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "launchs")
	response, responseError := client.httpClient.Do(request)
	if responseError != nil {
		return errors.New("GitHub に届きませんでした")
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	switch {
	case response.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case response.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case response.StatusCode == http.StatusForbidden && response.Header.Get("X-RateLimit-Remaining") != "0":
		// 回数の上限も 403 なので、残りがあるときだけ、許可の問題とする。
		return ErrForbidden
	case response.StatusCode >= http.StatusMultipleChoices:
		return fmt.Errorf("GitHub API が失敗しました(HTTP %d)", response.StatusCode)
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(result)
}

// Login は、許可した GitHub アカウントの名前を返す。
func (client *Client) Login(ctx context.Context, token string) (string, error) {
	var account struct {
		Login string `json:"login"`
	}
	callError := client.call(ctx, apiRequest{method: http.MethodGet, path: "/user", token: token, body: nil}, &account)
	return account.Login, callError
}

// Revoke は、利用者がこの OAuth App に与えた許可を、GitHub の側で取り消す(この許可の token は、全て無効になる)。
// token だけを無効にすると許可が残り、つなぎ直すときに、許可の画面(organization の選択)が出ない。
func (client *Client) Revoke(ctx context.Context, token string) error {
	encoded, encodeError := json.Marshal(map[string]string{"access_token": token})
	if encodeError != nil {
		return encodeError
	}
	request, requestError := http.NewRequestWithContext(ctx, http.MethodDelete, client.config.APIBaseURL+"/applications/"+url.PathEscape(client.config.ClientID)+"/grant", bytes.NewReader(encoded))
	if requestError != nil {
		return errors.New("許可の取り消しの要求を作れません")
	}
	// この API だけは、OAuth App の ID と秘密で認証する。
	request.SetBasicAuth(client.config.ClientID, client.config.ClientSecret)
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("User-Agent", "launchs")
	response, responseError := client.httpClient.Do(request)
	if responseError != nil {
		return errors.New("GitHub に届きませんでした")
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("access token を無効にできませんでした(HTTP %d)", response.StatusCode)
	}
	return nil
}

// PublicRepositories は、利用者と、利用者が属する organization の公開リポジトリを、更新が新しい順に返す(最大 pageLimit × 100 件)。
func (client *Client) PublicRepositories(ctx context.Context, token string) ([]model.Repository, error) {
	var repositories []model.Repository
	for page := 1; page <= pageLimit; page++ {
		var found []model.Repository
		path := "/user/repos?visibility=public&affiliation=owner,organization_member&sort=pushed&per_page=100&page=" + strconv.Itoa(page)
		if callError := client.call(ctx, apiRequest{method: http.MethodGet, path: path, token: token, body: nil}, &found); callError != nil {
			return nil, callError
		}
		repositories = append(repositories, found...)
		if len(found) < 100 {
			break
		}
	}
	return repositories, nil
}

// validFullName は、「所有者/名前」の形か(API のパスに埋め込むので、形を確かめる)。
func validFullName(fullName string) bool {
	return repositoryNamePattern.MatchString(fullName) && !strings.Contains(fullName, "..")
}

// Branches は、リポジトリのブランチの名前を返す(最大 pageLimit × 100 件)。
func (client *Client) Branches(ctx context.Context, token string, fullName string) ([]string, error) {
	if !validFullName(fullName) {
		return nil, ErrNotFound
	}
	names := []string{}
	for page := 1; page <= pageLimit; page++ {
		var found []struct {
			Name string `json:"name"`
		}
		path := "/repos/" + fullName + "/branches?per_page=100&page=" + strconv.Itoa(page)
		if callError := client.call(ctx, apiRequest{method: http.MethodGet, path: path, token: token, body: nil}, &found); callError != nil {
			return nil, callError
		}
		for _, branch := range found {
			names = append(names, branch.Name)
		}
		if len(found) < 100 {
			break
		}
	}
	return names, nil
}

// Tree は、指定のブランチの、全てのファイルとフォルダーを返す。
func (client *Client) Tree(ctx context.Context, token string, fullName string, branch string) ([]model.TreeEntry, error) {
	if !validFullName(fullName) {
		return nil, ErrNotFound
	}
	var result struct {
		Tree []model.TreeEntry `json:"tree"`
	}
	callError := client.call(ctx, apiRequest{method: http.MethodGet, path: "/repos/" + fullName + "/git/trees/" + url.PathEscape(branch) + "?recursive=1", token: token, body: nil}, &result)
	return result.Tree, callError
}

// FileContent は、指定のファイルの内容を返す(パスは、構成の一覧にあった、安全な文字だけのもの)。
func (client *Client) FileContent(ctx context.Context, token string, fullName string, branch string, path string) (string, error) {
	if !validFullName(fullName) {
		return "", ErrNotFound
	}
	parts := strings.Split(path, "/")
	for index := range parts {
		parts[index] = url.PathEscape(parts[index])
	}
	var result struct {
		Content string `json:"content"`
	}
	endpoint := "/repos/" + fullName + "/contents/" + strings.Join(parts, "/") + "?ref=" + url.QueryEscape(branch)
	if callError := client.call(ctx, apiRequest{method: http.MethodGet, path: endpoint, token: token, body: nil}, &result); callError != nil {
		return "", callError
	}
	// GitHub は、改行を挟んだ base64 を返す。
	decoded, decodeError := base64.StdEncoding.DecodeString(strings.ReplaceAll(result.Content, "\n", ""))
	return string(decoded), decodeError
}

// PutWorkflow は、workflow を、指定のブランチに commit する。作成者は launchs-bot にする。
// 同じ場所に、この PaaS が作っていないファイル(印で始まらないもの)があれば、上書きせず ErrNotManaged。
// 副作用: 利用者のリポジトリに、commit が 1 つ増える。
func (client *Client) PutWorkflow(ctx context.Context, token string, fullName string, branch string, content string) error {
	if !validFullName(fullName) {
		return ErrNotFound
	}
	path := "/repos/" + fullName + "/contents/" + model.WorkflowPath(client.config.InstanceID)
	var existing struct {
		SHA     string `json:"sha"`
		Content string `json:"content"`
	}
	getError := client.call(ctx, apiRequest{method: http.MethodGet, path: path + "?ref=" + url.QueryEscape(branch), token: token, body: nil}, &existing)
	if getError != nil && !errors.Is(getError, ErrNotFound) {
		return getError
	}
	// 利用者本人の操作と区別できるように、作成者を bot にする(メールは、実在しないドメインにする)。
	bot := map[string]string{"name": "launchs-bot", "email": "bot@launchs.invalid"}
	body := map[string]any{"message": "[launchs] ビルドの workflow を追加", "content": base64.StdEncoding.EncodeToString([]byte(content)), "author": bot, "committer": bot, "branch": branch}
	if getError == nil {
		decoded, decodeError := base64.StdEncoding.DecodeString(strings.ReplaceAll(existing.Content, "\n", ""))
		if decodeError != nil {
			return decodeError
		}
		if !strings.HasPrefix(string(decoded), model.ManagedMarker) {
			return ErrNotManaged
		}
		body["sha"] = existing.SHA
		body["message"] = "[launchs] ビルドの workflow を更新"
	}
	return client.call(ctx, apiRequest{method: http.MethodPut, path: path, token: token, body: body}, nil)
}

// Workflow は、指定のブランチにある、この PaaS の workflow の内容を返す。まだ無ければ ErrNotFound。
func (client *Client) Workflow(ctx context.Context, token string, fullName string, branch string) (string, error) {
	return client.FileContent(ctx, token, fullName, branch, model.WorkflowPath(client.config.InstanceID))
}

// Runs は、この PaaS の workflow の、指定のブランチの直近の実行を、新しい順に返す(5 件)。workflow がまだ無ければ ErrNotFound。
func (client *Client) Runs(ctx context.Context, token string, fullName string, branch string) ([]model.Run, error) {
	if !validFullName(fullName) {
		return nil, ErrNotFound
	}
	var result struct {
		Runs []model.Run `json:"workflow_runs"`
	}
	endpoint := "/repos/" + fullName + "/actions/workflows/" + model.WorkflowFile(client.config.InstanceID) + "/runs?per_page=5&branch=" + url.QueryEscape(branch)
	callError := client.call(ctx, apiRequest{method: http.MethodGet, path: endpoint, token: token, body: nil}, &result)
	return result.Runs, callError
}

// Steps は、実行の工程を返す(最初の job のもの。job がまだ無ければ空)。
func (client *Client) Steps(ctx context.Context, token string, fullName string, runID int64) ([]model.BuildStep, error) {
	if !validFullName(fullName) {
		return nil, ErrNotFound
	}
	var result struct {
		Jobs []struct {
			Steps []model.BuildStep `json:"steps"`
		} `json:"jobs"`
	}
	callError := client.call(ctx, apiRequest{method: http.MethodGet, path: "/repos/" + fullName + "/actions/runs/" + strconv.FormatInt(runID, 10) + "/jobs", token: token, body: nil}, &result)
	if callError != nil || len(result.Jobs) == 0 {
		return []model.BuildStep{}, callError
	}
	return result.Jobs[0].Steps, nil
}

// Pullable は、認証なしで、イメージを取得できるか(runtime が取得するときと同じ条件)。レジストリに届かなければエラー。
func (client *Client) Pullable(ctx context.Context, imageName string, tag string) (bool, error) {
	name := strings.TrimPrefix(imageName, model.ImageHost+"/")
	tokenRequest, tokenRequestError := http.NewRequestWithContext(ctx, http.MethodGet, client.config.RegistryBaseURL+"/token?scope=repository:"+url.QueryEscape(name)+":pull", nil)
	if tokenRequestError != nil {
		return false, errors.New("レジストリの要求を作れません")
	}
	tokenResponse, tokenError := client.httpClient.Do(tokenRequest)
	if tokenError != nil {
		return false, errors.New("レジストリに届きませんでした")
	}
	defer func() { _ = tokenResponse.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	// 非公開や、存在しないものは、ここで断られる。
	if tokenResponse.StatusCode != http.StatusOK {
		return false, nil
	}
	var anonymous struct {
		Token string `json:"token"`
	}
	if decodeError := json.NewDecoder(io.LimitReader(tokenResponse.Body, maxResponseBytes)).Decode(&anonymous); decodeError != nil {
		return false, errors.New("レジストリの応答を読めませんでした")
	}
	request, requestError := http.NewRequestWithContext(ctx, http.MethodHead, client.config.RegistryBaseURL+"/v2/"+name+"/manifests/"+url.PathEscape(tag), nil)
	if requestError != nil {
		return false, errors.New("レジストリの要求を作れません")
	}
	request.Header.Set("Authorization", "Bearer "+anonymous.Token)
	request.Header.Set("Accept", "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json")
	response, responseError := client.httpClient.Do(request)
	if responseError != nil {
		return false, errors.New("レジストリに届きませんでした")
	}
	defer func() { _ = response.Body.Close() }() // 読み終わった後の失敗は、打つ手が無い
	return response.StatusCode == http.StatusOK, nil
}
