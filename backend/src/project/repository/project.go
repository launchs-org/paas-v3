// Package repository は、projects テーブルを読み、状態を更新する(作成は quota の台帳が行う)。
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/project/model"
)

// ErrNotFound は、プロジェクトが無いとき。
var ErrNotFound = errors.New("プロジェクトが見つかりません")

// ErrNameTaken は、同じ持ち主の別のプロジェクトが、同じ名前(大文字小文字を区別しない)を使っているとき。
var ErrNameTaken = errors.New("同じ名前のプロジェクトがすでにあります")

// ProjectRepository は、projects テーブルを扱う。
type ProjectRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewProjectRepository は、リポジトリを作る。
func NewProjectRepository(database *gorm.DB, clock func() time.Time) *ProjectRepository {
	return &ProjectRepository{database: database, clock: clock}
}

// projectRow は、projects テーブルの 1 行。
type projectRow struct {
	ID        string
	UserID    string
	Name      string
	TenantID  *string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName は、テーブルの名前。
func (projectRow) TableName() string { return "projects" }

// toModel は、行をモデルにする。
func (row projectRow) toModel() model.Project {
	project := model.Project{ID: row.ID, UserID: row.UserID, Name: row.Name, Status: row.Status, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339)}
	if row.TenantID != nil {
		project.TenantID = *row.TenantID
	}
	return project
}

// Find は、持ち主とプロジェクトの ID で探す。他人のものは、無いのと同じ ErrNotFound。
func (repo *ProjectRepository) Find(ctx context.Context, userID string, projectID string) (model.Project, error) {
	if !ids.Valid(projectID) {
		return model.Project{}, ErrNotFound
	}
	var row projectRow
	findError := repo.database.WithContext(ctx).Where("id = ? AND user_id = ?", projectID, userID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return model.Project{}, ErrNotFound
	}
	if findError != nil {
		return model.Project{}, fmt.Errorf("プロジェクトを読めません: %w", findError)
	}
	return row.toModel(), nil
}

// FindByID は、持ち主を問わず、ID で探す(見回りが使う)。
func (repo *ProjectRepository) FindByID(ctx context.Context, projectID string) (model.Project, error) {
	if !ids.Valid(projectID) {
		return model.Project{}, ErrNotFound
	}
	var row projectRow
	findError := repo.database.WithContext(ctx).Where("id = ?", projectID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return model.Project{}, ErrNotFound
	}
	if findError != nil {
		return model.Project{}, fmt.Errorf("プロジェクトを読めません: %w", findError)
	}
	return row.toModel(), nil
}

// List は、利用者のプロジェクトを、作った順に返す。
func (repo *ProjectRepository) List(ctx context.Context, userID string) ([]model.Project, error) {
	var rows []projectRow
	if listError := repo.database.WithContext(ctx).Where("user_id = ?", userID).Order("created_at, id").Find(&rows).Error; listError != nil {
		return nil, fmt.Errorf("プロジェクトの一覧を読めません: %w", listError)
	}
	return toModels(rows), nil
}

// ListNotActive は、作っている途中か消している途中のプロジェクトを返す(見回りが進める)。
func (repo *ProjectRepository) ListNotActive(ctx context.Context) ([]model.Project, error) {
	var rows []projectRow
	listError := repo.database.WithContext(ctx).Where("status <> ?", model.StatusActive).Order("created_at").Limit(100).Find(&rows).Error
	if listError != nil {
		return nil, fmt.Errorf("途中のプロジェクトを読めません: %w", listError)
	}
	return toModels(rows), nil
}

// toModels は、行の一覧をモデルの一覧にする。
func toModels(rows []projectRow) []model.Project {
	projects := make([]model.Project, 0, len(rows))
	for _, row := range rows {
		projects = append(projects, row.toModel())
	}
	return projects
}

// SetTenant は、Tenant の ID を記録する。
func (repo *ProjectRepository) SetTenant(ctx context.Context, projectID string, tenantID string) error {
	execError := repo.database.WithContext(ctx).Exec("UPDATE projects SET tenant_id = ?, updated_at = ? WHERE id = ?", tenantID, repo.clock(), projectID).Error
	if execError != nil {
		return fmt.Errorf("Tenant の ID を記録できません: %w", execError)
	}
	return nil
}

// Rename は、プロジェクトの名前を変える。同じ持ち主の別のプロジェクトと名前が重なれば ErrNameTaken。
// 名前は画面に出すだけで、runtime の Tenant の名前(プロジェクトの ID)は変えない。
func (repo *ProjectRepository) Rename(ctx context.Context, userID string, projectID string, name string) error {
	result := repo.database.WithContext(ctx).Exec("UPDATE projects SET name = ?, updated_at = ? WHERE id = ? AND user_id = ?", name, repo.clock(), projectID, userID)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return ErrNameTaken
	}
	if result.Error != nil {
		return fmt.Errorf("プロジェクトの名前を変えられません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// SetStatus は、状態を更新する。消している途中のものを active に戻さない(from を指定して、その状態のときだけ更新する)。
func (repo *ProjectRepository) SetStatus(ctx context.Context, projectID string, from string, to string) error {
	execError := repo.database.WithContext(ctx).Exec("UPDATE projects SET status = ?, updated_at = ? WHERE id = ? AND status = ?", to, repo.clock(), projectID, from).Error
	if execError != nil {
		return fmt.Errorf("プロジェクトの状態を更新できません: %w", execError)
	}
	return nil
}

// Delete は、プロジェクトの行を消す(中の台帳の行も、外部キーで消える)。
// パイプラインは先に消す。step が spec を参照していて、project からの連鎖で spec が先に消えると、外部キーの違反になるため。
func (repo *ProjectRepository) Delete(ctx context.Context, projectID string) error {
	deleteError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		if execError := transaction.Exec("DELETE FROM pipelines WHERE project_id = ?", projectID).Error; execError != nil {
			return execError
		}
		return transaction.Exec("DELETE FROM projects WHERE id = ?", projectID).Error
	})
	if deleteError != nil {
		return fmt.Errorf("プロジェクトを消せません: %w", deleteError)
	}
	return nil
}

// RunExclusive は、他の backend が同時に動かさないように、アドバイザリロックを取れたときだけ work を行う。
// 取れなかったら何もしない(見回りを 1 つの backend だけで進めるため)。
func (repo *ProjectRepository) RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		var locked bool
		if scanError := transaction.Raw("SELECT pg_try_advisory_xact_lock(?)", key).Row().Scan(&locked); scanError != nil {
			return fmt.Errorf("ロックを取れません: %w", scanError)
		}
		if !locked {
			return nil
		}
		return work(ctx)
	})
}
