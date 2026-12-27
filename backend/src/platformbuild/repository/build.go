// Package repository は、builds のテーブルを読み書きする。
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/platformbuild/model"
)

// ErrNotFound は、登録が無いとき。
var ErrNotFound = errors.New("見つかりません")

// BuildRepository は、builds を扱う。
type BuildRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
}

// NewBuildRepository は、リポジトリを作る。
func NewBuildRepository(database *gorm.DB) *BuildRepository {
	return &BuildRepository{database: database}
}

// row は、builds の 1 行と、パイプラインの持ち主と名前。
type row struct {
	PipelineID     string
	ProjectID      string
	UserID         string
	Name           string
	Repository     string
	Branch         string
	Context        string
	Method         string
	Dockerfile     string
	Ports          string
	Publish        bool
	Alias          string
	SpecID         *string
	PublishedRunID *string
	PublishError   string
	// PublishAttempts 以下は、反映のやり直しの記録。
	PublishAttempts     int
	PublishAttemptRunID *string
	PublishRetryAt      *time.Time
	CreatedAt           time.Time
	RebuildVersion      int
	RebuildCommit       string
	PinCommit           string
}

// toModel は、行を登録にする。
func (record row) toModel() model.Build {
	build := model.Build{ID: record.PipelineID, ProjectID: record.ProjectID, UserID: record.UserID, Name: record.Name, Repository: record.Repository, Branch: record.Branch,
		Context: record.Context, Method: record.Method, Dockerfile: record.Dockerfile, Publish: record.Publish, Alias: record.Alias, PublishError: record.PublishError,
		PublishAttempts: record.PublishAttempts, CreatedAt: record.CreatedAt.UTC(),
		RebuildVersion: record.RebuildVersion, RebuildCommit: record.RebuildCommit, PinCommit: record.PinCommit}
	// 列は、この repository が書いた JSON だけが入る。読めなければ、サービスなしとして扱う。
	_ = json.Unmarshal([]byte(record.Ports), &build.Ports)
	if record.SpecID != nil {
		build.SpecID = *record.SpecID
	}
	if record.PublishedRunID != nil {
		build.PublishedRunID = *record.PublishedRunID
	}
	if record.PublishAttemptRunID != nil {
		build.PublishAttemptRunID = *record.PublishAttemptRunID
	}
	if record.PublishRetryAt != nil {
		build.PublishRetryAt = record.PublishRetryAt.UTC()
	}
	return build
}

// selectBuilds は、登録を読む文の頭。
const selectBuilds = `SELECT b.pipeline_id, p.project_id, p.user_id, p.name, b.repository, b.branch, b.context, b.method, b.dockerfile, b.ports::text AS ports, b.publish, b.alias, b.spec_id, b.published_run_id,
	b.publish_error, b.publish_attempts, b.publish_attempt_run_id, b.publish_retry_at, b.created_at,
	b.rebuild_version, b.rebuild_commit, b.pin_commit FROM builds b JOIN pipelines p ON p.id = b.pipeline_id`

// Create は、登録を足す(パイプラインの行は、先に作っておく)。
func (repo *BuildRepository) Create(ctx context.Context, build model.Build) error {
	ports, marshalError := json.Marshal(append([]model.Port{}, build.Ports...))
	if marshalError != nil {
		return fmt.Errorf("サービスを変換できません: %w", marshalError)
	}
	statement := "INSERT INTO builds (pipeline_id, repository, branch, context, method, dockerfile, ports, publish, alias) VALUES (?, ?, ?, ?, ?, ?, ?::jsonb, ?, ?)"
	execError := repo.database.WithContext(ctx).Exec(statement, build.ID, build.Repository, build.Branch, build.Context, build.Method, build.Dockerfile,
		string(ports), build.Publish, build.Alias).Error
	if execError != nil {
		return fmt.Errorf("ビルドの登録を足せません: %w", execError)
	}
	return nil
}

// query は、条件に合う登録を読む。
func (repo *BuildRepository) query(ctx context.Context, condition string, arguments ...any) ([]model.Build, error) {
	var rows []row
	if findError := repo.database.WithContext(ctx).Raw(selectBuilds+" "+condition, arguments...).Scan(&rows).Error; findError != nil {
		return nil, fmt.Errorf("ビルドの登録を読めません: %w", findError)
	}
	builds := make([]model.Build, 0, len(rows))
	for _, record := range rows {
		builds = append(builds, record.toModel())
	}
	return builds, nil
}

// Find は、パイプラインの ID の登録を返す。
func (repo *BuildRepository) Find(ctx context.Context, pipelineID string) (model.Build, error) {
	builds, findError := repo.query(ctx, "WHERE b.pipeline_id = ?", pipelineID)
	if findError != nil {
		return model.Build{}, findError
	}
	if len(builds) == 0 {
		return model.Build{}, ErrNotFound
	}
	return builds[0], nil
}

// List は、プロジェクトの登録を、作った順に返す。
func (repo *BuildRepository) List(ctx context.Context, projectID string) ([]model.Build, error) {
	return repo.query(ctx, "WHERE p.project_id = ? ORDER BY b.created_at, b.pipeline_id", projectID)
}

// Unpublished は、成功した実行があって、まだ spec に反映していない登録を返す。
// やり直しの時刻が来ていないものは返さない(失敗が続くものが LIMIT を埋めて、他を止めないように)。新しい実行は、待たせない。
func (repo *BuildRepository) Unpublished(ctx context.Context, now time.Time) ([]model.Build, error) {
	return repo.query(ctx, `WHERE EXISTS (SELECT 1 FROM pipeline_runs r WHERE r.pipeline_id = b.pipeline_id AND r.state = 'succeeded'
		AND r.number = (SELECT max(number) FROM pipeline_runs s WHERE s.pipeline_id = b.pipeline_id AND s.state = 'succeeded')
		AND r.id IS DISTINCT FROM b.published_run_id AND (r.id IS DISTINCT FROM b.publish_attempt_run_id OR b.publish_retry_at <= ?))
		ORDER BY b.publish_retry_at NULLS FIRST, b.created_at LIMIT 50`, now)
}

// SucceededRun は、いちばん新しい成功した実行の ID と、push の step の output を返す。
func (repo *BuildRepository) SucceededRun(ctx context.Context, pipelineID string) (string, string, error) {
	var found struct {
		ID     string
		Output string
	}
	query := `SELECT r.id, s.output FROM pipeline_runs r JOIN pipeline_run_steps s ON s.run_id = r.id AND s.name = ?
		WHERE r.pipeline_id = ? AND r.state = 'succeeded' ORDER BY r.number DESC LIMIT 1`
	result := repo.database.WithContext(ctx).Raw(query, model.StepPush, pipelineID).Scan(&found)
	if result.Error != nil {
		return "", "", fmt.Errorf("ビルドの結果を読めません: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return "", "", ErrNotFound
	}
	return found.ID, found.Output, nil
}

// Published は、反映した(失敗した)結果を記録する(specID が空なら、今の値のまま)。
func (repo *BuildRepository) Published(ctx context.Context, build model.Build) error {
	var retryAt *time.Time
	if !build.PublishRetryAt.IsZero() {
		retryAt = &build.PublishRetryAt
	}
	statement := `UPDATE builds SET spec_id = COALESCE(NULLIF(?, '')::uuid, spec_id), published_run_id = NULLIF(?, '')::uuid, publish_error = ?,
		publish_attempts = ?, publish_attempt_run_id = NULLIF(?, '')::uuid, publish_retry_at = ? WHERE pipeline_id = ?`
	execError := repo.database.WithContext(ctx).Exec(statement, build.SpecID, build.PublishedRunID, build.PublishError,
		build.PublishAttempts, build.PublishAttemptRunID, retryAt, build.ID).Error
	if execError != nil {
		return fmt.Errorf("反映の結果を記録できません: %w", execError)
	}
	return nil
}

// SetRebuild は、作り直しの記録を書く(版 0 は、無し)。
func (repo *BuildRepository) SetRebuild(ctx context.Context, build model.Build) error {
	statement := "UPDATE builds SET rebuild_version = ?, rebuild_commit = ?, pin_commit = ? WHERE pipeline_id = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, build.RebuildVersion, build.RebuildCommit, build.PinCommit, build.ID).Error; execError != nil {
		return fmt.Errorf("作り直しの記録を書けません: %w", execError)
	}
	return nil
}
