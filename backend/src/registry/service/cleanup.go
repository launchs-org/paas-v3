// Package service は、古いイメージの掃除の手順を組み立てる。
// 消してはいけないものを消すと動いているものが取れなくなるので、判断に必要な情報が 1 つでも取れなければ、何も消さない。
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// recordInterval は、push したイメージを記録する間隔(実行の記録が消える前に、写すため)。
const recordInterval = time.Minute

// Store は、記録と、DB の中の参照(repository が満たす)。
type Store interface {
	RecordPushed(ctx context.Context, stepName string) error
	Alive(ctx context.Context) ([]model.Image, error)
	MarkDeleted(ctx context.Context, image model.Image) error
	SpecImages(ctx context.Context) ([]string, error)
	PendingRequests(ctx context.Context) ([][]byte, error)
	Repositories(ctx context.Context) (model.Repositories, error)
	ActiveTenants(ctx context.Context) ([]string, error)
}

// Runtime は、runtime の読み取り(runtime のクライアントが満たす)。
type Runtime interface {
	ListTenants(ctx context.Context) ([]runtime.Tenant, error)
	ListWorkloads(ctx context.Context, tenantID string) ([]runtime.Workload, error)
	ListSpecs(ctx context.Context, workloadID string) ([]runtime.Spec, error)
}

// Deleter は、レジストリの削除(zot のクライアントが満たす)。
type Deleter interface {
	Delete(ctx context.Context, repository string, digest string) error
}

// Opener は、暗号化した内容を開く。
type Opener interface {
	Open(sealed []byte) ([]byte, error)
}

// Parts は、使う部品と設定。
type Parts struct {
	Store   Store
	Runtime Runtime
	// Registry は、消す先。nil なら、記録だけする。
	Registry Deleter
	Box      Opener
	// Retention は、残す決まり。Interval は、掃除の間隔。PushStep は、digest を出す step の名前。
	Retention model.Retention
	Interval  time.Duration
	PushStep  string
}

// CleanupService は、イメージの記録と掃除を持つ。
type CleanupService struct {
	parts Parts
	clock func() time.Time
}

// NewCleanupService は、サービスを作る。
func NewCleanupService(parts Parts, clock func() time.Time) *CleanupService {
	return &CleanupService{parts: parts, clock: clock}
}

// Record は、push したイメージを記録する。
func (svc *CleanupService) Record(ctx context.Context) error {
	return svc.parts.Store.RecordPushed(ctx, svc.parts.PushStep)
}

// Run は、記録と掃除を、それぞれの間隔で動かす。ctx が終わるまで戻らない。
// 掃除は、起動してすぐには動かさない(起動の直後は、周りがそろっていないことがある)。
func (svc *CleanupService) Run(ctx context.Context) {
	record := time.NewTicker(min(recordInterval, svc.parts.Interval))
	defer record.Stop()
	clean := time.NewTicker(svc.parts.Interval)
	defer clean.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-record.C:
			if recordError := svc.Record(ctx); recordError != nil {
				slog.WarnContext(ctx, "push したイメージを記録できませんでした", "error", recordError.Error())
			}
		case <-clean.C:
			deleted, cleanError := svc.Clean(ctx)
			if cleanError != nil {
				slog.WarnContext(ctx, "イメージを掃除できませんでした", "deleted", deleted, "error", cleanError.Error())
			} else if deleted > 0 {
				slog.InfoContext(ctx, "使われていないイメージを消しました", "deleted", deleted)
			}
		}
	}
}

// Clean は、使われていないイメージをレジストリから消して、消した数を返す。
func (svc *CleanupService) Clean(ctx context.Context) (int, error) {
	if svc.parts.Registry == nil {
		return 0, nil
	}
	expired, planError := svc.expired(ctx)
	if planError != nil {
		return 0, fmt.Errorf("使われているものを調べられないので、何も消しません: %w", planError)
	}
	deleted := 0
	var failures []error
	for _, image := range expired {
		if deleteError := svc.parts.Registry.Delete(ctx, image.Repository, image.Digest); deleteError != nil {
			failures = append(failures, fmt.Errorf("%s@%s: %w", image.Repository, image.Digest, deleteError))
			continue
		}
		deleted++
		if markError := svc.parts.Store.MarkDeleted(ctx, image); markError != nil {
			failures = append(failures, markError)
		}
	}
	return deleted, errors.Join(failures...)
}

// expired は、消してよいイメージを決める。
// 読む順番に意味がある: 始まる前の実行の内容は runtime に作った後で DB から消えるので、DB を先に、runtime を後に読む。
func (svc *CleanupService) expired(ctx context.Context) ([]model.Image, error) {
	if recordError := svc.Record(ctx); recordError != nil {
		return nil, recordError
	}
	images, aliveError := svc.parts.Store.Alive(ctx)
	if aliveError != nil || len(images) == 0 {
		return nil, aliveError
	}
	repositories, repositoriesError := svc.parts.Store.Repositories(ctx)
	if repositoriesError != nil {
		return nil, repositoriesError
	}
	refs := model.NewReferences()
	if pendingError := svc.addPending(ctx, refs); pendingError != nil {
		return nil, pendingError
	}
	specImages, specError := svc.parts.Store.SpecImages(ctx)
	if specError != nil {
		return nil, specError
	}
	refs.Add(specImages...)
	if runtimeError := svc.addRunning(ctx, refs); runtimeError != nil {
		return nil, runtimeError
	}
	return svc.parts.Retention.Expired(images, refs, repositories, svc.clock()), nil
}

// addPending は、runtime に作る前の実行が指すイメージを足す。開けないものがあれば、指すものが分からないのでエラー。
func (svc *CleanupService) addPending(ctx context.Context, refs *model.References) error {
	requests, listError := svc.parts.Store.PendingRequests(ctx)
	if listError != nil {
		return listError
	}
	for _, sealed := range requests {
		plain, openError := svc.parts.Box.Open(sealed)
		if openError != nil {
			return fmt.Errorf("実行の内容を開けません: %w", openError)
		}
		var request runtime.CreatePipelineRequest
		if unmarshalError := json.Unmarshal(plain, &request); unmarshalError != nil {
			return errors.New("実行の内容を読めません") // JSON のエラーの文は、秘密の値を含みうるので出さない
		}
		for _, step := range request.Steps {
			refs.Add(step.Spec.Image)
		}
	}
	return nil
}

// addRunning は、runtime のすべての Workload の、残っているすべての版(今の版と巻き戻し先)が指すイメージを足す。
func (svc *CleanupService) addRunning(ctx context.Context, refs *model.References) error {
	active, activeError := svc.parts.Store.ActiveTenants(ctx)
	if activeError != nil {
		return activeError
	}
	tenants, tenantsError := svc.parts.Runtime.ListTenants(ctx)
	if tenantsError != nil {
		return tenantsError
	}
	known := map[string]bool{}
	for _, tenant := range tenants {
		known[tenant.ID] = true
	}
	for _, tenantID := range active {
		if !known[tenantID] {
			return fmt.Errorf("使っているプロジェクトの Tenant が runtime にありません(接続先を確かめてください): %s", tenantID)
		}
	}
	for _, tenant := range tenants {
		workloads, listError := svc.parts.Runtime.ListWorkloads(ctx, tenant.ID)
		if listError != nil {
			return listError
		}
		for _, workload := range workloads {
			specs, specsError := svc.parts.Runtime.ListSpecs(ctx, workload.ID)
			// 一覧の後に消えたものは、もう何も指さない。
			if runtime.IsStatus(specsError, 404) {
				continue
			}
			if specsError != nil {
				return specsError
			}
			for _, spec := range specs {
				refs.Add(spec.Image, spec.ImageDigest)
			}
		}
	}
	return nil
}
