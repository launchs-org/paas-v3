//go:build apitest

// Package apitest は、偽の runtime と、使い捨ての PostgreSQL に対して、backend の API を通して確かめる。
package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// fakeRuntime は、runtime の API の、テストに必要なぶんを、メモリの上で動かす偽物。
// 作ったものは、すぐに ready と running になり、反映も済んだことにする。
type fakeRuntime struct {
	// mutex は、状態を守る。server は、待ち受け。
	mutex  sync.Mutex
	server *httptest.Server
	// 以下は、作ったものの状態。
	counter   int
	tenants   map[string]*runtime.Tenant
	workloads map[string]*runtime.Workload
	specs     map[string][]runtime.SpecInput
	volumes   map[string]*runtime.Volume
	routes    map[string]*runtime.Route
	// received は、Spec として受け取った JSON の控え(秘密の送り方を確かめる)。
	received []string
	// failures は、特定の問い合わせに、固定の状態を返させる(パス → 状態)。
	failures map[string]int
	// logs は、Workload ごとのログ(Workload を消しても残す。runtime が保存期間の間、ログを持つのと同じ)。
	logs map[string][]runtime.LogEntry
	// pipelines は、作ったパイプライン。pipelineRequests は、受け取った要求。
	pipelines map[string]*runtime.Pipeline
	// stepOutputs は、step の名前ごとに返す output(無ければ out-名前)。
	stepOutputs map[string]string
	// pullAuth は、最後に受け取った image_pull_auth。
	pullAuth         *runtime.ImagePullAuth
	pipelineRequests []runtime.CreatePipelineRequest
	// beforeCreatePipeline は、パイプラインを作る要求を受けた直後に呼ぶ(作っている最中の操作を試すため。ロックの外で呼ぶ)。
	beforeCreatePipeline func()
}

// newFakeRuntime は、偽の runtime を起動する。
func newFakeRuntime() *fakeRuntime {
	fake := &fakeRuntime{tenants: map[string]*runtime.Tenant{}, workloads: map[string]*runtime.Workload{}, specs: map[string][]runtime.SpecInput{},
		volumes: map[string]*runtime.Volume{}, routes: map[string]*runtime.Route{}, failures: map[string]int{}, logs: map[string][]runtime.LogEntry{}, pipelines: map[string]*runtime.Pipeline{}}
	fake.server = httptest.NewServer(http.HandlerFunc(fake.serve))
	return fake
}

// nextID は、新しい ID を返す(UUID の形)。
func (fake *fakeRuntime) nextID() string {
	fake.counter++
	return fmt.Sprintf("00000000-0000-7000-8000-%012d", fake.counter)
}

// reply は、JSON を返す。
func reply(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if value != nil {
		_ = json.NewEncoder(writer).Encode(value)
	}
}

// fail は、runtime のエラーの形を返す。
func fail(writer http.ResponseWriter, status int, code string, message string) {
	reply(writer, status, map[string]any{"error": map[string]any{"code": code, "message": message}})
}

// list は、一覧の形で返す。
func list[Item any](writer http.ResponseWriter, items []Item) {
	if items == nil {
		items = []Item{}
	}
	reply(writer, http.StatusOK, map[string]any{"items": items, "next_cursor": nil})
}

// serve は、要求を振り分ける。
func (fake *fakeRuntime) serve(writer http.ResponseWriter, request *http.Request) {
	fake.holdPipelineCreation(request)
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if status, forced := fake.failures[request.URL.Path]; forced {
		fail(writer, status, "forced", "テスト用の失敗")
		return
	}
	parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	switch {
	case request.URL.Path == "/healthz":
		reply(writer, http.StatusOK, map[string]string{"status": "ok"})
	case len(parts) >= 3 && parts[2] == "tenants":
		fake.tenant(writer, request, parts[3:])
	case len(parts) >= 3 && parts[2] == "workloads":
		fake.workload(writer, request, parts[3:])
	case len(parts) >= 3 && parts[2] == "volumes":
		fake.volume(writer, request, parts[3:])
	case len(parts) >= 3 && parts[2] == "pipelines":
		fake.pipeline(writer, request, parts[3:])
	case len(parts) >= 3 && parts[2] == "routes":
		fake.route(writer, request, parts[3:])
	default:
		fail(writer, http.StatusNotFound, "not_found", "ありません")
	}
}

// holdPipelineCreation は、パイプラインを作る要求のときだけ、テストの差し込みを呼ぶ。
func (fake *fakeRuntime) holdPipelineCreation(request *http.Request) {
	if request.Method != http.MethodPost || !strings.HasSuffix(request.URL.Path, "/pipelines") {
		return
	}
	fake.mutex.Lock()
	hook := fake.beforeCreatePipeline
	fake.mutex.Unlock()
	if hook != nil {
		hook()
	}
}

// logPage は、runtime のログの一覧の形で返す。since を省いたときと同じく、新しい方から limit 件を古い順に返し、next_cursor は古い方へ進む。
func logPage(writer http.ResponseWriter, request *http.Request, entries []runtime.LogEntry) {
	end := len(entries)
	if cursor, parseError := strconv.Atoi(request.URL.Query().Get("cursor")); parseError == nil {
		end = cursor
	}
	start := 0
	if limit, parseError := strconv.Atoi(request.URL.Query().Get("limit")); parseError == nil {
		start = max(0, end-limit)
	}
	var next any
	if start > 0 {
		next = strconv.Itoa(start)
	}
	reply(writer, http.StatusOK, map[string]any{"items": append([]runtime.LogEntry{}, entries[start:end]...), "next_cursor": next})
}

// decode は、本文を読む。
func decode(request *http.Request, destination any) {
	_ = json.NewDecoder(request.Body).Decode(destination)
}

// tenant は、/api/v1/tenants 以下を処理する。
func (fake *fakeRuntime) tenant(writer http.ResponseWriter, request *http.Request, parts []string) {
	switch {
	case len(parts) == 0 && request.Method == http.MethodPost:
		var body struct {
			Name  string        `json:"name"`
			Quota runtime.Quota `json:"quota"`
		}
		decode(request, &body)
		tenant := &runtime.Tenant{ID: fake.nextID(), Name: body.Name, Status: "ready", Quota: body.Quota, CreatedAt: time.Now()}
		fake.tenants[tenant.ID] = tenant
		reply(writer, http.StatusAccepted, tenant)
	case len(parts) == 0:
		items := make([]runtime.Tenant, 0, len(fake.tenants))
		for _, tenant := range fake.tenants {
			items = append(items, *tenant)
		}
		list(writer, items)
	case fake.tenants[parts[0]] == nil:
		fail(writer, http.StatusNotFound, "not_found", "ありません")
	case len(parts) == 1 && request.Method == http.MethodGet:
		reply(writer, http.StatusOK, fake.tenants[parts[0]])
	case len(parts) == 1 && request.Method == http.MethodPatch:
		reply(writer, http.StatusOK, fake.tenants[parts[0]])
	case len(parts) == 1 && request.Method == http.MethodDelete:
		delete(fake.tenants, parts[0])
		writer.WriteHeader(http.StatusAccepted)
	case len(parts) == 2:
		fake.tenantChildren(writer, request, parts[0], parts[1])
	default:
		fail(writer, http.StatusNotFound, "not_found", "ありません")
	}
}

// tenantChildren は、Tenant の下の workloads、volumes、routes、logs を処理する。
func (fake *fakeRuntime) tenantChildren(writer http.ResponseWriter, request *http.Request, tenantID string, kind string) {
	post := request.Method == http.MethodPost
	if kind == "pipelines" {
		fake.tenantPipelines(writer, request, tenantID)
		return
	}
	switch kind {
	case "workloads":
		if post {
			fake.createWorkload(writer, request, tenantID)
			return
		}
		var items []runtime.Workload
		for _, workload := range fake.workloads {
			if workload.TenantID == tenantID {
				items = append(items, *workload)
			}
		}
		list(writer, items)
	case "volumes":
		if post {
			var body runtime.CreateVolumeRequest
			decode(request, &body)
			volume := &runtime.Volume{ID: fake.nextID(), TenantID: tenantID, Name: body.Name, SizeGiB: body.SizeGiB, Shared: body.Shared, Status: "ready", MountedBy: []string{}, CreatedAt: time.Now()}
			fake.volumes[volume.ID] = volume
			reply(writer, http.StatusAccepted, volume)
			return
		}
		var items []runtime.Volume
		for _, volume := range fake.volumes {
			if volume.TenantID == tenantID {
				items = append(items, *volume)
			}
		}
		list(writer, items)
	case "routes":
		fake.tenantRoutes(writer, request, tenantID)
	case "usage":
		fakeUsage(writer)
	case "logs":
		logPage(writer, request, fake.logsOf(request.URL.Query().Get("workload_id")))
	default:
		list[runtime.LogEntry](writer, nil)
	}
}

// tenantRoutes は、Tenant の下の Route の作成と一覧を処理する。
func (fake *fakeRuntime) tenantRoutes(writer http.ResponseWriter, request *http.Request, tenantID string) {
	post := request.Method == http.MethodPost
	if post {
		fake.createRoute(writer, request, tenantID)
		return
	}
	var items []runtime.Route
	for _, route := range fake.routes {
		if route.TenantID == tenantID {
			items = append(items, *route)
		}
	}
	list(writer, items)
}

// fakeUsage は、Tenant の使用量の見本を返す。
func fakeUsage(writer http.ResponseWriter) {
	now := time.Now().UTC().Truncate(time.Second)
	reply(writer, http.StatusOK, runtime.Usage{Since: now.Add(-time.Hour), Until: now, StepSeconds: 30, Resources: runtime.UsageResources{CPUMillis: 250, MemoryMiB: 256},
		Points: []runtime.UsagePoint{{Time: now.Add(-time.Minute), Instances: 1, CPUMillisAvg: 1.5, CPUMillisMax: 2, MemoryBytesAvg: 1 << 20, MemoryBytesMax: 1 << 21}}})
}

// logsOf は、Workload のログを返す(消した Workload のものも含む)。
func (fake *fakeRuntime) logsOf(workloadID string) []runtime.LogEntry {
	return fake.logs[workloadID]
}

// createRoute は、Route を作る(host は、他の Tenant が使っていれば 409)。
func (fake *fakeRuntime) createRoute(writer http.ResponseWriter, request *http.Request, tenantID string) {
	var body runtime.CreateRouteRequest
	decode(request, &body)
	for _, route := range fake.routes {
		if route.Host == body.Host && route.TenantID != tenantID {
			fail(writer, http.StatusConflict, "host_taken", "host を他の Tenant が使っています")
			return
		}
		if route.Host == body.Host && route.Path == body.Path {
			fail(writer, http.StatusConflict, "route_conflict", "同じ host と path があります")
			return
		}
	}
	route := &runtime.Route{ID: fake.nextID(), TenantID: tenantID, Host: body.Host, Path: body.Path, WorkloadID: body.WorkloadID, Port: body.Port, Status: "ready", CreatedAt: time.Now()}
	fake.routes[route.ID] = route
	reply(writer, http.StatusAccepted, route)
}

// createWorkload は、Workload を作る。受け取った Spec は、JSON のまま控える。
func (fake *fakeRuntime) createWorkload(writer http.ResponseWriter, request *http.Request, tenantID string) {
	var body runtime.CreateWorkloadRequest
	decode(request, &body)
	// 認証情報は、本物の runtime と同じく、応答には返さない。
	if body.Spec.ImagePullAuth != nil {
		fake.pullAuth, body.Spec.ImagePullAuth = body.Spec.ImagePullAuth, nil
	}
	for _, workload := range fake.workloads {
		if workload.TenantID == tenantID && workload.Name == body.Name {
			fail(writer, http.StatusConflict, "name_taken", "同じ名前があります")
			return
		}
	}
	workload := &runtime.Workload{ID: fake.nextID(), TenantID: tenantID, Name: body.Name, Type: body.Type, Count: body.Count, SpecVersion: 1, Status: "running", CreatedAt: time.Now()}
	version := 1
	workload.ObservedSpecVersion = &version
	if body.Count != nil {
		workload.ReadyCount = *body.Count
	}
	fake.workloads[workload.ID] = workload
	fake.specs[workload.ID] = []runtime.SpecInput{body.Spec}
	encoded, _ := json.Marshal(body.Spec)
	fake.received = append(fake.received, string(encoded))
	reply(writer, http.StatusAccepted, workload)
}

// addWorkload は、版の並び(古い順)を持つ Workload を、API を通さずに足す。今の版は最後。
func (fake *fakeRuntime) addWorkload(tenantID string, specs []runtime.SpecInput) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	workload := &runtime.Workload{ID: fake.nextID(), TenantID: tenantID, Name: "extra", Type: "long_running", SpecVersion: len(specs), Status: "running", CreatedAt: time.Now()}
	fake.workloads[workload.ID] = workload
	fake.specs[workload.ID] = specs
}

// workload は、/api/v1/workloads 以下を処理する。
func (fake *fakeRuntime) workload(writer http.ResponseWriter, request *http.Request, parts []string) {
	workload := fake.workloads[parts[0]]
	if workload == nil {
		fail(writer, http.StatusNotFound, "not_found", "ありません")
		return
	}
	if len(parts) == 1 {
		switch request.Method {
		case http.MethodDelete:
			delete(fake.workloads, workload.ID)
			writer.WriteHeader(http.StatusAccepted)
		case http.MethodPatch:
			var body struct {
				Count int `json:"count"`
			}
			decode(request, &body)
			workload.Count = &body.Count
			reply(writer, http.StatusAccepted, workload)
		default:
			reply(writer, http.StatusOK, workload)
		}
		return
	}
	fake.workloadChildren(writer, request, workload, parts[1:])
}

// workloadChildren は、Workload の下の specs、rollback、instances などを処理する。
func (fake *fakeRuntime) workloadChildren(writer http.ResponseWriter, request *http.Request, workload *runtime.Workload, parts []string) {
	switch parts[0] {
	case "specs":
		fake.specRequests(writer, request, workload, parts[1:])
	case "rollback":
		var body struct {
			Version int `json:"version"`
		}
		decode(request, &body)
		if body.Version < 1 || body.Version > len(fake.specs[workload.ID]) {
			fail(writer, http.StatusNotFound, "not_found", "その版はありません")
			return
		}
		workload.SpecVersion = body.Version
		observed := body.Version
		workload.ObservedSpecVersion = &observed
		workload.Status = "running"
		reply(writer, http.StatusAccepted, workload)
	case "restart":
		reply(writer, http.StatusAccepted, workload)
	case "logs":
		logPage(writer, request, fake.logsOf(workload.ID))
	default:
		list[map[string]any](writer, nil)
	}
}

// specView は、Spec を、秘密の値を含めずに、返す形にする。
func specView(version int, spec runtime.SpecInput) runtime.Spec {
	view := runtime.Spec{Version: version, Image: spec.Image, Command: spec.Command, Args: spec.Args, Ports: spec.Ports, Resources: spec.Resources, HealthCheck: spec.HealthCheck, Mounts: spec.Mounts, CreatedAt: time.Now()}
	for _, env := range spec.Env {
		item := runtime.EnvVarView{Name: env.Name, Secret: env.Secret}
		if !env.Secret {
			value := env.Value
			item.Value = &value
		}
		view.Env = append(view.Env, item)
	}
	for _, file := range spec.Files {
		item := runtime.FileView{Path: file.Path, Secret: file.Secret}
		if !file.Secret {
			content := file.Content
			item.Content = &content
		}
		view.Files = append(view.Files, item)
	}
	return view
}

// specRequests は、Spec の作成、一覧、取得を処理する。
func (fake *fakeRuntime) specRequests(writer http.ResponseWriter, request *http.Request, workload *runtime.Workload, parts []string) {
	specs := fake.specs[workload.ID]
	switch {
	case request.Method == http.MethodPost:
		var spec runtime.SpecInput
		decode(request, &spec)
		// イメージに rejected を含む版は、受け付けない。
		if strings.Contains(spec.Image, "rejected") {
			fail(writer, http.StatusBadRequest, "invalid_request", "イメージの名前が正しくありません")
			return
		}
		fake.specs[workload.ID] = append(specs, spec)
		workload.SpecVersion = len(fake.specs[workload.ID])
		// イメージに broken を含む版は、起動に失敗したことにする(反映の済んだ版は、進めない)。
		if strings.Contains(spec.Image, "broken") {
			workload.Status = "degraded"
		} else {
			observed := workload.SpecVersion
			workload.ObservedSpecVersion = &observed
		}
		encoded, _ := json.Marshal(spec)
		fake.received = append(fake.received, string(encoded))
		reply(writer, http.StatusAccepted, workload)
	case len(parts) == 0:
		items := make([]runtime.Spec, 0, len(specs))
		for index := len(specs) - 1; index >= 0; index-- {
			items = append(items, specView(index+1, specs[index]))
		}
		list(writer, items)
	default:
		version, _ := strconv.Atoi(parts[0])
		if version < 1 || version > len(specs) {
			fail(writer, http.StatusNotFound, "not_found", "その版はありません")
			return
		}
		reply(writer, http.StatusOK, specView(version, specs[version-1]))
	}
}

// volume は、/api/v1/volumes 以下を処理する。
func (fake *fakeRuntime) volume(writer http.ResponseWriter, request *http.Request, parts []string) {
	volume := fake.volumes[parts[0]]
	if volume == nil {
		fail(writer, http.StatusNotFound, "not_found", "ありません")
		return
	}
	switch request.Method {
	case http.MethodDelete:
		delete(fake.volumes, volume.ID)
		writer.WriteHeader(http.StatusAccepted)
	case http.MethodPatch:
		var body struct {
			SizeGiB int `json:"size_gib"`
		}
		decode(request, &body)
		volume.SizeGiB = body.SizeGiB
		reply(writer, http.StatusAccepted, volume)
	default:
		reply(writer, http.StatusOK, volume)
	}
}

// route は、/api/v1/routes 以下を処理する。
func (fake *fakeRuntime) route(writer http.ResponseWriter, request *http.Request, parts []string) {
	route := fake.routes[parts[0]]
	if route == nil {
		fail(writer, http.StatusNotFound, "not_found", "ありません")
		return
	}
	if len(parts) == 2 && parts[1] == "access-logs" {
		fake.accessLogs(writer, request, route)
		return
	}
	switch request.Method {
	case http.MethodDelete:
		delete(fake.routes, route.ID)
		writer.WriteHeader(http.StatusAccepted)
	case http.MethodPatch:
		var body runtime.UpdateRouteRequest
		decode(request, &body)
		if body.WorkloadID != "" {
			route.WorkloadID = body.WorkloadID
		}
		if body.Port != "" {
			route.Port = body.Port
		}
		reply(writer, http.StatusOK, route)
	default:
		reply(writer, http.StatusOK, route)
	}
}

// accessLogs は、Route ごとに、1 秒おきの 3 件を新しい順に返す。path の長さだけ時刻をずらし、Route をまたいで順番が混ざるようにする。
func (fake *fakeRuntime) accessLogs(writer http.ResponseWriter, request *http.Request, route *runtime.Route) {
	limit, _ := strconv.Atoi(request.URL.Query().Get("limit"))
	start := time.Now().UTC().Truncate(time.Hour).Add(time.Duration(len(route.Path)) * time.Millisecond)
	entries := []runtime.AccessLogEntry{}
	for index := 0; index < min(limit, 3); index++ {
		entries = append(entries, runtime.AccessLogEntry{Time: start.Add(-time.Duration(index) * time.Second), WorkloadID: route.WorkloadID,
			Method: "GET", Host: route.Host, Path: route.Path, Status: 200, DurationMS: 1.5, SentBytes: 10})
	}
	var next *string
	if limit < 3 {
		cursor := "next"
		next = &cursor
	}
	reply(writer, http.StatusOK, map[string]any{"items": entries, "next_cursor": next})
}

// forget は、Workload を、runtime の側だけから消す(台帳との食い違いを作る)。
func (fake *fakeRuntime) forget(workloadID string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	delete(fake.workloads, workloadID)
}

// workloadCount は、runtime にある Workload の数。
func (fake *fakeRuntime) workloadCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.workloads)
}

// receivedSpecs は、受け取った Spec の JSON の控えを返す。
func (fake *fakeRuntime) receivedSpecs() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string(nil), fake.received...)
}

// jobs は、runtime にある job(1 回の実行)を、名前の順に返す。
func (fake *fakeRuntime) jobs() []runtime.Workload {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	var found []runtime.Workload
	for _, workload := range fake.workloads {
		if workload.Type == "job" {
			found = append(found, *workload)
		}
	}
	return found
}

// jobSpec は、job に送られた Spec を返す(最初の版)。
func (fake *fakeRuntime) jobSpec(workloadID string) runtime.SpecInput {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return fake.specs[workloadID][0]
}

// finishJob は、動いている job を、終了コードつきで終わらせる(0 なら succeeded、それ以外は failed)。
func (fake *fakeRuntime) finishJob(workloadID string, exitCode int, lines ...string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	workload := fake.workloads[workloadID]
	finished := time.Now()
	workload.ExitCode, workload.FinishedAt = &exitCode, &finished
	workload.Status = "succeeded"
	if exitCode != 0 {
		workload.Status = "failed"
	}
	for _, line := range lines {
		fake.logs[workloadID] = append(fake.logs[workloadID], runtime.LogEntry{Time: time.Now(), Stream: "stdout", Message: line, Instance: "pod"})
	}
}

// tenantOf は、プロジェクトの Tenant の ID を返す(Tenant は、プロジェクトの ID を名前にして作られる)。
func (fake *fakeRuntime) tenantOf(projectID string) string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	for _, tenant := range fake.tenants {
		if tenant.Name == projectID {
			return tenant.ID
		}
	}
	return ""
}

// force は、パスへの問い合わせに、固定の状態を返させる(0 で解く)。
func (fake *fakeRuntime) force(path string, status int) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if status == 0 {
		delete(fake.failures, path)
		return
	}
	fake.failures[path] = status
}

// routeCount は、runtime にある Route の数。
func (fake *fakeRuntime) routeCount() int {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return len(fake.routes)
}
