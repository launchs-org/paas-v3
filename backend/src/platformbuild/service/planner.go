// Package service は、基盤でのビルドの手順(実行の組み立て、登録、結果の spec への反映)を組み立てる。
package service

import (
	"context"
	"encoding/json"
	"time"

	pipelinemodel "github.com/launchs-org/paas-v3/src/pipeline/model"
	pipelineservice "github.com/launchs-org/paas-v3/src/pipeline/service"
	"github.com/launchs-org/paas-v3/src/platformbuild/builder"
	"github.com/launchs-org/paas-v3/src/platformbuild/model"
	registrymodel "github.com/launchs-org/paas-v3/src/registry/model"
	"github.com/launchs-org/paas-v3/src/runtime"
)

// ビルドの決まり。
const (
	// workspaceGiB は、ソースと出力を渡す作業用の領域の大きさ。
	workspaceGiB = 2
	// tokenMargin は、push の token の期限を、制限時間より長くする分。
	tokenMargin = 10 * time.Minute
	// lightCPUMillis と lightMemoryMB は、fetch と push の大きさ。
	lightCPUMillis = 250
	lightMemoryMB  = 256
	// dockerConfigDir は、push の job で認証のファイルを置く場所。
	dockerConfigDir = "/docker"
)

// Settings は、ビルドの step の設定。
type Settings struct {
	// FetchImage、BuildImage、PushImage は、step のイメージ。
	FetchImage string
	BuildImage string
	PushImage  string
	// CPUMillis と MemoryMB は、build の大きさ。TimeoutSeconds は、全体の制限時間。Insecure は、push を HTTP で行うか。
	CPUMillis      int
	MemoryMB       int
	TimeoutSeconds int
	Insecure       bool
}

// Planner は、ビルドの実行の内容を組み立てる(pipeline の service が使う)。
type Planner struct {
	// store は、登録。registry は、token と名前。settings は、step の設定。
	store    BuildStore
	registry *registrymodel.Registry
	settings Settings
}

// NewPlanner は、組み立ての部品を作る。registry が nil なら、ビルドは使えない。
func NewPlanner(store BuildStore, registry *registrymodel.Registry, settings Settings) *Planner {
	return &Planner{store: store, registry: registry, settings: settings}
}

// Plan は、fetch、build、push の 3 つの step を作る。秘密(push の token)は、利用者のコードが動かない push の step にだけ渡す。
func (planner *Planner) Plan(ctx context.Context, pipeline pipelinemodel.Pipeline) (pipelineservice.Plan, error) {
	if planner.registry == nil {
		return pipelineservice.Plan{}, unavailable()
	}
	build, findError := planner.store.Find(ctx, pipeline.ID)
	if findError != nil {
		return pipelineservice.Plan{}, convert(findError)
	}
	repository := registrymodel.Repository(build.ProjectID, build.ID)
	lifetime := time.Duration(planner.settings.TimeoutSeconds)*time.Second + tokenMargin
	token, tokenError := planner.registry.Token("build-"+build.ID, []registrymodel.Access{{Type: "repository", Name: repository,
		Actions: []string{registrymodel.ActionPull, registrymodel.ActionPush}}}, lifetime)
	if tokenError != nil {
		return pipelineservice.Plan{}, tokenError
	}
	dockerConfig, marshalError := json.Marshal(map[string]any{"auths": map[string]any{planner.registry.PushHost: map[string]string{"registrytoken": token}}})
	if marshalError != nil {
		return pipelineservice.Plan{}, marshalError
	}
	craneFlags := ""
	if planner.settings.Insecure {
		craneFlags = "--insecure"
	}
	fetch := planner.step(planner.settings.FetchImage, []string{"sh", "-c", builder.Fetch}, lightCPUMillis, lightMemoryMB)
	fetch.Env = []runtime.EnvVarInput{{Name: "REPOSITORY_URL", Value: build.CloneURL()}, {Name: "BRANCH", Value: build.Branch}}
	compile := planner.step(planner.settings.BuildImage, []string{"sh", "-c", builder.Build}, planner.settings.CPUMillis, planner.settings.MemoryMB)
	compile.Profile = "rootless_build"
	compile.Env = []runtime.EnvVarInput{{Name: "DOCKERFILE", Value: build.Dockerfile}, {Name: "BUILD_CONTEXT", Value: build.Context},
		{Name: "BUILDKITD_FLAGS", Value: "--oci-worker-no-process-sandbox"}}
	push := planner.step(planner.settings.PushImage, []string{"/busybox/sh", "-c", builder.Push}, lightCPUMillis, lightMemoryMB)
	push.Env = []runtime.EnvVarInput{{Name: "IMAGE", Value: planner.registry.PushHost + "/" + repository}, {Name: "CRANE_FLAGS", Value: craneFlags},
		{Name: "DOCKER_CONFIG", Value: dockerConfigDir}}
	push.Files = []runtime.FileInput{{Path: dockerConfigDir + "/config.json", Content: string(dockerConfig), Secret: true}}

	source := build.Repository + "@" + build.Branch
	return pipelineservice.Plan{
		Request: runtime.CreatePipelineRequest{TimeoutSeconds: planner.settings.TimeoutSeconds, Workspace: &runtime.Workspace{SizeGiB: workspaceGiB, Path: "/workspace"},
			Steps: []runtime.PipelineStepInput{{Name: model.StepFetch, Spec: fetch}, {Name: model.StepBuild, Spec: compile}, {Name: model.StepPush, Spec: push}}},
		Steps: []pipelinemodel.RunStep{
			{Name: model.StepFetch, SpecName: "組み込み", Command: "取得 " + source, State: pipelinemodel.StepPending},
			{Name: model.StepBuild, SpecName: "組み込み", Command: "ビルド " + build.Dockerfile, State: pipelinemodel.StepPending},
			{Name: model.StepPush, SpecName: "組み込み", Command: "レジストリに保存", State: pipelinemodel.StepPending},
		},
		CPUMillis: max(planner.settings.CPUMillis, lightCPUMillis), MemoryMB: max(planner.settings.MemoryMB, lightMemoryMB), WorkspaceMB: workspaceGiB * 1024,
	}, nil
}

// step は、ビルドの step に共通の Spec を作る(やり直さない)。
func (planner *Planner) step(image string, command []string, cpuMillis int, memoryMB int) runtime.SpecInput {
	retries, timeout := 0, planner.settings.TimeoutSeconds
	return runtime.SpecInput{Image: image, Command: command, Resources: &runtime.Resources{CPUMillis: cpuMillis, MemoryMiB: memoryMB}, Retries: &retries, TimeoutSeconds: &timeout}
}
