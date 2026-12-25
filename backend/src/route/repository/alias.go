package repository

import (
	"context"
	"fmt"
)

// Aliases は、プロジェクトの公開 URL の名前ごとの、追加の host を返す。
func (repo *HostRepository) Aliases(ctx context.Context, projectID string) (map[string]string, error) {
	var rows []struct {
		Name string
		Host string
	}
	if listError := repo.database.WithContext(ctx).Raw("SELECT name, host FROM route_aliases WHERE project_id = ?", projectID).Scan(&rows).Error; listError != nil {
		return nil, fmt.Errorf("追加の URL を読めません: %w", listError)
	}
	aliases := make(map[string]string, len(rows))
	for _, row := range rows {
		aliases[row.Name] = row.Host
	}
	return aliases, nil
}

// SaveAlias は、公開 URL の追加の host を記録する(1 つの公開 URL に 1 つ)。
func (repo *HostRepository) SaveAlias(ctx context.Context, projectID string, name string, host string) error {
	insert := "INSERT INTO route_aliases (project_id, name, host, created_at) VALUES (?, ?, ?, ?)"
	if execError := repo.database.WithContext(ctx).Exec(insert, projectID, name, host, repo.clock()).Error; execError != nil {
		return fmt.Errorf("追加の URL を記録できません: %w", execError)
	}
	return nil
}

// DeleteAlias は、追加の host の記録を消す。
func (repo *HostRepository) DeleteAlias(ctx context.Context, projectID string, name string) error {
	if execError := repo.database.WithContext(ctx).Exec("DELETE FROM route_aliases WHERE project_id = ? AND name = ?", projectID, name).Error; execError != nil {
		return fmt.Errorf("追加の URL の記録を消せません: %w", execError)
	}
	return nil
}
