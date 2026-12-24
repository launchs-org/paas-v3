// Package repository は、認証のテーブルを読み書きする。DB だけを扱う。
package repository

import "time"

// userRow は、users テーブルの 1 行。
type userRow struct {
	ID                 string
	UserName           string
	UserNameLower      string
	PasswordHash       string
	Status             string
	Role               string
	MustChangePassword bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// TableName は、テーブルの名前。
func (userRow) TableName() string { return "users" }

// sessionRow は、sessions テーブルの 1 行。
type sessionRow struct {
	TokenHash string `gorm:"primaryKey"`
	UserID    string
	IP        string `gorm:"column:ip"`
	UserAgent string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// TableName は、テーブルの名前。
func (sessionRow) TableName() string { return "sessions" }

// loginFailureRow は、login_failures テーブルの 1 行。
type loginFailureRow struct {
	UserNameLower string `gorm:"primaryKey"`
	FailedCount   int
	LockedUntil   *time.Time
	UpdatedAt     time.Time
}

// TableName は、テーブルの名前。
func (loginFailureRow) TableName() string { return "login_failures" }

// invitationRow は、invitations テーブルの 1 行。
type invitationRow struct {
	CodeHash  string `gorm:"primaryKey"`
	CreatedBy *string
	ExpiresAt time.Time
	UsedBy    *string
	UsedAt    *time.Time
	CreatedAt time.Time
}

// TableName は、テーブルの名前。
func (invitationRow) TableName() string { return "invitations" }

// loginEventRow は、login_events テーブルの 1 行。
type loginEventRow struct {
	ID            int64 `gorm:"primaryKey"`
	UserID        *string
	UserNameLower string
	Kind          string
	Result        string
	Reason        *string
	IP            string `gorm:"column:ip"`
	UserAgent     string
	OccurredAt    time.Time
}

// TableName は、テーブルの名前。
func (loginEventRow) TableName() string { return "login_events" }

// rateLimitEventRow は、rate_limit_events テーブルの 1 行。
type rateLimitEventRow struct {
	ID         int64 `gorm:"primaryKey"`
	Kind       string
	IP         string `gorm:"column:ip"`
	OccurredAt time.Time
}

// TableName は、テーブルの名前。
func (rateLimitEventRow) TableName() string { return "rate_limit_events" }
