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

// Login は、ユーザー名とパスワードでログインする。
// ユーザーが無い、パスワードが違う、ロック中、BAN のどれでも、同じ 401 を返し、ユーザーの有無を推測させない。
// 存在しないユーザーでも、同じ時間をかけて照合する。
func (svc *AuthService) Login(ctx context.Context, credentials Credentials, client Client) (LoggedIn, error) {
	now := svc.clock()
	if blockedError := svc.rejectBlocked(ctx, "login", client); blockedError != nil {
		return LoggedIn{}, blockedError
	}
	allowed, limitError := svc.store.AllowAndRecord(ctx, repository.RateRule{Kind: "login", IP: client.IP, Limit: loginIPLimit, Window: loginIPWindow}, now)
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
		return LoggedIn{}, svc.loginFailed(ctx, attempt{user: user, known: known, lowerName: lowerName, client: client}, reason)
	}
	if clearError := svc.store.ClearFailures(ctx, lowerName); clearError != nil {
		return LoggedIn{}, apperror.Internal(clearError)
	}
	svc.recordEvent(ctx, repository.LoginEvent{UserID: &user.ID, UserNameLower: lowerName, Kind: "login", Result: "success", IP: client.IP, UserAgent: client.UserAgent})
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

// attempt は、ログインの 1 回の試み(失敗の記録に使う)。
type attempt struct {
	// user と known は、見つかった利用者と、見つかったか。
	user  model.User
	known bool
	// lowerName は、試した名前(小文字)。client は、接続元。
	lowerName string
	client    Client
}

// loginFailed は、失敗を数えて履歴に残し、401 を返す。
func (svc *AuthService) loginFailed(ctx context.Context, tried attempt, reason string) error {
	if reason != "ロック中" {
		if registerError := svc.store.RegisterFailure(ctx, tried.lowerName, maxFailures, lockDuration, svc.clock()); registerError != nil {
			return apperror.Internal(registerError)
		}
	}
	var userID *string
	if tried.known {
		userID = &tried.user.ID
	}
	svc.recordEvent(ctx, repository.LoginEvent{UserID: userID, UserNameLower: tried.lowerName, Kind: "login", Result: "failure", Reason: reason, IP: tried.client.IP, UserAgent: tried.client.UserAgent})
	return apperror.New(401, "unauthorized", "ユーザー名かパスワードが違います")
}

// rejectBlocked は、管理者がブロックした IP からのログインと登録を、403 で断る(履歴に残す)。ブロックを確かめられないときは断らない(DB が不調でも、他の利用者を締め出さない。そのときは、回数の制限が働く)。
func (svc *AuthService) rejectBlocked(ctx context.Context, kind string, client Client) error {
	blocked, blockedError := svc.store.IsBlocked(ctx, client.IP, svc.clock())
	if blockedError != nil {
		slog.WarnContext(ctx, "ブロックを確かめられませんでした", "error", blockedError.Error())
		return nil
	}
	if !blocked {
		return nil
	}
	svc.recordEvent(ctx, repository.LoginEvent{UserNameLower: "", Kind: kind, Result: "failure", Reason: "ブロック中", IP: client.IP, UserAgent: client.UserAgent})
	return apperror.Forbidden("この接続元からは、ログインも登録もできません")
}
