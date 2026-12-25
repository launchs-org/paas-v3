package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/quota/model"
)

// AttachSpec は、ワークロードに spec を結び付ける。SpecID が空なら、空いている名前で spec と 1 版目を作る。
func (ledger *transactional) AttachSpec(ctx context.Context, link model.SpecLink) error {
	specID := link.SpecID
	if specID == "" {
		created, createError := ledger.createSpec(ctx, link)
		if createError != nil {
			return createError
		}
		specID = created
	}
	if execError := ledger.transaction.WithContext(ctx).Exec("UPDATE workloads SET spec_id = ? WHERE id = ?", specID, link.WorkloadID).Error; execError != nil {
		return fmt.Errorf("spec を結び付けられません: %w", execError)
	}
	statement := "UPDATE workload_specs SET template_version = ? WHERE workload_id = ? AND version = ?"
	if execError := ledger.transaction.WithContext(ctx).Exec(statement, link.SpecVersion, link.WorkloadID, link.RuntimeVersion).Error; execError != nil {
		return fmt.Errorf("spec の版を記録できません: %w", execError)
	}
	return nil
}

// StopFollowing は、ワークロードを、spec の新しい版に自動で入れ替えないようにする。
func (ledger *transactional) StopFollowing(ctx context.Context, workloadID string) error {
	if execError := ledger.transaction.WithContext(ctx).Exec("UPDATE workloads SET follow = false WHERE id = ?", workloadID).Error; execError != nil {
		return fmt.Errorf("自動の入れ替えを止められません: %w", execError)
	}
	return nil
}

// createSpec は、ワークロードの名前(使われていれば -2、-3 …を付けたもの)で、spec を作る。
func (ledger *transactional) createSpec(ctx context.Context, link model.SpecLink) (string, error) {
	name := link.Name
	for suffix := 2; ; suffix++ {
		var count int64
		countError := ledger.transaction.WithContext(ctx).Raw("SELECT count(*) FROM specs WHERE project_id = ? AND name = ?", link.ProjectID, name).Scan(&count).Error
		if countError != nil {
			return "", fmt.Errorf("spec の名前を確かめられません: %w", countError)
		}
		if count == 0 {
			break
		}
		name = link.Name + "-" + strconv.Itoa(suffix)
	}
	specID := ids.New()
	statement := "INSERT INTO specs (id, project_id, user_id, name, version, created_at, updated_at) VALUES (?, ?, ?, ?, 1, ?, ?)"
	if execError := ledger.transaction.WithContext(ctx).Exec(statement, specID, link.ProjectID, link.UserID, name, ledger.now, ledger.now).Error; execError != nil {
		return "", translate(execError, "spec を作れません")
	}
	version := "INSERT INTO spec_versions (spec_id, version, image, ciphertext, created_at) VALUES (?, 1, ?, ?, ?)"
	if execError := ledger.transaction.WithContext(ctx).Exec(version, specID, link.Image, link.Ciphertext, ledger.now).Error; execError != nil {
		return "", fmt.Errorf("spec の版を作れません: %w", execError)
	}
	return specID, nil
}
