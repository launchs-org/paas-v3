package service

import (
	"context"
	"errors"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// Authenticate は、Cookie の値から、ログイン中の利用者を返す。無い、期限切れ、BAN は、区別せず 401。
func (svc *AuthService) Authenticate(ctx context.Context, token string) (model.User, error) {
	if token == "" {
		return model.User{}, apperror.Unauthorized()
	}
	session, findError := svc.store.FindSession(ctx, model.HashSessionToken(token))
	if errors.Is(findError, repository.ErrNotFound) {
		return model.User{}, apperror.Unauthorized()
	}
	if findError != nil {
		return model.User{}, apperror.Internal(findError)
	}
	if session.Expired(svc.clock()) {
		return model.User{}, apperror.Unauthorized()
	}
	user, userError := svc.store.FindUserByID(ctx, session.UserID)
	if errors.Is(userError, repository.ErrNotFound) || (userError == nil && !user.Active()) {
		return model.User{}, apperror.Unauthorized()
	}
	if userError != nil {
		return model.User{}, apperror.Internal(userError)
	}
	return user, nil
}

// Logout は、セッションを消す。
func (svc *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	if deleteError := svc.store.DeleteSession(ctx, model.HashSessionToken(token)); deleteError != nil {
		return apperror.Internal(deleteError)
	}
	return nil
}

// ChangePassword は、今のパスワードを確かめてから、新しいパスワードにする。
// ほかの場所のセッションはすべて消す(パスワードが漏れたときに、乗っ取りを続けさせないため)。一時発行の印も消える。
func (svc *AuthService) ChangePassword(ctx context.Context, userID string, currentPassword string, newPassword string, currentToken string) error {
	user, findError := svc.store.FindUserByID(ctx, userID)
	if findError != nil {
		return apperror.Unauthorized()
	}
	matched, verifyError := svc.verify(ctx, currentPassword, user.PasswordHash)
	if verifyError != nil {
		return verifyError
	}
	if !matched {
		return apperror.InvalidRequest("今のパスワードが違います")
	}
	if policyError := svc.policy.Check(user.UserName, newPassword); policyError != nil {
		return apperror.InvalidRequest(policyError.Error())
	}
	hashed, hashError := svc.hash(ctx, newPassword)
	if hashError != nil {
		return hashError
	}
	if updateError := svc.store.UpdatePassword(ctx, userID, hashed, false, svc.clock()); updateError != nil {
		return apperror.Internal(updateError)
	}
	if deleteError := svc.store.DeleteUserSessions(ctx, userID, model.HashSessionToken(currentToken)); deleteError != nil {
		return apperror.Internal(deleteError)
	}
	return nil
}

// HistoryEntry は、ログイン履歴の 1 件(本人に見せる形)。
type HistoryEntry struct {
	// Kind は、signup か login。
	Kind string
	// Result は、success か failure。
	Result string
	// Reason は、失敗の理由。
	Reason string
	// IP と UserAgent は、接続元。
	IP        string
	UserAgent string
	// OccurredAt は、時刻。
	OccurredAt string
}

// History は、本人のログイン履歴を新しい順に返す。
func (svc *AuthService) History(ctx context.Context, userID string) ([]HistoryEntry, error) {
	events, listError := svc.store.ListEvents(ctx, userID, historyLimit)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	entries := make([]HistoryEntry, 0, len(events))
	for _, event := range events {
		entries = append(entries, HistoryEntry{Kind: event.Kind, Result: event.Result, Reason: event.Reason, IP: event.IP,
			UserAgent: event.UserAgent, OccurredAt: event.OccurredAt.UTC().Format("2006-01-02T15:04:05Z")})
	}
	return entries, nil
}

// Cleanup は、期限が切れたセッションと古い制限の記録を消す(見回りが呼ぶ)。
func (svc *AuthService) Cleanup(ctx context.Context) error {
	if cleanError := svc.store.DeleteExpiredSessions(ctx, svc.clock()); cleanError != nil {
		return apperror.Internal(cleanError)
	}
	return nil
}
