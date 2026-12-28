package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
)

// CreateAuthorization は、認可を始める。期限の切れたものは、ここで消す(見回りを持たないため)。
func (repo *TokenRepository) CreateAuthorization(ctx context.Context, authorization model.Authorization, now time.Time) error {
	database := repo.database.WithContext(ctx)
	if cleanError := database.Where("expires_at <= ?", now).Delete(&authorizationRow{}).Error; cleanError != nil {
		return fmt.Errorf("古い認可を消せません: %w", cleanError)
	}
	row := authorizationRow{DeviceHash: authorization.DeviceHash, UserCode: authorization.UserCode, ClientName: authorization.ClientName,
		IP: authorization.IP, Status: model.StatusPending, ProjectIDs: []string{}, ExpiresAt: authorization.ExpiresAt}
	if createError := database.Create(&row).Error; createError != nil {
		return fmt.Errorf("認可を始められません: %w", createError)
	}
	return nil
}

// FindByUserCode は、確認コードから、認可を探す。
func (repo *TokenRepository) FindByUserCode(ctx context.Context, userCode string) (model.Authorization, error) {
	return repo.findAuthorization(repo.database.WithContext(ctx).Where("user_code = ?", userCode))
}

// FindByDevice は、CLI が持つ値のハッシュから、認可を探す。
func (repo *TokenRepository) FindByDevice(ctx context.Context, deviceHash string) (model.Authorization, error) {
	return repo.findAuthorization(repo.database.WithContext(ctx).Where("device_hash = ?", deviceHash))
}

// findAuthorization は、条件に合う認可を 1 つ読む。
func (repo *TokenRepository) findAuthorization(query *gorm.DB) (model.Authorization, error) {
	var row authorizationRow
	findError := query.Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return model.Authorization{}, ErrNotFound
	}
	if findError != nil {
		return model.Authorization{}, fmt.Errorf("認可を読めません: %w", findError)
	}
	return row.toModel(), nil
}

// Decide は、待っている認可を、許可か拒否にする。待っていないものは ErrNotFound(2 回は決められない)。
func (repo *TokenRepository) Decide(ctx context.Context, authorization model.Authorization, now time.Time) error {
	userID := authorization.UserID
	row := authorizationRow{Status: authorization.Status, UserID: &userID, Scope: authorization.Grant.Scope,
		ProjectIDs: append([]string{}, authorization.Grant.ProjectIDs...), TokenDays: authorization.Grant.Days}
	result := repo.database.WithContext(ctx).Model(&authorizationRow{}).
		Where("user_code = ? AND status = ? AND expires_at > ?", authorization.UserCode, model.StatusPending, now).
		Select("status", "user_id", "scope", "project_ids", "token_days").Updates(&row)
	if result.Error != nil {
		return fmt.Errorf("認可を決められません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Redeem は、許可された認可を消して、引き換えにトークンを作る。1 回だけ成功する。
func (repo *TokenRepository) Redeem(ctx context.Context, deviceHash string, token model.Token) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var rows []authorizationRow
		result := transaction.Clauses(clause.Returning{}).Where("device_hash = ? AND status = ?", deviceHash, model.StatusApproved).Delete(&rows)
		if result.Error != nil {
			return fmt.Errorf("認可を使えません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		return createWithin(transaction, token)
	})
}
