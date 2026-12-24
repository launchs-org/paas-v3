package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/admin/model"
)

// quotaColumns は、上限の列(quota_defaults と account_quotas で同じ)。
var quotaColumns = []string{"max_projects", "max_workloads", "max_volumes", "max_volume_total_mb", "max_volume_mb", "max_cpu_millis", "max_memory_mb"} //nolint:gochecknoglobals // 変わらない列の名前の表

// quotaRow は、上限の列の値(NULL があるので、ポインターで受ける)。
type quotaRow struct {
	MaxProjects      *int
	MaxWorkloads     *int
	MaxVolumes       *int
	MaxVolumeTotalMB *int
	MaxVolumeMB      *int
	MaxCPUMillis     *int
	MaxMemoryMB      *int
}

// toOverrides は、行を上書きの値にする。
func (row quotaRow) toOverrides() model.QuotaOverrides {
	return model.QuotaOverrides{Projects: row.MaxProjects, Workloads: row.MaxWorkloads, Volumes: row.MaxVolumes, VolumeTotalMB: row.MaxVolumeTotalMB,
		VolumeMB: row.MaxVolumeMB, CPUMillis: row.MaxCPUMillis, MemoryMB: row.MaxMemoryMB}
}

// values は、上書きを、列の並びの値にする。
func values(overrides model.QuotaOverrides) []any {
	fields := overrides.Fields()
	result := make([]any, 0, len(fields))
	for _, field := range fields {
		result = append(result, field.Value)
	}
	return result
}

// Defaults は、全体の既定の上限を返す。
func (repo *AdminRepository) Defaults(ctx context.Context) (model.QuotaOverrides, error) {
	var row quotaRow
	if takeError := repo.database.WithContext(ctx).Table("quota_defaults").Take(&row).Error; takeError != nil {
		return model.QuotaOverrides{}, fmt.Errorf("既定の上限を読めません: %w", takeError)
	}
	return row.toOverrides(), nil
}

// SetDefaults は、全体の既定の上限を置き換える(すでにある利用者の使用量が超えても、消さない。新しく作れなくなるだけ)。
func (repo *AdminRepository) SetDefaults(ctx context.Context, overrides model.QuotaOverrides, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, _ time.Time) error {
		assignments := make([]string, 0, len(quotaColumns))
		for _, column := range quotaColumns {
			assignments = append(assignments, column+" = ?")
		}
		if execError := transaction.Exec("UPDATE quota_defaults SET "+strings.Join(assignments, ", "), values(overrides)...).Error; execError != nil {
			return fmt.Errorf("既定の上限を更新できません: %w", execError)
		}
		return nil
	})
}

// Overrides は、利用者の上限の上書きを返す(行が無ければ、すべて nil)。
func (repo *AdminRepository) Overrides(ctx context.Context, userID string) (model.QuotaOverrides, error) {
	var row quotaRow
	takeError := repo.database.WithContext(ctx).Table("account_quotas").Where("user_id = ?", userID).Take(&row).Error
	if errors.Is(takeError, gorm.ErrRecordNotFound) {
		return model.QuotaOverrides{}, nil
	}
	if takeError != nil {
		return model.QuotaOverrides{}, fmt.Errorf("上限の上書きを読めません: %w", takeError)
	}
	return row.toOverrides(), nil
}

// SetOverrides は、利用者の上限の上書きを、一式で置き換える(無い項目は既定に戻る)。上限の行をロックしてから書くので、同時の作成の確認と順番が付く。
func (repo *AdminRepository) SetOverrides(ctx context.Context, userID string, overrides model.QuotaOverrides, entry model.AuditEntry) error {
	return repo.inTransaction(ctx, entry, func(transaction *gorm.DB, now time.Time) error {
		if ensureError := transaction.Exec("INSERT INTO account_quotas (user_id, updated_at) VALUES (?, ?) ON CONFLICT (user_id) DO NOTHING", userID, now).Error; ensureError != nil {
			return fmt.Errorf("上限の行を作れません: %w", ensureError)
		}
		assignments := make([]string, 0, len(quotaColumns)+1)
		for _, column := range quotaColumns {
			assignments = append(assignments, column+" = ?")
		}
		arguments := append(values(overrides), now, userID)
		statement := "UPDATE account_quotas SET " + strings.Join(assignments, ", ") + ", updated_at = ? WHERE user_id = ?"
		if execError := transaction.Exec(statement, arguments...).Error; execError != nil {
			return fmt.Errorf("上限の上書きを更新できません: %w", execError)
		}
		return nil
	})
}
