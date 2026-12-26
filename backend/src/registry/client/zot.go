// Package client は、レジストリ(zot)の API を呼ぶ。使うのは、掃除の manifest の削除だけ。
package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/model"
)

// deleteTokenLifetime は、削除の token の期限。
const deleteTokenLifetime = time.Minute

// deleteSubject は、削除の token の持ち主の名前(zot のログに出る)。
const deleteSubject = "paas-cleanup"

// Zot は、zot の API のクライアント。
type Zot struct {
	// baseURL は、backend から見た zot の URL(末尾の / なし)。
	baseURL string
	// registry は、token の署名。
	registry *model.Registry
	// http は、通信の道具。
	http *http.Client
}

// NewZot は、クライアントを作る。
func NewZot(baseURL string, registry *model.Registry) *Zot {
	return &Zot{baseURL: strings.TrimRight(baseURL, "/"), registry: registry, http: &http.Client{Timeout: 30 * time.Second}}
}

// Delete は、manifest を digest で消す。もう無いものは、成功とする。
// token は、そのリポジトリの pull と delete だけで、ここから外に出さない。
func (zot *Zot) Delete(ctx context.Context, repository string, digest string) error {
	access := []model.Access{{Type: "repository", Name: repository, Actions: []string{model.ActionPull, model.ActionDelete}}}
	token, tokenError := zot.registry.Token(deleteSubject, access, deleteTokenLifetime)
	if tokenError != nil {
		return tokenError
	}
	request, requestError := http.NewRequestWithContext(ctx, http.MethodDelete, zot.baseURL+"/v2/"+repository+"/manifests/"+digest, nil)
	if requestError != nil {
		return fmt.Errorf("削除の要求を作れません: %w", requestError)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, sendError := zot.http.Do(request)
	if sendError != nil {
		return fmt.Errorf("レジストリに問い合わせられません: %w", sendError)
	}
	defer func() { _ = response.Body.Close() }() // 本文は読まないので、閉じる失敗に打つ手は無い
	if response.StatusCode != http.StatusAccepted && response.StatusCode != http.StatusNotFound {
		return fmt.Errorf("レジストリが削除に %d を返しました", response.StatusCode)
	}
	return nil
}
