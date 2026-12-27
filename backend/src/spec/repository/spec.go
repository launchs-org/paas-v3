// Package repository は、spec と版の読み書きを扱う。
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
)

// ErrNotFound と ErrNameTaken と ErrInUse は、spec が無い、名前が使われている、使われていて消せないとき。
var (
	ErrNotFound  = errors.New("spec がありません")
	ErrNameTaken = errors.New("同じ名前の spec がすでにあります")
	ErrInUse     = errors.New("spec は使われています")
)

// Spec は、spec 1 つと、その今の版の中身。
type Spec struct {
	// ID と ProjectID と UserID と Name は、ID、持ち主、名前。
	ID        string
	ProjectID string
	UserID    string
	Name      string
	// Version は、今の版。Image と Ciphertext は、今の版の中身(Image は、移行で作ったものは空)。
	Version    int
	Image      string
	Ciphertext []byte
	// UpdatedAt は、最後に版を作った時刻。
	UpdatedAt time.Time
}

// User は、spec を使っているワークロード。
type User struct {
	// SpecID は、使っている spec。
	SpecID string
	// WorkloadID と Name は、ワークロードの ID と名前。
	WorkloadID string
	Name       string
	// Follow は、新しい版に自動で入れ替えるか。
	Follow bool
	// Applied は、ワークロードに最後に反映した spec の版(分からなければ 0)。
	Applied int
	// FailedVersion は、起動に失敗した版(0 は無し)。
	FailedVersion int
}

// SpecRepository は、specs と spec_versions を読み書きする。
type SpecRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewSpecRepository は、リポジトリを作る。
func NewSpecRepository(database *gorm.DB, clock func() time.Time) *SpecRepository {
	return &SpecRepository{database: database, clock: clock}
}

// selectSpecs は、spec と今の版をまとめて読む文。
const selectSpecs = `SELECT specs.id, specs.project_id, specs.user_id, specs.name, specs.version, spec_versions.image, spec_versions.ciphertext, specs.updated_at
	FROM specs JOIN spec_versions ON spec_versions.spec_id = specs.id AND spec_versions.version = specs.version WHERE specs.project_id = ?`

// List は、プロジェクトの spec を、名前の順に返す。
func (repo *SpecRepository) List(ctx context.Context, projectID string) ([]Spec, error) {
	var specs []Spec
	if listError := repo.database.WithContext(ctx).Raw(selectSpecs+" ORDER BY specs.name", projectID).Scan(&specs).Error; listError != nil {
		return nil, fmt.Errorf("spec の一覧を読めません: %w", listError)
	}
	return specs, nil
}

// Find は、プロジェクトの中の spec を返す。他のプロジェクトのものは、無いのと同じ。
func (repo *SpecRepository) Find(ctx context.Context, projectID string, specID string) (Spec, error) {
	if !ids.Valid(specID) {
		return Spec{}, ErrNotFound
	}
	var specs []Spec
	if findError := repo.database.WithContext(ctx).Raw(selectSpecs+" AND specs.id = ?", projectID, specID).Scan(&specs).Error; findError != nil {
		return Spec{}, fmt.Errorf("spec を読めません: %w", findError)
	}
	if len(specs) == 0 {
		return Spec{}, ErrNotFound
	}
	return specs[0], nil
}

// Create は、spec と 1 版目を作る。
func (repo *SpecRepository) Create(ctx context.Context, spec Spec) error {
	return repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		now := repo.clock()
		insert := "INSERT INTO specs (id, project_id, user_id, name, version, created_at, updated_at) VALUES (?, ?, ?, ?, 1, ?, ?) ON CONFLICT (project_id, name) DO NOTHING"
		result := transaction.Exec(insert, spec.ID, spec.ProjectID, spec.UserID, spec.Name, now, now)
		if result.Error != nil {
			return fmt.Errorf("spec を作れません: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrNameTaken
		}
		return repo.insertVersion(transaction, spec.ID, 1, NewVersion{Image: spec.Image, Ciphertext: spec.Ciphertext, Source: SourceManual})
	})
}

// AddVersion は、新しい版を作って、今の版にする。版の番号を返す。
func (repo *SpecRepository) AddVersion(ctx context.Context, specID string, next NewVersion) (int, error) {
	version := 0
	transactionError := repo.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		// 行を更新してから番号を使うので、同時に 2 つ足しても、同じ番号にならない。
		update := "UPDATE specs SET version = version + 1, updated_at = ? WHERE id = ? RETURNING version"
		if updateError := transaction.Raw(update, repo.clock(), specID).Scan(&version).Error; updateError != nil {
			return fmt.Errorf("spec の版を進められません: %w", updateError)
		}
		if version == 0 {
			return ErrNotFound
		}
		return repo.insertVersion(transaction, specID, version, next)
	})
	return version, transactionError
}

// insertVersion は、版の中身を足す。
func (repo *SpecRepository) insertVersion(transaction *gorm.DB, specID string, version int, next NewVersion) error {
	insert := "INSERT INTO spec_versions (spec_id, version, image, ciphertext, created_at, source, commit_sha, from_version) VALUES (?, ?, ?, ?, ?, ?, ?, NULLIF(?, 0))"
	if execError := transaction.Exec(insert, specID, version, next.Image, next.Ciphertext, repo.clock(), next.Source, next.Commit, next.From).Error; execError != nil {
		return fmt.Errorf("spec の版を作れません: %w", execError)
	}
	return nil
}

// Users は、プロジェクトの spec を使っているワークロードを返す。
func (repo *SpecRepository) Users(ctx context.Context, projectID string) ([]User, error) {
	var users []User
	query := `SELECT w.spec_id, w.id AS workload_id, w.name, w.follow, w.failed_version,
		COALESCE((SELECT s.template_version FROM workload_specs s WHERE s.workload_id = w.id AND s.template_version IS NOT NULL ORDER BY s.version DESC LIMIT 1), 0) AS applied
		FROM workloads w WHERE w.project_id = ? AND w.spec_id IS NOT NULL ORDER BY w.name`
	if listError := repo.database.WithContext(ctx).Raw(query, projectID).Scan(&users).Error; listError != nil {
		return nil, fmt.Errorf("spec を使っているものを読めません: %w", listError)
	}
	return users, nil
}

// Delete は、どのワークロードも使っていない spec を消す。
func (repo *SpecRepository) Delete(ctx context.Context, specID string) error {
	result := repo.database.WithContext(ctx).Exec("DELETE FROM specs WHERE id = ? AND NOT EXISTS (SELECT 1 FROM workloads WHERE spec_id = ?) AND NOT EXISTS (SELECT 1 FROM jobs WHERE spec_id = ?) AND NOT EXISTS (SELECT 1 FROM pipeline_steps WHERE spec_id = ?)", specID, specID, specID, specID)
	if result.Error != nil {
		return fmt.Errorf("spec を消せません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrInUse
	}
	return nil
}

// Link は、ワークロードを spec に結び付けて、runtime の版が spec の何版かを記録する。
func (repo *SpecRepository) Link(ctx context.Context, workloadID string, specID string, specVersion int, runtimeVersion int) error {
	if execError := repo.database.WithContext(ctx).Exec("UPDATE workloads SET spec_id = ? WHERE id = ?", specID, workloadID).Error; execError != nil {
		return fmt.Errorf("spec を結び付けられません: %w", execError)
	}
	statement := "UPDATE workload_specs SET template_version = ? WHERE workload_id = ? AND version = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, specVersion, workloadID, runtimeVersion).Error; execError != nil {
		return fmt.Errorf("spec の版を記録できません: %w", execError)
	}
	return nil
}
