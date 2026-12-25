package repository

import (
	"context"
	"encoding/json"
	"fmt"
)

// Labels は、利用者が付けたラベルを返す。
func (repo *WorkloadRepository) Labels(ctx context.Context, workloadID string) ([]string, error) {
	var raw string
	if findError := repo.database.WithContext(ctx).Raw("SELECT labels::text FROM workloads WHERE id = ?", workloadID).Scan(&raw).Error; findError != nil {
		return nil, fmt.Errorf("ラベルを読めません: %w", findError)
	}
	labels := []string{}
	if raw == "" {
		return labels, nil
	}
	if unmarshalError := json.Unmarshal([]byte(raw), &labels); unmarshalError != nil {
		return nil, fmt.Errorf("ラベルを読めません: %w", unmarshalError)
	}
	return labels, nil
}

// SetLabels は、利用者のラベルを置き換える。
func (repo *WorkloadRepository) SetLabels(ctx context.Context, workloadID string, labels []string) error {
	raw, marshalError := json.Marshal(labels)
	if marshalError != nil {
		return fmt.Errorf("ラベルを JSON にできません: %w", marshalError)
	}
	if saveError := repo.database.WithContext(ctx).Exec("UPDATE workloads SET labels = ?::jsonb WHERE id = ?", string(raw), workloadID).Error; saveError != nil {
		return fmt.Errorf("ラベルを保存できません: %w", saveError)
	}
	return nil
}
