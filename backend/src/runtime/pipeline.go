package runtime

import (
	"context"
	"net/http"
	"time"
)

// Workspace は、step の間でファイルを渡すための、runtime が作って終わったら消すボリューム。
type Workspace struct {
	// SizeGiB は、容量(GiB)。
	SizeGiB int `json:"size_gib"`
	// Path は、全部の step がマウントする場所。
	Path string `json:"path"`
}

// PipelineStepInput は、パイプラインの step 1 つ(送る形)。
type PipelineStepInput struct {
	// Name は、step の名前。Spec は、動かす中身(job の Spec)。
	Name string    `json:"name"`
	Spec SpecInput `json:"spec"`
}

// CreatePipelineRequest は、パイプラインを作る要求。
type CreatePipelineRequest struct {
	// Name は、名前(Tenant の中で一意)。
	Name string `json:"name"`
	// TimeoutSeconds は、作成からの全体の制限時間。
	TimeoutSeconds int `json:"timeout_seconds,omitempty"`
	// Workspace は、作業用の領域(使わなければ nil)。
	Workspace *Workspace `json:"workspace,omitempty"`
	// Steps は、実行の順の step。
	Steps []PipelineStepInput `json:"steps"`
}

// PipelineStep は、runtime が返す step の様子。
type PipelineStep struct {
	// Name は、step の名前。WorkloadID は、step の Workload の ID。
	Name       string `json:"name"`
	WorkloadID string `json:"workload_id"`
	// Status は、pending、running、succeeded、failed、skipped、deleting。
	Status string `json:"status"`
	// Reasons は、理由。
	Reasons []Reason `json:"reasons"`
	// ExitCode と Output と FinishedAt は、結果。
	ExitCode   *int       `json:"exit_code"`
	Output     *string    `json:"output"`
	FinishedAt *time.Time `json:"finished_at"`
}

// Pipeline は、runtime のパイプライン(渡した step の 1 回の実行)。
type Pipeline struct {
	// ID と TenantID と Name は、ID と名前。
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	// Status は、running、succeeded、failed、deleting。Reason は、failed の理由(step_failed、timeout)。
	Status string  `json:"status"`
	Reason *string `json:"reason"`
	// Steps は、実行の順の step。
	Steps []PipelineStep `json:"steps"`
	// CreatedAt と FinishedAt は、時刻。
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// CreatePipeline は、パイプラインを作る(202)。
func (client *Client) CreatePipeline(ctx context.Context, tenantID string, request CreatePipelineRequest) (Pipeline, error) {
	var pipeline Pipeline
	err := client.do(ctx, http.MethodPost, "/api/v1/tenants/"+tenantID+"/pipelines", request, &pipeline)
	return pipeline, err
}

// ListPipelines は、Tenant の中のパイプラインをすべて返す。
func (client *Client) ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error) {
	return listAll[Pipeline](ctx, client, "/api/v1/tenants/"+tenantID+"/pipelines", nil)
}

// GetPipeline は、パイプラインを取得する。
func (client *Client) GetPipeline(ctx context.Context, pipelineID string) (Pipeline, error) {
	var pipeline Pipeline
	err := client.do(ctx, http.MethodGet, "/api/v1/pipelines/"+pipelineID, nil, &pipeline)
	return pipeline, err
}

// DeletePipeline は、パイプラインを消すよう頼む(実行中なら中止する。202)。
func (client *Client) DeletePipeline(ctx context.Context, pipelineID string) error {
	return client.do(ctx, http.MethodDelete, "/api/v1/pipelines/"+pipelineID, nil, nil)
}
