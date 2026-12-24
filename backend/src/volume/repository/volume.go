// Package repository は、ボリュームの台帳(持ち主の確認用)を読む。書き込みは quota の Ledger が行う。
package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
)

// ErrNotFound は、台帳にボリュームが無いとき。
var ErrNotFound = errors.New("ボリュームが見つかりません")

// Entry は、台帳のボリューム 1 件。
type Entry struct {
	// ID は、runtime の ID。
	ID string
	// ProjectID は、プロジェクト。
	ProjectID string
	// Name は、名前。
	Name string
	// SizeMB は、容量(MB)。
	SizeMB int
	// Shared は、共有か。
	Shared bool
}

// VolumeRepository は、volumes テーブルを読む。
type VolumeRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
}

// NewVolumeRepository は、リポジトリを作る。
func NewVolumeRepository(database *gorm.DB) *VolumeRepository {
	return &VolumeRepository{database: database}
}

// volumeRow は、volumes テーブルの 1 行。
type volumeRow struct {
	ID        string
	ProjectID string
	Name      string
	SizeMB    int
	Shared    bool
}

// TableName は、テーブルの名前。
func (volumeRow) TableName() string { return "volumes" }

// Find は、プロジェクトの中のボリュームを ID で探す。他のプロジェクトのものは、無いのと同じ。
func (repo *VolumeRepository) Find(ctx context.Context, projectID string, volumeID string) (Entry, error) {
	if !ids.Valid(volumeID) {
		return Entry{}, ErrNotFound
	}
	var row volumeRow
	findError := repo.database.WithContext(ctx).Where("id = ? AND project_id = ?", volumeID, projectID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return Entry{}, ErrNotFound
	}
	if findError != nil {
		return Entry{}, fmt.Errorf("ボリュームを読めません: %w", findError)
	}
	return Entry{ID: row.ID, ProjectID: row.ProjectID, Name: row.Name, SizeMB: row.SizeMB, Shared: row.Shared}, nil
}

// List は、プロジェクトのボリュームを、作った順に返す。
func (repo *VolumeRepository) List(ctx context.Context, projectID string) ([]Entry, error) {
	var rows []volumeRow
	if listError := repo.database.WithContext(ctx).Where("project_id = ?", projectID).Order("created_at, id").Find(&rows).Error; listError != nil {
		return nil, fmt.Errorf("ボリュームの一覧を読めません: %w", listError)
	}
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, Entry{ID: row.ID, ProjectID: row.ProjectID, Name: row.Name, SizeMB: row.SizeMB, Shared: row.Shared})
	}
	return entries, nil
}
