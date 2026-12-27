package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	specmodel "github.com/launchs-org/paas-v3/src/spec/model"

	"github.com/google/uuid"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/github/model"
	"github.com/launchs-org/paas-v3/src/github/repository"
	jobservice "github.com/launchs-org/paas-v3/src/job/service"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	quotamodel "github.com/launchs-org/paas-v3/src/quota/model"
	quotaservice "github.com/launchs-org/paas-v3/src/quota/service"
	routeservice "github.com/launchs-org/paas-v3/src/route/service"
	"github.com/launchs-org/paas-v3/src/runtime"
	specservice "github.com/launchs-org/paas-v3/src/spec/service"
	volumeservice "github.com/launchs-org/paas-v3/src/volume/service"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// buildStartDelay は、ビルドを頼んでから、最初に見回るまでの時間。
const buildStartDelay = 10 * time.Second

// LinkStore は、結び付けの保存先(repository が満たす)。
type LinkStore interface {
	Create(ctx context.Context, link model.Link) error
	Find(ctx context.Context, projectID string, linkID string) (model.Link, error)
	FindByID(ctx context.Context, linkID string) (model.Link, error)
	List(ctx context.Context, projectID string) ([]model.Link, error)
	ListDue(ctx context.Context, now time.Time, limit int) ([]model.Link, error)
	Record(ctx context.Context, link model.Link) error
	SetAutoUpdate(ctx context.Context, linkID string, autoUpdate bool) error
	Delete(ctx context.Context, linkID string) error
	MarkNotified(ctx context.Context, repositoryID int64, branch string, now time.Time) (int64, error)
	RunExclusive(ctx context.Context, key int64, work func(ctx context.Context) error) error
	ListByBranch(ctx context.Context, repositoryID int64, branch string) ([]model.Link, error)
}

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。Require は、使える状態のものだけ。Get は、状態を問わない。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
	Get(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// Specs は、push されたイメージを spec に反映する(spec の service が満たす)。
type Specs interface {
	PushImage(ctx context.Context, userID string, projectID string, specID string, pushed specmodel.Pushed) error
	OfWorkload(ctx context.Context, projectID string, workloadID string) (string, error)
	Create(ctx context.Context, userID string, projectID string, name string, content runtime.SpecInput) (specservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]specservice.View, error)
}

// Jobs は、ジョブの作成(job の service が満たす)。
type Jobs interface {
	Create(ctx context.Context, userID string, projectID string, input jobservice.Input) (jobservice.JobView, error)
}

// Workloads は、ワークロードの作成と変更(workload の service が満たす)。
type Workloads interface {
	Create(ctx context.Context, userID string, projectID string, input workloadservice.CreateInput) (workloadservice.View, error)
	Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (workloadservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]workloadservice.View, error)
}

// Volumes は、ボリュームの作成と一覧(volume の service が満たす)。
type Volumes interface {
	Create(ctx context.Context, userID string, projectID string, input volumeservice.CreateInput) (volumeservice.View, error)
	List(ctx context.Context, userID string, projectID string) ([]volumeservice.View, error)
}

// Routes は、ルートの作成と確認(route の service が満たす)。
type Routes interface {
	Create(ctx context.Context, userID string, projectID string, target routeservice.Target) (routeservice.View, error)
	HostTaken(ctx context.Context, name string) (bool, error)
	List(ctx context.Context, userID string, projectID string) ([]routeservice.View, error)
}

// LimitReader は、利用者の上限と使用量を読む口(quota の repository が満たす)。
type LimitReader interface {
	Read(ctx context.Context, userID string) (quotamodel.Limits, quotamodel.Usage, error)
}

// Settings は、結び付けのサービスの設定。
type Settings struct {
	// InstanceID は、workflow のファイル名に使う、この PaaS の ID。
	InstanceID string
	// NotifyURL は、workflow がビルドの終わりを知らせる、この PaaS の公開 URL(空なら知らせの工程を入れない)。
	NotifyURL string
	// ImageRef は、イメージの名前とコミットから、runtime に送る参照を作る(nil なら「名前:コミット」)。
	ImageRef func(imageName string, commit string) string
}

// Parts は、結び付けのサービスが使う部品。
type Parts struct {
	Projects    ProjectGuard
	Connections *ConnectionService
	Links       LinkStore
	Workloads   Workloads
	Specs       Specs
	Jobs        Jobs
	Volumes     Volumes
	Routes      Routes
	Limits      LimitReader
	Box         *secretbox.Box
}

// LinkService は、結び付けの作成、変更、解除を行う。最初のビルドを待ってワークロードを作る処理は、見回り(Patrol)が行う。
type LinkService struct {
	// parts は、使う部品。settings は、設定。clock は、今の時刻。
	parts    Parts
	settings Settings
	clock    func() time.Time
}

// NewLinkService は、サービスを作る。
func NewLinkService(parts Parts, settings Settings, clock func() time.Time) *LinkService {
	return &LinkService{parts: parts, settings: settings, clock: clock}
}

// CreateInput は、結び付けを作る入力(画面の 質問の答え)。
type CreateInput struct {
	// Repository は、「所有者/名前」(質問 1)。Branch は、ビルドするブランチ(空なら既定のブランチ)。
	Repository string
	Branch     string
	// Setup は、質問 2〜9 の答え。
	Setup model.Setup
	// AutoUpdate は、push のたびに入れ替えるか。
	AutoUpdate bool
}

// View は、画面に出す結び付け 1 つ。環境変数と設定ファイルの値は含めない。
type View struct {
	// ID と ProjectID は、結び付けとプロジェクト。
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	// Repository と Branch と Folder と Method と Dockerfile は、リポジトリとビルドの方法。
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
	Folder     string `json:"folder"`
	Method     string `json:"method"`
	Dockerfile string `json:"dockerfile"`
	// SpecID は、この結び付けの spec(作り終えたら入る)。
	SpecID *string `json:"spec_id"`
	// WorkloadName は、作る(作った)ワークロードの名前。WorkloadID は、作り終えたら入る。
	WorkloadName string  `json:"workload_name"`
	WorkloadID   *string `json:"workload_id"`
	// AutoUpdate は、push のたびに入れ替えるか。
	AutoUpdate bool `json:"auto_update"`
	// Status は、building、deploying、live、failed。FailedStage は、failed のときの段階(build、deploy)。Message は、利用者に見せる文。
	Status      string `json:"status"`
	FailedStage string `json:"failed_stage"`
	Message     string `json:"message"`
	// BuildStatus は、直近のビルドの状態(running、success、failure)。BuildURL は、GitHub の画面。BuildSteps は、工程。FailedStep は、失敗した工程の名前。
	BuildStatus string            `json:"build_status"`
	BuildURL    string            `json:"build_url"`
	BuildSteps  []model.BuildStep `json:"build_steps"`
	FailedStep  string            `json:"failed_step"`
	// Commit は、反映した(反映中の)commit。
	Commit string `json:"commit"`
	// CreatedAt は、作った時刻(RFC 3339)。
	CreatedAt string `json:"created_at"`
}

// ViewOf は、結び付けを画面の形にする。
func ViewOf(link model.Link) View {
	steps := link.BuildSteps
	if steps == nil {
		steps = []model.BuildStep{}
	}
	view := View{ID: link.ID, ProjectID: link.ProjectID, Repository: link.Repository, Branch: link.Branch, Folder: link.Context, Method: string(link.Method), Dockerfile: link.Dockerfile,
		WorkloadName: link.WorkloadName, AutoUpdate: link.AutoUpdate, Status: link.Status, FailedStage: link.FailedStage, Message: link.Message,
		BuildStatus: link.BuildStatus, BuildURL: link.BuildURL, BuildSteps: steps, Commit: link.DeployedCommit, CreatedAt: link.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")}
	if link.WorkloadID != "" {
		workloadID := link.WorkloadID
		view.WorkloadID = &workloadID
	}
	if link.SpecID != "" {
		specID := link.SpecID
		view.SpecID = &specID
	}
	if index := slices.IndexFunc(steps, func(step model.BuildStep) bool { return step.Conclusion == "failure" }); index >= 0 {
		view.FailedStep = steps[index].Name
	}
	return view
}

// notifyURL は、workflow に入れる知らせ先(無ければ空)。
func (svc *LinkService) notifyURL() string { return svc.settings.NotifyURL }

// volumeName は、新しく作るボリュームの名前(ワークロードの名前に、番号を付ける)。
func volumeName(workloadName string, index int) string {
	if index == 0 {
		return workloadName + "-data"
	}
	return workloadName + "-data-" + strconv.Itoa(index+1)
}

// Create は、結び付けを作る。入力と上限と名前の重なりを、何も作る前に確かめ、workflow を選んだブランチに commit する(これでビルドが始まる)。
// ワークロードは、最初のビルドが終わってから、見回りが作る。
// 副作用: 利用者のリポジトリに、commit が 1 つ増える。
func (svc *LinkService) Create(ctx context.Context, userID string, projectID string, input CreateInput) (View, error) {
	project, projectError := svc.parts.Projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	setup := input.Setup
	if validateError := setup.Validate(); validateError != nil {
		return View{}, apperror.InvalidRequest(validateError.Error())
	}
	if input.Branch != "" && !model.ValidBranch(input.Branch) {
		return View{}, apperror.InvalidRequest(model.ErrInvalidBranch.Error())
	}
	token, found, findError := svc.parts.Connections.RequireRepository(ctx, userID, input.Repository)
	if findError != nil {
		return View{}, findError
	}
	branch := input.Branch
	if branch == "" {
		branch = found.DefaultBranch
	}
	if checkError := svc.checkNamesAndLimits(ctx, userID, project.ID, setup); checkError != nil {
		return View{}, checkError
	}
	entries, treeError := svc.parts.Connections.api.Tree(ctx, token, found.FullName, branch)
	if treeError != nil {
		return View{}, githubError(treeError)
	}
	content, renderError := model.RenderWorkflow(branch, entries, model.BuildChoice{Method: setup.Method, Context: setup.Folder, Dockerfile: setup.Dockerfile, NotifyURL: svc.notifyURL()})
	if renderError != nil {
		return View{}, githubError(renderError)
	}
	sealed, sealError := svc.sealSetup(setup)
	if sealError != nil {
		return View{}, sealError
	}
	link, prepareError := svc.prepareLink(ctx, linkDraft{userID: userID, projectID: project.ID, found: found, branch: branch, setup: setup, sealed: sealed, autoUpdate: input.AutoUpdate})
	if prepareError != nil {
		return View{}, prepareError
	}
	// workflow を commit できなければ、記録を消す(ビルドが始まらないものを残さない)。
	startedAt, publishError := svc.publish(ctx, token, found.FullName, branch, content)
	if publishError != nil {
		_ = svc.parts.Links.Delete(context.WithoutCancel(ctx), link.ID) // 取り消しの失敗は、打つ手が無い(元のエラーを返す)
		return View{}, publishError
	}
	if !startedAt.IsZero() {
		// すでにあるビルドを使うので、それ以降の実行を見るようにする。
		link.BuildRequestedAt = startedAt
		if saveError := svc.parts.Links.Record(ctx, link); saveError != nil {
			return View{}, apperror.Internal(saveError)
		}
	}
	return ViewOf(link), nil
}

// linkDraft は、結び付けの記録を作るための材料。
type linkDraft struct {
	// userID と projectID は、持ち主と置き先。found と branch は、つなぐリポジトリとブランチ。
	userID    string
	projectID string
	found     model.Repository
	branch    string
	// setup は、答え。sealed は、それを暗号化したもの。autoUpdate は、自動更新の初期値。
	setup      model.Setup
	sealed     []byte
	autoUpdate bool
}

// prepareLink は、結び付けの記録を作る。同じリポジトリは、組み立て方が同じなら何件でも結び付けられる。
func (svc *LinkService) prepareLink(ctx context.Context, draft linkDraft) (model.Link, error) {
	userID, projectID, found, branch, setup, sealed, autoUpdate := draft.userID, draft.projectID, draft.found, draft.branch, draft.setup, draft.sealed, draft.autoUpdate
	existing, listError := svc.parts.Links.ListByBranch(ctx, found.ID, branch)
	if listError != nil {
		return model.Link{}, apperror.Internal(listError)
	}
	for _, other := range existing {
		if other.Status == model.StatusFailed {
			// 自分の、同じ名前で失敗したままの記録は、作り直せる。失敗した記録は、組み立て方をしばらない。
			if other.UserID == userID && other.ProjectID == projectID && other.WorkloadName == setup.Name {
				if deleteError := svc.parts.Links.Delete(ctx, other.ID); deleteError != nil {
					return model.Link{}, apperror.Internal(deleteError)
				}
			}
			continue
		}
		// workflow のファイルは 1 つなので、組み立て方が違うと、前の結び付けのイメージが変わってしまう。
		if other.Method != setup.Method || other.Context != setup.Folder || other.Dockerfile != setup.Dockerfile {
			return model.Link{}, apperror.Conflict("build_settings_differ",
				"このリポジトリのこのブランチは、別の組み立て方で結び付いています。組み立て方(方法、フォルダ、Dockerfile)を同じにするか、別のブランチを選んでください")
		}
	}
	now := svc.clock()
	link := model.Link{ID: ids.New(), UserID: userID, ProjectID: projectID, Repository: found.FullName, RepositoryID: found.ID, Branch: branch, ImageName: found.ImageName(),
		Method: setup.Method, Context: setup.Folder, Dockerfile: setup.Dockerfile, SetupCiphertext: sealed, WorkloadName: setup.Name, AutoUpdate: autoUpdate,
		NextCheckAt: now.Add(buildStartDelay), CreatedAt: now}
	link.StartBuild(now)
	createError := svc.parts.Links.Create(ctx, link)
	if errors.Is(createError, repository.ErrNameTaken) {
		return model.Link{}, apperror.Conflict("name_taken", "同じ名前のワークロードを、すでに GitHub から作っています")
	}
	if createError != nil {
		return model.Link{}, apperror.Internal(createError)
	}
	return link, nil
}

// reuseRunningLimit は、実行中のビルドを、そのまま使ってよい、始まってからの長さ(これより古いものは、止まっているとみなして、作り直す)。
const reuseRunningLimit = 30 * time.Minute

// publish は、workflow を commit する。依頼ごとの印を足すので、commit が必ず増えて、ビルドが始まる。
// ただし、同じ中身のファイルがすでにあり、そのビルドが使えるときは、commit せず、そのビルドが始まった時刻を返す(それ以外は、ゼロの時刻)。
func (svc *LinkService) publish(ctx context.Context, token string, fullName string, branch string, content string) (time.Time, error) {
	if startedAt, reusable := svc.reusableBuild(ctx, token, fullName, branch, content); reusable {
		return startedAt, nil
	}
	if putError := svc.parts.Connections.api.PutWorkflow(ctx, token, fullName, branch, content+model.RequestMarker+uuid.NewString()+"\n"); putError != nil {
		return time.Time{}, githubError(putError)
	}
	return time.Time{}, nil
}

// reusableBuild は、同じ中身の workflow がすでにあって、直近のビルドが成功か実行中なら、その始まった時刻を返す。
// 読めないときは、使えないものとして扱う(commit して、ビルドし直すので、困らない)。
func (svc *LinkService) reusableBuild(ctx context.Context, token string, fullName string, branch string, content string) (time.Time, bool) {
	existing, readError := svc.parts.Connections.api.Workflow(ctx, token, fullName, branch)
	if readError != nil {
		return time.Time{}, false
	}
	if body, _, _ := strings.Cut(existing, model.RequestMarker); body != content {
		return time.Time{}, false
	}
	runs, runsError := svc.parts.Connections.api.Runs(ctx, token, fullName, branch)
	if runsError != nil || len(runs) == 0 {
		return time.Time{}, false
	}
	startedAt, parseError := time.Parse(time.RFC3339, runs[0].CreatedAt)
	if parseError != nil {
		return time.Time{}, false
	}
	switch runs[0].BuildState() {
	case model.BuildSuccess:
		return startedAt, true
	case model.BuildRunning:
		return startedAt, svc.clock().Sub(startedAt) < reuseRunningLimit
	}
	return time.Time{}, false
}

// sealSetup は、質問の答えを暗号化する(環境変数と設定ファイルの値を含むので、そのまま DB に入れない)。
func (svc *LinkService) sealSetup(setup model.Setup) ([]byte, error) {
	plain, marshalError := json.Marshal(setup)
	if marshalError != nil {
		return nil, apperror.Internal(marshalError)
	}
	sealed, sealError := svc.parts.Box.Seal(plain)
	if sealError != nil {
		return nil, apperror.Internal(sealError)
	}
	return sealed, nil
}

// checkNamesAndLimits は、何も作る前に、名前の重なりと、公開名と、上限を確かめる(足りなければ 409 で断る)。
// ビルドを待たせてから断らないための確認で、作るときにも、それぞれの service が確かめ直す。
func (svc *LinkService) checkNamesAndLimits(ctx context.Context, userID string, projectID string, setup model.Setup) error {
	// 起動しないときは、spec の名前だけを確かめる(大きさや公開 URL は、起動するときに確かめる)。
	if setup.Launch != model.LaunchWorkload {
		specs, specsError := svc.parts.Specs.List(ctx, userID, projectID)
		if specsError != nil {
			return specsError
		}
		if slices.ContainsFunc(specs, func(item specservice.View) bool { return item.Name == setup.Name }) {
			return apperror.Conflict("name_taken", "同じ名前の spec が、すでにあります")
		}
		return nil
	}
	workloads, workloadsError := svc.parts.Workloads.List(ctx, userID, projectID)
	if workloadsError != nil {
		return workloadsError
	}
	if slices.ContainsFunc(workloads, func(item workloadservice.View) bool { return item.Name == setup.Name }) {
		return apperror.Conflict("name_taken", "同じ名前のワークロードが、すでにあります")
	}
	volumes, volumesError := svc.parts.Volumes.List(ctx, userID, projectID)
	if volumesError != nil {
		return volumesError
	}
	index := 0
	for _, data := range setup.Data {
		if data.VolumeID != "" {
			if !slices.ContainsFunc(volumes, func(item volumeservice.View) bool { return item.ID == data.VolumeID }) {
				return apperror.NotFound()
			}
			continue
		}
		name := volumeName(setup.Name, index)
		index++
		if slices.ContainsFunc(volumes, func(item volumeservice.View) bool { return item.Name == name }) {
			return apperror.Conflict("name_taken", "同じ名前のボリュームが、すでにあります。ワークロードの名前を変えてください")
		}
	}
	if setup.Public != nil {
		taken, takenError := svc.parts.Routes.HostTaken(ctx, setup.Public.Host)
		if takenError != nil {
			return takenError
		}
		if taken {
			return apperror.Conflict("name_taken", "この公開 URL の名前は、すでに使われています")
		}
	}
	limits, usage, readError := svc.parts.Limits.Read(ctx, userID)
	if readError != nil {
		return apperror.Internal(readError)
	}
	footprint := quotamodel.Footprint{CPUMillis: setup.CPUMillis, MemoryMB: setup.MemoryMB, Count: setup.Count}
	return quotaservice.ToConflict(limits.CheckBundle(usage, []quotamodel.Footprint{footprint}, setup.NewVolumeSizes()))
}

// List は、プロジェクトの結び付けを返す。
func (svc *LinkService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.parts.Projects.Get(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	links, listError := svc.parts.Links.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	views := make([]View, 0, len(links))
	for _, link := range links {
		views = append(views, ViewOf(link))
	}
	return views, nil
}

// find は、プロジェクトの結び付けを探す(他人のものは 404)。
func (svc *LinkService) find(ctx context.Context, userID string, projectID string, linkID string) (model.Link, error) {
	project, projectError := svc.parts.Projects.Get(ctx, userID, projectID)
	if projectError != nil {
		return model.Link{}, projectError
	}
	link, findError := svc.parts.Links.Find(ctx, project.ID, linkID)
	if errors.Is(findError, repository.ErrNotFound) {
		return model.Link{}, apperror.NotFound()
	}
	if findError != nil {
		return model.Link{}, apperror.Internal(findError)
	}
	return link, nil
}

// Get は、結び付けを 1 つ返す。
func (svc *LinkService) Get(ctx context.Context, userID string, projectID string, linkID string) (View, error) {
	link, findError := svc.find(ctx, userID, projectID, linkID)
	if findError != nil {
		return View{}, findError
	}
	return ViewOf(link), nil
}

// SetAutoUpdate は、push のたびにイメージを入れ替えるかを変える。
func (svc *LinkService) SetAutoUpdate(ctx context.Context, userID string, projectID string, linkID string, autoUpdate bool) (View, error) {
	link, findError := svc.find(ctx, userID, projectID, linkID)
	if findError != nil {
		return View{}, findError
	}
	if setError := svc.parts.Links.SetAutoUpdate(ctx, link.ID, autoUpdate); setError != nil {
		return View{}, apperror.Internal(setError)
	}
	link.AutoUpdate = autoUpdate
	return ViewOf(link), nil
}

// Retry は、失敗した結び付けをやり直す。ビルドの失敗は、workflow を入れ直して、もう一度ビルドする。作る段階の失敗は、ビルドをやり直さず、続きから作る。
// 副作用: ビルドの失敗のとき、利用者のリポジトリに、commit が 1 つ増える。
func (svc *LinkService) Retry(ctx context.Context, userID string, projectID string, linkID string) (View, error) {
	link, findError := svc.find(ctx, userID, projectID, linkID)
	if findError != nil {
		return View{}, findError
	}
	if link.Status != model.StatusFailed {
		return View{}, apperror.Conflict("not_failed", "やり直せるのは、失敗したときだけです")
	}
	now := svc.clock()
	if link.FailedStage == model.StageDeploy {
		link.Status, link.FailedStage, link.Message, link.NextCheckAt = model.StatusDeploying, "", "", now
		return svc.saveRetry(ctx, link)
	}
	token, found, repositoryError := svc.parts.Connections.RequireRepository(ctx, userID, link.Repository)
	if repositoryError != nil {
		return View{}, repositoryError
	}
	entries, treeError := svc.parts.Connections.api.Tree(ctx, token, found.FullName, link.Branch)
	if treeError != nil {
		return View{}, githubError(treeError)
	}
	content, renderError := model.RenderWorkflow(link.Branch, entries, model.BuildChoice{Method: link.Method, Context: link.Context, Dockerfile: link.Dockerfile, NotifyURL: svc.notifyURL()})
	if renderError != nil {
		return View{}, githubError(renderError)
	}
	startedAt, publishError := svc.publish(ctx, token, found.FullName, link.Branch, content)
	if publishError != nil {
		return View{}, publishError
	}
	link.StartBuild(now)
	if !startedAt.IsZero() {
		link.BuildRequestedAt = startedAt
	}
	link.NextCheckAt = now.Add(buildStartDelay)
	return svc.saveRetry(ctx, link)
}

// saveRetry は、やり直しの状態を保存して、画面の形で返す。
func (svc *LinkService) saveRetry(ctx context.Context, link model.Link) (View, error) {
	if saveError := svc.parts.Links.Record(ctx, link); saveError != nil {
		return View{}, apperror.Internal(saveError)
	}
	return ViewOf(link), nil
}

// Unlink は、GitHub との結び付けを解除する。ワークロードと、リポジトリの workflow は、残る(これからの push は、反映されなくなる)。
func (svc *LinkService) Unlink(ctx context.Context, userID string, projectID string, linkID string) error {
	link, findError := svc.find(ctx, userID, projectID, linkID)
	if findError != nil {
		return findError
	}
	if deleteError := svc.parts.Links.Delete(ctx, link.ID); deleteError != nil {
		return apperror.Internal(deleteError)
	}
	return nil
}

// userMessage は、エラーから、利用者に見せてよい文を取り出す(内部の理由は見せない)。
func userMessage(err error) string {
	apiError, ok := apperror.As(err)
	if !ok || apiError.Status >= 500 {
		return "作成できませんでした。時間をおいて、やり直してください。"
	}
	message := apiError.Message
	for _, detail := range apiError.Details {
		message += "(" + detail.Field + ": " + detail.Message + ")"
	}
	return strings.TrimSpace(message)
}
