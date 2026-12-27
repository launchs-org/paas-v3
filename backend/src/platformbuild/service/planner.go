// Package service は、基盤でのビルドの手順(実行の組み立て、登録、結果の spec への反映)を組み立てる。
package service

import (
	"context"
	"encoding/json"
	"strconv"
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
	// planMemoryMB は、Railpack の計画を作る job のメモリ(言語の道具の版を調べる道具を取って動かす)。
	planMemoryMB = 512
	// railpackEphemeralMiB は、Railpack でビルドする job の一時的なディスク。言語の道具と土台のイメージを展開するので、
	// 小さい Node のアプリでも 2.6 GiB 使う(runtime の既定は 1 GiB)。
	railpackEphemeralMiB = 6144
	// dockerConfigDir は、push の job で認証のファイルを置く場所。
	dockerConfigDir = "/docker"
)

// Settings は、ビルドの step の設定。
type Settings struct {
	// FetchImage、BuildImage、PushImage は、step のイメージ。
	FetchImage string
	BuildImage string
	PushImage  string
	// RailpackFrontend は、Railpack の計画を読む BuildKit の frontend のイメージ(計画を作る CLI と同じ版)。
	RailpackFrontend string
	// CPUMillis と MemoryMB は、build の大きさ。TimeoutSeconds は、全体の制限時間。Insecure は、push を HTTP で行うか。
	CPUMillis      int
	MemoryMB       int
	TimeoutSeconds int
	Insecure       bool
	// MaxImageBytes は、1 つのイメージの上限(圧縮後)。Capacity は、プロジェクトの空きの確認(nil なら確かめない)。
	MaxImageBytes int64
	Capacity      Capacity
}

// Planner は、ビルドの実行の内容を組み立てる(pipeline の service が使う)。
type Planner struct {
	// store は、登録。registry は、token と名前。settings は、step の設定。
	store    BuildStore
	registry *registrymodel.Registry
	settings Settings
}

// Capacity は、ビルドを始める前の、イメージの置き場所の空きの確認(registry の service が満たす)。
type Capacity interface {
	Reserve(ctx context.Context, projectID string) error
}

// NewPlanner は、組み立ての部品を作る。registry が nil なら、ビルドは使えない。
func NewPlanner(store BuildStore, registry *registrymodel.Registry, settings Settings) *Planner {
	return &Planner{store: store, registry: registry, settings: settings}
}

// Plan は、fetch、build、push の step を作る(Railpack のときは、fetch の後に計画を作る step が入る)。秘密(push の token)は、利用者のコードが動かない push の step にだけ渡す。
func (planner *Planner) Plan(ctx context.Context, pipeline pipelinemodel.Pipeline) (pipelineservice.Plan, error) {
	if planner.registry == nil {
		return pipelineservice.Plan{}, unavailable()
	}
	build, findError := planner.store.Find(ctx, pipeline.ID)
	if findError != nil {
		return pipelineservice.Plan{}, convert(findError)
	}
	if planner.settings.Capacity != nil {
		if reserveError := planner.settings.Capacity.Reserve(ctx, build.ProjectID); reserveError != nil {
			return pipelineservice.Plan{}, reserveError
		}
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
	fetch.Env = []runtime.EnvVarInput{{Name: "REPOSITORY_URL", Value: build.CloneURL()}, {Name: "BRANCH", Value: build.Branch}, {Name: "COMMIT", Value: build.PinCommit}}
	compile, middle, label := planner.compile(build)
	push := planner.step(planner.settings.PushImage, []string{"/busybox/sh", "-c", builder.Push}, lightCPUMillis, lightMemoryMB)
	push.Env = []runtime.EnvVarInput{{Name: "IMAGE", Value: planner.registry.PushHost + "/" + repository}, {Name: "CRANE_FLAGS", Value: craneFlags},
		{Name: "DOCKER_CONFIG", Value: dockerConfigDir}, {Name: "MAX_IMAGE_BYTES", Value: strconv.FormatInt(planner.settings.MaxImageBytes, 10)}}
	push.Files = []runtime.FileInput{{Path: dockerConfigDir + "/config.json", Content: string(dockerConfig), Secret: true}}

	source := build.Repository + "@" + build.Branch
	steps := []runtime.PipelineStepInput{{Name: model.StepFetch, Spec: fetch}}
	records := []pipelinemodel.RunStep{record(model.StepFetch, "取得 "+source)}
	if middle != nil {
		steps = append(steps, runtime.PipelineStepInput{Name: model.StepPlan, Spec: *middle})
		records = append(records, record(model.StepPlan, "Railpack で判定"))
	}
	steps = append(steps, runtime.PipelineStepInput{Name: model.StepBuild, Spec: compile}, runtime.PipelineStepInput{Name: model.StepPush, Spec: push})
	records = append(records, record(model.StepBuild, "ビルド "+label), record(model.StepPush, "レジストリに保存"))
	return pipelineservice.Plan{
		Request:   runtime.CreatePipelineRequest{TimeoutSeconds: planner.settings.TimeoutSeconds, Workspace: &runtime.Workspace{SizeGiB: workspaceGiB, Path: "/workspace"}, Steps: steps},
		Steps:     records,
		CPUMillis: max(planner.settings.CPUMillis, lightCPUMillis), MemoryMB: max(planner.settings.MemoryMB, planMemoryMB), WorkspaceMB: workspaceGiB * 1024,
	}, nil
}

// record は、始める前の組み込みの step の記録を作る。
func record(name string, command string) pipelinemodel.RunStep {
	return pipelinemodel.RunStep{Name: name, SpecName: "組み込み", Command: command, State: pipelinemodel.StepPending}
}

// compile は、組み立て方に合わせた build の step を作る。Railpack のときは、その前に動かす計画の step も返す。label は、画面に出す元。
func (planner *Planner) compile(build model.Build) (runtime.SpecInput, *runtime.SpecInput, string) {
	script, label := builder.Build, build.Dockerfile
	env := []runtime.EnvVarInput{{Name: "DOCKERFILE", Value: build.Dockerfile}}
	var middle *runtime.SpecInput
	if build.Method == model.MethodRailpack {
		script, label = builder.Railpack, "Railpack"
		env = []runtime.EnvVarInput{{Name: "RAILPACK_FRONTEND", Value: planner.settings.RailpackFrontend}}
		// git のイメージ(alpine)に、wget と tar が入っているので、そのまま使う。
		prepare := planner.step(planner.settings.FetchImage, []string{"sh", "-c", builder.Plan}, lightCPUMillis, planMemoryMB)
		prepare.Env = []runtime.EnvVarInput{{Name: "BUILD_CONTEXT", Value: build.Context}}
		middle = &prepare
	}
	compile := planner.step(planner.settings.BuildImage, []string{"sh", "-c", script}, planner.settings.CPUMillis, planner.settings.MemoryMB)
	compile.Profile = "rootless_build"
	env = append(env, runtime.EnvVarInput{Name: "BUILD_CONTEXT", Value: build.Context}, runtime.EnvVarInput{Name: "BUILDKITD_FLAGS", Value: "--oci-worker-no-process-sandbox"})
	compile.Env = env
	if build.Method == model.MethodRailpack {
		compile.Resources.EphemeralStorageMiB = railpackEphemeralMiB
	}
	return compile, middle, label
}

// step は、ビルドの step に共通の Spec を作る(やり直さない)。
func (planner *Planner) step(image string, command []string, cpuMillis int, memoryMB int) runtime.SpecInput {
	retries, timeout := 0, planner.settings.TimeoutSeconds
	return runtime.SpecInput{Image: image, Command: command, Resources: &runtime.Resources{CPUMillis: cpuMillis, MemoryMiB: memoryMB}, Retries: &retries, TimeoutSeconds: &timeout}
}
