// Package service は、管理者の操作(概要、利用者の BAN と役割とパスワードの一時発行、招待、ログイン履歴、ワークロードの一覧、上限、IP のブロック、監査ログ)を組み立てる。
// 変更は、すべて監査ログに残す(秘密の値は入れない)。
package service

import (
	"context"
	"errors"
	"net/netip"
	"time"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/repository"
	authmodel "github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
)

// AdminStore は、管理者の機能の保存先(repository が満たす)。
type AdminStore interface {
	Users(ctx context.Context, query string, page repository.PageQuery) ([]repository.UserRow, error)
	User(ctx context.Context, userID string) (repository.UserRow, error)
	SetStatus(ctx context.Context, userID string, status string, entry model.AuditEntry) error
	SetRole(ctx context.Context, userID string, role string, entry model.AuditEntry) error
	Unlock(ctx context.Context, userName string, entry model.AuditEntry) error
	ReplacePassword(ctx context.Context, userID string, userName string, hash string, entry model.AuditEntry) error
	CreateInvitation(ctx context.Context, codeHash string, note string, expiresAt time.Time, entry model.AuditEntry) (string, error)
	Invitations(ctx context.Context, page repository.PageQuery) ([]repository.InvitationRow, error)
	RevokeInvitation(ctx context.Context, invitationID string, entry model.AuditEntry) error
	LoginEvents(ctx context.Context, filter repository.LoginFilter, limit int, cursorID int64, after bool) ([]repository.LoginEventRow, error)
	Suspicious(ctx context.Context, since time.Time, minFailures int) ([]repository.SuspiciousRow, error)
	Blocks(ctx context.Context) ([]repository.BlockRow, error)
	AddBlock(ctx context.Context, network netip.Prefix, reason string, expiresAt *time.Time, entry model.AuditEntry) (string, error)
	RemoveBlock(ctx context.Context, blockID string, entry model.AuditEntry) error
	AuditLogs(ctx context.Context, action string, limit int, cursorID int64, after bool) ([]repository.AuditRow, error)
	Defaults(ctx context.Context) (model.QuotaOverrides, error)
	SetDefaults(ctx context.Context, overrides model.QuotaOverrides, entry model.AuditEntry) error
	Overrides(ctx context.Context, userID string) (model.QuotaOverrides, error)
	SetOverrides(ctx context.Context, userID string, overrides model.QuotaOverrides, entry model.AuditEntry) error
	Overview(ctx context.Context) (repository.OverviewRow, error)
	ProjectCounts(ctx context.Context) ([]repository.StateCount, error)
	RunCounts(ctx context.Context, since time.Time) ([]repository.StateCount, error)
	Workloads(ctx context.Context, filter repository.WorkloadFilter, page repository.PageQuery) ([]repository.WorkloadRow, error)
}

// CredentialMaker は、一時のパスワードと招待コードを作る(auth の service が満たす)。
type CredentialMaker interface {
	NewTemporaryPassword(ctx context.Context) (string, string, error)
	NewInvitationCode() (string, error)
}

// QuotaReader は、利用者の上限と使用量の読み出し(quota の repository が満たす)。
type QuotaReader interface {
	Read(ctx context.Context, userID string) (quotamodel.Limits, quotamodel.Usage, error)
}

// Actor は、操作している管理者と、その接続元。
type Actor struct {
	// ID と Name は、管理者。IP は、接続元。
	ID   string
	Name string
	IP   string
}

// entry は、監査ログの 1 件を作る。
func (actor Actor) entry(action string, target string, detail string) model.AuditEntry {
	return model.AuditEntry{ActorID: actor.ID, ActorName: actor.Name, Action: action, Target: target, Detail: detail, IP: actor.IP}
}

// AdminService は、管理者の操作の手順を持つ。
type AdminService struct {
	// store は、保存先。
	store AdminStore
	// credentials は、一時のパスワードと招待コードを作る。
	credentials CredentialMaker
	// quotas は、上限と使用量を読む。
	quotas QuotaReader
	// clock は、今の時刻。
	clock func() time.Time
	// registryCapacity は、レジストリのディスクの大きさ(分からなければ 0)。
	registryCapacity int64
}

// NewAdminService は、サービスを作る。
func NewAdminService(store AdminStore, credentials CredentialMaker, quotas QuotaReader, clock func() time.Time) *AdminService {
	return &AdminService{store: store, credentials: credentials, quotas: quotas, clock: clock}
}

// SetRegistryCapacity は、概要に出すレジストリのディスクの大きさを決める(組み立てのときに 1 回だけ呼ぶ)。
func (svc *AdminService) SetRegistryCapacity(bytes int64) { svc.registryCapacity = bytes }

// convert は、保存先のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrAlreadyDone):
		return apperror.Conflict("already_done", "すでにその状態です")
	case errors.Is(err, repository.ErrLastAdmin):
		return apperror.Conflict("last_admin", "最後の管理者は外せません。先に別の管理者を作ってください")
	case errors.Is(err, repository.ErrNotActive):
		return apperror.Conflict("invitation_not_active", "有効な招待ではありません(使用済み、期限切れ、取り消し済み)")
	default:
		if _, ok := apperror.As(err); ok {
			return err
		}
		return apperror.Internal(err)
	}
}

// Page は、一覧の 1 ページ(次のページを読む印つき)。
type Page[Item any] struct {
	// Items は、このページの分。NextCursor は、次の印(最後なら null)。
	Items      []Item  `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

// pageLimit は、一覧の件数を確かめる(1〜100、既定 20)。
func pageLimit(limit int) (int, error) {
	if limit == 0 {
		return 20, nil
	}
	if limit < 1 || limit > 100 {
		return 0, apperror.InvalidRequest("limit は 1 〜 100 にしてください")
	}
	return limit, nil
}

// invalidCursor は、続きの印が正しくないときのエラー。
func invalidCursor() *apperror.Error {
	return apperror.InvalidRequest("cursor が正しくありません")
}

// withUserName は、監査ログの補足に、操作の対象の利用者の名前を入れる(ID だけでは、消えた後に誰か分からないため)。
func withUserName(user repository.UserRow) string { return "user_name=" + user.UserName }

// isAdmin は、管理者か。
func isAdmin(user repository.UserRow) bool { return user.Role == authmodel.RoleAdmin }
