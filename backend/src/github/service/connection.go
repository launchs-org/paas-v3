// Package service は、GitHub 連携の手順(接続、リポジトリの読み取り、結び付けの作成と変更、見回り、workflow からの知らせ)を組み立てる。
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/github/client"
	"github.com/launchs-org/paas-v3/src/github/model"
	"github.com/launchs-org/paas-v3/src/github/repository"
)

// stateLifetime は、許可の往復にかけてよい時間。
const stateLifetime = 10 * time.Minute

// maxExposedLookups は、EXPOSE を調べる Dockerfile の数の上限。
const maxExposedLookups = 10

// ConnectionStore は、接続と OAuth の state の保存先(repository が満たす)。
type ConnectionStore interface {
	Find(ctx context.Context, userID string) (repository.Connection, error)
	Upsert(ctx context.Context, connection repository.Connection) error
	Delete(ctx context.Context, userID string) error
	CreateState(ctx context.Context, stateHash string, userID string, sessionHash string, expiresAt time.Time) error
	ConsumeState(ctx context.Context, stateHash string) (string, string, error)
}

// GitHubAPI は、GitHub の操作(client.Client が満たす)。
type GitHubAPI interface {
	PermissionsURL() string
	AuthorizeURL(state string) string
	ExchangeCode(ctx context.Context, code string) (string, error)
	Login(ctx context.Context, token string) (string, error)
	Revoke(ctx context.Context, token string) error
	PublicRepositories(ctx context.Context, token string) ([]model.Repository, error)
	Branches(ctx context.Context, token string, fullName string) ([]string, error)
	Tree(ctx context.Context, token string, fullName string, branch string) ([]model.TreeEntry, error)
	FileContent(ctx context.Context, token string, fullName string, branch string, path string) (string, error)
	Workflow(ctx context.Context, token string, fullName string, branch string) (string, error)
	PutWorkflow(ctx context.Context, token string, fullName string, branch string, content string) error
	Runs(ctx context.Context, token string, fullName string, branch string) ([]model.Run, error)
	Steps(ctx context.Context, token string, fullName string, runID int64) ([]model.BuildStep, error)
	Pullable(ctx context.Context, imageName string, tag string) (bool, error)
}

// ConnectionService は、GitHub の接続と、リポジトリの読み取りを行う。
type ConnectionService struct {
	// store は、接続の保存先。api は、GitHub。box は、access token の暗号化。
	store ConnectionStore
	api   GitHubAPI
	box   *secretbox.Box
	// enabled は、OAuth App の設定がそろっているか(無ければ、機能だけを止める)。
	enabled bool
	// clock は、今の時刻。
	clock func() time.Time
}

// NewConnectionService は、サービスを作る。enabled が false なら、接続の状態の確認以外は 503 を返す。
func NewConnectionService(store ConnectionStore, api GitHubAPI, box *secretbox.Box, enabled bool, clock func() time.Time) *ConnectionService {
	return &ConnectionService{store: store, api: api, box: box, enabled: enabled, clock: clock}
}

// Status は、接続の状態。
type Status struct {
	// Available は、サーバーに、GitHub 連携の設定があるか(無ければ、画面は「使えません」と出す)。
	Available bool `json:"available"`
	// Connected は、つないでいるか。Login は、GitHub のアカウント名。
	Connected bool   `json:"connected"`
	Login     string `json:"login"`
	// PermissionsURL は、organization の許可を与える GitHub の画面。
	PermissionsURL string `json:"permissions_url"`
}

// errUnavailable は、機能が止まっているときのエラー。
func errUnavailable() error {
	return apperror.New(503, "github_unavailable", "この PaaS では、GitHub との連携が設定されていません")
}

// errNotConnected は、GitHub につないでいないときのエラー。
func errNotConnected() error {
	return apperror.Conflict("github_not_connected", "GitHub につないでください")
}

// hashOf は、秘密の値(state、セッションの値)のハッシュ。DB には値そのものを入れない。
func hashOf(purpose string, value string) string {
	sum := sha256.Sum256([]byte(purpose + ":" + value))
	return hex.EncodeToString(sum[:])
}

// Status は、接続の状態を返す。
func (svc *ConnectionService) Status(ctx context.Context, userID string) (Status, error) {
	if !svc.enabled {
		return Status{}, nil
	}
	connection, findError := svc.store.Find(ctx, userID)
	if errors.Is(findError, repository.ErrNotFound) {
		return Status{Available: true}, nil
	}
	if findError != nil {
		return Status{}, apperror.Internal(findError)
	}
	return Status{Available: true, Connected: true, Login: connection.Login, PermissionsURL: svc.api.PermissionsURL()}, nil
}

// Authorize は、許可の画面の URL を作る。state は 1 回だけ使え、始めたブラウザのセッションに結び付ける(他人に URL を踏ませて、その人の GitHub を自分につなぐことを防ぐ)。
func (svc *ConnectionService) Authorize(ctx context.Context, userID string, sessionToken string) (string, error) {
	if !svc.enabled {
		return "", errUnavailable()
	}
	raw := make([]byte, 32)
	if _, randomError := rand.Read(raw); randomError != nil {
		return "", apperror.Internal(randomError)
	}
	state := base64.RawURLEncoding.EncodeToString(raw)
	if saveError := svc.store.CreateState(ctx, hashOf("state", state), userID, hashOf("session", sessionToken), svc.clock().Add(stateLifetime)); saveError != nil {
		return "", apperror.Internal(saveError)
	}
	return svc.api.AuthorizeURL(state), nil
}

// Callback は、GitHub から戻ってきたときに、state を確かめて、接続を保存する。
// state は、使うと同時に消える。無い、使用済み、期限切れ、別の利用者、別のセッションは、区別せず同じ 400 にする。
func (svc *ConnectionService) Callback(ctx context.Context, userID string, sessionToken string, code string, state string) error {
	if !svc.enabled {
		return errUnavailable()
	}
	invalid := apperror.InvalidRequest("つなぎ直してください(確認の有効期限が切れたか、不正な要求です)")
	if code == "" || state == "" {
		return invalid
	}
	stateUserID, stateSession, consumeError := svc.store.ConsumeState(ctx, hashOf("state", state))
	if errors.Is(consumeError, repository.ErrNotFound) {
		return invalid
	}
	if consumeError != nil {
		return apperror.Internal(consumeError)
	}
	if stateUserID != userID || stateSession != hashOf("session", sessionToken) {
		return invalid
	}
	token, exchangeError := svc.api.ExchangeCode(ctx, code)
	if exchangeError != nil {
		return apperror.InvalidRequest("GitHub の許可を受け取れませんでした").WithCause(exchangeError)
	}
	login, loginError := svc.api.Login(ctx, token)
	if loginError != nil {
		return apperror.New(502, "github_error", "GitHub のアカウントを確認できませんでした").WithCause(loginError)
	}
	sealed, sealError := svc.box.Seal([]byte(token))
	if sealError != nil {
		return apperror.Internal(sealError)
	}
	if saveError := svc.store.Upsert(ctx, repository.Connection{UserID: userID, Login: login, TokenCiphertext: sealed}); saveError != nil {
		return apperror.Internal(saveError)
	}
	return nil
}

// Token は、利用者の access token を復号して返す。つないでいなければ 409(github_not_connected)。
func (svc *ConnectionService) Token(ctx context.Context, userID string) (string, error) {
	if !svc.enabled {
		return "", errUnavailable()
	}
	connection, findError := svc.store.Find(ctx, userID)
	if errors.Is(findError, repository.ErrNotFound) {
		return "", errNotConnected()
	}
	if findError != nil {
		return "", apperror.Internal(findError)
	}
	plain, openError := svc.box.Open(connection.TokenCiphertext)
	if openError != nil {
		return "", apperror.Conflict("github_not_connected", "GitHub の接続を読めません。つなぎ直してください").WithCause(openError)
	}
	return string(plain), nil
}

// Disconnect は、接続を解除する。GitHub の側の許可の取り消しは、失敗しても進める(取り消せなかったことは、ログに残す)。
// 結び付けは消さない(ワークロードは動き続ける。GitHub から新しい版を受け取れなくなる)。
func (svc *ConnectionService) Disconnect(ctx context.Context, userID string) error {
	token, tokenError := svc.Token(ctx, userID)
	if tokenError != nil {
		return tokenError
	}
	if revokeError := svc.api.Revoke(ctx, token); revokeError != nil {
		slog.WarnContext(ctx, "GitHub の許可を取り消せませんでした", "error", revokeError.Error())
	}
	if deleteError := svc.store.Delete(ctx, userID); deleteError != nil {
		return apperror.Internal(deleteError)
	}
	return nil
}

// githubError は、GitHub の操作のエラーを、利用者に見せるエラーにする(token は、元のエラーにも含まれない)。
func githubError(cause error) error {
	switch {
	case errors.Is(cause, client.ErrNotFound):
		return apperror.NotFound().WithCause(cause)
	case errors.Is(cause, client.ErrForbidden):
		return apperror.Conflict("github_forbidden", "GitHub が許可しませんでした。organization のリポジトリは、GitHub で organization に許可を与えてください(ブランチの保護で、直接の commit が禁止されている場合もあります)").WithCause(cause)
	case errors.Is(cause, client.ErrUnauthorized):
		return apperror.Conflict("github_not_connected", "GitHub の許可が無効です。接続を解除して、つなぎ直してください").WithCause(cause)
	case errors.Is(cause, client.ErrNotManaged):
		return apperror.Conflict("workflow_exists", "同じ場所に、この PaaS が作っていない workflow が、すでにあります。上書きしません").WithCause(cause)
	case errors.Is(cause, model.ErrInvalidBuildChoice), errors.Is(cause, model.ErrInvalidBranch):
		return apperror.InvalidRequest(cause.Error()).WithCause(cause)
	}
	return apperror.New(502, "github_error", "GitHub の操作に失敗しました").WithCause(cause)
}

// Repositories は、利用者と organization の、書き込める公開リポジトリを返す。
func (svc *ConnectionService) Repositories(ctx context.Context, userID string) ([]model.Repository, error) {
	token, tokenError := svc.Token(ctx, userID)
	if tokenError != nil {
		return nil, tokenError
	}
	return svc.usable(ctx, token)
}

// usable は、token で見える公開リポジトリのうち、使えるものだけを返す。
func (svc *ConnectionService) usable(ctx context.Context, token string) ([]model.Repository, error) {
	repositories, listError := svc.api.PublicRepositories(ctx, token)
	if listError != nil {
		return nil, githubError(listError)
	}
	return slices.DeleteFunc(repositories, func(item model.Repository) bool { return !item.Usable() }), nil
}

// RequireRepository は、利用者の公開リポジトリの一覧にあるものだけを返す(画面の値は信用しない。無ければ 404)。
func (svc *ConnectionService) RequireRepository(ctx context.Context, userID string, fullName string) (string, model.Repository, error) {
	token, tokenError := svc.Token(ctx, userID)
	if tokenError != nil {
		return "", model.Repository{}, tokenError
	}
	repositories, listError := svc.usable(ctx, token)
	if listError != nil {
		return "", model.Repository{}, listError
	}
	index := slices.IndexFunc(repositories, func(item model.Repository) bool { return item.FullName == fullName })
	if index < 0 {
		return "", model.Repository{}, apperror.NotFound()
	}
	return token, repositories[index], nil
}

// SourceView は、画面で選ぶための構成と、公開先、ポートの推測。
type SourceView struct {
	// Source は、フォルダーと Dockerfile。
	model.Source
	// Image は、公開先のイメージ名(タグを除く)。
	Image string `json:"image"`
	// Ports は、Dockerfile のパスごとの、EXPOSE のポート(分かるものだけ)。
	Ports map[string]int `json:"ports"`
	// Branch は、中身を読んだブランチ。DefaultBranch は、既定のブランチ。Branches は、選べるブランチ。
	Branch        string   `json:"branch"`
	DefaultBranch string   `json:"default_branch"`
	Branches      []string `json:"branches"`
}

// Source は、リポジトリの構成を返す(branch が空なら、既定のブランチ)。
func (svc *ConnectionService) Source(ctx context.Context, userID string, fullName string, branch string) (SourceView, error) {
	token, found, findError := svc.RequireRepository(ctx, userID, fullName)
	if findError != nil {
		return SourceView{}, findError
	}
	branches, branchesError := svc.api.Branches(ctx, token, found.FullName)
	if branchesError != nil {
		return SourceView{}, githubError(branchesError)
	}
	if branch == "" {
		branch = found.DefaultBranch
	}
	if !slices.Contains(branches, branch) {
		return SourceView{}, apperror.NotFound()
	}
	entries, treeError := svc.api.Tree(ctx, token, found.FullName, branch)
	if treeError != nil {
		return SourceView{}, githubError(treeError)
	}
	view := SourceView{Source: model.AnalyzeSource(entries), Image: found.ImageName(), Ports: map[string]int{}, Branch: branch, DefaultBranch: found.DefaultBranch, Branches: branches}
	// ポートは、初期値の手がかりなので、読めなくても、失敗にしない。
	for index, dockerfile := range view.Dockerfiles {
		if index >= maxExposedLookups {
			break
		}
		content, contentError := svc.api.FileContent(ctx, token, found.FullName, branch, dockerfile)
		if contentError != nil {
			continue
		}
		if port := model.ExposedPort(content); port > 0 {
			view.Ports[dockerfile] = port
		}
	}
	return view, nil
}
