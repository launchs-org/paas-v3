// Package service は、API トークンの発行と認証、CLI の認可の手順を持つ。
package service

import (
	"context"
	"errors"
	"time"

	"github.com/launchs-org/paas-v3/src/base/ids"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/apitoken/repository"
	authmodel "github.com/launchs-org/paas-v3/src/auth/model"
	authrepository "github.com/launchs-org/paas-v3/src/auth/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// Store は、トークンと認可の置き場。
type Store interface {
	CreateToken(ctx context.Context, token model.Token) error
	ListTokens(ctx context.Context, userID string) ([]model.Token, error)
	FindToken(ctx context.Context, hash string) (model.Token, error)
	RevokeToken(ctx context.Context, userID string, tokenID string, now time.Time) error
	TouchToken(ctx context.Context, tokenID string, now time.Time, before time.Time) error
	CreateAuthorization(ctx context.Context, authorization model.Authorization, now time.Time) error
	FindByUserCode(ctx context.Context, userCode string) (model.Authorization, error)
	FindByDevice(ctx context.Context, deviceHash string) (model.Authorization, error)
	Decide(ctx context.Context, authorization model.Authorization, now time.Time) error
	Redeem(ctx context.Context, deviceHash string, token model.Token) error
}

// Accounts は、利用者と、接続元の制限を引く(認証の置き場)。
type Accounts interface {
	FindUserByID(ctx context.Context, id string) (authmodel.User, error)
	AllowAndRecord(ctx context.Context, rule authrepository.RateRule, now time.Time) (bool, error)
	IsBlocked(ctx context.Context, ip string, now time.Time) (bool, error)
}

// ProjectCheck は、プロジェクトが本人のものかを確かめる(違えば 404 のエラー)。
type ProjectCheck func(ctx context.Context, userID string, projectID string) error

// TokenService は、API トークンと CLI の認可の手順。
type TokenService struct {
	// store は、トークンと認可の置き場。accounts は、利用者と制限。
	store    Store
	accounts Accounts
	// ownProject は、対象に選んだプロジェクトの確認。
	ownProject ProjectCheck
	// publicOrigin は、認可のリンクの先頭。
	publicOrigin string
	// clock は、今の時刻。
	clock func() time.Time
}

// NewTokenService は、service を作る。
func NewTokenService(store Store, accounts Accounts, ownProject ProjectCheck, publicOrigin string, clock func() time.Time) *TokenService {
	return &TokenService{store: store, accounts: accounts, ownProject: ownProject, publicOrigin: publicOrigin, clock: clock}
}

// checkGrant は、権限と期限と対象を確かめる。
func (svc *TokenService) checkGrant(ctx context.Context, userID string, grant model.Grant) error {
	if grantError := grant.Validate(); grantError != nil {
		return apperror.InvalidRequest(grantError.Error())
	}
	for _, projectID := range grant.ProjectIDs {
		if projectError := svc.ownProject(ctx, userID, projectID); projectError != nil {
			return projectError
		}
	}
	return nil
}

// newToken は、新しい番号を付けて、トークンを作る。
func (svc *TokenService) newToken(userID string, name string, grant model.Grant) (model.Token, string, error) {
	token, value, makeError := model.NewToken(ids.New(), userID, name, grant, svc.clock())
	if makeError != nil {
		return model.Token{}, "", apperror.Internal(makeError)
	}
	return token, value, nil
}

// storeError は、置き場のエラーを、API のエラーにする。
func storeError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrTooMany):
		return apperror.Conflict("too_many_tokens", "トークンは 20 個までです。使わないものを失効させてください")
	default:
		return apperror.Internal(err)
	}
}
