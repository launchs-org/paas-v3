package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/job/model"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// ログを読むときの決まり。
const (
	// logPageSize は、runtime から 1 回に読む行数。
	logPageSize = 500
	// logScanLimit は、1 回の実行で読む行数の上限(出力が多すぎる job で、メモリを使い切らないため)。
	logScanLimit = 20000
)

// LogsView は、実行のログの応答の形。
type LogsView struct {
	// Items は、古い順のログ。
	Items []model.LogLine `json:"items"`
	// Truncated は、上限で古い方を削ったか。
	Truncated bool `json:"truncated"`
	// Source は、saved(PaaS に写したもの)か live(runtime から読んだもの)。
	Source string `json:"source"`
}

// readLogs は、runtime から実行のログを読み、新しい方を上限の中で残す。job を消した後でも、runtime はログを保存期間の間持っているので、読める。
// since を省くと、runtime は新しいページから返し、next_cursor は古い方へ進む(ページの中は古い順)ので、後で読んだページほど前に置く。
func (svc *JobService) readLogs(ctx context.Context, project projectmodel.Project, run model.Run) ([]model.LogLine, bool, error) {
	var lines []model.LogLine
	cursor := ""
	fromTenant := false
	for len(lines) < logScanLimit {
		query := runtime.LogQuery{Limit: logPageSize, Cursor: cursor}
		var page runtime.LogPage
		var pageError error
		if fromTenant {
			query.WorkloadID = run.RuntimeWorkloadID
			page, pageError = svc.runtime.TenantLogs(ctx, project.TenantID, query)
		} else {
			page, pageError = svc.runtime.WorkloadLogs(ctx, run.RuntimeWorkloadID, query)
		}
		if runtime.IsStatus(pageError, 404) && !fromTenant {
			// job を消した後は、Tenant のログから、その ID で絞って読む。
			fromTenant, cursor, lines = true, "", nil
			continue
		}
		if pageError != nil {
			return nil, false, pageError
		}
		older := make([]model.LogLine, 0, len(page.Items)+len(lines))
		for _, entry := range page.Items {
			older = append(older, model.LogLine{Time: entry.Time.UTC(), Stream: entry.Stream, Message: entry.Message})
		}
		lines = append(older, lines...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			kept, truncated := model.KeepTail(lines, model.MaxLogLines, model.MaxLogBytes)
			return kept, truncated, nil
		}
		cursor = *page.NextCursor
	}
	kept, _ := model.KeepTail(lines, model.MaxLogLines, model.MaxLogBytes)
	return kept, true, nil
}

// saveLogs は、runtime のログを、上限を付けて PaaS に写す(runtime はログを保存期間 — 既定 7 日 — で消すが、実行の記録は新しい 20 回分を残すため)。
func (svc *JobService) saveLogs(ctx context.Context, project projectmodel.Project, run model.Run) error {
	lines, truncated, readError := svc.readLogs(ctx, project, run)
	if readError != nil {
		return readError
	}
	encoded, encodeError := json.Marshal(lines)
	if encodeError != nil {
		return fmt.Errorf("ログを JSON にできません: %w", encodeError)
	}
	return svc.store.SaveLogs(ctx, run.ID, string(encoded), truncated)
}

// Logs は、実行のログを返す。写し終えていれば PaaS に写したもの、まだなら runtime から読んだもの。動いていなかった回(飛ばした、動かし始める前)は空。
func (svc *JobService) Logs(ctx context.Context, userID string, projectID string, jobID string, runID string) (LogsView, error) {
	project, run, findError := svc.findRun(ctx, userID, projectID, jobID, runID)
	if findError != nil {
		return LogsView{}, findError
	}
	run = svc.refresh(ctx, run)
	if run.LogsSaved {
		return svc.savedLogs(ctx, run)
	}
	if run.RuntimeWorkloadID == "" {
		return LogsView{Items: []model.LogLine{}, Source: "live"}, nil
	}
	lines, truncated, readError := svc.readLogs(ctx, project, run)
	if readError != nil {
		return LogsView{}, runtime.ToAppError(readError)
	}
	if lines == nil {
		lines = []model.LogLine{}
	}
	return LogsView{Items: lines, Truncated: truncated, Source: "live"}, nil
}

// savedLogs は、PaaS に写したログを返す。
func (svc *JobService) savedLogs(ctx context.Context, run model.Run) (LogsView, error) {
	stored, readError := svc.store.Logs(ctx, run.ID)
	if readError != nil {
		return LogsView{}, convert(readError)
	}
	var lines []model.LogLine
	if decodeError := json.Unmarshal([]byte(stored), &lines); decodeError != nil {
		return LogsView{}, apperror.Internal(decodeError)
	}
	if lines == nil {
		lines = []model.LogLine{}
	}
	return LogsView{Items: lines, Truncated: run.LogsTruncated, Source: "saved"}, nil
}
