package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/apitoken/repository"
	authmodel "github.com/launchs-org/paas-v3/src/auth/model"
	authrepository "github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// 間違ったトークンは、接続元ごとに、10 分に 30 回まで。
const (
	failureLimit  = 30
	failureWindow = 10 * time.Minute
	// touchEvery は、最後に使った時刻を書き直す間隔。
	touchEvery = time.Minute
)

// Authenticate は、トークンの値から、利用者とトークンを返す。無い、失効、期限切れ、利用停止は、区別せず 401。
func (svc *TokenService) Authenticate(ctx context.Context, value string, ip string) (authmodel.User, model.Token, error) {
	now := svc.clock()
	token, findError := svc.store.FindToken(ctx, model.Hash(value))
	if errors.Is(findError, repository.ErrNotFound) || (findError == nil && token.Expired(now)) {
		return authmodel.User{}, model.Token{}, svc.rejected(ctx, ip)
	}
	if findError != nil {
		return authmodel.User{}, model.Token{}, apperror.Internal(findError)
	}
	user, userError := svc.accounts.FindUserByID(ctx, token.UserID)
	if errors.Is(userError, authrepository.ErrNotFound) || (userError == nil && !user.Active()) {
		return authmodel.User{}, model.Token{}, apperror.Unauthorized()
	}
	if userError != nil {
		return authmodel.User{}, model.Token{}, apperror.Internal(userError)
	}
	// 記録に失敗しても、要求は通す(ログにだけ残す)。
	if touchError := svc.store.TouchToken(ctx, token.ID, now, now.Add(-touchEvery)); touchError != nil {
		slog.WarnContext(ctx, "トークンの使用の記録に失敗しました", "error", touchError)
	}
	return user, token, nil
}

// rejected は、間違ったトークンの回数を数えて、401 か 429 を返す。
func (svc *TokenService) rejected(ctx context.Context, ip string) error {
	allowed, limitError := svc.accounts.AllowAndRecord(ctx, authrepository.RateRule{Kind: "token", IP: ip, Limit: failureLimit, Window: failureWindow}, svc.clock())
	if limitError != nil {
		return apperror.Internal(limitError)
	}
	if !allowed {
		return apperror.TooManyRequests("失敗が多すぎます。しばらくしてからやり直してください")
	}
	return apperror.Unauthorized()
}
