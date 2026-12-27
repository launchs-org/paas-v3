// Package repository は、イメージの記録と、掃除の判断に使う DB の内容を読み書きする。
package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/registry/model"
)

// ImageRepository は、registry_images を扱い、イメージを指す DB の内容を読む。
type ImageRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewImageRepository は、リポジトリを作る。
func NewImageRepository(database *gorm.DB, clock func() time.Time) *ImageRepository {
	return &ImageRepository{database: database, clock: clock}
}

// RecordPushed は、成功したビルドの push の結果を、まだ記録していなければ足す。
// 同じ digest がもう一度 push されたら、時刻を新しくして、消した印を外す。
// output は利用者のコードが触れる領域を通るので、形が違うものは入れない。
func (repo *ImageRepository) RecordPushed(ctx context.Context, stepName string) error {
	statement := `INSERT INTO registry_images (repository, digest, pushed_at, size_bytes)
		SELECT p.project_id::text || '/' || p.id::text, split_part(s.output, ' ', 1), max(COALESCE(r.finished_at, r.updated_at)),
		max(COALESCE(NULLIF(btrim(split_part(s.output, ' ', 3), E' \\n\\r\\t'), ''), '0')::bigint)
		FROM builds b JOIN pipelines p ON p.id = b.pipeline_id
		JOIN pipeline_runs r ON r.pipeline_id = b.pipeline_id AND r.state = 'succeeded'
		JOIN pipeline_run_steps s ON s.run_id = r.id AND s.name = ?
		WHERE s.output ~ '^sha256:[0-9a-f]{64} [0-9a-f]{40}( [0-9]{1,15}){0,1}\s*$'
		GROUP BY 1, 2
		ON CONFLICT (repository, digest) DO UPDATE SET pushed_at = EXCLUDED.pushed_at, size_bytes = EXCLUDED.size_bytes, deleted_at = NULL
		WHERE EXCLUDED.pushed_at > registry_images.pushed_at`
	// GORM が ? を引数の場所とみなすので、正規表現には ? を使わない。
	if execError := repo.database.WithContext(ctx).Exec(statement, stepName).Error; execError != nil {
		return fmt.Errorf("push したイメージを記録できません: %w", execError)
	}
	return nil
}

// Alive は、まだ消していない記録を返す。
func (repo *ImageRepository) Alive(ctx context.Context) ([]model.Image, error) {
	var images []model.Image
	query := "SELECT repository, digest, pushed_at, size_bytes FROM registry_images WHERE deleted_at IS NULL"
	if findError := repo.database.WithContext(ctx).Raw(query).Scan(&images).Error; findError != nil {
		return nil, fmt.Errorf("イメージの記録を読めません: %w", findError)
	}
	return images, nil
}

// MarkDeleted は、zot から消した印を付ける。
func (repo *ImageRepository) MarkDeleted(ctx context.Context, image model.Image) error {
	statement := "UPDATE registry_images SET deleted_at = ? WHERE repository = ? AND digest = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, repo.clock(), image.Repository, image.Digest).Error; execError != nil {
		return fmt.Errorf("消した印を付けられません: %w", execError)
	}
	return nil
}

// strings は、1 列の問い合わせの結果を返す。
func (repo *ImageRepository) strings(ctx context.Context, query string) ([]string, error) {
	var values []string
	if findError := repo.database.WithContext(ctx).Raw(query).Scan(&values).Error; findError != nil {
		return nil, fmt.Errorf("掃除の判断に使う内容を読めません: %w", findError)
	}
	return values, nil
}

// SpecImages は、すべての spec の、最新の版のイメージを返す。古い版は、ワークロードが使っているか戻し先のときに runtime の側で守られる。
func (repo *ImageRepository) SpecImages(ctx context.Context) ([]string, error) {
	return repo.strings(ctx, "SELECT DISTINCT v.image FROM spec_versions v JOIN specs s ON s.id = v.spec_id AND s.version = v.version")
}

// VersionsOf は、プロジェクトのイメージを指している spec の版を、「名前 v番号」で古い順に返す。
func (repo *ImageRepository) VersionsOf(ctx context.Context, projectID string) ([]string, error) {
	var names []string
	query := `SELECT s.name || ' v' || v.version FROM specs s JOIN spec_versions v ON v.spec_id = s.id
		JOIN registry_images i ON i.deleted_at IS NULL AND position(i.digest in v.image) > 0 AND position(i.repository in v.image) > 0
		WHERE s.project_id = ? ORDER BY i.pushed_at LIMIT 5`
	if findError := repo.database.WithContext(ctx).Raw(query, projectID).Scan(&names).Error; findError != nil {
		return nil, fmt.Errorf("イメージを使っている版を読めません: %w", findError)
	}
	return names, nil
}

// PendingRequests は、runtime に作る前かもしれない実行の、送る内容(暗号化したまま)を返す。
func (repo *ImageRepository) PendingRequests(ctx context.Context) ([][]byte, error) {
	var requests [][]byte
	query := "SELECT request FROM pipeline_runs WHERE state IN ('queued', 'starting') AND request IS NOT NULL"
	rows, queryError := repo.database.WithContext(ctx).Raw(query).Rows()
	if queryError != nil {
		return nil, fmt.Errorf("実行の内容を読めません: %w", queryError)
	}
	defer func() { _ = rows.Close() }() // 読み終わった後の失敗は、打つ手が無い
	for rows.Next() {
		var request []byte
		if scanError := rows.Scan(&request); scanError != nil {
			return nil, fmt.Errorf("実行の内容を読めません: %w", scanError)
		}
		requests = append(requests, request)
	}
	if rowsError := rows.Err(); rowsError != nil {
		return nil, fmt.Errorf("実行の内容を読めません: %w", rowsError)
	}
	return requests, nil
}

// Repositories は、登録が残っているリポジトリと、ビルドが実行中のリポジトリを返す。
func (repo *ImageRepository) Repositories(ctx context.Context) (model.Repositories, error) {
	const selectName = "SELECT p.project_id::text || '/' || p.id::text FROM builds b JOIN pipelines p ON p.id = b.pipeline_id"
	registered, registeredError := repo.strings(ctx, selectName)
	if registeredError != nil {
		return model.Repositories{}, registeredError
	}
	busy, busyError := repo.strings(ctx, selectName+" WHERE EXISTS (SELECT 1 FROM pipeline_runs r WHERE r.pipeline_id = b.pipeline_id AND r.state IN ('queued', 'starting', 'running'))")
	if busyError != nil {
		return model.Repositories{}, busyError
	}
	repositories := model.Repositories{Registered: map[string]bool{}, Busy: map[string]bool{}}
	for _, name := range registered {
		repositories.Registered[name] = true
	}
	for _, name := range busy {
		repositories.Busy[name] = true
	}
	return repositories, nil
}

// ActiveTenants は、使っている最中のプロジェクトの Tenant の ID を返す。
func (repo *ImageRepository) ActiveTenants(ctx context.Context) ([]string, error) {
	return repo.strings(ctx, "SELECT tenant_id::text FROM projects WHERE status = 'active' AND tenant_id IS NOT NULL")
}
