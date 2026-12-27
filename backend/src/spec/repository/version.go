package repository

import (
	"context"
	"fmt"
	"time"
)

// 版ができたきっかけ。
const (
	SourceManual = "manual"
	SourceBuild  = "build"
)

// NewVersion は、足す版。From は、古い版を元に作ったときの元の番号(0 は無し)。
type NewVersion struct {
	Image      string
	Ciphertext []byte
	Source     string
	Commit     string
	From       int
}

// Version は、保存した版。
type Version struct {
	Version     int
	Image       string
	Ciphertext  []byte
	Source      string
	CommitSha   string
	FromVersion int
	CreatedAt   time.Time
	// ImageDeleted は、この版のイメージを掃除で消したか。SizeBytes は、圧縮後の大きさ(分からなければ 0)。
	ImageDeleted bool
	SizeBytes    int64
}

// selectVersions は、版を読む文。
const selectVersions = `SELECT version, image, ciphertext, source, commit_sha, COALESCE(from_version, 0) AS from_version, created_at,
	COALESCE(i.deleted_at IS NOT NULL, false) AS image_deleted, COALESCE(i.size_bytes, 0) AS size_bytes
	FROM spec_versions v LEFT JOIN registry_images i ON position(i.repository in v.image) > 0 AND position(i.digest in v.image) > 0 WHERE v.spec_id = ?`

// Versions は、spec の版を新しい順に、limit まで返す。
func (repo *SpecRepository) Versions(ctx context.Context, specID string, limit int) ([]Version, error) {
	var versions []Version
	if listError := repo.database.WithContext(ctx).Raw(selectVersions+" ORDER BY version DESC LIMIT ?", specID, limit).Scan(&versions).Error; listError != nil {
		return nil, fmt.Errorf("spec の版の一覧を読めません: %w", listError)
	}
	return versions, nil
}

// FindVersion は、spec の版を 1 つ返す。
func (repo *SpecRepository) FindVersion(ctx context.Context, specID string, version int) (Version, error) {
	var versions []Version
	if findError := repo.database.WithContext(ctx).Raw(selectVersions+" AND version = ?", specID, version).Scan(&versions).Error; findError != nil {
		return Version{}, fmt.Errorf("spec の版を読めません: %w", findError)
	}
	if len(versions) == 0 {
		return Version{}, ErrNotFound
	}
	return versions[0], nil
}

// AppliedVersion は、runtime の版が、spec の何版の内容かを返す(分からなければ 0)。
// ワークロードで直した版には番号が無いので、それより前の、いちばん近い番号を使う。
func (repo *SpecRepository) AppliedVersion(ctx context.Context, workloadID string, runtimeVersion int) (int, error) {
	applied := 0
	query := "SELECT COALESCE((SELECT template_version FROM workload_specs WHERE workload_id = ? AND version <= ? AND template_version IS NOT NULL ORDER BY version DESC LIMIT 1), 0)"
	if readError := repo.database.WithContext(ctx).Raw(query, workloadID, runtimeVersion).Scan(&applied).Error; readError != nil {
		return 0, fmt.Errorf("適用した版を読めません: %w", readError)
	}
	return applied, nil
}

// State は、ワークロードの自動の入れ替えの状態。
type State struct {
	WorkloadID     string
	ProjectID      string
	UserID         string
	SpecID         string
	Follow         bool
	RollingVersion int
	FailedVersion  int
}

// selectStates は、spec を使うワークロードの状態を読む文。
const selectStates = "SELECT w.id AS workload_id, w.project_id, w.user_id, w.spec_id, w.follow, w.rolling_version, w.failed_version FROM workloads w JOIN specs s ON s.id = w.spec_id"

// State は、ワークロード 1 つの状態を返す。
func (repo *SpecRepository) State(ctx context.Context, projectID string, workloadID string) (State, error) {
	var states []State
	if readError := repo.database.WithContext(ctx).Raw(selectStates+" WHERE w.project_id = ? AND w.id = ?", projectID, workloadID).Scan(&states).Error; readError != nil {
		return State{}, fmt.Errorf("ワークロードの状態を読めません: %w", readError)
	}
	if len(states) == 0 {
		return State{}, ErrNotFound
	}
	return states[0], nil
}

// Unsettled は、入れ替えの途中のものと、自動なのに最新の版になっていないものを返す。
func (repo *SpecRepository) Unsettled(ctx context.Context) ([]State, error) {
	var states []State
	query := selectStates + ` WHERE w.rolling_version > 0 OR (w.follow AND w.failed_version < s.version AND s.version >
		COALESCE((SELECT ws.template_version FROM workload_specs ws WHERE ws.workload_id = w.id AND ws.template_version IS NOT NULL ORDER BY ws.version DESC LIMIT 1), s.version))`
	if readError := repo.database.WithContext(ctx).Raw(query).Scan(&states).Error; readError != nil {
		return nil, fmt.Errorf("入れ替えの途中のものを読めません: %w", readError)
	}
	return states, nil
}

// SetState は、ワークロードの自動の入れ替えの状態を書く。
func (repo *SpecRepository) SetState(ctx context.Context, state State) error {
	statement := "UPDATE workloads SET follow = ?, rolling_version = ?, failed_version = ? WHERE id = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, state.Follow, state.RollingVersion, state.FailedVersion, state.WorkloadID).Error; execError != nil {
		return fmt.Errorf("ワークロードの状態を書けません: %w", execError)
	}
	return nil
}

// ReplaceImage は、版のイメージを入れ直す(「もう一度ビルド」だけが使う。他の中身は変えない)。
func (repo *SpecRepository) ReplaceImage(ctx context.Context, specID string, version int, next NewVersion) error {
	statement := "UPDATE spec_versions SET image = ?, ciphertext = ? WHERE spec_id = ? AND version = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, next.Image, next.Ciphertext, specID, version).Error; execError != nil {
		return fmt.Errorf("版のイメージを入れ直せません: %w", execError)
	}
	return nil
}

// MarkBuilt は、ビルドが作った版の、きっかけと commit を記録する。
func (repo *SpecRepository) MarkBuilt(ctx context.Context, specID string, version int, commit string) error {
	statement := "UPDATE spec_versions SET source = ?, commit_sha = ? WHERE spec_id = ? AND version = ?"
	if execError := repo.database.WithContext(ctx).Exec(statement, SourceBuild, commit, specID, version).Error; execError != nil {
		return fmt.Errorf("版の由来を記録できません: %w", execError)
	}
	return nil
}
