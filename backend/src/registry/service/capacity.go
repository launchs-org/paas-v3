package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/registry/model"
)

// Usage は、プロジェクトのイメージの使用量。
type Usage struct {
	UsedBytes       int64 `json:"used_bytes"`
	LimitBytes      int64 `json:"limit_bytes"`
	ImageLimitBytes int64 `json:"image_limit_bytes"`
}

// Usage は、プロジェクトのイメージの合計を返す。層の共有は数えないので、実際のディスクより大きめになる。
func (svc *CleanupService) Usage(ctx context.Context, projectID string) (Usage, error) {
	// 定期の記録を待たずに、push の済んだ分を数える。
	if recordError := svc.Record(ctx); recordError != nil {
		return Usage{}, apperror.Internal(recordError)
	}
	images, aliveError := svc.parts.Store.Alive(ctx)
	if aliveError != nil {
		return Usage{}, apperror.Internal(aliveError)
	}
	usage := Usage{LimitBytes: svc.parts.Limits.Project, ImageLimitBytes: svc.parts.Limits.Image}
	for _, image := range images {
		if strings.HasPrefix(image.Repository, projectID+"/") {
			usage.UsedBytes += image.SizeBytes
		}
	}
	return usage, nil
}

// Reserve は、もう 1 つイメージが入る空きをプロジェクトに作る。使っていない古いものから消し、足りなければ断る。
func (svc *CleanupService) Reserve(ctx context.Context, projectID string) error {
	room := svc.parts.Limits.Project - svc.parts.Limits.Image
	usage, usageError := svc.Usage(ctx, projectID)
	if usageError != nil || usage.UsedBytes <= room {
		return usageError
	}
	if svc.parts.Registry != nil {
		choose := func(images []model.Image, refs *model.References, repositories model.Repositories) []model.Image {
			return svc.parts.Retention.Evict(images, refs, repositories, svc.clock(), model.Budget{Prefix: projectID + "/", Limit: room})
		}
		chosen, planError := svc.decide(ctx, svc.addRunning, choose)
		if planError == nil {
			_, planError = svc.remove(ctx, chosen, choose)
		}
		if planError != nil {
			slog.WarnContext(ctx, "空きを作るための掃除ができません", "project_id", projectID, "error", planError.Error())
		}
		if usage, usageError = svc.Usage(ctx, projectID); usageError != nil || usage.UsedBytes <= room {
			return usageError
		}
	}
	names, namesError := svc.parts.Store.VersionsOf(ctx, projectID)
	if namesError != nil {
		return apperror.Internal(namesError)
	}
	const mebibyte = 1 << 20
	return apperror.Conflict("image_quota_exceeded", fmt.Sprintf("イメージの容量が足りないので、ビルドできません(使用中 %d MB、上限 %d MB)。使っていないワークロードや spec を消してください。古いもの: %s",
		usage.UsedBytes/mebibyte, usage.LimitBytes/mebibyte, strings.Join(names, "、")))
}
