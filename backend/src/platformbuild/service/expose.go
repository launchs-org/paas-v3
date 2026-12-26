package service

import (
	"context"
	"log/slog"
	"slices"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/platformbuild/model"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	specservice "github.com/launchs-org/paas-v3/src/spec/service"
)

// expose は、公開を頼まれた登録を、起動して公開する(spec を初めて作ったときに 1 回だけ)。
// 失敗してもやり直さない(同じものを二重に起動しないように)。理由を画面に出して、利用者が spec の画面から起動する。
func (svc *BuildService) expose(ctx context.Context, build *model.Build) {
	if !build.Publish {
		return
	}
	workload, launchError := svc.parts.Specs.Launch(ctx, build.UserID, build.ProjectID, build.SpecID, specservice.LaunchInput{Name: build.Name})
	if launchError != nil {
		slog.WarnContext(ctx, "ビルドしたものを起動できませんでした", "build_id", build.ID, "error", launchError.Error())
		build.PublishError = "spec はできましたが、起動できませんでした。spec の画面から起動してください" + detailOf(launchError)
		return
	}
	svc.open(ctx, build, workload.ID)
}

// resume は、前の回が途中で止まった公開を、今の状態を見て続ける。
// spec を使うワークロードがあれば起動はしない(二重に起動しないため)。公開 URL も、届いているものがあれば作らない。
func (svc *BuildService) resume(ctx context.Context, build *model.Build, spec specservice.View) error {
	if !build.Publish {
		return nil
	}
	if len(spec.Workloads) == 0 {
		svc.expose(ctx, build)
		return nil
	}
	index := slices.IndexFunc(spec.Workloads, func(workload specservice.WorkloadRef) bool { return workload.Name == build.Name })
	if index < 0 {
		build.PublishError = "この spec を使うワークロードがもうあるので、起動と公開はしませんでした。公開するには、公開 URL の画面から足してください"
		return nil
	}
	workloadID := spec.Workloads[index].ID
	routes, listError := svc.parts.Routes.List(ctx, build.UserID, build.ProjectID)
	if listError != nil {
		return listError
	}
	for _, route := range routes {
		if slices.ContainsFunc(route.Paths, func(path routeservice.PathView) bool { return path.WorkloadID == workloadID }) {
			if route.Alias == "" {
				svc.addAlias(ctx, build, route.Name)
			}
			return nil
		}
	}
	svc.open(ctx, build, workloadID)
	return nil
}

// open は、ワークロードに届く公開 URL を作り、頼まれていれば追加の名前を付ける。
// 追加の名前は別に付ける(名前が使えなくても、公開 URL は残り、理由も分けて伝えられる)。
func (svc *BuildService) open(ctx context.Context, build *model.Build, workloadID string) {
	target := routeservice.Target{Path: "/", WorkloadID: workloadID, Port: build.PublicPort()}
	route, routeError := svc.parts.Routes.Create(ctx, build.UserID, build.ProjectID, target)
	if routeError != nil {
		slog.WarnContext(ctx, "ビルドしたものを公開できませんでした", "build_id", build.ID, "error", routeError.Error())
		build.PublishError = "起動しましたが、公開できませんでした。公開 URL の画面から足してください" + detailOf(routeError)
		return
	}
	svc.addAlias(ctx, build, route.Name)
}

// addAlias は、公開 URL に、頼まれた追加の名前を付ける(頼まれていなければ、何もしない)。
func (svc *BuildService) addAlias(ctx context.Context, build *model.Build, routeName string) {
	if build.Alias == "" {
		return
	}
	if _, aliasError := svc.parts.Routes.SetAlias(ctx, build.UserID, build.ProjectID, routeName, build.Alias); aliasError != nil {
		slog.WarnContext(ctx, "ビルドしたものに追加の名前を付けられませんでした", "build_id", build.ID, "error", aliasError.Error())
		build.PublishError = "公開しましたが、追加の名前(" + build.Alias + ")は付けられませんでした。公開 URL の画面から付けてください" + detailOf(aliasError)
	}
}

// detailOf は、利用者に見せてよい失敗の理由を、かっこ書きにする(内部のエラーの文は使わない)。
func detailOf(err error) string {
	if apiError, ok := apperror.As(err); ok {
		return "(" + apiError.Message + ")"
	}
	return ""
}
