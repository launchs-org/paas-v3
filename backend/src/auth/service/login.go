package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// logWarning は、本来の処理を止めない失敗を、ログに残す。
func logWarning(ctx context.Context, message string, cause error) {
	slog.WarnContext(ctx, message, "error", cause.Error())
}

// Login は、ユーザー名とパスワードでログインする。
// ユーザーが無い、パスワードが違う、ロック中、BAN のどれでも、同じ 401 を返し、ユーザーの有無を推測させない。
// 存在しないユーザーでも、同じ時間をかけて照合する。
func (svc *AuthService) Login(ctx context.Context, credentials Credentials, client Client) (LoggedIn, error) {
	now := svc.clock()
	allowed, limitError := svc.store.AllowAndRecord(ctx, "login", client.IP, loginIPLimit, loginIPWindow, now)
	if limitError != nil {
		return LoggedIn{}, apperror.Internal(limitError)
	}
	if !allowed {
		return LoggedIn{}, apperror.TooManyRequests("ログインの回数が多すぎます。しばらくしてからやり直してください")
	}
	lowerName := strings.ToLower(strings.TrimSpace(credentials.UserName))
	if lowerName == "" || credentials.Password == "" || len(credentials.Password) > model.MaxPasswordLength {
		return LoggedIn{}, apperror.Unauthorized()
	}
	user, findError := svc.store.FindUserByName(ctx, lowerName)
	if findError != nil && !errors.Is(findError, repository.ErrNotFound) {
		return LoggedIn{}, apperror.Internal(findError)
	}
	known := findError == nil
	reason, checkError := svc.check(ctx, user, known, lowerName, credentials.Password)
	if checkError != nil {
		return LoggedIn{}, checkError
	}
	if reason != "" {
		return LoggedIn{}, svc.loginFailed(ctx, user, known, lowerName, reason, client)
	}
	if clearError := svc.store.ClearFailures(ctx, lowerName); clearError != nil {
		return LoggedIn{}, apperror.Internal(clearError)
	}
	svc.recordEvent(ctx, &user.ID, lowerName, "login", "success", "", client)
	return svc.startSession(ctx, user, client)
}

// check は、ロック、パスワード、BAN を確かめ、通らない理由(通れば空)を返す。理由は履歴に残すだけで、利用者には返さない。
func (svc *AuthService) check(ctx context.Context, user model.User, known bool, lowerName string, password string) (string, error) {
	lockedUntil, lockError := svc.store.LockedUntil(ctx, lowerName)
	if lockError != nil {
		return "", apperror.Internal(lockError)
	}
	locked := lockedUntil.After(svc.clock())
	hash := svc.dummyHash
	if known {
		hash = user.PasswordHash
	}
	matched, verifyError := svc.verify(ctx, password, hash)
	if verifyError != nil {
		return "", verifyError
	}
	switch {
	case locked:
		return "ロック中", nil
	case !known || !matched:
		return "ユーザー名かパスワードが違う", nil
	case !user.Active():
		return "停止中", nil
	default:
		return "", nil
	}
}

// loginFailed は、失敗を数えて履歴に残し、401 を返す。
func (svc *AuthService) loginFailed(ctx context.Context, user model.User, known bool, lowerName string, reason string, client Client) error {
	if reason != "ロック中" {
		if registerError := svc.store.RegisterFailure(ctx, lowerName, maxFailures, lockDuration, svc.clock()); registerError != nil {
			return apperror.Internal(registerError)
		}
	}
	var userID *string
	if known {
		userID = &user.ID
	}
	svc.recordEvent(ctx, userID, lowerName, "login", "failure", reason, client)
	return apperror.New(401, "unauthorized", "ユーザー名かパスワードが違います")
}
