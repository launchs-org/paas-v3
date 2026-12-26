package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	jobmodel "github.com/launchs-org/paas-v3/src/job/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// ログを読むときの決まり。
const (
	// logPageSize は、runtime から 1 回に読む行数。
	logPageSize = 500
	// logScanLimit は、1 回で読む行数の上限(出力が多すぎる step で、メモリを使い切らないため)。
	logScanLimit = 20000
)

// LogsView は、step のログの応答の形。
type LogsView struct {
	// Items は、古い順のログ。
	Items []jobmodel.LogLine `json:"items"`
	// Truncated は、上限で古い方を削ったか。
	Truncated bool `json:"truncated"`
}

// StepRef は、実行の step を指すもの(引数の数を抑えるためにまとめる)。
type StepRef struct {
	// PipelineID と RunID は、定義と実行。Step は、0 から数えた順番。
	PipelineID string
	RunID      string
	Step       int
}

// Logs は、実行の step 1 つのログを返す。runtime の Tenant のログを step の Workload の ID で絞って読むので、消した後も、保存期間の間は読める。
func (svc *PipelineService) Logs(ctx context.Context, userID string, projectID string, ref StepRef) (LogsView, error) {
	project, run, findError := svc.findRun(ctx, userID, projectID, ref.PipelineID, ref.RunID)
	if findError != nil {
		return LogsView{}, findError
	}
	run = svc.refresh(ctx, run)
	if ref.Step < 0 || ref.Step >= len(run.Steps) {
		return LogsView{}, apperror.NotFound()
	}
	workloadID := run.Steps[ref.Step].RuntimeWorkloadID
	lines := []jobmodel.LogLine{}
	if workloadID == "" {
		return LogsView{Items: lines}, nil
	}
	// since を省くと、runtime は新しいページから返し、next_cursor は古い方へ進む(ページの中は古い順)。後で読んだページほど、前に置く。
	cursor, more := "", false
	for {
		page, pageError := svc.runtime.TenantLogs(ctx, project.TenantID, runtime.LogQuery{WorkloadID: workloadID, Limit: logPageSize, Cursor: cursor})
		if pageError != nil {
			return LogsView{}, runtime.ToAppError(pageError)
		}
		older := make([]jobmodel.LogLine, 0, len(page.Items)+len(lines))
		for _, entry := range page.Items {
			older = append(older, jobmodel.LogLine{Time: entry.Time.UTC(), Stream: entry.Stream, Message: entry.Message})
		}
		lines = append(older, lines...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		if len(lines) >= logScanLimit {
			more = true
			break
		}
		cursor = *page.NextCursor
	}
	kept, truncated := jobmodel.KeepTail(lines, jobmodel.MaxLogLines, jobmodel.MaxLogBytes)
	if kept == nil {
		kept = []jobmodel.LogLine{}
	}
	return LogsView{Items: kept, Truncated: truncated || more}, nil
}
