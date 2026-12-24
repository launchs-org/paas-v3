// Package controller は、ログの API の入口を持つ。
package controller

import (
	"context"
	"io"
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// LogUseCase は、controller が使う手順(service が満たす)。
type LogUseCase interface {
	WorkloadLogs(ctx context.Context, userID string, projectID string, workloadID string, query runtime.LogQuery) (runtime.LogPage, error)
	ProjectLogs(ctx context.Context, userID string, projectID string, query runtime.LogQuery) (runtime.LogPage, error)
	Follow(ctx context.Context, userID string, projectID string, workloadID string, query runtime.LogQuery) (io.ReadCloser, error)
}

// LogController は、ログの API の入口。
type LogController struct {
	// useCase は、手順。
	useCase LogUseCase
}

// NewLogController は、controller を作る。
func NewLogController(useCase LogUseCase) *LogController {
	return &LogController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *LogController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	base := "/api/v1/projects/{project_id}"
	mux.Handle("GET "+base+"/workloads/{workload_id}/logs", requireUser(httpx.Wrap(ctrl.workloadLogs)))
	mux.Handle("GET "+base+"/logs", requireUser(httpx.Wrap(ctrl.projectLogs)))
}

// queryOf は、問い合わせの値をログの条件にする。limit は数字だけを通す。
func queryOf(request *http.Request) (runtime.LogQuery, error) {
	values := request.URL.Query()
	query := runtime.LogQuery{Since: values.Get("since"), Until: values.Get("until"), Instance: values.Get("instance"),
		Stream: values.Get("stream"), Cursor: values.Get("cursor"), WorkloadID: values.Get("workload_id")}
	if limit := values.Get("limit"); limit != "" {
		number, parseError := strconv.Atoi(limit)
		if parseError != nil || number < 1 || number > 10000 {
			return runtime.LogQuery{}, apperror.InvalidRequest("limit は 1 〜 10000 の数字にしてください")
		}
		query.Limit = number
	}
	return query, nil
}

// workloadLogs は、ワークロードのログを返す。follow=true なら、流し続ける。
func (ctrl *LogController) workloadLogs(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	query, queryError := queryOf(request)
	if queryError != nil {
		return queryError
	}
	projectID, workloadID := request.PathValue("project_id"), request.PathValue("workload_id")
	if request.URL.Query().Get("follow") == "true" {
		return ctrl.follow(writer, request, query)
	}
	logPage, logsError := ctrl.useCase.WorkloadLogs(request.Context(), user.ID, projectID, workloadID, query)
	if logsError != nil {
		return logsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, logPage)
}

// projectLogs は、プロジェクト全体のログを返す。
func (ctrl *LogController) projectLogs(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	query, queryError := queryOf(request)
	if queryError != nil {
		return queryError
	}
	logPage, logsError := ctrl.useCase.ProjectLogs(request.Context(), user.ID, request.PathValue("project_id"), query)
	if logsError != nil {
		return logsError
	}
	return httpx.WriteJSON(writer, http.StatusOK, logPage)
}

// follow は、runtime のログの流れ(SSE)を、そのまま利用者に流す。切れたら、利用者が Last-Event-ID をつけてつなぎ直す。
func (ctrl *LogController) follow(writer http.ResponseWriter, request *http.Request, query runtime.LogQuery) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	query.LastEventID = request.Header.Get("Last-Event-ID")
	stream, followError := ctrl.useCase.Follow(request.Context(), user.ID, request.PathValue("project_id"), request.PathValue("workload_id"), query)
	if followError != nil {
		return followError
	}
	defer func() { _ = stream.Close() }() // 閉じる失敗は、流し終わった後なので、打つ手が無い
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("X-Accel-Buffering", "no")
	writer.WriteHeader(http.StatusOK)
	flusher := http.NewResponseController(writer)
	buffer := make([]byte, 4096)
	for {
		count, readError := stream.Read(buffer)
		if count > 0 {
			if _, writeError := writer.Write(buffer[:count]); writeError != nil {
				return nil
			}
			if flushError := flusher.Flush(); flushError != nil {
				return nil
			}
		}
		if readError != nil {
			return nil
		}
	}
}
