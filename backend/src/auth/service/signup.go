package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
)

// Signup は、新しい利用者を登録して、そのままログインした状態にする。
// 順序: IP の回数の制限 → 入力の検査 → ハッシュ → 保存(招待の使用済みと同じトランザクション)。
func (svc *AuthService) Signup(ctx context.Context, credentials Credentials, client Client) (LoggedIn, error) {
	now := svc.clock()
	if blockedError := svc.rejectBlocked(ctx, "signup", client); blockedError != nil {
		return LoggedIn{}, blockedError
	}
	allowed, limitError := svc.store.AllowAndRecord(ctx, repository.RateRule{Kind: "signup", IP: client.IP, Limit: signupIPLimit, Window: signupIPWindow}, now)
	if limitError != nil {
		return LoggedIn{}, apperror.Internal(limitError)
	}
	if !allowed {
		return LoggedIn{}, apperror.TooManyRequests("登録の回数が多すぎます。しばらくしてからやり直してください")
	}
	name, nameError := model.ValidateUserName(credentials.UserName)
	if nameError != nil {
		return LoggedIn{}, apperror.InvalidRequest(nameError.Error())
	}
	if policyError := svc.policy.Check(name, credentials.Password); policyError != nil {
		return LoggedIn{}, apperror.InvalidRequest(policyError.Error())
	}
	invitationHash := ""
	if svc.inviteOnly() {
		if credentials.InvitationCode == "" {
			return LoggedIn{}, apperror.InvalidRequest("招待コードが必要です")
		}
		invitationHash = model.HashSessionToken(credentials.InvitationCode)
	}
	hashed, hashError := svc.hash(ctx, credentials.Password)
	if hashError != nil {
		return LoggedIn{}, hashError
	}
	user, userError := model.NewUser(ids.New(), name, hashed)
	if userError != nil {
		return LoggedIn{}, apperror.InvalidRequest(userError.Error())
	}
	if createError := svc.store.CreateUser(ctx, user, invitationHash, now); createError != nil {
		return LoggedIn{}, svc.signupError(createError)
	}
	svc.recordEvent(ctx, repository.LoginEvent{UserID: &user.ID, UserNameLower: user.UserNameLower, Kind: "signup", Result: "success", IP: client.IP, UserAgent: client.UserAgent})
	return svc.startSession(ctx, user, client)
}

// signupError は、保存の失敗を利用者向けのエラーにする。
func (svc *AuthService) signupError(createError error) error {
	switch {
	case errors.Is(createError, repository.ErrUserNameTaken):
		return apperror.Conflict("user_name_taken", "そのユーザー名はすでに使われています")
	case errors.Is(createError, repository.ErrInvitationInvalid):
		return apperror.InvalidRequest("招待コードが正しくないか、使用済みか、期限が切れています")
	default:
		return apperror.Internal(createError)
	}
}

// recordEvent は、ログイン履歴を残す(時刻は、ここで入れる)。履歴の失敗で本来の処理を止めない(ログにだけ残す)。
func (svc *AuthService) recordEvent(ctx context.Context, event repository.LoginEvent) {
	event.OccurredAt = svc.clock()
	if recordError := svc.store.RecordEvent(ctx, event); recordError != nil {
		slog.WarnContext(ctx, "ログイン履歴を残せませんでした", "error", recordError.Error())
	}
}
