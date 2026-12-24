package repository

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/base/ids"
)

// LoginEvents は、全員のログイン履歴を新しい順に返す。result(success か failure)と、ユーザー名の部分一致で絞れる(空なら絞らない)。
func (repo *AdminRepository) LoginEvents(ctx context.Context, filter LoginFilter, limit int, cursorID int64, after bool) ([]LoginEventRow, error) {
	pattern := ""
	if filter.UserName != "" {
		pattern = likePattern(filter.UserName)
	}
	statement := `SELECT e.id, e.user_id, e.user_name_lower AS user_name, e.kind, e.result, e.reason, e.ip, e.user_agent, e.occurred_at FROM login_events e
		WHERE (? = '' OR e.result = ?) AND (? = '' OR e.user_name_lower LIKE ?) AND (NOT ? OR e.id < ?) ORDER BY e.id DESC LIMIT ?`
	var rows []LoginEventRow
	scanError := repo.database.WithContext(ctx).Raw(statement, filter.Result, filter.Result, pattern, pattern, after, cursorID, limit).Scan(&rows).Error
	if scanError != nil {
		return nil, fmt.Errorf("ログイン履歴を読めません: %w", scanError)
	}
	return rows, nil
}

// Suspicious は、期間内に失敗が minFailures 回以上の IP を、失敗の多い順に、最大 100 件返す。blocked は、今ブロックされているか。
func (repo *AdminRepository) Suspicious(ctx context.Context, since time.Time, minFailures int) ([]SuspiciousRow, error) {
	statement := `SELECT e.ip, count(*) FILTER (WHERE e.result = 'failure') AS failures, count(*) FILTER (WHERE e.result = 'success') AS successes,
		count(DISTINCT e.user_name_lower) AS user_names, max(e.occurred_at) AS last_seen,
		EXISTS (SELECT 1 FROM blocked_ips b WHERE b.network >>= e.ip::inet AND (b.expires_at IS NULL OR b.expires_at > ?)) AS blocked
		FROM login_events e WHERE e.occurred_at >= ? AND e.ip ~ '^[0-9a-fA-F:.]+$' GROUP BY e.ip
		HAVING count(*) FILTER (WHERE e.result = 'failure') >= ? ORDER BY failures DESC, last_seen DESC LIMIT 100`
	var rows []SuspiciousRow
	if scanError := repo.database.WithContext(ctx).Raw(statement, repo.clock(), since, minFailures).Scan(&rows).Error; scanError != nil {
		return nil, fmt.Errorf("不審な IP を読めません: %w", scanError)
	}
	return rows, nil
}

// Blocks は、期限内のブロックを、新しい順に返す。
func (repo *AdminRepository) Blocks(ctx context.Context) ([]BlockRow, error) {
	statement := `SELECT id, network::text AS network, reason, created_by, created_by_name, created_at, expires_at FROM blocked_ips
		WHERE expires_at IS NULL OR expires_at > ? ORDER BY created_at DESC, id DESC`
	var rows []BlockRow
	if scanError := repo.database.WithContext(ctx).Raw(statement, repo.clock()).Scan(&rows).Error; scanError != nil {
		return nil, fmt.Errorf("ブロックの一覧を読めません: %w", scanError)
	}
	return rows, nil
}

// AddBlock は、IP の範囲をブロックする。ID を返す。
func (repo *AdminRepository) AddBlock(ctx context.Context, network netip.Prefix, reason string, expiresAt *time.Time, entry model.AuditEntry) (string, error) {
	blockID := ids.New()
	entry.Target = network.String()
	changeError := repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		statement := "INSERT INTO blocked_ips (id, network, reason, created_by, created_by_name, created_at, expires_at) VALUES (?, ?::cidr, ?, ?, ?, ?, ?)"
		if execError := transaction.Exec(statement, blockID, network.String(), reason, entry.ActorID, entry.ActorName, now, expiresAt).Error; execError != nil {
			return fmt.Errorf("ブロックを足せません: %w", execError)
		}
		return nil
	})
	return blockID, changeError
}

// RemoveBlock は、ブロックを解く。無ければ ErrNotFound。解いた範囲は、監査ログの対象に残す。
func (repo *AdminRepository) RemoveBlock(ctx context.Context, blockID string, entry model.AuditEntry) error {
	if !ids.Valid(blockID) {
		return ErrNotFound
	}
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var networks []string
		if deleteError := transaction.Raw("DELETE FROM blocked_ips WHERE id = ? RETURNING network::text", blockID).Scan(&networks).Error; deleteError != nil {
			return fmt.Errorf("ブロックを解けません: %w", deleteError)
		}
		if len(networks) == 0 {
			return ErrNotFound
		}
		entry.Target = networks[0]
		return appendAudit(transaction, entry, repo.clock())
	})
}

// AuditLogs は、監査ログを新しい順に返す。action で絞れる(空なら絞らない)。
func (repo *AdminRepository) AuditLogs(ctx context.Context, action string, limit int, cursorID int64, after bool) ([]AuditRow, error) {
	statement := `SELECT id, occurred_at, actor_id, actor_name, action, target, detail, ip FROM admin_audit_logs
		WHERE (? = '' OR action = ?) AND (NOT ? OR id < ?) ORDER BY id DESC LIMIT ?`
	var rows []AuditRow
	if scanError := repo.database.WithContext(ctx).Raw(statement, action, action, after, cursorID, limit).Scan(&rows).Error; scanError != nil {
		return nil, fmt.Errorf("監査ログを読めません: %w", scanError)
	}
	return rows, nil
}
