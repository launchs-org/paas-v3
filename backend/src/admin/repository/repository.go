package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/base/ids"
)

// 呼び出し側が errors.Is で見分けるエラー。
var (
	// ErrNotFound は、対象が無いとき。
	ErrNotFound = errors.New("見つかりません")
	// ErrAlreadyDone は、すでにその状態のとき(BAN 済みの人をもう一度 BAN するなど)。
	ErrAlreadyDone = errors.New("すでにその状態です")
	// ErrLastAdmin は、最後の管理者を外そうとしたとき。
	ErrLastAdmin = errors.New("最後の管理者です")
	// ErrNotActive は、有効でない招待を取り消そうとしたとき。
	ErrNotActive = errors.New("有効な招待ではありません")
)

// AdminRepository は、管理者の機能のテーブルを読み書きする。変更は、監査ログの追記と同じトランザクションで行う。
type AdminRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewAdminRepository は、リポジトリを作る。
func NewAdminRepository(database *gorm.DB, clock func() time.Time) *AdminRepository {
	return &AdminRepository{database: database, clock: clock}
}

// appendAudit は、監査ログを 1 件追記する(変更と同じトランザクションの中で呼ぶので、変更だけが残って記録が無い、ということが起きない)。
func appendAudit(transaction *gorm.DB, entry model.AuditEntry, now time.Time) error {
	statement := "INSERT INTO admin_audit_logs (occurred_at, actor_id, actor_name, action, target, detail, ip) VALUES (?, ?, ?, ?, ?, ?, ?)"
	if execError := transaction.Exec(statement, now, entry.ActorID, entry.ActorName, entry.Action, entry.Target, entry.Detail, entry.IP).Error; execError != nil {
		return fmt.Errorf("監査ログを残せません: %w", execError)
	}
	return nil
}

// inTransaction は、変更を行い、同じトランザクションで監査ログを残す。
func (repo *AdminRepository) inTransaction(ctx context.Context, entry model.AuditEntry, change func(transaction *gorm.DB, now time.Time) error) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		now := repo.clock()
		if changeError := change(transaction, now); changeError != nil {
			return changeError
		}
		return appendAudit(transaction, entry, now)
	})
}

// likePattern は、部分一致の検索語を、LIKE の特別な文字を無効にした形にする。
func likePattern(text string) string {
	escaper := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + escaper.Replace(strings.ToLower(strings.TrimSpace(text))) + "%"
}

// Users は、利用者を新しい順に、limit 件(続きがあるか調べるため、呼ぶ側が 1 件多く頼む)返す。after が true なら、(cursorTime, cursorID) より古いもの。
func (repo *AdminRepository) Users(ctx context.Context, query string, page PageQuery) ([]UserRow, error) {
	statement := `SELECT u.id, u.user_name, u.role, u.status, u.must_change_password, u.created_at, f.locked_until,
		(SELECT count(*) FROM projects p WHERE p.user_id = u.id) AS projects, (SELECT count(*) FROM workloads w WHERE w.user_id = u.id) AS workloads
		FROM users u LEFT JOIN login_failures f ON f.user_name_lower = u.user_name_lower AND f.locked_until > ?
		WHERE (? = '' OR u.user_name_lower LIKE ?) AND (NOT ? OR (u.created_at, u.id) < (?, ?))
		ORDER BY u.created_at DESC, u.id DESC LIMIT ?`
	var rows []UserRow
	pattern := ""
	if strings.TrimSpace(query) != "" {
		pattern = likePattern(query)
	}
	scanError := repo.database.WithContext(ctx).Raw(statement, repo.clock(), pattern, pattern, page.After, page.CursorTime, page.CursorID, page.Limit).Scan(&rows).Error
	if scanError != nil {
		return nil, fmt.Errorf("利用者の一覧を読めません: %w", scanError)
	}
	return rows, nil
}

// User は、利用者 1 人を返す。無ければ ErrNotFound。
func (repo *AdminRepository) User(ctx context.Context, userID string) (UserRow, error) {
	statement := `SELECT u.id, u.user_name, u.role, u.status, u.must_change_password, u.created_at, f.locked_until,
		(SELECT count(*) FROM projects p WHERE p.user_id = u.id) AS projects, (SELECT count(*) FROM workloads w WHERE w.user_id = u.id) AS workloads
		FROM users u LEFT JOIN login_failures f ON f.user_name_lower = u.user_name_lower AND f.locked_until > ? WHERE u.id = ?`
	var rows []UserRow
	if scanError := repo.database.WithContext(ctx).Raw(statement, repo.clock(), userID).Scan(&rows).Error; scanError != nil {
		return UserRow{}, fmt.Errorf("利用者を読めません: %w", scanError)
	}
	if len(rows) == 0 {
		return UserRow{}, ErrNotFound
	}
	return rows[0], nil
}

// SetStatus は、利用者の状態(active か banned)を変える。BAN のときは、同じトランザクションでセッションを全部消す。すでにその状態なら ErrAlreadyDone。
func (repo *AdminRepository) SetStatus(ctx context.Context, userID string, status string, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		result := transaction.Exec("UPDATE users SET status = ?, updated_at = ? WHERE id = ? AND status <> ?", status, now, userID, status)
		if result.Error != nil {
			return fmt.Errorf("状態を更新できません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return repo.missingOrDone(transaction, userID)
		}
		if status == "banned" {
			if deleteError := transaction.Exec("DELETE FROM sessions WHERE user_id = ?", userID).Error; deleteError != nil {
				return fmt.Errorf("セッションを消せません: %w", deleteError)
			}
		}
		return nil
	})
}

// missingOrDone は、更新が 0 件だったとき、利用者が無いのか、すでにその状態なのかを返す。
func (repo *AdminRepository) missingOrDone(transaction *gorm.DB, userID string) error {
	var count int64
	if countError := transaction.Table("users").Where("id = ?", userID).Count(&count).Error; countError != nil {
		return fmt.Errorf("利用者を数えられません: %w", countError)
	}
	if count == 0 {
		return ErrNotFound
	}
	return ErrAlreadyDone
}

// SetRole は、役割を変える。管理者を外すときは、管理者の行をロックして数え、最後の 1 人なら ErrLastAdmin(同時に 2 人を外して、管理者がいなくなることを防ぐ)。
func (repo *AdminRepository) SetRole(ctx context.Context, userID string, role string, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		var admins []string
		if lockError := transaction.Raw("SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE").Scan(&admins).Error; lockError != nil {
			return fmt.Errorf("管理者をロックできません: %w", lockError)
		}
		isAdmin := false
		for _, adminID := range admins {
			isAdmin = isAdmin || adminID == userID
		}
		if role != "admin" && isAdmin && len(admins) <= 1 {
			return ErrLastAdmin
		}
		result := transaction.Exec("UPDATE users SET role = ?, updated_at = ? WHERE id = ? AND role <> ?", role, now, userID, role)
		if result.Error != nil {
			return fmt.Errorf("役割を更新できません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return repo.missingOrDone(transaction, userID)
		}
		return nil
	})
}

// Unlock は、ログインの失敗の回数とロックを消す。
func (repo *AdminRepository) Unlock(ctx context.Context, userName string, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, _ time.Time) error {
		if deleteError := transaction.Exec("DELETE FROM login_failures WHERE user_name_lower = ?", strings.ToLower(userName)).Error; deleteError != nil {
			return fmt.Errorf("ロックを解けません: %w", deleteError)
		}
		return nil
	})
}

// ReplacePassword は、パスワードのハッシュを置き換えて、変更の強制の印を付け、セッションを全部消し、ロックを解く。
func (repo *AdminRepository) ReplacePassword(ctx context.Context, userID string, userName string, hash string, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		result := transaction.Exec("UPDATE users SET password_hash = ?, must_change_password = true, updated_at = ? WHERE id = ?", hash, now, userID)
		if result.Error != nil {
			return fmt.Errorf("パスワードを置き換えられません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		if deleteError := transaction.Exec("DELETE FROM sessions WHERE user_id = ?", userID).Error; deleteError != nil {
			return fmt.Errorf("セッションを消せません: %w", deleteError)
		}
		if revokeError := transaction.Exec("UPDATE api_tokens SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL", now, userID).Error; revokeError != nil {
			return fmt.Errorf("トークンを失効できません: %w", revokeError)
		}
		if deleteError := transaction.Exec("DELETE FROM login_failures WHERE user_name_lower = ?", strings.ToLower(userName)).Error; deleteError != nil {
			return fmt.Errorf("ロックを解けません: %w", deleteError)
		}
		return nil
	})
}

// CreateInvitation は、招待を足す(コードはハッシュだけ)。ID を返す。
func (repo *AdminRepository) CreateInvitation(ctx context.Context, codeHash string, note string, expiresAt time.Time, entry model.AuditEntry) (string, error) {
	invitationID := ids.New()
	entry.Target = invitationID
	changeError := repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		statement := "INSERT INTO invitations (id, code_hash, created_by, note, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?)"
		if execError := transaction.Exec(statement, invitationID, codeHash, entry.ActorID, note, expiresAt, now).Error; execError != nil {
			return fmt.Errorf("招待を保存できません: %w", execError)
		}
		return nil
	})
	return invitationID, changeError
}

// Invitations は、招待を新しい順に返す。
func (repo *AdminRepository) Invitations(ctx context.Context, page PageQuery) ([]InvitationRow, error) {
	statement := `SELECT id, note, created_by, created_at, expires_at, used_by, used_at, revoked_at FROM invitations
		WHERE (NOT ? OR (created_at, id) < (?, ?::uuid)) ORDER BY created_at DESC, id DESC LIMIT ?`
	var rows []InvitationRow
	if scanError := repo.database.WithContext(ctx).Raw(statement, page.After, page.CursorTime, nonEmptyUUID(page.CursorID), page.Limit).Scan(&rows).Error; scanError != nil {
		return nil, fmt.Errorf("招待の一覧を読めません: %w", scanError)
	}
	return rows, nil
}

// nonEmptyUUID は、続きの印が無いときの、型だけ合わせた ID を返す(条件が false のとき、値は使われない)。
func nonEmptyUUID(value string) string {
	if value == "" {
		return "00000000-0000-0000-0000-000000000000"
	}
	return value
}

// RevokeInvitation は、有効な招待を取り消す。無ければ ErrNotFound、有効でなければ ErrNotActive。
func (repo *AdminRepository) RevokeInvitation(ctx context.Context, invitationID string, entry model.AuditEntry) error {
	if !ids.Valid(invitationID) {
		return ErrNotFound
	}
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		result := transaction.Exec("UPDATE invitations SET revoked_at = ? WHERE id = ? AND revoked_at IS NULL AND used_at IS NULL AND expires_at > ?", now, invitationID, now)
		if result.Error != nil {
			return fmt.Errorf("招待を取り消せません: %w", result.Error)
		}
		if result.RowsAffected > 0 {
			return nil
		}
		var count int64
		if countError := transaction.Table("invitations").Where("id = ?", invitationID).Count(&count).Error; countError != nil {
			return fmt.Errorf("招待を数えられません: %w", countError)
		}
		if count == 0 {
			return ErrNotFound
		}
		return ErrNotActive
	})
}
