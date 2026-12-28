// Package repository は、API トークンと CLI の認可のテーブルを読み書きする。DB だけを扱う。
package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
)

// ErrNotFound は、対象が無いとき。
var ErrNotFound = errors.New("見つかりません")

// TokenRepository は、api_tokens と cli_authorizations を扱う。
type TokenRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
}

// NewTokenRepository は、リポジトリを作る。
func NewTokenRepository(database *gorm.DB) *TokenRepository {
	return &TokenRepository{database: database}
}

// tokenRow は、api_tokens の 1 行。
type tokenRow struct {
	ID         string
	UserID     string
	Name       string
	TokenHash  string
	Prefix     string
	Scope      string
	ProjectIDs []string `gorm:"column:project_ids;serializer:json"`
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
	RevokedAt  *time.Time
}

// TableName は、テーブルの名前。
func (tokenRow) TableName() string { return "api_tokens" }

// toModel は、行をモデルにする。
func (row tokenRow) toModel() model.Token {
	return model.Token{ID: row.ID, UserID: row.UserID, Name: row.Name, Hash: row.TokenHash, Prefix: row.Prefix, Scope: row.Scope,
		ProjectIDs: row.ProjectIDs, ExpiresAt: row.ExpiresAt, LastUsedAt: row.LastUsedAt, CreatedAt: row.CreatedAt}
}

// toRow は、モデルを行にする。
func toRow(token model.Token) tokenRow {
	return tokenRow{ID: token.ID, UserID: token.UserID, Name: token.Name, TokenHash: token.Hash, Prefix: token.Prefix, Scope: token.Scope,
		ProjectIDs: token.ProjectIDs, ExpiresAt: token.ExpiresAt, CreatedAt: token.CreatedAt}
}

// authorizationRow は、cli_authorizations の 1 行。
type authorizationRow struct {
	DeviceHash string `gorm:"primaryKey"`
	UserCode   string
	ClientName string
	IP         string `gorm:"column:ip"`
	Status     string
	UserID     *string
	Scope      string
	ProjectIDs []string `gorm:"column:project_ids;serializer:json"`
	TokenDays  int
	ExpiresAt  time.Time
}

// TableName は、テーブルの名前。
func (authorizationRow) TableName() string { return "cli_authorizations" }

// toModel は、行をモデルにする。
func (row authorizationRow) toModel() model.Authorization {
	userID := ""
	if row.UserID != nil {
		userID = *row.UserID
	}
	return model.Authorization{DeviceHash: row.DeviceHash, UserCode: row.UserCode, ClientName: row.ClientName, IP: row.IP, Status: row.Status,
		UserID: userID, Grant: model.Grant{Scope: row.Scope, ProjectIDs: row.ProjectIDs, Days: row.TokenDays}, ExpiresAt: row.ExpiresAt}
}
