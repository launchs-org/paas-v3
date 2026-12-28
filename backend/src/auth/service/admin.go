package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
)

// CreateAdmin は、管理者を作る(コマンドからだけ。API では作れない)。パスワードは通常と同じ規則を通す。
func (svc *AuthService) CreateAdmin(ctx context.Context, userName string, password string) (model.User, error) {
	name, nameError := model.ValidateUserName(userName)
	if nameError != nil {
		return model.User{}, apperror.InvalidRequest(nameError.Error())
	}
	if policyError := svc.policy.Check(name, password); policyError != nil {
		return model.User{}, apperror.InvalidRequest(policyError.Error())
	}
	hashed, hashError := svc.hash(ctx, password)
	if hashError != nil {
		return model.User{}, hashError
	}
	user, userError := model.NewUser(ids.New(), name, hashed)
	if userError != nil {
		return model.User{}, apperror.InvalidRequest(userError.Error())
	}
	user.Role = model.RoleAdmin
	if createError := svc.store.CreateUser(ctx, user, "", svc.clock()); createError != nil {
		return model.User{}, svc.signupError(createError)
	}
	return user, nil
}

// Invite は、招待コードを 1 つ作る。コードはここで返すだけで、DB にはハッシュしか残さない。
func (svc *AuthService) Invite(ctx context.Context, createdBy string) (string, time.Time, error) {
	code, codeError := newInvitationCode()
	if codeError != nil {
		return "", time.Time{}, apperror.Internal(codeError)
	}
	now := svc.clock()
	expiresAt := now.Add(invitationTTL)
	if saveError := svc.store.CreateInvitation(ctx, model.HashSessionToken(code), createdBy, expiresAt, now); saveError != nil {
		return "", time.Time{}, apperror.Internal(saveError)
	}
	return code, expiresAt, nil
}

// Ban は、利用者を停止して、セッションをすべて消す。unban が true なら解除する(消したセッションは戻らない)。
func (svc *AuthService) Ban(ctx context.Context, userName string, unban bool) error {
	user, findError := svc.store.FindUserByName(ctx, strings.ToLower(strings.TrimSpace(userName)))
	if errors.Is(findError, repository.ErrNotFound) {
		return apperror.NotFound()
	}
	if findError != nil {
		return apperror.Internal(findError)
	}
	status := model.StatusBanned
	if unban {
		status = model.StatusActive
	}
	if setError := svc.store.SetStatus(ctx, user.ID, status, svc.clock()); setError != nil {
		return apperror.Internal(setError)
	}
	return nil
}

// ResetPassword は、一時のパスワードを発行する。次にログインした後、変更するまで他の操作をさせない。
// 元のセッションはすべて消す。一時のパスワードは、ここで返すだけにする。
func (svc *AuthService) ResetPassword(ctx context.Context, userName string) (string, error) {
	user, findError := svc.store.FindUserByName(ctx, strings.ToLower(strings.TrimSpace(userName)))
	if errors.Is(findError, repository.ErrNotFound) {
		return "", apperror.NotFound()
	}
	if findError != nil {
		return "", apperror.Internal(findError)
	}
	temporary, codeError := newInvitationCode()
	if codeError != nil {
		return "", apperror.Internal(codeError)
	}
	hashed, hashError := svc.hash(ctx, temporary)
	if hashError != nil {
		return "", hashError
	}
	if updateError := svc.store.UpdatePassword(ctx, user.ID, hashed, true, svc.clock()); updateError != nil {
		return "", apperror.Internal(updateError)
	}
	if deleteError := svc.store.DeleteUserSessions(ctx, user.ID, ""); deleteError != nil {
		return "", apperror.Internal(deleteError)
	}
	if revokeError := svc.store.DeleteUserTokens(ctx, user.ID, svc.clock()); revokeError != nil {
		return "", apperror.Internal(revokeError)
	}
	return temporary, nil
}

// NewTemporaryPassword は、一時のパスワードを作り、そのハッシュと一緒に返す(管理者が、監査ログと同じトランザクションで置き換えるため。平文は呼んだ側が 1 回だけ見せる)。
func (svc *AuthService) NewTemporaryPassword(ctx context.Context) (string, string, error) {
	temporary, codeError := newInvitationCode()
	if codeError != nil {
		return "", "", apperror.Internal(codeError)
	}
	hashed, hashError := svc.hash(ctx, temporary)
	if hashError != nil {
		return "", "", hashError
	}
	return temporary, hashed, nil
}

// NewInvitationCode は、推測できない招待コードを作る(管理者の招待の発行が使う)。
func (svc *AuthService) NewInvitationCode() (string, error) {
	code, codeError := newInvitationCode()
	if codeError != nil {
		return "", apperror.Internal(codeError)
	}
	return code, nil
}
