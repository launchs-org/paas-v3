// Package repository は、利用者ごとの上限と、runtime に作ったものの台帳(projects、workloads、volumes)を扱う。
package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/launchs-org/paas-v3/src/quota/model"
)

// LedgerRepository は、上限の行をロックして、台帳を読み書きする。
type LedgerRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewLedgerRepository は、リポジトリを作る。
func NewLedgerRepository(database *gorm.DB, clock func() time.Time) *LedgerRepository {
	return &LedgerRepository{database: database, clock: clock}
}

// limitRow は、quota_defaults と account_quotas の列(上書きは NULL があるので、ポインターで受ける)。
type limitRow struct {
	MaxProjects      *int
	MaxWorkloads     *int
	MaxVolumes       *int
	MaxVolumeTotalMB *int
	MaxVolumeMB      *int
	MaxCPUMillis     *int
	MaxMemoryMB      *int
}

// transactional は、ロックを取った後の書き込み口(トランザクションを持つ)。
type transactional struct {
	// transaction は、上限の行のロックを持つトランザクション。
	transaction *gorm.DB
	limits      model.Limits
	usage       model.Usage
	now         time.Time
}

// WithLock は、利用者の上限の行をロックし、上限と使用量を読んで、work を行う。work が失敗したら、書き込みを取り消す。
func (repo *LedgerRepository) WithLock(ctx context.Context, userID string, work func(ledger model.Ledger) error) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		now := repo.clock()
		ensure := transaction.Exec("INSERT INTO account_quotas (user_id, updated_at) VALUES (?, ?) ON CONFLICT (user_id) DO NOTHING", userID, now)
		if ensure.Error != nil {
			return fmt.Errorf("上限の行を作れません: %w", ensure.Error)
		}
		var override limitRow
		if lockError := transaction.Table("account_quotas").Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).Take(&override).Error; lockError != nil {
			return fmt.Errorf("上限の行をロックできません: %w", lockError)
		}
		limits, limitsError := loadLimits(transaction, override)
		if limitsError != nil {
			return limitsError
		}
		usage, usageError := loadUsage(transaction, userID)
		if usageError != nil {
			return usageError
		}
		return work(&transactional{transaction: transaction, limits: limits, usage: usage, now: now})
	})
}

// Read は、利用者の上限を、ロックせずに読む(表示用)。使用量も返す。
func (repo *LedgerRepository) Read(ctx context.Context, userID string) (model.Limits, model.Usage, error) {
	var override limitRow
	database := repo.database.WithContext(ctx)
	findError := database.Table("account_quotas").Where("user_id = ?", userID).Take(&override).Error
	if findError != nil && findError != gorm.ErrRecordNotFound { //nolint:errorlint // gorm の番兵エラーを直接比べる(包まれない)
		return model.Limits{}, model.Usage{}, fmt.Errorf("上限を読めません: %w", findError)
	}
	limits, limitsError := loadLimits(database, override)
	if limitsError != nil {
		return model.Limits{}, model.Usage{}, limitsError
	}
	usage, usageError := loadUsage(database, userID)
	return limits, usage, usageError
}

// loadLimits は、既定に、利用者ごとの上書きを重ねた上限を返す。
func loadLimits(database *gorm.DB, override limitRow) (model.Limits, error) {
	var defaults limitRow
	if findError := database.Table("quota_defaults").Take(&defaults).Error; findError != nil {
		return model.Limits{}, fmt.Errorf("既定の上限を読めません: %w", findError)
	}
	pick := func(value *int, fallback *int) int {
		if value != nil {
			return *value
		}
		return *fallback
	}
	return model.Limits{
		Projects:      pick(override.MaxProjects, defaults.MaxProjects),
		Workloads:     pick(override.MaxWorkloads, defaults.MaxWorkloads),
		Volumes:       pick(override.MaxVolumes, defaults.MaxVolumes),
		VolumeTotalMB: pick(override.MaxVolumeTotalMB, defaults.MaxVolumeTotalMB),
		VolumeMB:      pick(override.MaxVolumeMB, defaults.MaxVolumeMB),
		CPUMillis:     pick(override.MaxCPUMillis, defaults.MaxCPUMillis),
		MemoryMB:      pick(override.MaxMemoryMB, defaults.MaxMemoryMB),
	}, nil
}

// loadUsage は、台帳から使用量を数える。
func loadUsage(database *gorm.DB, userID string) (model.Usage, error) {
	var usage model.Usage
	row := database.Raw(`SELECT
		(SELECT count(*) FROM projects WHERE user_id = ?) AS projects,
		(SELECT count(*) FROM workloads WHERE user_id = ?) AS workloads,
		(SELECT coalesce(sum(cpu_millis * count), 0) FROM workloads WHERE user_id = ?) AS cpu_millis,
		(SELECT coalesce(sum(memory_mb * count), 0) FROM workloads WHERE user_id = ?) AS memory_mb,
		(SELECT count(*) FROM volumes WHERE user_id = ?) AS volumes,
		(SELECT coalesce(sum(size_mb), 0) FROM volumes WHERE user_id = ?) AS volume_total_mb`,
		userID, userID, userID, userID, userID, userID).Row()
	if scanError := row.Scan(&usage.Projects, &usage.Workloads, &usage.CPUMillis, &usage.MemoryMB, &usage.Volumes, &usage.VolumeTotalMB); scanError != nil {
		return model.Usage{}, fmt.Errorf("使用量を数えられません: %w", scanError)
	}
	return usage, nil
}

// Limits は、ロックを取った時点の上限。
func (ledger *transactional) Limits() model.Limits { return ledger.limits }

// Usage は、ロックを取った時点の使用量。
func (ledger *transactional) Usage() model.Usage { return ledger.usage }

// AddProject は、プロジェクトを足す。tenant はまだ無いので NULL で、状態は creating。
func (ledger *transactional) AddProject(ctx context.Context, entry model.ProjectEntry) error {
	statement := "INSERT INTO projects (id, user_id, name, status, created_at, updated_at) VALUES (?, ?, ?, 'creating', ?, ?)"
	if execError := ledger.transaction.WithContext(ctx).Exec(statement, entry.ID, entry.UserID, entry.Name, ledger.now, ledger.now).Error; execError != nil {
		return translate(execError, "プロジェクトを足せません")
	}
	return nil
}

// AddWorkload は、ワークロードを足す。
func (ledger *transactional) AddWorkload(ctx context.Context, entry model.WorkloadEntry) error {
	statement := "INSERT INTO workloads (id, project_id, user_id, name, cpu_millis, memory_mb, count, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
	execError := ledger.transaction.WithContext(ctx).Exec(statement, entry.ID, entry.ProjectID, entry.UserID, entry.Name, entry.CPUMillis, entry.MemoryMB, entry.Count, ledger.now).Error
	if execError != nil {
		return translate(execError, "ワークロードを台帳に足せません")
	}
	return nil
}

// SetWorkloadShape は、ワークロードの大きさと台数を更新する。
func (ledger *transactional) SetWorkloadShape(ctx context.Context, workloadID string, cpuMillis int, memoryMB int, count int) error {
	execError := ledger.transaction.WithContext(ctx).Exec("UPDATE workloads SET cpu_millis = ?, memory_mb = ?, count = ? WHERE id = ?", cpuMillis, memoryMB, count, workloadID).Error
	if execError != nil {
		return fmt.Errorf("ワークロードの台帳を更新できません: %w", execError)
	}
	return nil
}

// DeleteWorkload は、ワークロードを台帳から消す。
func (ledger *transactional) DeleteWorkload(ctx context.Context, workloadID string) error {
	if execError := ledger.transaction.WithContext(ctx).Exec("DELETE FROM workloads WHERE id = ?", workloadID).Error; execError != nil {
		return fmt.Errorf("ワークロードを台帳から消せません: %w", execError)
	}
	return nil
}

// AddVolume は、ボリュームを足す。
func (ledger *transactional) AddVolume(ctx context.Context, entry model.VolumeEntry) error {
	statement := "INSERT INTO volumes (id, project_id, user_id, name, size_mb, shared, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
	execError := ledger.transaction.WithContext(ctx).Exec(statement, entry.ID, entry.ProjectID, entry.UserID, entry.Name, entry.SizeMB, entry.Shared, ledger.now).Error
	if execError != nil {
		return translate(execError, "ボリュームを台帳に足せません")
	}
	return nil
}

// SetVolumeSize は、ボリュームの容量を更新する。
func (ledger *transactional) SetVolumeSize(ctx context.Context, volumeID string, sizeMB int) error {
	if execError := ledger.transaction.WithContext(ctx).Exec("UPDATE volumes SET size_mb = ? WHERE id = ?", sizeMB, volumeID).Error; execError != nil {
		return fmt.Errorf("ボリュームの台帳を更新できません: %w", execError)
	}
	return nil
}

// DeleteVolume は、ボリュームを台帳から消す。
func (ledger *transactional) DeleteVolume(ctx context.Context, volumeID string) error {
	if execError := ledger.transaction.WithContext(ctx).Exec("DELETE FROM volumes WHERE id = ?", volumeID).Error; execError != nil {
		return fmt.Errorf("ボリュームを台帳から消せません: %w", execError)
	}
	return nil
}
