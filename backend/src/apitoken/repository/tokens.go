package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
)

// ErrTooMany は、使えるトークンが上限に達しているとき。
var ErrTooMany = errors.New("トークンの数が上限です")

// CreateToken は、上限を超えないことを確かめて、トークンを作る。
func (repo *TokenRepository) CreateToken(ctx context.Context, token model.Token) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		return createWithin(transaction, token)
	})
}

// createWithin は、トランザクションの中で、数を確かめてから 1 つ足す。
func createWithin(transaction *gorm.DB, token model.Token) error {
	// 同時に発行しても上限を超えないように、持ち主ごとに順番にする。
	if lockError := transaction.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "api_tokens|"+token.UserID).Error; lockError != nil {
		return fmt.Errorf("ロックを取れません: %w", lockError)
	}
	var used int64
	countError := transaction.Model(&tokenRow{}).
		Where("user_id = ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > ?)", token.UserID, token.CreatedAt).Count(&used).Error
	if countError != nil {
		return fmt.Errorf("トークンを数えられません: %w", countError)
	}
	if used >= model.MaxTokens {
		return ErrTooMany
	}
	row := toRow(token)
	if createError := transaction.Create(&row).Error; createError != nil {
		return fmt.Errorf("トークンを作れません: %w", createError)
	}
	return nil
}

// ListTokens は、本人の、失効していないトークンを、新しい順に返す(期限切れも含む。画面で分かるように)。
func (repo *TokenRepository) ListTokens(ctx context.Context, userID string) ([]model.Token, error) {
	var rows []tokenRow
	if listError := repo.database.WithContext(ctx).Where("user_id = ? AND revoked_at IS NULL", userID).Order("created_at DESC").Find(&rows).Error; listError != nil {
		return nil, fmt.Errorf("トークンを読めません: %w", listError)
	}
	tokens := make([]model.Token, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, row.toModel())
	}
	return tokens, nil
}

// FindToken は、ハッシュから、失効していないトークンを探す。
func (repo *TokenRepository) FindToken(ctx context.Context, hash string) (model.Token, error) {
	var row tokenRow
	findError := repo.database.WithContext(ctx).Where("token_hash = ? AND revoked_at IS NULL", hash).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return model.Token{}, ErrNotFound
	}
	if findError != nil {
		return model.Token{}, fmt.Errorf("トークンを読めません: %w", findError)
	}
	return row.toModel(), nil
}

// RevokeToken は、本人のトークンを失効させる。無ければ ErrNotFound。
func (repo *TokenRepository) RevokeToken(ctx context.Context, userID string, tokenID string, now time.Time) error {
	result := repo.database.WithContext(ctx).Model(&tokenRow{}).Where("id = ? AND user_id = ? AND revoked_at IS NULL", tokenID, userID).Update("revoked_at", now)
	if result.Error != nil {
		return fmt.Errorf("トークンを失効できません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// TouchToken は、最後に使った時刻を書く。呼ぶたびに書かないように、before より新しければ何もしない。
func (repo *TokenRepository) TouchToken(ctx context.Context, tokenID string, now time.Time, before time.Time) error {
	touchError := repo.database.WithContext(ctx).Model(&tokenRow{}).Where("id = ? AND (last_used_at IS NULL OR last_used_at < ?)", tokenID, before).Update("last_used_at", now).Error
	if touchError != nil {
		return fmt.Errorf("使った時刻を書けません: %w", touchError)
	}
	return nil
}
