// Package repository は、ワークロードの台帳の読み出しと、送った Spec(暗号化)の保存を扱う。
// 台帳への書き込みは、上限の行をロックしている間に、quota の Ledger が行う。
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

// ErrNotFound は、台帳か Spec が無いとき。
var ErrNotFound = errors.New("見つかりません")

// Entry は、台帳のワークロード 1 件。
type Entry struct {
	// ID は、runtime の ID。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	// CPUMillis と MemoryMB は 1 台分、Count は台数。
	CPUMillis int
	MemoryMB  int
	Count     int
}

// WorkloadRepository は、workloads と workload_specs を読み書きする。
type WorkloadRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewWorkloadRepository は、リポジトリを作る。
func NewWorkloadRepository(database *gorm.DB, clock func() time.Time) *WorkloadRepository {
	return &WorkloadRepository{database: database, clock: clock}
}

// workloadRow は、workloads テーブルの 1 行。
type workloadRow struct {
	ID        string
	ProjectID string
	UserID    string
	Name      string
	CPUMillis int
	MemoryMB  int
	Count     int
	CreatedAt time.Time
}

// TableName は、テーブルの名前。
func (workloadRow) TableName() string { return "workloads" }

// toEntry は、行を Entry にする。
func (row workloadRow) toEntry() Entry {
	return Entry{ID: row.ID, ProjectID: row.ProjectID, UserID: row.UserID, Name: row.Name, CPUMillis: row.CPUMillis, MemoryMB: row.MemoryMB, Count: row.Count}
}

// specRow は、workload_specs テーブルの 1 行。
type specRow struct {
	WorkloadID string `gorm:"primaryKey"`
	Version    int    `gorm:"primaryKey"`
	Ciphertext []byte
	CreatedAt  time.Time
}

// TableName は、テーブルの名前。
func (specRow) TableName() string { return "workload_specs" }

// Find は、プロジェクトの中のワークロードを ID で探す。他のプロジェクトのものは、無いのと同じ。
func (repo *WorkloadRepository) Find(ctx context.Context, projectID string, workloadID string) (Entry, error) {
	if !ids.Valid(workloadID) {
		return Entry{}, ErrNotFound
	}
	var row workloadRow
	findError := repo.database.WithContext(ctx).Where("id = ? AND project_id = ?", workloadID, projectID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return Entry{}, ErrNotFound
	}
	if findError != nil {
		return Entry{}, fmt.Errorf("ワークロードを読めません: %w", findError)
	}
	return row.toEntry(), nil
}

// FindByName は、プロジェクトの中のワークロードを名前で探す。
func (repo *WorkloadRepository) FindByName(ctx context.Context, projectID string, name string) (Entry, error) {
	var row workloadRow
	findError := repo.database.WithContext(ctx).Where("project_id = ? AND name = ?", projectID, name).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return Entry{}, ErrNotFound
	}
	if findError != nil {
		return Entry{}, fmt.Errorf("ワークロードを読めません: %w", findError)
	}
	return row.toEntry(), nil
}

// List は、プロジェクトのワークロードを、作った順に返す。
func (repo *WorkloadRepository) List(ctx context.Context, projectID string) ([]Entry, error) {
	var rows []workloadRow
	if listError := repo.database.WithContext(ctx).Where("project_id = ?", projectID).Order("created_at, id").Find(&rows).Error; listError != nil {
		return nil, fmt.Errorf("ワークロードの一覧を読めません: %w", listError)
	}
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, row.toEntry())
	}
	return entries, nil
}

// SaveSpec は、送った Spec(暗号化したもの)を、版ごとに保存する。同じ版は上書きする(同じ中身を送り直したとき)。
func (repo *WorkloadRepository) SaveSpec(ctx context.Context, workloadID string, version int, ciphertext []byte) error {
	row := specRow{WorkloadID: workloadID, Version: version, Ciphertext: ciphertext, CreatedAt: repo.clock()}
	upsert := clause.OnConflict{Columns: []clause.Column{{Name: "workload_id"}, {Name: "version"}}, DoUpdates: clause.AssignmentColumns([]string{"ciphertext"})}
	if saveError := repo.database.WithContext(ctx).Clauses(upsert).Create(&row).Error; saveError != nil {
		return fmt.Errorf("Spec を保存できません: %w", saveError)
	}
	return nil
}

// LoadSpec は、保存した Spec(暗号化したもの)を読む。無ければ ErrNotFound。
func (repo *WorkloadRepository) LoadSpec(ctx context.Context, workloadID string, version int) ([]byte, error) {
	var row specRow
	findError := repo.database.WithContext(ctx).Where("workload_id = ? AND version = ?", workloadID, version).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if findError != nil {
		return nil, fmt.Errorf("Spec を読めません: %w", findError)
	}
	return row.Ciphertext, nil
}
