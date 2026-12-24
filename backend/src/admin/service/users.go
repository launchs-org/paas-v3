package service

import (
	"context"
	"time"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/repository"
	authmodel "github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
)

// UserView は、利用者 1 人の応答の形。パスワードのハッシュは出さない。
type UserView struct {
	// ID 以下は、利用者の項目。
	ID       string `json:"id"`
	UserName string `json:"user_name"`
	// Role は、user か admin。Status は、active か banned。
	Role   string `json:"role"`
	Status string `json:"status"`
	// Locked は、ログインの失敗(5 回)でロック中か(BAN とは別)。LockedUntil は、ロックが解ける時刻。
	Locked      bool    `json:"locked"`
	LockedUntil *string `json:"locked_until"`
	// MustChangePassword は、一時のパスワードで、変更が済んでいないか。
	MustChangePassword bool `json:"must_change_password"`
	// Projects と Workloads は、持っている数。
	Projects  int `json:"projects"`
	Workloads int `json:"workloads"`
	// CreatedAt は、登録した時刻。
	CreatedAt string `json:"created_at"`
}

// userViewOf は、利用者を応答の形にする。
func userViewOf(row repository.UserRow) UserView {
	view := UserView{ID: row.ID, UserName: row.UserName, Role: row.Role, Status: row.Status, Locked: row.LockedUntil != nil, MustChangePassword: row.MustChangePassword,
		Projects: row.Projects, Workloads: row.Workloads, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339)}
	if row.LockedUntil != nil {
		until := row.LockedUntil.UTC().Format(time.RFC3339)
		view.LockedUntil = &until
	}
	return view
}

// ListUsers は、利用者を新しい順に返す。query は、ユーザー名の部分一致。
func (svc *AdminService) ListUsers(ctx context.Context, query string, limit int, cursor string) (Page[UserView], error) {
	size, limitError := pageLimit(limit)
	if limitError != nil {
		return Page[UserView]{}, limitError
	}
	cursorTime, cursorID, after, ok := model.ParseTimeCursor(cursor)
	if !ok {
		return Page[UserView]{}, invalidCursor()
	}
	rows, listError := svc.store.Users(ctx, query, repository.PageQuery{Limit: size + 1, After: after, CursorTime: cursorTime, CursorID: cursorID})
	if listError != nil {
		return Page[UserView]{}, convert(listError)
	}
	next := (*string)(nil)
	if len(rows) > size {
		rows = rows[:size]
		last := rows[len(rows)-1]
		token := model.Cursor(last.CreatedAt.UTC().Format(time.RFC3339Nano), last.ID)
		next = &token
	}
	views := make([]UserView, 0, len(rows))
	for _, row := range rows {
		views = append(views, userViewOf(row))
	}
	return Page[UserView]{Items: views, NextCursor: next}, nil
}

// GetUser は、利用者 1 人を返す。
func (svc *AdminService) GetUser(ctx context.Context, userID string) (UserView, error) {
	row, findError := svc.store.User(ctx, userID)
	if findError != nil {
		return UserView{}, convert(findError)
	}
	return userViewOf(row), nil
}

// target は、操作の対象の利用者を探す。無ければ 404。
func (svc *AdminService) target(ctx context.Context, userID string) (repository.UserRow, error) {
	row, findError := svc.store.User(ctx, userID)
	if findError != nil {
		return repository.UserRow{}, convert(findError)
	}
	return row, nil
}

// Ban は、利用者を停止して、セッションを全部消す。自分自身は 400。すでに停止中なら 409。
func (svc *AdminService) Ban(ctx context.Context, actor Actor, userID string) (UserView, error) {
	if userID == actor.ID {
		return UserView{}, apperror.InvalidRequest("自分自身は停止できません")
	}
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return UserView{}, targetError
	}
	if setError := svc.store.SetStatus(ctx, user.ID, authmodel.StatusBanned, actor.entry(model.ActionUserBan, user.ID, withUserName(user))); setError != nil {
		return UserView{}, convert(setError)
	}
	return svc.GetUser(ctx, user.ID)
}

// Unban は、停止を解く(消したセッションは戻らない)。停止中でなければ 409。
func (svc *AdminService) Unban(ctx context.Context, actor Actor, userID string) (UserView, error) {
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return UserView{}, targetError
	}
	if setError := svc.store.SetStatus(ctx, user.ID, authmodel.StatusActive, actor.entry(model.ActionUserUnban, user.ID, withUserName(user))); setError != nil {
		return UserView{}, convert(setError)
	}
	return svc.GetUser(ctx, user.ID)
}

// Unlock は、ログインの失敗の回数とロックを消す(IP ごとの制限は解かない)。
func (svc *AdminService) Unlock(ctx context.Context, actor Actor, userID string) (UserView, error) {
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return UserView{}, targetError
	}
	if unlockError := svc.store.Unlock(ctx, user.UserName, actor.entry(model.ActionUserUnlock, user.ID, withUserName(user))); unlockError != nil {
		return UserView{}, convert(unlockError)
	}
	return svc.GetUser(ctx, user.ID)
}

// SetRole は、管理者の付け外しをする。自分自身の役割は変えられない(400)。最後の管理者は外せない(409)。
func (svc *AdminService) SetRole(ctx context.Context, actor Actor, userID string, role string) (UserView, error) {
	if roleError := model.ValidateRole(role); roleError != nil {
		return UserView{}, apperror.InvalidRequest(roleError.Error())
	}
	if userID == actor.ID {
		return UserView{}, apperror.InvalidRequest("自分自身の役割は変えられません。別の管理者に頼んでください")
	}
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return UserView{}, targetError
	}
	detail := withUserName(user) + " role=" + user.Role + "→" + role
	if setError := svc.store.SetRole(ctx, user.ID, role, actor.entry(model.ActionRoleChange, user.ID, detail)); setError != nil {
		return UserView{}, convert(setError)
	}
	return svc.GetUser(ctx, user.ID)
}

// TemporaryPassword は、一時のパスワードの応答の形(平文は、この応答でだけ分かる)。
type TemporaryPassword struct {
	// Password は、20 文字ほどの一時のパスワード。本人が変えるまで、他の操作はできない。
	Password string `json:"password"`
}

// ResetPassword は、一時のパスワードを発行する。管理者のパスワードは、API からは変えられない(403。自分自身も)。
// 一時のパスワードは、ここで返すだけで、DB にはハッシュしか残さない。そのユーザーのセッションは全部消え、ロックも解ける。
func (svc *AdminService) ResetPassword(ctx context.Context, actor Actor, userID string) (TemporaryPassword, error) {
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return TemporaryPassword{}, targetError
	}
	if isAdmin(user) {
		return TemporaryPassword{}, apperror.Forbidden("管理者のパスワードは、画面からは変えられません。サーバーのコマンドを使ってください")
	}
	plain, hashed, makeError := svc.credentials.NewTemporaryPassword(ctx)
	if makeError != nil {
		return TemporaryPassword{}, makeError
	}
	if replaceError := svc.store.ReplacePassword(ctx, user.ID, user.UserName, hashed, actor.entry(model.ActionPasswordReset, user.ID, withUserName(user))); replaceError != nil {
		return TemporaryPassword{}, convert(replaceError)
	}
	return TemporaryPassword{Password: plain}, nil
}

// QuotaView は、利用者の上限の応答の形。
type QuotaView struct {
	// Limits は、効いている上限。Usage は、今の使用量。Overrides は、管理者が決めた上書き(無い項目は null)。
	Limits    quotamodel.Limits    `json:"limits"`
	Usage     quotamodel.Usage     `json:"usage"`
	Overrides model.QuotaOverrides `json:"overrides"`
}

// GetUserQuota は、利用者の上限と使用量と上書きを返す。
func (svc *AdminService) GetUserQuota(ctx context.Context, userID string) (QuotaView, error) {
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return QuotaView{}, targetError
	}
	limits, usage, readError := svc.quotas.Read(ctx, user.ID)
	if readError != nil {
		return QuotaView{}, convert(readError)
	}
	overrides, overridesError := svc.store.Overrides(ctx, user.ID)
	if overridesError != nil {
		return QuotaView{}, convert(overridesError)
	}
	return QuotaView{Limits: limits, Usage: usage, Overrides: overrides}, nil
}

// SetUserQuota は、利用者の上限の上書きを、一式で置き換える(無い項目は既定に戻る)。すでにある使用量が超えても、消さない。
func (svc *AdminService) SetUserQuota(ctx context.Context, actor Actor, userID string, overrides model.QuotaOverrides) (QuotaView, error) {
	if validateError := overrides.Validate(); validateError != nil {
		return QuotaView{}, apperror.InvalidRequest(validateError.Error())
	}
	user, targetError := svc.target(ctx, userID)
	if targetError != nil {
		return QuotaView{}, targetError
	}
	entry := actor.entry(model.ActionQuotaUser, user.ID, withUserName(user)+" "+overrides.Describe())
	if setError := svc.store.SetOverrides(ctx, user.ID, overrides, entry); setError != nil {
		return QuotaView{}, convert(setError)
	}
	return svc.GetUserQuota(ctx, user.ID)
}

// GetDefaults は、全体の既定の上限を返す。
func (svc *AdminService) GetDefaults(ctx context.Context) (model.QuotaOverrides, error) {
	defaults, readError := svc.store.Defaults(ctx)
	return defaults, convert(readError)
}

// SetDefaults は、全体の既定の上限を置き換える(すべての項目が要る)。
func (svc *AdminService) SetDefaults(ctx context.Context, actor Actor, defaults model.QuotaOverrides) (model.QuotaOverrides, error) {
	if validateError := defaults.ValidateDefaults(); validateError != nil {
		return model.QuotaOverrides{}, apperror.InvalidRequest(validateError.Error())
	}
	if setError := svc.store.SetDefaults(ctx, defaults, actor.entry(model.ActionQuotaDefaults, "", defaults.Describe())); setError != nil {
		return model.QuotaOverrides{}, convert(setError)
	}
	return svc.GetDefaults(ctx)
}
