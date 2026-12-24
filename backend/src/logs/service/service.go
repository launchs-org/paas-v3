// Package service は、ログの読み出しを組み立てる。ログは runtime が持ち、PaaS には写さない。
package service

import (
	"context"
	"errors"
	"io"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	workloadrepo "github.com/launchs-org/paas-v3/src/workload/repository"
)

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// LogAPI は、ログが使う runtime の API(runtime.Client が満たす)。
type LogAPI interface {
	WorkloadLogs(ctx context.Context, workloadID string, query runtime.LogQuery) (runtime.LogPage, error)
	TenantLogs(ctx context.Context, tenantID string, query runtime.LogQuery) (runtime.LogPage, error)
	FollowLogs(ctx context.Context, workloadID string, query runtime.LogQuery, lastEventID string) (io.ReadCloser, error)
}

// WorkloadStore は、ワークロードの台帳の読み出し(repository が満たす)。
type WorkloadStore interface {
	Find(ctx context.Context, projectID string, workloadID string) (workloadrepo.Entry, error)
}

// LogService は、ログの手順を持つ。
type LogService struct {
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// runtime は、runtime の API。
	runtime LogAPI
	// workloads は、持ち主の確認。
	workloads WorkloadStore
}

// NewLogService は、サービスを作る。
func NewLogService(projects ProjectGuard, api LogAPI, workloads WorkloadStore) *LogService {
	return &LogService{projects: projects, runtime: api, workloads: workloads}
}

// own は、ワークロードがプロジェクトのものかを確かめる。他のプロジェクトのものは 404。
func (svc *LogService) own(ctx context.Context, userID string, projectID string, workloadID string) (projectmodel.Project, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectmodel.Project{}, projectError
	}
	if _, findError := svc.workloads.Find(ctx, project.ID, workloadID); findError != nil {
		if errors.Is(findError, workloadrepo.ErrNotFound) {
			return projectmodel.Project{}, apperror.NotFound()
		}
		return projectmodel.Project{}, apperror.Internal(findError)
	}
	return project, nil
}

// WorkloadLogs は、ワークロードのログを 1 ページ返す。
func (svc *LogService) WorkloadLogs(ctx context.Context, userID string, projectID string, workloadID string, query runtime.LogQuery) (runtime.LogPage, error) {
	if _, ownError := svc.own(ctx, userID, projectID, workloadID); ownError != nil {
		return runtime.LogPage{}, ownError
	}
	logPage, logsError := svc.runtime.WorkloadLogs(ctx, workloadID, query)
	if logsError != nil {
		return runtime.LogPage{}, runtime.ToAppError(logsError)
	}
	if logPage.Items == nil {
		logPage.Items = []runtime.LogEntry{}
	}
	return logPage, nil
}

// ProjectLogs は、プロジェクト全体のログ(消したワークロードのものも含む)を 1 ページ返す。workload_id で絞れる(そのワークロードはこのプロジェクトのものか確かめる。消したものは台帳に無いので確かめない)。
func (svc *LogService) ProjectLogs(ctx context.Context, userID string, projectID string, query runtime.LogQuery) (runtime.LogPage, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return runtime.LogPage{}, projectError
	}
	logPage, logsError := svc.runtime.TenantLogs(ctx, project.TenantID, query)
	if logsError != nil {
		return runtime.LogPage{}, runtime.ToAppError(logsError)
	}
	if logPage.Items == nil {
		logPage.Items = []runtime.LogEntry{}
	}
	return logPage, nil
}

// Follow は、ログの追尾(Server-Sent Events)を開く。閉じるのは呼んだ側。
func (svc *LogService) Follow(ctx context.Context, userID string, projectID string, workloadID string, query runtime.LogQuery, lastEventID string) (io.ReadCloser, error) {
	if _, ownError := svc.own(ctx, userID, projectID, workloadID); ownError != nil {
		return nil, ownError
	}
	stream, followError := svc.runtime.FollowLogs(ctx, workloadID, query, lastEventID)
	if followError != nil {
		return nil, runtime.ToAppError(followError)
	}
	return stream, nil
}
