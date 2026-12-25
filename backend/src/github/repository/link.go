package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/github/model"
)

// LinkRepository は、github_links を扱う。
type LinkRepository struct {
	// database は、GORM の接続。clock は、今の時刻。
	database *gorm.DB
	clock    func() time.Time
}

// NewLinkRepository は、リポジトリを作る。
func NewLinkRepository(database *gorm.DB, clock func() time.Time) *LinkRepository {
	return &LinkRepository{database: database, clock: clock}
}

// linkRow は、github_links テーブルの 1 行。
type linkRow struct {
	ID               string `gorm:"primaryKey"`
	UserID           string
	ProjectID        string
	Repository       string
	RepositoryID     int64
	Branch           string
	ImageName        string
	Method           string
	Context          string
	Dockerfile       string
	SetupCiphertext  []byte
	WorkloadName     string
	WorkloadID       *string
	SpecID           *string
	AutoUpdate       bool
	Status           string
	FailedStage      string
	Message          string
	BuildRequestedAt time.Time
	BuildRunID       int64
	BuildStatus      string
	BuildURL         string
	BuildSteps       []byte
	PullAttempts     int
	Progress         []byte
	DeployedCommit   string
	NotifiedAt       *time.Time
	CheckedAt        *time.Time
	NextCheckAt      time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// TableName は、テーブルの名前。
func (linkRow) TableName() string { return "github_links" }

// progressColumns は、見回りが書き換える列(auto_update は利用者が、notified_at は知らせが書くので、含めない)。
func progressColumns() []string {
	return []string{"setup_ciphertext", "workload_id", "spec_id", "status", "failed_stage", "message", "build_requested_at", "build_run_id", "build_status", "build_url",
		"build_steps", "pull_attempts", "progress", "deployed_commit", "checked_at", "next_check_at", "updated_at"}
}

// toRow は、Link を行にする。
func toRow(link model.Link) (linkRow, error) {
	steps, stepsError := model.EncodeSteps(link.BuildSteps)
	progress, progressError := json.Marshal(link.Progress)
	if marshalError := errors.Join(stepsError, progressError); marshalError != nil {
		return linkRow{}, fmt.Errorf("結び付けの記録を JSON にできません: %w", marshalError)
	}
	row := linkRow{ID: link.ID, UserID: link.UserID, ProjectID: link.ProjectID, Repository: link.Repository, RepositoryID: link.RepositoryID, Branch: link.Branch,
		ImageName: link.ImageName, Method: string(link.Method), Context: link.Context, Dockerfile: link.Dockerfile, SetupCiphertext: link.SetupCiphertext,
		WorkloadName: link.WorkloadName, AutoUpdate: link.AutoUpdate, Status: link.Status, FailedStage: link.FailedStage, Message: link.Message,
		BuildRequestedAt: link.BuildRequestedAt, BuildRunID: link.BuildRunID, BuildStatus: link.BuildStatus, BuildURL: link.BuildURL, BuildSteps: steps,
		PullAttempts: link.PullAttempts, Progress: progress, DeployedCommit: link.DeployedCommit, NotifiedAt: link.NotifiedAt, CheckedAt: link.CheckedAt,
		NextCheckAt: link.NextCheckAt, CreatedAt: link.CreatedAt}
	if link.WorkloadID != "" {
		workloadID := link.WorkloadID
		row.WorkloadID = &workloadID
	}
	if link.SpecID != "" {
		specID := link.SpecID
		row.SpecID = &specID
	}
	return row, nil
}

// toLink は、行を Link にする。
func (row linkRow) toLink() (model.Link, error) {
	link := model.Link{ID: row.ID, UserID: row.UserID, ProjectID: row.ProjectID, Repository: row.Repository, RepositoryID: row.RepositoryID, Branch: row.Branch,
		ImageName: row.ImageName, Method: model.BuildMethod(row.Method), Context: row.Context, Dockerfile: row.Dockerfile, SetupCiphertext: row.SetupCiphertext,
		WorkloadName: row.WorkloadName, AutoUpdate: row.AutoUpdate, Status: row.Status, FailedStage: row.FailedStage, Message: row.Message,
		BuildRequestedAt: row.BuildRequestedAt, BuildRunID: row.BuildRunID, BuildStatus: row.BuildStatus, BuildURL: row.BuildURL, PullAttempts: row.PullAttempts,
		DeployedCommit: row.DeployedCommit, NotifiedAt: row.NotifiedAt, CheckedAt: row.CheckedAt, NextCheckAt: row.NextCheckAt, CreatedAt: row.CreatedAt}
	if row.WorkloadID != nil {
		link.WorkloadID = *row.WorkloadID
	}
	if row.SpecID != nil {
		link.SpecID = *row.SpecID
	}
	stepsError := json.Unmarshal(row.BuildSteps, &link.BuildSteps)
	progressError := json.Unmarshal(row.Progress, &link.Progress)
	if unmarshalError := errors.Join(stepsError, progressError); unmarshalError != nil {
		return model.Link{}, fmt.Errorf("結び付けの記録を読めません: %w", unmarshalError)
	}
	return link, nil
}

// Create は、結び付けを作る。同じプロジェクトで同じ名前を、すでに結び付けていれば、ErrNameTaken。
func (repo *LinkRepository) Create(ctx context.Context, link model.Link) error {
	row, rowError := toRow(link)
	if rowError != nil {
		return rowError
	}
	row.CreatedAt, row.UpdatedAt = repo.clock(), repo.clock()
	createError := repo.database.WithContext(ctx).Create(&row).Error
	if errors.Is(createError, gorm.ErrDuplicatedKey) {
		return ErrNameTaken
	}
	if createError != nil {
		return fmt.Errorf("結び付けを作れません: %w", createError)
	}
	return nil
}

// Find は、プロジェクトの中の結び付けを ID で探す。他のプロジェクトのものは、無いのと同じ。
func (repo *LinkRepository) Find(ctx context.Context, projectID string, linkID string) (model.Link, error) {
	if !validUUID(linkID) || !validUUID(projectID) {
		return model.Link{}, ErrNotFound
	}
	return repo.take(ctx, "project_id = ? AND id = ?", projectID, linkID)
}

// FindByID は、結び付けを ID だけで探す(見回りが使う。利用者の入力では使わない)。
func (repo *LinkRepository) FindByID(ctx context.Context, linkID string) (model.Link, error) {
	return repo.take(ctx, "id = ?", linkID)
}

// ListByBranch は、指定のリポジトリとブランチの結び付けを、利用者をまたいで返す(workflow のファイルを共有するため)。
func (repo *LinkRepository) ListByBranch(ctx context.Context, repositoryID int64, branch string) ([]model.Link, error) {
	var rows []linkRow
	if findError := repo.database.WithContext(ctx).Where("repository_id = ? AND branch = ?", repositoryID, branch).Find(&rows).Error; findError != nil {
		return nil, fmt.Errorf("結び付けを読めません: %w", findError)
	}
	links := make([]model.Link, 0, len(rows))
	for _, row := range rows {
		link, readError := row.toLink()
		if readError != nil {
			return nil, readError
		}
		links = append(links, link)
	}
	return links, nil
}

// take は、条件に合う結び付けを 1 つ返す。
func (repo *LinkRepository) take(ctx context.Context, query string, arguments ...any) (model.Link, error) {
	var row linkRow
	findError := repo.database.WithContext(ctx).Where(query, arguments...).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return model.Link{}, ErrNotFound
	}
	if findError != nil {
		return model.Link{}, fmt.Errorf("結び付けを読めません: %w", findError)
	}
	return row.toLink()
}

// List は、プロジェクトの結び付けを、新しい順に返す。
func (repo *LinkRepository) List(ctx context.Context, projectID string) ([]model.Link, error) {
	var rows []linkRow
	if findError := repo.database.WithContext(ctx).Where("project_id = ?", projectID).Order("created_at DESC, id DESC").Find(&rows).Error; findError != nil {
		return nil, fmt.Errorf("結び付けの一覧を読めません: %w", findError)
	}
	return toLinks(rows)
}

// ListDue は、見回る時刻を過ぎた結び付けを返す(古いものから)。
func (repo *LinkRepository) ListDue(ctx context.Context, now time.Time, limit int) ([]model.Link, error) {
	var rows []linkRow
	findError := repo.database.WithContext(ctx).Where("next_check_at <= ?", now).Order("next_check_at ASC").Limit(limit).Find(&rows).Error
	if findError != nil {
		return nil, fmt.Errorf("見回る結び付けを読めません: %w", findError)
	}
	return toLinks(rows)
}

// toLinks は、行を Link の一覧にする。
func toLinks(rows []linkRow) ([]model.Link, error) {
	links := make([]model.Link, 0, len(rows))
	for _, row := range rows {
		link, linkError := row.toLink()
		if linkError != nil {
			return nil, linkError
		}
		links = append(links, link)
	}
	return links, nil
}

// Record は、見回りが書き換える列を保存する(auto_update は、利用者が変えるので、上書きしない)。
func (repo *LinkRepository) Record(ctx context.Context, link model.Link) error {
	row, rowError := toRow(link)
	if rowError != nil {
		return rowError
	}
	row.UpdatedAt = repo.clock()
	saveError := repo.database.WithContext(ctx).Model(&linkRow{}).Where("id = ?", link.ID).Select(progressColumns()).Updates(&row).Error
	if saveError != nil {
		return fmt.Errorf("結び付けを保存できません: %w", saveError)
	}
	// 見回りを始めた後に知らせが届いていたら、次の見回りを待たせない(知らせを取りこぼさないため)。
	catchUpError := repo.database.WithContext(ctx).Model(&linkRow{}).Where("id = ? AND notified_at > checked_at AND next_check_at > ?", link.ID, repo.clock()).
		Update("next_check_at", repo.clock()).Error
	if catchUpError != nil {
		return fmt.Errorf("次の見回りを早められません: %w", catchUpError)
	}
	return nil
}

// SetAutoUpdate は、自動更新を切り替える。変えたら、すぐ見回る(オンにしたとき、新しいビルドをすぐ反映するため)。
func (repo *LinkRepository) SetAutoUpdate(ctx context.Context, linkID string, autoUpdate bool) error {
	update := map[string]any{"auto_update": autoUpdate, "updated_at": repo.clock()}
	if autoUpdate {
		update["next_check_at"] = repo.clock()
	}
	if updateError := repo.database.WithContext(ctx).Model(&linkRow{}).Where("id = ?", linkID).Updates(update).Error; updateError != nil {
		return fmt.Errorf("自動更新を切り替えられません: %w", updateError)
	}
	return nil
}

// Delete は、結び付けを消す。
func (repo *LinkRepository) Delete(ctx context.Context, linkID string) error {
	if deleteError := repo.database.WithContext(ctx).Where("id = ?", linkID).Delete(&linkRow{}).Error; deleteError != nil {
		return fmt.Errorf("結び付けを消せません: %w", deleteError)
	}
	return nil
}

// MarkNotified は、リポジトリとブランチの結び付けに、「知らせが届いた」印を付けて、すぐ見回る対象にする。状態は書き換えない。
// 印を付けた数を返す(0 なら、該当する結び付けが無い)。
func (repo *LinkRepository) MarkNotified(ctx context.Context, repositoryID int64, branch string, now time.Time) (int64, error) {
	result := repo.database.WithContext(ctx).Model(&linkRow{}).Where("repository_id = ? AND branch = ?", repositoryID, branch).
		Updates(map[string]any{"notified_at": now, "next_check_at": now})
	if result.Error != nil {
		return 0, fmt.Errorf("知らせを記録できません: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// RunExclusive は、他の backend が同時に動かさないように、アドバイザリロックを取れたときだけ work を行う。取れなかったら何もしない。
func (repo *LinkRepository) RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error {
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
