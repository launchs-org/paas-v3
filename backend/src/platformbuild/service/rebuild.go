package service

import (
	"context"
	"log/slog"
	"slices"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/platformbuild/model"
	registryservice "github.com/launchs-org/paas-v3/src/registry/service"
	specservice "github.com/launchs-org/paas-v3/src/spec/service"
)

// UsageReader は、プロジェクトのイメージの使用量(registry の service が満たす)。
type UsageReader interface {
	Usage(ctx context.Context, projectID string) (registryservice.Usage, error)
}

// Usage は、プロジェクトのイメージの使用量を返す。レジストリが無ければ 0。
func (svc *BuildService) Usage(ctx context.Context, userID string, projectID string) (registryservice.Usage, error) {
	project, projectError := svc.parts.Projects.Require(ctx, userID, projectID)
	if projectError != nil || svc.parts.Usage == nil {
		return registryservice.Usage{}, projectError
	}
	return svc.parts.Usage.Usage(ctx, project.ID)
}

// RebuildTarget は、作り直す spec の版。
type RebuildTarget struct {
	SpecID  string
	Version int
}

// Rebuild は、消えたイメージを、同じ commit からもう一度ビルドする。できたイメージは、その版に入れ直す(版は増やさない)。
func (svc *BuildService) Rebuild(ctx context.Context, userID string, projectID string, target RebuildTarget) error {
	project, projectError := svc.parts.Projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	build, buildError := svc.buildOf(ctx, project.ID, target.SpecID)
	if buildError != nil {
		return buildError
	}
	versions, versionsError := svc.parts.Specs.Versions(ctx, userID, project.ID, target.SpecID)
	if versionsError != nil {
		return versionsError
	}
	index := slices.IndexFunc(versions, func(view specservice.VersionView) bool { return view.Version == target.Version })
	if index < 0 || versions[index].Commit == "" {
		return apperror.Conflict("cannot_rebuild", "この版は、元の commit が分からないので、もう一度ビルドできません")
	}
	previous := build
	build.RebuildVersion, build.RebuildCommit, build.PinCommit = target.Version, versions[index].Commit, versions[index].Commit
	if saveError := svc.parts.Store.SetRebuild(ctx, build); saveError != nil {
		return apperror.Internal(saveError)
	}
	_, startError := svc.parts.Pipelines.Start(ctx, userID, project.ID, build.ID)
	// 取る commit の指定は、この実行だけのもの。始められなければ、記録を元に戻す。
	build.PinCommit = ""
	if startError != nil {
		build = previous
	}
	if saveError := svc.parts.Store.SetRebuild(ctx, build); saveError != nil {
		slog.WarnContext(ctx, "作り直しの記録を書けませんでした", "build_id", build.ID, "error", saveError.Error())
	}
	return startError
}

// buildOf は、spec を作った登録を返す。
func (svc *BuildService) buildOf(ctx context.Context, projectID string, specID string) (model.Build, error) {
	builds, listError := svc.parts.Store.List(ctx, projectID)
	if listError != nil {
		return model.Build{}, apperror.Internal(listError)
	}
	index := slices.IndexFunc(builds, func(build model.Build) bool { return build.SpecID == specID })
	if index < 0 {
		return model.Build{}, apperror.Conflict("cannot_rebuild", "この spec は、リポジトリからのビルドで作ったものではありません")
	}
	return builds[index], nil
}

// finishRebuild は、作り直しの結果を、その版に入れ直す。作り直しの実行でなければ false。
func (svc *BuildService) finishRebuild(ctx context.Context, build model.Build, image string, commit string) (bool, error) {
	if build.RebuildVersion == 0 {
		return false, nil
	}
	rebuilt := build.RebuildCommit == commit
	if rebuilt {
		target := specservice.Replacement{ProjectID: build.ProjectID, SpecID: build.SpecID, Version: build.RebuildVersion, Image: image}
		if replaceError := svc.parts.Specs.ReplaceImage(ctx, target); replaceError != nil {
			return true, replaceError
		}
	}
	build.RebuildVersion, build.RebuildCommit = 0, ""
	return rebuilt, svc.parts.Store.SetRebuild(ctx, build)
}
