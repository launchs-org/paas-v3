package runtime

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// CreateWorkload は、Workload を作る(202。版 1 の Spec もできる)。
func (client *Client) CreateWorkload(ctx context.Context, tenantID string, request CreateWorkloadRequest) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodPost, "/api/v1/tenants/"+tenantID+"/workloads", nil, request, &workload)
	return workload, err
}

// ListWorkloads は、Tenant の中の Workload をすべて返す。
func (client *Client) ListWorkloads(ctx context.Context, tenantID string) ([]Workload, error) {
	return listAll[Workload](ctx, client, "/api/v1/tenants/"+tenantID+"/workloads", nil)
}

// GetWorkload は、Workload を取得する。
func (client *Client) GetWorkload(ctx context.Context, workloadID string) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID, nil, nil, &workload)
	return workload, err
}

// ScaleWorkload は、台数を変える。
func (client *Client) ScaleWorkload(ctx context.Context, workloadID string, count int) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodPatch, "/api/v1/workloads/"+workloadID, nil, map[string]int{"count": count}, &workload)
	return workload, err
}

// DeleteWorkload は、Workload を消すよう頼む(202)。
func (client *Client) DeleteWorkload(ctx context.Context, workloadID string) error {
	return client.do(ctx, http.MethodDelete, "/api/v1/workloads/"+workloadID, nil, nil, nil)
}

// RestartWorkload は、中身を変えずに入れ替える。
func (client *Client) RestartWorkload(ctx context.Context, workloadID string) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodPost, "/api/v1/workloads/"+workloadID+"/restart", nil, nil, &workload)
	return workload, err
}

// RollbackWorkload は、古い版に戻す。
func (client *Client) RollbackWorkload(ctx context.Context, workloadID string, version int) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodPost, "/api/v1/workloads/"+workloadID+"/rollback", nil, map[string]int{"version": version}, &workload)
	return workload, err
}

// CreateSpec は、新しい Spec を送る(デプロイ)。中身が今の版と同じなら、版は増えない。
func (client *Client) CreateSpec(ctx context.Context, workloadID string, spec SpecInput) (Workload, error) {
	var workload Workload
	err := client.do(ctx, http.MethodPost, "/api/v1/workloads/"+workloadID+"/specs", nil, spec, &workload)
	return workload, err
}

// ListSpecs は、Spec の版を新しい方から、すべて返す。
func (client *Client) ListSpecs(ctx context.Context, workloadID string) ([]Spec, error) {
	var all []Spec
	params := url.Values{"limit": {strconv.Itoa(20)}}
	for {
		var current page[Spec]
		if getError := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID+"/specs", params, nil, &current); getError != nil {
			return nil, getError
		}
		all = append(all, current.Items...)
		if current.NextCursor == nil || *current.NextCursor == "" {
			return all, nil
		}
		params.Set("cursor", *current.NextCursor)
	}
}

// GetSpec は、Spec の版を 1 つ取得する。
func (client *Client) GetSpec(ctx context.Context, workloadID string, version int) (Spec, error) {
	var spec Spec
	err := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID+"/specs/"+strconv.Itoa(version), nil, nil, &spec)
	return spec, err
}

// ListInstances は、動いている Instance を返す。
func (client *Client) ListInstances(ctx context.Context, workloadID string) ([]Instance, error) {
	var response struct {
		Items []Instance `json:"items"`
	}
	err := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID+"/instances", nil, nil, &response)
	return response.Items, err
}

// ListEvents は、状態の履歴を新しい方から返す(1 ページ分)。
func (client *Client) ListEvents(ctx context.Context, workloadID string, limit int) ([]WorkloadEvent, error) {
	var response page[WorkloadEvent]
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	err := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID+"/events", params, nil, &response)
	return response.Items, err
}

// ListInstanceExits は、終わった Instance の履歴を返す(1 ページ分)。
func (client *Client) ListInstanceExits(ctx context.Context, workloadID string, limit int) ([]InstanceExit, error) {
	var response page[InstanceExit]
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	err := client.do(ctx, http.MethodGet, "/api/v1/workloads/"+workloadID+"/instance-exits", params, nil, &response)
	return response.Items, err
}
