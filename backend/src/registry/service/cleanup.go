// Package service は、古いイメージの掃除の手順を組み立てる。
// 消してはいけないものを消すと動いているものが取れなくなるので、判断に必要な情報が 1 つでも取れなければ、何も消さない。
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// recordInterval は、push したイメージを記録する間隔(実行の記録が消える前に、写すため)。
const recordInterval = time.Minute

// firstCleanDelay は、起動から 1 回目の掃除までの時間。起動の直後は周りがそろっていないことがあるので少し待つが、
// 掃除の間隔までは待たない(再起動が続くと、一度も動かなくなるため)。
const firstCleanDelay = 3 * time.Minute

// Store は、記録と、DB の中の参照(repository が満たす)。
type Store interface {
	RecordPushed(ctx context.Context, stepName string) error
	Alive(ctx context.Context) ([]model.Image, error)
	MarkDeleted(ctx context.Context, image model.Image) error
	SpecImages(ctx context.Context) ([]string, error)
	PendingRequests(ctx context.Context) ([][]byte, error)
	Repositories(ctx context.Context) (model.Repositories, error)
	ActiveTenants(ctx context.Context) ([]string, error)
	VersionsOf(ctx context.Context, projectID string) ([]string, error)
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
	// Limits は、大きさの上限。
	Limits Limits
}

// Limits は、イメージの大きさの上限(圧縮後)。
type Limits struct {
	// Image は 1 つ、Project はプロジェクトの合計。
	Image   int64
	Project int64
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
// 掃除の 1 回目は起動の firstCleanDelay 後(間隔の方が短ければ間隔の後)で、その後は間隔ごと。
func (svc *CleanupService) Run(ctx context.Context) {
	record := time.NewTicker(min(recordInterval, svc.parts.Interval))
	defer record.Stop()
	clean := time.NewTimer(min(firstCleanDelay, svc.parts.Interval))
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
			clean.Reset(svc.parts.Interval)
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
	return svc.remove(ctx, expired, svc.retained)
}

// selector は、記録と参照から、消すイメージを選ぶ。
type selector func([]model.Image, *model.References, model.Repositories) []model.Image

// retained は、決まりの期限を過ぎたものを選ぶ。
func (svc *CleanupService) retained(images []model.Image, refs *model.References, repositories model.Repositories) []model.Image {
	return svc.parts.Retention.Expired(images, refs, repositories, svc.clock())
}

// remove は、選んだイメージを、消す直前に確かめ直しながら消す。
func (svc *CleanupService) remove(ctx context.Context, expired []model.Image, choose selector) (int, error) {
	deleted := 0
	var failures []error
	for _, image := range expired {
		// 一覧を作った後に、参照や同じ digest の push が始まりうるので、消す直前に確かめ直す。
		still, confirmError := svc.confirm(ctx, image, choose)
		if confirmError != nil {
			failures = append(failures, fmt.Errorf("消す直前の確認ができないので、残りは消しません: %w", confirmError))
			break
		}
		if !still {
			continue
		}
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
	return svc.decide(ctx, svc.addRunning, svc.retained)
}

// confirm は、image を今も消してよいかを返す。
// まず全部を読み直し、runtime を読んでいる間に変わりうる DB の内容(push の時刻、ビルドの実行中、spec、始まる前の実行)を、
// 最後にもう一度読む。どれかで外れるか、push の時刻が変わっていれば、消さない。
func (svc *CleanupService) confirm(ctx context.Context, image model.Image, choose selector) (bool, error) {
	same := func(other model.Image) bool {
		return other.Repository == image.Repository && other.Digest == image.Digest && other.PushedAt.Equal(image.PushedAt)
	}
	full, fullError := svc.decide(ctx, svc.addRunning, choose)
	if fullError != nil || !slices.ContainsFunc(full, same) {
		return false, fullError
	}
	latest, latestError := svc.decide(ctx, nil, choose)
	if latestError != nil {
		return false, latestError
	}
	return slices.ContainsFunc(latest, same), nil
}

// decide は、記録して読み直した内容から、消してよいイメージを決める。running は runtime の参照を足す(nil なら DB だけを読む)。
func (svc *CleanupService) decide(ctx context.Context, running func(context.Context, *model.References) error, choose selector) ([]model.Image, error) {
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
	if running != nil {
		if runtimeError := running(ctx, refs); runtimeError != nil {
			return nil, runtimeError
		}
	}
	return choose(images, refs, repositories), nil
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
