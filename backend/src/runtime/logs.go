package runtime

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// values は、ログの条件を、問い合わせの値にする。
func (query LogQuery) values() url.Values {
	params := url.Values{}
	set := func(key string, value string) {
		if value != "" {
			params.Set(key, value)
		}
	}
	set("since", query.Since)
	set("until", query.Until)
	set("instance", query.Instance)
	set("stream", query.Stream)
	set("cursor", query.Cursor)
	set("workload_id", query.WorkloadID)
	if query.Limit > 0 {
		params.Set("limit", strconv.Itoa(query.Limit))
	}
	return params
}

// WorkloadLogs は、Workload のログを 1 ページ返す。
func (client *Client) WorkloadLogs(ctx context.Context, workloadID string, query LogQuery) (LogPage, error) {
	var logPage LogPage
	err := client.do(ctx, http.MethodGet, withQuery("/api/v1/workloads/"+workloadID+"/logs", query.values()), nil, &logPage)
	return logPage, err
}

// TenantLogs は、Tenant のログを 1 ページ返す(消した Workload のものを含む)。
func (client *Client) TenantLogs(ctx context.Context, tenantID string, query LogQuery) (LogPage, error) {
	var logPage LogPage
	err := client.do(ctx, http.MethodGet, withQuery("/api/v1/tenants/"+tenantID+"/logs", query.values()), nil, &logPage)
	return logPage, err
}

// FollowLogs は、ログの追尾(Server-Sent Events)を開く。閉じるのは呼んだ側。lastEventID があれば、続きから受け取る。
func (client *Client) FollowLogs(ctx context.Context, workloadID string, query LogQuery) (io.ReadCloser, error) {
	params := query.values()
	params.Set("follow", "true")
	request, requestError := client.newRequest(ctx, http.MethodGet, withQuery("/api/v1/workloads/"+workloadID+"/logs", params), nil)
	if requestError != nil {
		return nil, requestError
	}
	request.Header.Set("Accept", "text/event-stream")
	if query.LastEventID != "" {
		request.Header.Set("Last-Event-ID", query.LastEventID)
	}
	// 追尾は長く続くので、全体の時間切れは付けない(context で止める)。
	streaming := &http.Client{Transport: client.http.Transport}
	response, sendError := streaming.Do(request)
	if sendError != nil {
		return nil, fmt.Errorf("runtime に問い合わせられません: %w", sendError)
	}
	if response.StatusCode >= http.StatusBadRequest {
		defer closeBody(response.Body)
		payload, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20)) // 読めなければ形の誤りとして扱う(空の本文から parseError が作る)
		return nil, parseError(response.StatusCode, payload)
	}
	return response.Body, nil
}
