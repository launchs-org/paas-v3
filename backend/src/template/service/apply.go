// Package service は、テンプレートの一覧、詳細と、適用(ボリューム → ワークロード → ルートの順に作る)を組み立てる。
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/template/model"
	"github.com/launchs-org/paas-v3/src/template/repository"
	volumeservice "github.com/launchs-org/paas-v3/src/volume/service"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// 手順の種類と状態。
const (
	stepVolume   = "volume"
	stepWorkload = "workload"
	stepRoute    = "route"

	statePending = "pending"
	stateRunning = "running"
	stateDone    = "done"
	stateFailed  = "failed"

	applyRunning   = "running"
	applySucceeded = "succeeded"
	applyFailed    = "failed"
)

// ApplyStore は、適用の記録の保存先(repository が満たす)。
type ApplyStore interface {
	Create(ctx context.Context, apply repository.Apply) error
	Find(ctx context.Context, projectID string, applyID string) (repository.Apply, error)
	List(ctx context.Context, projectID string) ([]repository.Apply, error)
	Update(ctx context.Context, applyID string, status string, steps []repository.Step, reason string) error
}

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// LimitReader は、利用者の上限と使用量を読む口(quota の repository が満たす)。
type LimitReader interface {
	Read(ctx context.Context, userID string) (quotamodel.Limits, quotamodel.Usage, error)
}

// ExistingNames は、プロジェクトにすでにあるワークロードとボリュームの名前。
type ExistingNames struct {
	// Workloads と Volumes は、名前の集合。
	Workloads map[string]bool
	Volumes   map[string]bool
}

// overlaps は、計画のワークロードかボリュームの名前が、すでにあるものと重なるかを返す。
func (existing ExistingNames) overlaps(plan model.Plan) bool {
	for _, workload := range plan.Workloads {
		if existing.Workloads[workload.Name] {
			return true
		}
	}
	for _, volume := range plan.Volumes {
		if existing.Volumes[volume.Name] {
			return true
		}
	}
	return false
}

// Creator は、ワークロードとボリュームとルートを作る口(それぞれの service が満たす)。
type Creator interface {
	CreateWorkload(ctx context.Context, userID string, projectID string, input workloadservice.CreateInput) (workloadservice.View, error)
	CreateVolume(ctx context.Context, userID string, projectID string, input volumeservice.CreateInput) (volumeservice.View, error)
	CreateRoute(ctx context.Context, userID string, projectID string, target routeservice.Target) error
	Names(ctx context.Context, userID string, projectID string) (ExistingNames, error)
	HostTaken(ctx context.Context, name string) (bool, error)
}

// TemplateService は、テンプレートの手順を持つ。
type TemplateService struct {
	// registry は、読み込んだテンプレート。
	registry *model.Registry
	// projects は、プロジェクトの確認。
	projects ProjectGuard
	// store は、適用の記録の保存先。
	store ApplyStore
	// creator は、作る口。
	creator Creator
	// limits は、上限の読み出し。
	limits LimitReader
	// box は、入力した値の暗号化。
	box *secretbox.Box
	// background は、適用を動かす context(リクエストが終わっても続けるため、サーバー全体のものを使う)。
	background context.Context
}

// Parts は、サービスが使う部品。
type Parts struct {
	// Projects は、プロジェクトの確認。Store は、適用の記録の保存先。
	Projects ProjectGuard
	Store    ApplyStore
	// Creator は、作る口。Box は、入力した値の暗号化。
	Creator Creator
	Limits  LimitReader
	Box     *secretbox.Box
}

// NewTemplateService は、サービスを作る。background は、サーバーが止まるまで有効な context。
func NewTemplateService(background context.Context, registry *model.Registry, parts Parts) *TemplateService {
	return &TemplateService{registry: registry, projects: parts.Projects, store: parts.Store, creator: parts.Creator, limits: parts.Limits, box: parts.Box, background: background}
}

// ApplyInput は、テンプレートを適用する入力。
type ApplyInput struct {
	// TemplateID は、テンプレート。Name は、公開 URL の名前。Values は、変数の値(省くと既定値か自動生成)。
	TemplateID string
	Name       string
	Values     map[string]string
	// Overrides は、「詳しい設定」(ワークロードごとの CPU、メモリ、環境変数、設定ファイル、ボリュームの容量)。
	Overrides model.Overrides
}

// ApplyView は、適用の進み具合(画面の「準備中」に使う)。
type ApplyView struct {
	// ID は、適用の ID。TemplateID と Name は、テンプレートと公開 URL の名前。
	ID         string `json:"id"`
	TemplateID string `json:"template_id"`
	Name       string `json:"name"`
	// Status は、running、succeeded、failed。Error は、止まった理由。
	Status string `json:"status"`
	Error  string `json:"error"`
	// Steps は、手順ごとの状態。
	Steps []repository.Step `json:"steps"`
	// Done と Total は、終わった手順の数と全部の数。
	Done  int `json:"done"`
	Total int `json:"total"`
	// CreatedAt は、始めた時刻。
	CreatedAt string `json:"created_at"`
}

// toApplyView は、記録を画面の形にする。
func toApplyView(apply repository.Apply) ApplyView {
	done := 0
	for _, step := range apply.Steps {
		if step.Status == stateDone {
			done++
		}
	}
	return ApplyView{ID: apply.ID, TemplateID: apply.TemplateID, Name: apply.Name, Status: apply.Status, Error: apply.Error, Steps: apply.Steps,
		Done: done, Total: len(apply.Steps), CreatedAt: apply.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")}
}

// stepsOf は、計画から、手順の一覧(まだ何もしていない状態)を作る。
func stepsOf(plan model.Plan, name string) []repository.Step {
	var steps []repository.Step
	for _, volume := range plan.Volumes {
		steps = append(steps, repository.Step{Kind: stepVolume, Name: volume.Name, Status: statePending})
	}
	for _, workload := range plan.Workloads {
		steps = append(steps, repository.Step{Kind: stepWorkload, Name: workload.Name, Status: statePending})
	}
	for _, route := range plan.Routes {
		steps = append(steps, repository.Step{Kind: stepRoute, Name: name + " " + route.Path, Status: statePending})
	}
	return steps
}

// Apply は、テンプレートを適用する。入力を確かめて記録を作り、作る処理は背景で進める(進み具合は Progress で読む)。
func (svc *TemplateService) Apply(ctx context.Context, userID string, projectID string, input ApplyInput) (ApplyView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return ApplyView{}, projectError
	}
	template, found := svc.registry.Get(input.TemplateID)
	if !found {
		return ApplyView{}, apperror.NotFound()
	}
	values, valuesError := template.ResolveValues(input.Values)
	if valuesError != nil {
		return ApplyView{}, apperror.InvalidRequest(valuesError.Error())
	}
	plan, planError := svc.checkedPlan(ctx, userID, project, chosenTemplate{template: template, values: values, input: input})
	if planError != nil {
		return ApplyView{}, planError
	}
	sealed, sealError := svc.sealValues(values)
	if sealError != nil {
		return ApplyView{}, sealError
	}
	apply := repository.Apply{ID: ids.New(), ProjectID: project.ID, TemplateID: template.Manifest.ID, TemplateVersion: template.Version, Name: input.Name,
		Status: applyRunning, Steps: stepsOf(plan, input.Name), ValuesCiphertext: sealed}
	if createError := svc.store.Create(ctx, apply); createError != nil {
		return ApplyView{}, apperror.Internal(createError)
	}
	// リクエストが終わっても続けるため、リクエストの context ではなく、サーバー全体の context で動かす。
	go svc.run(svc.background, userID, project, apply, plan) //nolint:contextcheck // 意図して、リクエストの context を引き継がない
	return svc.Progress(ctx, userID, projectID, apply.ID)
}

// sealValues は、入力した値と自動で作った値を、JSON にして暗号化する。
func (svc *TemplateService) sealValues(values map[string]string) ([]byte, error) {
	plain, marshalError := json.Marshal(values)
	if marshalError != nil {
		return nil, apperror.Internal(marshalError)
	}
	sealed, sealError := svc.box.Seal(plain)
	if sealError != nil {
		return nil, apperror.Internal(sealError)
	}
	return sealed, nil
}

// Progress は、適用の進み具合を返す。
func (svc *TemplateService) Progress(ctx context.Context, userID string, projectID string, applyID string) (ApplyView, error) {
	apply, findError := svc.find(ctx, userID, projectID, applyID)
	if findError != nil {
		return ApplyView{}, findError
	}
	return toApplyView(apply), nil
}

// find は、適用の記録を、プロジェクトの持ち主の確認つきで探す。
func (svc *TemplateService) find(ctx context.Context, userID string, projectID string, applyID string) (repository.Apply, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return repository.Apply{}, projectError
	}
	apply, findError := svc.store.Find(ctx, project.ID, applyID)
	if errors.Is(findError, repository.ErrNotFound) {
		return repository.Apply{}, apperror.NotFound()
	}
	if findError != nil {
		return repository.Apply{}, apperror.Internal(findError)
	}
	return apply, nil
}

// List は、プロジェクトの適用の記録を新しい順に返す。
func (svc *TemplateService) List(ctx context.Context, userID string, projectID string) ([]ApplyView, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	applies, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	views := make([]ApplyView, 0, len(applies))
	for _, apply := range applies {
		views = append(views, toApplyView(apply))
	}
	return views, nil
}

// Values は、適用で使った値(自動で作ったパスワードを含む)と、展開した案内を返す。秘密の値を含むので、この API だけが返す。
func (svc *TemplateService) Values(ctx context.Context, userID string, projectID string, applyID string) (map[string]string, string, error) {
	apply, findError := svc.find(ctx, userID, projectID, applyID)
	if findError != nil {
		return nil, "", findError
	}
	plain, openError := svc.box.Open(apply.ValuesCiphertext)
	if openError != nil {
		return nil, "", apperror.Internal(openError)
	}
	var values map[string]string
	if unmarshalError := json.Unmarshal(plain, &values); unmarshalError != nil {
		return nil, "", apperror.Internal(unmarshalError)
	}
	template, found := svc.registry.Get(apply.TemplateID)
	if !found {
		return values, "", nil
	}
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, "", projectError
	}
	return values, template.ExpandNotes(values, project.Name), nil
}

// run は、計画を順に作る。手順ごとに記録を更新し、止まったら、できたものは残して、どこで止まったかと理由を記録する。
func (svc *TemplateService) run(ctx context.Context, userID string, project projectmodel.Project, apply repository.Apply, plan model.Plan) {
	steps := apply.Steps
	record := func(status string, reason string) {
		if updateError := svc.store.Update(ctx, apply.ID, status, steps, reason); updateError != nil {
			slog.ErrorContext(ctx, "適用の記録を更新できませんでした", "apply_id", apply.ID, "error", updateError.Error())
		}
	}
	workloadIDs := map[string]string{}
	for index := range steps {
		steps[index].Status = stateRunning
		record(applyRunning, "")
		resourceID, stepError := svc.perform(ctx, job{userID: userID, project: project, apply: apply, plan: plan, workloadIDs: workloadIDs}, steps[index])
		if stepError != nil {
			steps[index].Status, steps[index].Error = stateFailed, userMessage(stepError)
			record(applyFailed, fmt.Sprintf("%s「%s」で止まりました: %s", kindLabel(steps[index].Kind), steps[index].Name, steps[index].Error))
			return
		}
		steps[index].Status, steps[index].ResourceID = stateDone, resourceID
	}
	record(applySucceeded, "")
}

// kindLabel は、手順の種類の日本語の名前。
func kindLabel(kind string) string {
	switch kind {
	case stepVolume:
		return "ボリューム"
	case stepWorkload:
		return "ワークロード"
	default:
		return "ルート"
	}
}

// userMessage は、エラーを、画面に出す文にする(秘密の値を含まない文だけ)。
func userMessage(err error) string {
	if apiError, ok := apperror.As(err); ok {
		// runtime が項目ごとに返した理由(どの項目か)も伝える。項目の名前と理由だけで、値は含まれない。
		message := apiError.Message
		for _, detail := range apiError.Details {
			message += "(" + detail.Field + ": " + detail.Message + ")"
		}
		return message
	}
	return "処理できませんでした"
}

// job は、適用 1 回の、手順をまたいで使う情報。
type job struct {
	// userID と project は、持ち主とプロジェクト。apply は、記録。plan は、作るもの。
	userID  string
	project projectmodel.Project
	apply   repository.Apply
	plan    model.Plan
	// workloadIDs は、作ったワークロードの名前 → ID(ルートの届け先に使う)。
	workloadIDs map[string]string
}

// perform は、手順 1 つを行い、作ったものの ID を返す。
func (svc *TemplateService) perform(ctx context.Context, work job, step repository.Step) (string, error) {
	userID, project, apply, plan, workloadIDs := work.userID, work.project, work.apply, work.plan, work.workloadIDs
	switch step.Kind {
	case stepVolume:
		for _, volume := range plan.Volumes {
			if volume.Name == step.Name {
				view, createError := svc.creator.CreateVolume(ctx, userID, project.ID, volumeservice.CreateInput{Name: volume.Name, SizeMB: volume.SizeMB})
				return view.ID, createError
			}
		}
	case stepWorkload:
		for _, workload := range plan.Workloads {
			if workload.Name == step.Name {
				view, createError := svc.creator.CreateWorkload(ctx, userID, project.ID, workloadInput(workload))
				workloadIDs[workload.Name] = view.ID
				return view.ID, createError
			}
		}
	default:
		for _, route := range plan.Routes {
			if apply.Name+" "+route.Path == step.Name {
				return "", svc.creator.CreateRoute(ctx, userID, project.ID, routeservice.Target{Name: apply.Name, Path: route.Path, WorkloadID: workloadIDs[route.Workload], Port: route.Port})
			}
		}
	}
	return "", apperror.Internal(errors.New("手順に対応する計画がありません"))
}

// workloadInput は、計画のワークロードを、作る入力にする。
func workloadInput(workload model.PlanWorkload) workloadservice.CreateInput {
	spec := runtime.SpecInput{Image: workload.Image, Command: workload.Command, Args: workload.Args,
		Resources: &runtime.Resources{CPUMillis: workload.CPUMillis, MemoryMiB: workload.MemoryMB}}
	for _, env := range workload.Env {
		spec.Env = append(spec.Env, runtime.EnvVarInput{Name: env.Name, Value: env.Value, Secret: env.Secret})
	}
	for _, file := range workload.Files {
		spec.Files = append(spec.Files, runtime.FileInput{Path: file.Path, Content: file.Content, Secret: file.Secret})
	}
	for _, port := range workload.Ports {
		spec.Ports = append(spec.Ports, runtime.Port{Name: port.Name, Port: port.Port, Protocol: port.Protocol})
	}
	for _, mount := range workload.Mounts {
		spec.Mounts = append(spec.Mounts, runtime.Mount{Volume: mount.Volume, Path: mount.Path})
	}
	return workloadservice.CreateInput{Name: workload.Name, Spec: spec, Count: workload.Count}
}

// chosenTemplate は、適用する、テンプレートと、補い終えた変数の値と、利用者の入力。
type chosenTemplate struct {
	template model.Template
	values   map[string]string
	input    ApplyInput
}

// checkedPlan は、計画を作り、何も作る前に、名前の重なり、公開名、上限を確かめる(足りなければ 409 で断る)。
// ワークロードとボリュームの名前が、プロジェクトの中にすでにあれば、全部の名前の前に「<公開名>-」を付けて、同じテンプレートをもう一度入れられるようにする(v2 は名前に印を付けていた)。
func (svc *TemplateService) checkedPlan(ctx context.Context, userID string, project projectmodel.Project, chosen chosenTemplate) (model.Plan, error) {
	template, values, input := chosen.template, chosen.values, chosen.input
	needsName := len(template.Rules) > 0
	if needsName || input.Name != "" {
		if nameError := routeservice.ValidateName(input.Name); nameError != nil {
			return model.Plan{}, nameError
		}
	}
	existing, existingError := svc.creator.Names(ctx, userID, project.ID)
	if existingError != nil {
		return model.Plan{}, existingError
	}
	plan, prefix := model.Plan{}, ""
	for attempt := 0; attempt < 2; attempt++ {
		var expandError error
		if plan, expandError = template.Expand(values, project.Name, prefix); expandError != nil {
			return model.Plan{}, apperror.Internal(expandError)
		}
		if !existing.overlaps(plan) {
			break
		}
		if attempt == 1 || input.Name == "" {
			return model.Plan{}, apperror.Conflict("name_taken", "同じ名前のワークロードかボリュームが、すでにあります。公開名を変えてください")
		}
		prefix = input.Name + "-"
	}
	if overrideError := input.Overrides.Apply(&plan, prefix); overrideError != nil {
		return model.Plan{}, apperror.InvalidRequest(overrideError.Error())
	}
	if needsName {
		taken, takenError := svc.creator.HostTaken(ctx, input.Name)
		if takenError != nil {
			return model.Plan{}, takenError
		}
		if taken {
			return model.Plan{}, apperror.Conflict("name_taken", "この名前はすでに使われています")
		}
	}
	return plan, svc.checkLimits(ctx, userID, plan)
}

// checkLimits は、計画の合計が、上限に入るかを確かめる。
func (svc *TemplateService) checkLimits(ctx context.Context, userID string, plan model.Plan) error {
	limits, usage, readError := svc.limits.Read(ctx, userID)
	if readError != nil {
		return apperror.Internal(readError)
	}
	workloads, volumeSizes := plan.Footprint()
	footprints := make([]quotamodel.Footprint, 0, len(workloads))
	for _, item := range workloads {
		footprints = append(footprints, quotamodel.Footprint(item))
	}
	if checkError := limits.CheckBundle(usage, footprints, volumeSizes); checkError != nil {
		return quotaservice.ToConflict(checkError)
	}
	return nil
}
