// Package turnstile は、Cloudflare Turnstile(人が操作しているかの確認)の結果を、Cloudflare に問い合わせて確かめる。
package turnstile

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// VerifyURL は、結果を確かめる先。
const VerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// Verifier は、画面が受け取った合言葉(token)を確かめる。
type Verifier struct {
	// secret は、この widget の秘密の鍵。ログにもエラーの文にも出さない。
	secret string
	// endpoint は、問い合わせ先(テストでは差し替える)。
	endpoint string
	// client は、問い合わせに使う。止まった相手を待ち続けないよう、時間の上限を付ける。
	client *http.Client
}

// NewVerifier は、verifier を作る。
func NewVerifier(secret string, endpoint string) *Verifier {
	return &Verifier{secret: secret, endpoint: endpoint, client: &http.Client{Timeout: 10 * time.Second}}
}

// Verify は、token が本物なら true を返す。問い合わせ自体ができないときは error を返す(呼ぶ側は通さない)。
func (verifier *Verifier) Verify(ctx context.Context, token string, ip string) (bool, error) {
	// Cloudflare の token は 2048 文字まで。空や長すぎる値は、問い合わせるまでもない。
	if token == "" || len(token) > 2048 {
		return false, nil
	}
	form := url.Values{"secret": {verifier.secret}, "response": {token}}
	if ip != "" {
		form.Set("remoteip", ip)
	}
	request, requestError := http.NewRequestWithContext(ctx, http.MethodPost, verifier.endpoint, strings.NewReader(form.Encode()))
	if requestError != nil {
		return false, fmt.Errorf("turnstile の要求を作れません: %w", requestError)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, sendError := verifier.client.Do(request)
	if sendError != nil {
		return false, fmt.Errorf("turnstile に問い合わせできません: %w", sendError)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("turnstile が状態 %d を返しました", response.StatusCode)
	}
	var result struct {
		Success bool `json:"success"`
	}
	if decodeError := json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result); decodeError != nil {
		return false, fmt.Errorf("turnstile の応答を読めません: %w", decodeError)
	}
	return result.Success, nil
}
