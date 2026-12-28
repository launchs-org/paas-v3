// Package client は、launchs の API を呼ぶ。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/cli/src/cli"
)

// maxResponseBytes は、応答を読む上限(ログの 1 万行が収まる大きさ)。
const maxResponseBytes = 64 << 20

// Client は、API の呼び出し。
type Client struct {
	// base は、接続先。token は、API トークン。
	base  string
	token string
	// accessID と accessSecret は、Cloudflare Access の service token。
	accessID     string
	accessSecret string
	// agent は、User-Agent。
	agent string
	http  *http.Client
}

// Options は、接続の指定。
type Options struct {
	URL, Token, AccessID, AccessSecret, Agent string
}

// New は、クライアントを作る。
func New(options Options) *Client {
	return &Client{base: options.URL, token: options.Token, accessID: options.AccessID, accessSecret: options.AccessSecret, agent: options.Agent,
		// 別の場所へ転送されたら追わない(トークンを、ほかへ送らないため)。
		http: &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Call は、/api/v1 の下を呼び、応答の JSON を返す。本文が無ければ nil。
func (client *Client) Call(ctx context.Context, method string, path string, body any) (any, error) {
	var reader io.Reader
	if body != nil {
		encoded, encodeError := json.Marshal(body)
		if encodeError != nil {
			return nil, cli.Fail(cli.ExitFailed, "error", "送る内容を作れません")
		}
		reader = bytes.NewReader(encoded)
	}
	request, requestError := http.NewRequestWithContext(ctx, method, client.base+"/api/v1"+path, reader)
	if requestError != nil {
		return nil, cli.Usage("呼ぶ先が正しくありません: %s", path)
	}
	if client.token != "" {
		request.Header.Set("Authorization", "Bearer "+client.token)
	}
	if client.accessID != "" {
		request.Header.Set("CF-Access-Client-Id", client.accessID)
		request.Header.Set("CF-Access-Client-Secret", client.accessSecret)
	}
	request.Header.Set("User-Agent", client.agent)
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, doError := client.http.Do(request)
	if doError != nil {
		return nil, cli.Fail(cli.ExitUnavailable, "network", "%s につながりません", client.base)
	}
	defer func() { _ = response.Body.Close() }()
	data, readError := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if readError != nil {
		return nil, cli.Fail(cli.ExitUnavailable, "network", "応答を読めません")
	}
	if isAccessPage(response) {
		return nil, cli.Fail(cli.ExitAuth, "cloudflare_access",
			"Cloudflare Access に止められました。環境変数 CF_ACCESS_CLIENT_ID と CF_ACCESS_CLIENT_SECRET に service token を入れてください")
	}
	if response.StatusCode >= 300 {
		return nil, failureOf(response.StatusCode, data)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var decoded any
	if decodeError := json.Unmarshal(data, &decoded); decodeError != nil {
		return nil, cli.Fail(cli.ExitUnavailable, "network", "launchs の応答ではありません。接続先の URL を確かめてください")
	}
	return decoded, nil
}

// isAccessPage は、API ではなく、Cloudflare Access のログインへ送られたか。
func isAccessPage(response *http.Response) bool {
	return strings.Contains(response.Header.Get("Location"), "cloudflareaccess.com") ||
		(response.StatusCode >= 300 && strings.Contains(response.Header.Get("Www-Authenticate"), "Cloudflare-Access"))
}

// failureOf は、エラーの応答を、終了コードのあるエラーにする。
func failureOf(status int, data []byte) error {
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Details []struct {
				Field   string `json:"field"`
				Message string `json:"message"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(data, &body)
	message := body.Error.Message
	if message == "" {
		message = http.StatusText(status)
	}
	for _, detail := range body.Error.Details {
		message += " / " + detail.Field + ": " + detail.Message
	}
	code := cli.ExitFailed
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		code = cli.ExitAuth
	case status == http.StatusNotFound:
		code = cli.ExitNotFound
	case status == http.StatusConflict || status == http.StatusTooManyRequests:
		code = cli.ExitConflict
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity || status == http.StatusRequestEntityTooLarge:
		code = cli.ExitInvalid
	case status >= 500 || status == http.StatusNotImplemented:
		code = cli.ExitUnavailable
	}
	kind := body.Error.Code
	if kind == "" {
		kind = "error"
	}
	return &cli.Error{Kind: kind, Message: message, Code: code}
}
