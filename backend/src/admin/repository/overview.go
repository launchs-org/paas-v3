package repository

import (
	"context"
	"fmt"
	"time"
)

// Overview は、全体の概要の数を返す。
func (repo *AdminRepository) Overview(ctx context.Context) (OverviewRow, error) {
	statement := `SELECT
		(SELECT count(*) FROM users) AS users,
		(SELECT count(*) FROM users WHERE status = 'active') AS active_users,
		(SELECT count(*) FROM users WHERE status = 'banned') AS banned_users,
		(SELECT count(*) FROM users WHERE role = 'admin') AS admins,
		(SELECT count(*) FROM workloads) AS workloads,
		(SELECT count(*) FROM volumes) AS volumes,
		(SELECT coalesce(sum(size_mb), 0) FROM volumes) AS volume_total_mb,
		(SELECT count(*) FROM invitations WHERE used_at IS NULL AND revoked_at IS NULL AND expires_at > ?) AS invitations,
		(SELECT count(*) FROM blocked_ips WHERE expires_at IS NULL OR expires_at > ?) AS blocked_ips,
		(SELECT COALESCE(sum(size_bytes), 0) FROM registry_images WHERE deleted_at IS NULL) AS registry_bytes`
	var rows []OverviewRow
	now := repo.clock()
	if scanError := repo.database.WithContext(ctx).Raw(statement, now, now).Scan(&rows).Error; scanError != nil || len(rows) == 0 {
		return OverviewRow{}, fmt.Errorf("概要を読めません: %w", scanError)
	}
	return rows[0], nil
}

// ProjectCounts は、状態ごとのプロジェクトの数を返す。
func (repo *AdminRepository) ProjectCounts(ctx context.Context) ([]StateCount, error) {
	return repo.counts(ctx, "SELECT status AS state, count(*) AS count FROM projects GROUP BY status ORDER BY status")
}

// RunCounts は、since 以降のジョブの実行を、状態ごとに数える。
func (repo *AdminRepository) RunCounts(ctx context.Context, since time.Time) ([]StateCount, error) {
	return repo.counts(ctx, "SELECT state, count(*) AS count FROM job_runs WHERE created_at >= ? GROUP BY state ORDER BY state", since)
}

// counts は、状態ごとの数を読む。
func (repo *AdminRepository) counts(ctx context.Context, statement string, arguments ...any) ([]StateCount, error) {
	var rows []StateCount
	if scanError := repo.database.WithContext(ctx).Raw(statement, arguments...).Scan(&rows).Error; scanError != nil {
		return nil, fmt.Errorf("数を読めません: %w", scanError)
	}
	return rows, nil
}

// Workloads は、全員のワークロードを新しい順に返す(台帳の値)。q は、ワークロードとプロジェクトと利用者の名前の部分一致。userID で、利用者を絞れる。
func (repo *AdminRepository) Workloads(ctx context.Context, filter WorkloadFilter, page PageQuery) ([]WorkloadRow, error) {
	pattern := ""
	if filter.Query != "" {
		pattern = likePattern(filter.Query)
	}
	statement := `SELECT w.id, w.name, w.project_id, p.name AS project_name, w.user_id, u.user_name, w.cpu_millis, w.memory_mb, w.count, w.created_at
		FROM workloads w JOIN projects p ON p.id = w.project_id JOIN users u ON u.id = w.user_id
		WHERE (? = '' OR lower(w.name) LIKE ? OR lower(p.name) LIKE ? OR u.user_name_lower LIKE ?) AND (? = '' OR w.user_id = ?)
		AND (NOT ? OR (w.created_at, w.id) < (?, ?::uuid)) ORDER BY w.created_at DESC, w.id DESC LIMIT ?`
	var rows []WorkloadRow
	scanError := repo.database.WithContext(ctx).Raw(statement, pattern, pattern, pattern, pattern, filter.UserID, filter.UserID, page.After, page.CursorTime, nonEmptyUUID(page.CursorID), page.Limit).Scan(&rows).Error
	if scanError != nil {
		return nil, fmt.Errorf("ワークロードの一覧を読めません: %w", scanError)
	}
	return rows, nil
}
