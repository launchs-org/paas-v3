package service

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/apitoken/repository"
	authrepository "github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// 認可は、接続元ごとに、10 分に 20 回まで始められる。
const (
	startLimit  = 20
	startWindow = 10 * time.Minute
	// maxClientName は、端末の名前の長さの上限。
	maxClientName = 80
)

// Started は、始めた認可。DeviceCode は、CLI だけが持つ。
type Started struct {
	// DeviceCode と UserCode は、受け取りと確認に使う値。
	DeviceCode string
	UserCode   string
	// URL は、利用者がブラウザで開くリンク。
	URL string
}

// Start は、CLI の認可を始める(認証は無い)。
func (svc *TokenService) Start(ctx context.Context, clientName string, ip string) (Started, error) {
	now := svc.clock()
	blocked, blockedError := svc.accounts.IsBlocked(ctx, ip, now)
	if blockedError != nil {
		return Started{}, apperror.Internal(blockedError)
	}
	if blocked {
		return Started{}, apperror.Forbidden("この接続元からは使えません")
	}
	allowed, limitError := svc.accounts.AllowAndRecord(ctx, authrepository.RateRule{Kind: "cli", IP: ip, Limit: startLimit, Window: startWindow}, now)
	if limitError != nil {
		return Started{}, apperror.Internal(limitError)
	}
	if !allowed {
		return Started{}, apperror.TooManyRequests("ログインの開始が多すぎます。しばらくしてからやり直してください")
	}
	device, deviceError := model.NewSecret()
	if deviceError != nil {
		return Started{}, apperror.Internal(deviceError)
	}
	code, codeError := model.NewUserCode()
	if codeError != nil {
		return Started{}, apperror.Internal(codeError)
	}
	authorization := model.Authorization{DeviceHash: model.Hash(device), UserCode: code, ClientName: cleanName(clientName), IP: ip, ExpiresAt: now.Add(model.AuthorizationTTL)}
	if createError := svc.store.CreateAuthorization(ctx, authorization, now); createError != nil {
		return Started{}, apperror.Internal(createError)
	}
	return Started{DeviceCode: device, UserCode: code, URL: svc.publicOrigin + "/cli-login?code=" + url.QueryEscape(code)}, nil
}

// cleanName は、画面に出す端末の名前から、制御文字を除いて短くする(認証の無い人が入れる値のため)。
func cleanName(name string) string {
	cleaned := []rune(strings.TrimSpace(strings.Map(func(letter rune) rune {
		if unicode.IsPrint(letter) {
			return letter
		}
		return -1
	}, name)))
	return string(cleaned[:min(len(cleaned), maxClientName)])
}

// Pending は、利用者が確かめる、待っている認可を返す。
func (svc *TokenService) Pending(ctx context.Context, userCode string) (model.Authorization, error) {
	authorization, findError := svc.store.FindByUserCode(ctx, strings.ToUpper(strings.TrimSpace(userCode)))
	if errors.Is(findError, repository.ErrNotFound) || (findError == nil && (authorization.Status != model.StatusPending || authorization.Expired(svc.clock()))) {
		return model.Authorization{}, apperror.NotFound()
	}
	if findError != nil {
		return model.Authorization{}, apperror.Internal(findError)
	}
	return authorization, nil
}

// Approve は、ログイン中の利用者が、認可を許可する。
func (svc *TokenService) Approve(ctx context.Context, userID string, userCode string, grant model.Grant) error {
	authorization, pendingError := svc.Pending(ctx, userCode)
	if pendingError != nil {
		return pendingError
	}
	if grantError := svc.checkGrant(ctx, userID, grant); grantError != nil {
		return grantError
	}
	authorization.Status, authorization.UserID, authorization.Grant = model.StatusApproved, userID, grant
	if decideError := svc.store.Decide(ctx, authorization, svc.clock()); decideError != nil {
		return storeError(decideError)
	}
	return nil
}

// Deny は、認可を拒否する。
func (svc *TokenService) Deny(ctx context.Context, userID string, userCode string) error {
	authorization, pendingError := svc.Pending(ctx, userCode)
	if pendingError != nil {
		return pendingError
	}
	authorization.Status, authorization.UserID, authorization.Grant = model.StatusDenied, userID, model.Grant{}
	if decideError := svc.store.Decide(ctx, authorization, svc.clock()); decideError != nil {
		return storeError(decideError)
	}
	return nil
}

// Exchange は、CLI が、許可されたトークンを受け取る。待っている、拒否、期限切れは、code で区別できる 400。
func (svc *TokenService) Exchange(ctx context.Context, deviceCode string) (Issued, error) {
	expired := apperror.Rejected("expired_token", "認可の期限が切れました。もう一度ログインしてください")
	deviceHash := model.Hash(deviceCode)
	authorization, findError := svc.store.FindByDevice(ctx, deviceHash)
	if errors.Is(findError, repository.ErrNotFound) || (findError == nil && authorization.Expired(svc.clock())) {
		return Issued{}, expired
	}
	if findError != nil {
		return Issued{}, apperror.Internal(findError)
	}
	switch authorization.Status {
	case model.StatusPending:
		return Issued{}, apperror.Rejected("authorization_pending", "ブラウザでの許可を待っています")
	case model.StatusDenied:
		return Issued{}, apperror.Rejected("access_denied", "ブラウザで拒否されました")
	default:
	}
	name := "CLI"
	if authorization.ClientName != "" {
		name = "CLI: " + authorization.ClientName
	}
	nameRunes := []rune(name)
	token, value, makeError := svc.newToken(authorization.UserID, string(nameRunes[:min(len(nameRunes), 60)]), authorization.Grant)
	if makeError != nil {
		return Issued{}, makeError
	}
	redeemError := svc.store.Redeem(ctx, deviceHash, token)
	if errors.Is(redeemError, repository.ErrNotFound) {
		return Issued{}, expired
	}
	if redeemError != nil {
		return Issued{}, storeError(redeemError)
	}
	return Issued{Token: token, Value: value}, nil
}
