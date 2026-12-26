//go:build apitest

package apitest

import (
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// tenantPipelines は、Tenant の下のパイプラインの作成と一覧を処理する。
func (fake *fakeRuntime) tenantPipelines(writer http.ResponseWriter, request *http.Request, tenantID string) {
	if request.Method == http.MethodPost {
		fake.createPipeline(writer, request, tenantID)
		return
	}
	var items []runtime.Pipeline
	for _, pipeline := range fake.pipelines {
		if pipeline.TenantID == tenantID {
			items = append(items, *pipeline)
		}
	}
	list(writer, items)
}

// createPipeline は、パイプラインを作る。最初の step を実行中、残りを順番待ちにする。
func (fake *fakeRuntime) createPipeline(writer http.ResponseWriter, request *http.Request, tenantID string) {
	var body runtime.CreatePipelineRequest
	decode(request, &body)
	for _, pipeline := range fake.pipelines {
		if pipeline.TenantID == tenantID && pipeline.Name == body.Name {
			fail(writer, http.StatusConflict, "name_taken", "同じ名前があります")
			return
		}
	}
	pipeline := &runtime.Pipeline{ID: fake.nextID(), TenantID: tenantID, Name: body.Name, Status: "running", CreatedAt: time.Now()}
	for index, step := range body.Steps {
		status := "pending"
		if index == 0 {
			status = "running"
		}
		pipeline.Steps = append(pipeline.Steps, runtime.PipelineStep{Name: step.Name, WorkloadID: fake.nextID(), Status: status, Reasons: []runtime.Reason{}})
	}
	fake.pipelines[pipeline.ID] = pipeline
	fake.pipelineRequests = append(fake.pipelineRequests, body)
	reply(writer, http.StatusAccepted, pipeline)
}

// pipeline は、/api/v1/pipelines 以下を処理する。消したものは、すぐに無くなる。
func (fake *fakeRuntime) pipeline(writer http.ResponseWriter, request *http.Request, parts []string) {
	pipeline := fake.pipelines[parts[0]]
	switch {
	case pipeline == nil:
		fail(writer, http.StatusNotFound, "not_found", "ありません")
	case request.Method == http.MethodDelete:
		delete(fake.pipelines, parts[0])
		reply(writer, http.StatusAccepted, pipeline)
	default:
		reply(writer, http.StatusOK, pipeline)
	}
}

// livePipelines は、runtime に残っているパイプラインを返す。
func (fake *fakeRuntime) livePipelines() []runtime.Pipeline {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	var found []runtime.Pipeline
	for _, pipeline := range fake.pipelines {
		found = append(found, *pipeline)
	}
	return found
}

// finishStep は、実行中の step を終わらせる。成功なら次を実行中にし、失敗なら残りを実行しなかったにして、全体を終える。
func (fake *fakeRuntime) finishStep(pipelineID string, exitCode int, lines ...string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	pipeline := fake.pipelines[pipelineID]
	for index := range pipeline.Steps {
		step := &pipeline.Steps[index]
		if step.Status != "running" {
			continue
		}
		finished, output := time.Now(), "out-"+step.Name
		if fixed := fake.stepOutputs[step.Name]; fixed != "" {
			output = fixed
		}
		step.Status, step.ExitCode, step.FinishedAt, step.Output = "succeeded", &exitCode, &finished, &output
		for _, line := range lines {
			fake.logs[step.WorkloadID] = append(fake.logs[step.WorkloadID], runtime.LogEntry{Time: time.Now(), Stream: "stdout", Message: line, Instance: "pod"})
		}
		switch {
		case exitCode != 0:
			step.Status = "failed"
			for rest := index + 1; rest < len(pipeline.Steps); rest++ {
				pipeline.Steps[rest].Status = "skipped"
			}
			reason := "step_failed"
			pipeline.Status, pipeline.Reason, pipeline.FinishedAt = "failed", &reason, &finished
		case index+1 < len(pipeline.Steps):
			pipeline.Steps[index+1].Status = "running"
		default:
			pipeline.Status, pipeline.FinishedAt = "succeeded", &finished
		}
		return
	}
}
