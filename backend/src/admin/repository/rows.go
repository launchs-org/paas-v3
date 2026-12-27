// Package repository は、管理者の機能が読み書きするテーブル(利用者、招待、ログイン履歴、ブロック、監査ログ、上限、ワークロードの一覧)を扱う。DB だけを扱う。
package repository

import "time"

// PageQuery は、時刻と ID で並べた一覧の、ページの指定。
type PageQuery struct {
	// Limit は、読む件数(続きがあるか調べるため、呼ぶ側が 1 件多く頼む)。
	Limit int
	// After が true なら、(CursorTime, CursorID) より古いものを読む。
	After      bool
	CursorTime time.Time
	CursorID   string
}

// LoginFilter は、ログイン履歴の絞り込み(空なら絞らない)。
type LoginFilter struct {
	// Result は、success か failure。UserName は、ユーザー名の部分一致。
	Result   string
	UserName string
}

// WorkloadFilter は、ワークロードの一覧の絞り込み(空なら絞らない)。
type WorkloadFilter struct {
	// Query は、ワークロード、プロジェクト、ユーザーの名前の部分一致。UserID は、持ち主。
	Query  string
	UserID string
}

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
	RegistryBytes int64
}

// StateCount は、状態ごとの数。
type StateCount struct {
	State string
	Count int
}
