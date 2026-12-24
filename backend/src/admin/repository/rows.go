// Package repository は、管理者の機能が読み書きするテーブル(利用者、招待、ログイン履歴、ブロック、監査ログ、上限、ワークロードの一覧)を扱う。DB だけを扱う。
package repository

import "time"

// UserRow は、利用者の一覧の 1 件。パスワードのハッシュは読まない。
type UserRow struct {
	ID                 string
	UserName           string
	Role               string
	Status             string
	MustChangePassword bool
	CreatedAt          time.Time
	LockedUntil        *time.Time
	Projects           int
	Workloads          int
}

// InvitationRow は、招待の一覧の 1 件。コードは持たない(ハッシュしか残していない)。
type InvitationRow struct {
	ID        string
	Note      string
	CreatedBy *string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedBy    *string
	UsedAt    *time.Time
	RevokedAt *time.Time
}

// LoginEventRow は、ログイン履歴の 1 件(全員分)。
type LoginEventRow struct {
	ID         int64
	UserID     *string
	UserName   string
	Kind       string
	Result     string
	Reason     *string
	IP         string
	UserAgent  string
	OccurredAt time.Time
}

// BlockRow は、ブロックの 1 件。
type BlockRow struct {
	ID            string
	Network       string
	Reason        string
	CreatedBy     string
	CreatedByName string
	CreatedAt     time.Time
	ExpiresAt     *time.Time
}

// SuspiciousRow は、失敗の多い IP の 1 件。
type SuspiciousRow struct {
	IP        string
	Failures  int
	Successes int
	UserNames int
	LastSeen  time.Time
	Blocked   bool
}

// AuditRow は、監査ログの 1 件。
type AuditRow struct {
	ID         int64
	OccurredAt time.Time
	ActorID    string
	ActorName  string
	Action     string
	Target     string
	Detail     string
	IP         string
}

// WorkloadRow は、全員のワークロードの一覧の 1 件(台帳の値。状態は runtime が持つので、ここには無い)。
type WorkloadRow struct {
	ID          string
	Name        string
	ProjectID   string
	ProjectName string
	UserID      string
	UserName    string
	CPUMillis   int
	MemoryMB    int
	Count       int
	CreatedAt   time.Time
}

// OverviewRow は、全体の概要の数。
type OverviewRow struct {
	Users         int
	ActiveUsers   int
	BannedUsers   int
	Admins        int
	Workloads     int
	Volumes       int
	VolumeTotalMB int
	Invitations   int
	BlockedIPs    int
}

// StateCount は、状態ごとの数。
type StateCount struct {
	State string
	Count int
}
