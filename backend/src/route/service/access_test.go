package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// pagedLogs は、total 件のアクセスログを、Cursor でページに分けて返す。
type pagedLogs struct {
	RouteAPI
	total int
}

func (logs pagedLogs) RouteAccessLogs(_ context.Context, _ string, query runtime.AccessLogQuery) ([]runtime.AccessLogEntry, string, error) {
	start, _ := strconv.Atoi(query.Cursor)
	end := min(start+query.Limit, logs.total)
	next := ""
	if end < logs.total {
		next = strconv.Itoa(end)
	}
	return make([]runtime.AccessLogEntry, end-start), next, nil
}

// 1 ページ(1000 件)を超える数は、続きをたどって集め、上限で止める。
func TestReadRoute_ページをたどる(test *testing.T) {
	cases := []struct {
		total, limit, want int
		more               bool
	}{
		{total: 2500, limit: 10000, want: 2500, more: false},
		{total: 2500, limit: 1500, want: 1500, more: true},
		{total: 0, limit: 100, want: 0, more: false},
	}
	for _, testCase := range cases {
		svc := &RouteService{runtime: pagedLogs{total: testCase.total}}
		entries, more, readError := svc.readRoute(context.Background(), "route", runtime.AccessLogQuery{}, testCase.limit)
		if readError != nil || len(entries) != testCase.want || more != testCase.more {
			test.Errorf("total=%d limit=%d: %d 件 more=%v %v", testCase.total, testCase.limit, len(entries), more, readError)
		}
	}
}
