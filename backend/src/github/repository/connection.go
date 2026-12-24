// Package repository は、GitHub 連携の DB(接続、OAuth の state、結び付け)を扱う。DB だけを扱い、GitHub にも runtime にも触れない。
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/launchs-org/paas-v3/src/base/ids"
)

// ErrNotFound は、行が無いとき。
var ErrNotFound = errors.New("見つかりません")

// ErrRepositoryTaken は、同じ利用者が、同じリポジトリをすでに結び付けているとき。
var ErrRepositoryTaken = errors.New("このリポジトリは、すでに結び付けています")

// ErrNameTaken は、同じプロジェクトに、同じ名前の結び付けがすでにあるとき。
var ErrNameTaken = errors.New("同じ名前の結び付けが、すでにあります")

// Connection は、GitHub の接続 1 つ。
type Connection struct {
	// UserID は、持ち主。Login は、GitHub のアカウント名。
	UserID string
	Login  string
	// TokenCiphertext は、暗号化した access token。
	TokenCiphertext []byte
}

// ConnectionRepository は、github_connections と github_oauth_states を扱う。
type ConnectionRepository struct {
	// database は、GORM の接続。clock は、今の時刻。
	database *gorm.DB
	clock    func() time.Time
}

// NewConnectionRepository は、リポジトリを作る。
func NewConnectionRepository(database *gorm.DB, clock func() time.Time) *ConnectionRepository {
	return &ConnectionRepository{database: database, clock: clock}
}

// connectionRow は、github_connections テーブルの 1 行。
type connectionRow struct {
	UserID          string `gorm:"primaryKey"`
	Login           string
	TokenCiphertext []byte
	CreatedAt       time.Time
}

// TableName は、テーブルの名前。
func (connectionRow) TableName() string { return "github_connections" }

// stateRow は、github_oauth_states テーブルの 1 行。
type stateRow struct {
	StateHash   string `gorm:"primaryKey"`
	UserID      string
	SessionHash string
	ExpiresAt   time.Time
	CreatedAt   time.Time
}

// TableName は、テーブルの名前。
func (stateRow) TableName() string { return "github_oauth_states" }

// Find は、利用者の接続を返す。無ければ ErrNotFound。
func (repo *ConnectionRepository) Find(ctx context.Context, userID string) (Connection, error) {
	var row connectionRow
	findError := repo.database.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return Connection{}, ErrNotFound
	}
	if findError != nil {
		return Connection{}, fmt.Errorf("GitHub の接続を読めません: %w", findError)
	}
	return Connection{UserID: row.UserID, Login: row.Login, TokenCiphertext: row.TokenCiphertext}, nil
}

// Upsert は、接続を保存する(つなぎ直しは、置き換える)。
func (repo *ConnectionRepository) Upsert(ctx context.Context, connection Connection) error {
	row := connectionRow{UserID: connection.UserID, Login: connection.Login, TokenCiphertext: connection.TokenCiphertext, CreatedAt: repo.clock()}
	saveError := repo.database.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"login", "token_ciphertext"}),
	}).Create(&row).Error
	if saveError != nil {
		return fmt.Errorf("GitHub の接続を保存できません: %w", saveError)
	}
	return nil
}

// Delete は、接続を消す。
func (repo *ConnectionRepository) Delete(ctx context.Context, userID string) error {
	if deleteError := repo.database.WithContext(ctx).Where("user_id = ?", userID).Delete(&connectionRow{}).Error; deleteError != nil {
		return fmt.Errorf("GitHub の接続を消せません: %w", deleteError)
	}
	return nil
}

// CreateState は、OAuth の往復の state(のハッシュ)を残す。期限が切れたものは、ここで片付ける。
func (repo *ConnectionRepository) CreateState(ctx context.Context, stateHash string, userID string, sessionHash string, expiresAt time.Time) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if cleanError := transaction.Where("expires_at < ?", repo.clock()).Delete(&stateRow{}).Error; cleanError != nil {
			return fmt.Errorf("古い state を消せません: %w", cleanError)
		}
		row := stateRow{StateHash: stateHash, UserID: userID, SessionHash: sessionHash, ExpiresAt: expiresAt, CreatedAt: repo.clock()}
		if createError := transaction.Create(&row).Error; createError != nil {
			return fmt.Errorf("state を保存できません: %w", createError)
		}
		return nil
	})
}

// ConsumeState は、state を 1 回だけ使う(使うと同時に消す)。期限内のものだけを返し、無い、使用済み、期限切れは ErrNotFound。
// 消すのと読むのを 1 つの文で行うので、同時に 2 回使われても、成功するのは 1 回だけ。
func (repo *ConnectionRepository) ConsumeState(ctx context.Context, stateHash string) (string, string, error) {
	var rows []stateRow
	consumeError := repo.database.WithContext(ctx).Clauses(clause.Returning{}).Where("state_hash = ? AND expires_at > ?", stateHash, repo.clock()).Delete(&rows).Error
	if consumeError != nil {
		return "", "", fmt.Errorf("state を使えません: %w", consumeError)
	}
	if len(rows) == 0 {
		return "", "", ErrNotFound
	}
	return rows[0].UserID, rows[0].SessionHash, nil
}

// validUUID は、文字列が UUID の形か(DB の型の誤りで 500 にしないため)。
func validUUID(text string) bool { return ids.Valid(text) }
