package repository

import (
	"context"
	"encoding/json"
	"fmt"
)

// OriginRecord は、ワークロード 1 つが、どこから作られたかの記録(GitHub の結び付けか、テンプレートの適用)。
type OriginRecord struct {
	// WorkloadID は、対象のワークロード。
	WorkloadID string
	// Repository は、GitHub から作ったときの「所有者/名前」(そうでなければ空)。
	Repository string
	// TemplateID は、テンプレートから作ったときのテンプレート。ApplyName は、そのときの公開名(2 回目以降の名前の前置きになる)。
	TemplateID string
	ApplyName  string
	// WorkloadName は、テンプレートの適用が作ったときの、ワークロードの名前(前置きを含む)。
	WorkloadName string
}

// OriginsOf は、プロジェクトの中のワークロードの元の記録を、ワークロードの ID ごとに返す。
// 結び付けと適用の記録から読むので、ワークロードの名前やイメージから推測しない。記録が無いものは、返さない(イメージから作ったもの)。
func (repo *WorkloadRepository) OriginsOf(ctx context.Context, projectID string) (map[string]OriginRecord, error) {
	records := map[string]OriginRecord{}
	var links []struct {
		WorkloadID string
		Repository string
	}
	linkError := repo.database.WithContext(ctx).Raw("SELECT workload_id::text AS workload_id, repository FROM github_links WHERE project_id = ? AND workload_id IS NOT NULL", projectID).Scan(&links).Error
	if linkError != nil {
		return nil, fmt.Errorf("GitHub の結び付けを読めません: %w", linkError)
	}
	for _, link := range links {
		records[link.WorkloadID] = OriginRecord{WorkloadID: link.WorkloadID, Repository: link.Repository}
	}
	var applies []struct {
		TemplateID string
		Name       string
		Steps      []byte
	}
	applyError := repo.database.WithContext(ctx).Raw("SELECT template_id, name, steps FROM template_applies WHERE project_id = ? ORDER BY created_at", projectID).Scan(&applies).Error
	if applyError != nil {
		return nil, fmt.Errorf("テンプレートの適用の記録を読めません: %w", applyError)
	}
	for _, apply := range applies {
		var steps []struct {
			Kind       string `json:"kind"`
			Name       string `json:"name"`
			ResourceID string `json:"resource_id"`
		}
		if json.Unmarshal(apply.Steps, &steps) != nil {
			continue
		}
		for _, step := range steps {
			if step.Kind == "workload" && step.ResourceID != "" {
				records[step.ResourceID] = OriginRecord{WorkloadID: step.ResourceID, TemplateID: apply.TemplateID, ApplyName: apply.Name, WorkloadName: step.Name}
			}
		}
	}
	return records, nil
}
