package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// Issued は、発行したトークン。Value は、この 1 回だけ見せる。
type Issued struct {
	// Token は、記録。
	Token model.Token
	// Value は、トークンの値。
	Value string
}

// Issue は、画面から、トークンを発行する。
func (svc *TokenService) Issue(ctx context.Context, userID string, name string, grant model.Grant) (Issued, error) {
	validated, nameError := model.ValidateName(name)
	if nameError != nil {
		return Issued{}, apperror.InvalidRequest(nameError.Error())
	}
	if grantError := svc.checkGrant(ctx, userID, grant); grantError != nil {
		return Issued{}, grantError
	}
	token, value, makeError := svc.newToken(userID, validated, grant)
	if makeError != nil {
		return Issued{}, makeError
	}
	if createError := svc.store.CreateToken(ctx, token); createError != nil {
		return Issued{}, storeError(createError)
	}
	return Issued{Token: token, Value: value}, nil
}

// List は、本人のトークンを返す。
func (svc *TokenService) List(ctx context.Context, userID string) ([]model.Token, error) {
	tokens, listError := svc.store.ListTokens(ctx, userID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	return tokens, nil
}

// Revoke は、本人のトークンを失効させる。
func (svc *TokenService) Revoke(ctx context.Context, userID string, tokenID string) error {
	if revokeError := svc.store.RevokeToken(ctx, userID, tokenID, svc.clock()); revokeError != nil {
		return storeError(revokeError)
	}
	return nil
}
