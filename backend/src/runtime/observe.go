package runtime

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Usage は、Workload の使用量のグラフ。
type Usage struct {
	// Since と Until は、点のある範囲。StepSeconds は、点の間隔。
	Since       time.Time `json:"since"`
	Until       time.Time `json:"until"`
	StepSeconds int       `json:"step_seconds"`
	// Resources は、Instance 1 つに割り当てた量。
	Resources UsageResources `json:"resources"`
	// Points は、古い順の点。値の無い間の点は入らない。
	Points []UsagePoint `json:"points"`
}

// UsageResources は、Instance 1 つに割り当てた量。
type UsageResources struct {
	// CPUMillis は、確保した量(上限ではない)。MemoryMiB は、上限(超えると落とされる)。
	CPUMillis int `json:"cpu_millis"`
	MemoryMiB int `json:"memory_mib"`
}

// UsagePoint は、グラフの 1 つの点。値は、動いていた Instance の合計。
type UsagePoint struct {
	// Time は、間隔の始まり。Instances は、動いていた数。
	Time      time.Time `json:"time"`
	Instances int       `json:"instances"`
	// CPUMillisAvg と CPUMillisMax は、CPU の平均と最大(1000 分の 1 コア)。
	CPUMillisAvg float64 `json:"cpu_millis_avg"`
	CPUMillisMax float64 `json:"cpu_millis_max"`
	// MemoryBytesAvg と MemoryBytesMax は、メモリの平均と最大(バイト)。
	MemoryBytesAvg int64 `json:"memory_bytes_avg"`
	MemoryBytesMax int64 `json:"memory_bytes_max"`
	// ReceivedBytes と SentBytes は、間の通信量(測れなければ nil)。
	ReceivedBytes *int64 `json:"received_bytes"`
	SentBytes     *int64 `json:"sent_bytes"`
}

// AccessLogQuery は、アクセスログの条件。空のものは、絞り込まない。
type AccessLogQuery struct {
	// Since は、これより後のもの。
	Since time.Time
	// Status は、404 のような番号か、4xx のような種類。Path は、パスの前方一致。
	Status string
	Path   string
	// Limit は、返す数の上限。Cursor は、前のページの続き。
	Limit  int
	Cursor string
}

// AccessLogEntry は、アクセスログ 1 件。
type AccessLogEntry struct {
	// Time は、呼びかけの届いた時刻。WorkloadID は、届けた先。
	Time       time.Time `json:"time"`
	WorkloadID string    `json:"workload_id"`
	// Method、Host、Path は、呼びかけの中身(? から後ろは入らない)。
	Method string `json:"method"`
	Host   string `json:"host"`
	Path   string `json:"path"`
	// Status は、応答の番号。DurationMS は、かかった時間。SentBytes は、返した量。
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
	SentBytes  int64   `json:"sent_bytes"`
	// ClientIP は、呼びかけた側の IP(残さない設定なら nil)。
	ClientIP *string `json:"client_ip"`
}

// WorkloadUsage は、Workload の、since から今までの使用量を返す。点の間隔は runtime に任せる。
func (client *Client) WorkloadUsage(ctx context.Context, workloadID string, since time.Time) (Usage, error) {
	var usage Usage
	params := url.Values{"since": {since.UTC().Format(time.RFC3339Nano)}}
	err := client.do(ctx, http.MethodGet, withQuery("/api/v1/workloads/"+workloadID+"/usage", params), nil, &usage)
	return usage, err
}

// RouteAccessLogs は、Route のアクセスログを、新しい順に 1 ページ返す。続きがあれば、次の Cursor も返す。
func (client *Client) RouteAccessLogs(ctx context.Context, routeID string, query AccessLogQuery) ([]AccessLogEntry, string, error) {
	var response struct {
		Items      []AccessLogEntry `json:"items"`
		NextCursor *string          `json:"next_cursor"`
	}
	params := url.Values{"since": {query.Since.UTC().Format(time.RFC3339Nano)}, "limit": {strconv.Itoa(query.Limit)}}
	if query.Status != "" {
		params.Set("status", query.Status)
	}
	if query.Path != "" {
		params.Set("path", query.Path)
	}
	if query.Cursor != "" {
		params.Set("cursor", query.Cursor)
	}
	err := client.do(ctx, http.MethodGet, withQuery("/api/v1/routes/"+routeID+"/access-logs", params), nil, &response)
	next := ""
	if response.NextCursor != nil {
		next = *response.NextCursor
	}
	return response.Items, next, err
}
