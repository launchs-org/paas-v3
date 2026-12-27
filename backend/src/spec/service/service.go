// Package service は、spec(何を動かすかのひな形)の手順を組み立てる。起動は workload の手順を使う。
package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/model"
	"github.com/launchs-org/paas-v3/src/spec/repository"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// Store は、spec の保存先(repository が満たす)。
type Store interface {
	List(ctx context.Context, projectID string) ([]repository.Spec, error)
	Find(ctx context.Context, projectID string, specID string) (repository.Spec, error)
	Create(ctx context.Context, spec repository.Spec) error
	AddVersion(ctx context.Context, specID string, next repository.NewVersion) (int, error)
	Versions(ctx context.Context, specID string, limit int) ([]repository.Version, error)
	FindVersion(ctx context.Context, specID string, version int) (repository.Version, error)
	AppliedVersion(ctx context.Context, workloadID string, runtimeVersion int) (int, error)
	State(ctx context.Context, projectID string, workloadID string) (repository.State, error)
	Unsettled(ctx context.Context) ([]repository.State, error)
	SetState(ctx context.Context, state repository.State) error
	ReplaceImage(ctx context.Context, specID string, version int, next repository.NewVersion) error
	MarkBuilt(ctx context.Context, specID string, version int, commit string) error
	Users(ctx context.Context, projectID string) ([]repository.User, error)
	Delete(ctx context.Context, specID string) error
	Link(ctx context.Context, workloadID string, specID string, specVersion int, runtimeVersion int) error
}

// Workloads は、起動と入れ替えに使う、ワークロードの手順(workload の service が満たす)。
type Workloads interface {
	Create(ctx context.Context, userID string, projectID string, input workloadservice.CreateInput) (workloadservice.View, error)
	Mutate(ctx context.Context, userID string, projectID string, workloadID string, mutate func(spec *runtime.SpecInput) error) (workloadservice.View, error)
	State(ctx context.Context, userID string, projectID string, workloadID string) (runtime.Workload, error)
	Values(ctx context.Context, userID string, projectID string, workloadID string) (runtime.SpecInput, error)
	Revert(ctx context.Context, userID string, projectID string, workloadID string, version int) error
}

// SpecService は、spec の手順を持つ。
type SpecService struct {
	// projects は、プロジェクトの確認。store は、保存先。workloads は、起動と入れ替え。
	projects  ProjectGuard
	store     Store
	workloads Workloads
	// box は、中身の暗号化。
	box *secretbox.Box
}

// NewSpecService は、サービスを作る。
func NewSpecService(projects ProjectGuard, store Store, workloads Workloads, box *secretbox.Box) *SpecService {
	return &SpecService{projects: projects, store: store, workloads: workloads, box: box}
}

// WorkloadRef は、spec を使っているワークロード。
type WorkloadRef struct {
	// ID と Name は、ワークロードの ID と名前。
	ID   string `json:"id"`
	Name string `json:"name"`
	// Follow は、新しい版に自動で入れ替えるか。
	Follow bool `json:"follow"`
}

// View は、画面に出す spec 1 つ。環境変数と設定ファイルは、名前と場所だけ。
type View struct {
	// ID と Name と Version は、ID、名前、今の版。
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int    `json:"version"`
	// Image は、イメージ。
	Image string `json:"image"`
	// Command と Args は、起動のコマンドと引数。
	Command []string `json:"command"`
	Args    []string `json:"args"`
	// Ports は、ポート。DataPaths は、ボリュームをつなぐ場所。
	Ports     []runtime.Port `json:"ports"`
	DataPaths []string       `json:"data_paths"`
	// EnvNames と FilePaths は、環境変数の名前と、設定ファイルの場所。
	EnvNames  []string `json:"env_names"`
	FilePaths []string `json:"file_paths"`
	// Workloads は、使っているワークロード。
	Workloads []WorkloadRef `json:"workloads"`
	// UpdatedAt は、最後に版を作った時刻(RFC 3339)。
	UpdatedAt string `json:"updated_at"`
}

// List は、プロジェクトの spec を返す。
func (svc *SpecService) List(ctx context.Context, userID string, projectID string) ([]View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	specs, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	users, usersError := svc.store.Users(ctx, project.ID)
	if usersError != nil {
		return nil, apperror.Internal(usersError)
	}
	views := make([]View, 0, len(specs))
	for _, spec := range specs {
		view, viewError := svc.view(spec, users)
		if viewError != nil {
			return nil, viewError
		}
		views = append(views, view)
	}
	return views, nil
}

// Get は、spec を 1 つ返す。
func (svc *SpecService) Get(ctx context.Context, userID string, projectID string, specID string) (View, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return View{}, loadError
	}
	users, usersError := svc.store.Users(ctx, projectID)
	if usersError != nil {
		return View{}, apperror.Internal(usersError)
	}
	return svc.view(spec, users)
}

// Values は、spec の中身を、秘密の値も含めて返す(持ち主が直すときに使う)。
func (svc *SpecService) Values(ctx context.Context, userID string, projectID string, specID string) (runtime.SpecInput, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return runtime.SpecInput{}, loadError
	}
	return svc.open(spec)
}

// Create は、spec を作る。
func (svc *SpecService) Create(ctx context.Context, userID string, projectID string, name string, content runtime.SpecInput) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	trimmed, nameError := model.ValidateName(name)
	if nameError != nil {
		return View{}, apperror.InvalidRequest(nameError.Error())
	}
	sealed, template, sealError := svc.seal(content)
	if sealError != nil {
		return View{}, sealError
	}
	spec := repository.Spec{ID: ids.New(), ProjectID: project.ID, UserID: userID, Name: trimmed, Image: template.Image, Ciphertext: sealed}
	if createError := svc.store.Create(ctx, spec); createError != nil {
		return View{}, convert(createError)
	}
	return svc.Get(ctx, userID, project.ID, spec.ID)
}

// Delete は、どのワークロードも使っていない spec を消す。
func (svc *SpecService) Delete(ctx context.Context, userID string, projectID string, specID string) error {
	if _, loadError := svc.load(ctx, userID, projectID, specID); loadError != nil {
		return loadError
	}
	if deleteError := svc.store.Delete(ctx, specID); deleteError != nil {
		return convert(deleteError)
	}
	return nil
}

// load は、プロジェクトを確かめて、spec を読む。
func (svc *SpecService) load(ctx context.Context, userID string, projectID string, specID string) (repository.Spec, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return repository.Spec{}, projectError
	}
	spec, findError := svc.store.Find(ctx, project.ID, specID)
	if findError != nil {
		return repository.Spec{}, convert(findError)
	}
	return spec, nil
}

// open は、保存した中身を開いて、ひな形にする。移行で作った版は大きさを含むので、ここで除く。
func (svc *SpecService) open(spec repository.Spec) (runtime.SpecInput, error) {
	plain, openError := svc.box.Open(spec.Ciphertext)
	if openError != nil {
		return runtime.SpecInput{}, apperror.Conflict("spec_unreadable", "保存した設定を読めません。環境変数と設定ファイルを入れ直してください")
	}
	var content runtime.SpecInput
	if unmarshalError := json.Unmarshal(plain, &content); unmarshalError != nil {
		return runtime.SpecInput{}, apperror.Internal(unmarshalError)
	}
	return model.Template(content), nil
}

// seal は、中身をひな形にして、環境変数と設定ファイルを秘密の扱いにし、暗号化する。
func (svc *SpecService) seal(content runtime.SpecInput) ([]byte, runtime.SpecInput, error) {
	if content.Image == "" {
		return nil, runtime.SpecInput{}, apperror.InvalidRequest("イメージを入れてください")
	}
	template := model.Template(content)
	for index := range template.Env {
		template.Env[index].Secret = true
	}
	for index := range template.Files {
		template.Files[index].Secret = true
	}
	plain, marshalError := json.Marshal(template)
	if marshalError != nil {
		return nil, runtime.SpecInput{}, apperror.Internal(marshalError)
	}
	sealed, sealError := svc.box.Seal(plain)
	if sealError != nil {
		return nil, runtime.SpecInput{}, apperror.Internal(sealError)
	}
	return sealed, template, nil
}

// view は、spec を画面の形にする。
func (svc *SpecService) view(spec repository.Spec, users []repository.User) (View, error) {
	content, openError := svc.open(spec)
	if openError != nil {
		return View{}, openError
	}
	view := View{ID: spec.ID, Name: spec.Name, Version: spec.Version, Image: content.Image, Command: append([]string{}, content.Command...),
		Args: append([]string{}, content.Args...), Ports: append([]runtime.Port{}, content.Ports...), DataPaths: model.DataPaths(content),
		EnvNames: []string{}, FilePaths: []string{}, Workloads: []WorkloadRef{}, UpdatedAt: spec.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")}
	for _, env := range content.Env {
		view.EnvNames = append(view.EnvNames, env.Name)
	}
	for _, file := range content.Files {
		view.FilePaths = append(view.FilePaths, file.Path)
	}
	for _, user := range users {
		if user.SpecID == spec.ID {
			view.Workloads = append(view.Workloads, WorkloadRef{ID: user.WorkloadID, Name: user.Name, Follow: user.Follow})
		}
	}
	return view, nil
}

// convert は、保存先のエラーを、利用者に返すエラーにする。
func convert(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrNameTaken):
		return apperror.Conflict("name_taken", err.Error())
	case errors.Is(err, repository.ErrInUse):
		return apperror.Conflict("spec_in_use", "この spec を使っているワークロード、ジョブ、パイプラインがあるので、消せません")
	default:
		return apperror.Internal(err)
	}
}
