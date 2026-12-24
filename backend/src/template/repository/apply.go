// Package repository は、テンプレートの適用の記録(template_applies)を扱う。
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/launchs-org/paas-v3/src/base/ids"
)

// ErrNotFound は、適用の記録が無いとき。
var ErrNotFound = errors.New("見つかりません")

// Step は、適用の手順 1 つ(ボリュームの作成、ワークロードの作成、ルートの作成)。
type Step struct {
	// Kind は、volume、workload、route。Name は、対象の名前(ルートは公開 URL の名前とパス)。
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Status は、pending、running、done、failed。
	Status string `json:"status"`
	// Error は、失敗の理由(失敗のときだけ)。
	Error string `json:"error,omitempty"`
	// ResourceID は、作ったものの ID(workload と volume)。
	ResourceID string `json:"resource_id,omitempty"`
}

// Apply は、適用の記録 1 件。
type Apply struct {
	// ID は、適用の ID。ProjectID は、プロジェクト。
	ID        string
	ProjectID string
	// TemplateID と TemplateVersion は、使ったテンプレートと版。Name は、公開 URL の名前。
	TemplateID      string
	TemplateVersion string
	Name            string
	// Status は、running、succeeded、failed。Steps は、手順ごとの状態。Error は、止まった理由。
	Status string
	Steps  []Step
	Error  string
	// ValuesCiphertext は、入力した値と自動で作った値(暗号化)。
	ValuesCiphertext []byte
	// CreatedAt は、始めた時刻。
	CreatedAt time.Time
}

// ApplyRepository は、template_applies テーブルを扱う。
type ApplyRepository struct {
	// database は、GORM の接続。
	database *gorm.DB
	// clock は、今の時刻。
	clock func() time.Time
}

// NewApplyRepository は、リポジトリを作る。
func NewApplyRepository(database *gorm.DB, clock func() time.Time) *ApplyRepository {
	return &ApplyRepository{database: database, clock: clock}
}

// applyRow は、template_applies テーブルの 1 行。
type applyRow struct {
	ID               string
	ProjectID        string
	TemplateID       string
	TemplateVersion  string
	Name             string
	Status           string
	Steps            []byte
	Error            string
	ValuesCiphertext []byte
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// TableName は、テーブルの名前。
func (applyRow) TableName() string { return "template_applies" }

// toApply は、行を Apply にする。
func (row applyRow) toApply() (Apply, error) {
	apply := Apply{ID: row.ID, ProjectID: row.ProjectID, TemplateID: row.TemplateID, TemplateVersion: row.TemplateVersion, Name: row.Name,
		Status: row.Status, Error: row.Error, ValuesCiphertext: row.ValuesCiphertext, CreatedAt: row.CreatedAt}
	if unmarshalError := json.Unmarshal(row.Steps, &apply.Steps); unmarshalError != nil {
		return Apply{}, fmt.Errorf("手順を読めません: %w", unmarshalError)
	}
	return apply, nil
}

// Create は、適用の記録を作る。
func (repo *ApplyRepository) Create(ctx context.Context, apply Apply) error {
	steps, marshalError := json.Marshal(apply.Steps)
	if marshalError != nil {
		return fmt.Errorf("手順を保存できません: %w", marshalError)
	}
	now := repo.clock()
	row := applyRow{ID: apply.ID, ProjectID: apply.ProjectID, TemplateID: apply.TemplateID, TemplateVersion: apply.TemplateVersion, Name: apply.Name,
		Status: apply.Status, Steps: steps, ValuesCiphertext: apply.ValuesCiphertext, CreatedAt: now, UpdatedAt: now}
	if createError := repo.database.WithContext(ctx).Create(&row).Error; createError != nil {
		return fmt.Errorf("適用の記録を作れません: %w", createError)
	}
	return nil
}

// Find は、プロジェクトの中の適用の記録を探す。他のプロジェクトのものは、無いのと同じ。
func (repo *ApplyRepository) Find(ctx context.Context, projectID string, applyID string) (Apply, error) {
	if !ids.Valid(applyID) {
		return Apply{}, ErrNotFound
	}
	var row applyRow
	findError := repo.database.WithContext(ctx).Where("id = ? AND project_id = ?", applyID, projectID).Take(&row).Error
	if errors.Is(findError, gorm.ErrRecordNotFound) {
		return Apply{}, ErrNotFound
	}
	if findError != nil {
		return Apply{}, fmt.Errorf("適用の記録を読めません: %w", findError)
	}
	return row.toApply()
}

// List は、プロジェクトの適用の記録を新しい順に返す。
func (repo *ApplyRepository) List(ctx context.Context, projectID string) ([]Apply, error) {
	var rows []applyRow
	if listError := repo.database.WithContext(ctx).Where("project_id = ?", projectID).Order("created_at DESC").Limit(50).Find(&rows).Error; listError != nil {
		return nil, fmt.Errorf("適用の記録を読めません: %w", listError)
	}
	applies := make([]Apply, 0, len(rows))
	for _, row := range rows {
		apply, convertError := row.toApply()
		if convertError != nil {
			return nil, convertError
		}
		applies = append(applies, apply)
	}
	return applies, nil
}

// Update は、状態、手順、止まった理由を更新する。
func (repo *ApplyRepository) Update(ctx context.Context, applyID string, status string, steps []Step, reason string) error {
	encoded, marshalError := json.Marshal(steps)
	if marshalError != nil {
		return fmt.Errorf("手順を保存できません: %w", marshalError)
	}
	updates := map[string]any{"status": status, "steps": encoded, "error": reason, "updated_at": repo.clock()}
	if updateError := repo.database.WithContext(ctx).Model(&applyRow{}).Where("id = ?", applyID).Updates(updates).Error; updateError != nil {
		return fmt.Errorf("適用の記録を更新できません: %w", updateError)
	}
	return nil
}

// FailStale は、動いているはずなのに、しばらく更新が無い記録(backend が止まった)を、中断として終わらせる。
// 手順ごとに更新時刻を進めるので、進行中のものは対象にならない(backend が 2 つ動いていても、相手の進行中を壊さない)。
// 条件つきの UPDATE なので、同時に呼んでも二重には終わらせない。終わらせた数を返す。
func (repo *ApplyRepository) FailStale(ctx context.Context, staleFor time.Duration) (int, error) {
	now := repo.clock()
	statement := `UPDATE template_applies SET status = 'failed',
		error = '準備の途中で、サーバーが止まりました。作れたものは残っています。残りは、手で足してください',
		steps = (SELECT coalesce(jsonb_agg(CASE WHEN step->>'status' IN ('pending','running') THEN jsonb_set(step, '{status}', '"failed"') || jsonb_build_object('error', '途中で止まりました') ELSE step END ORDER BY ordinality), '[]'::jsonb)
			FROM jsonb_array_elements(template_applies.steps) WITH ORDINALITY AS item(step, ordinality)),
		updated_at = ?
		WHERE status = 'running' AND updated_at < ?`
	result := repo.database.WithContext(ctx).Exec(statement, now, now.Add(-staleFor))
	if result.Error != nil {
		return 0, fmt.Errorf("途中の記録を終わらせられません: %w", result.Error)
	}
	return int(result.RowsAffected), nil
}
