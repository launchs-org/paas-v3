// Package repository は、ウィザードの下書きの読み書きを扱う。
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
)

// ErrNotFound と ErrTooMany は、下書きが無い、数が上限のとき。
var (
	ErrNotFound = errors.New("下書きがありません")
	ErrTooMany  = errors.New("下書きが多すぎます")
)

// maxDrafts は、プロジェクトに残せる下書きの数。
const maxDrafts = 20

// Draft は、下書き 1 つ。
type Draft struct {
	// ID と ProjectID と UserID と Title は、ID、持ち主、一覧に出す名前。
	ID        string
	ProjectID string
	UserID    string
	Title     string
	// Ciphertext は、途中の内容(暗号化)。
	Ciphertext []byte
	// UpdatedAt は、最後に保存した時刻。
	UpdatedAt time.Time
}

// DraftRepository は、wizard_drafts を読み書きする。
type DraftRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewDraftRepository は、リポジトリを作る。
func NewDraftRepository(database *gorm.DB, clock func() time.Time) *DraftRepository {
	return &DraftRepository{database: database, clock: clock}
}

// columns は、読み出す列。
const columns = "id, project_id, user_id, title, ciphertext, updated_at"

// List は、プロジェクトの下書きを、新しい順に返す。
func (repo *DraftRepository) List(ctx context.Context, projectID string) ([]Draft, error) {
	var drafts []Draft
	query := "SELECT " + columns + " FROM wizard_drafts WHERE project_id = ? ORDER BY updated_at DESC, id"
	if listError := repo.database.WithContext(ctx).Raw(query, projectID).Scan(&drafts).Error; listError != nil {
		return nil, fmt.Errorf("下書きの一覧を読めません: %w", listError)
	}
	return drafts, nil
}

// Find は、プロジェクトの中の下書きを返す。
func (repo *DraftRepository) Find(ctx context.Context, projectID string, draftID string) (Draft, error) {
	if !ids.Valid(draftID) {
		return Draft{}, ErrNotFound
	}
	var drafts []Draft
	query := "SELECT " + columns + " FROM wizard_drafts WHERE project_id = ? AND id = ?"
	if findError := repo.database.WithContext(ctx).Raw(query, projectID, draftID).Scan(&drafts).Error; findError != nil {
		return Draft{}, fmt.Errorf("下書きを読めません: %w", findError)
	}
	if len(drafts) == 0 {
		return Draft{}, ErrNotFound
	}
	return drafts[0], nil
}

// Create は、下書きを足す。数が上限なら ErrTooMany。
func (repo *DraftRepository) Create(ctx context.Context, draft Draft) error {
	now := repo.clock()
	insert := `INSERT INTO wizard_drafts (id, project_id, user_id, title, ciphertext, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ? WHERE (SELECT count(*) FROM wizard_drafts WHERE project_id = ?) < ?`
	result := repo.database.WithContext(ctx).Exec(insert, draft.ID, draft.ProjectID, draft.UserID, draft.Title, draft.Ciphertext, now, now, draft.ProjectID, maxDrafts)
	if result.Error != nil {
		return fmt.Errorf("下書きを保存できません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrTooMany
	}
	return nil
}

// Replace は、下書きの内容を置き換える。
func (repo *DraftRepository) Replace(ctx context.Context, draft Draft) error {
	update := "UPDATE wizard_drafts SET title = ?, ciphertext = ?, updated_at = ? WHERE id = ? AND project_id = ?"
	result := repo.database.WithContext(ctx).Exec(update, draft.Title, draft.Ciphertext, repo.clock(), draft.ID, draft.ProjectID)
	if result.Error != nil {
		return fmt.Errorf("下書きを保存できません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete は、下書きを消す。
func (repo *DraftRepository) Delete(ctx context.Context, projectID string, draftID string) error {
	result := repo.database.WithContext(ctx).Exec("DELETE FROM wizard_drafts WHERE id = ? AND project_id = ?", draftID, projectID)
	if result.Error != nil {
		return fmt.Errorf("下書きを消せません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
