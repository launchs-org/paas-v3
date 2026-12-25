package controller

import (
	"context"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
	"github.com/launchs-org/paas-v3/src/github/model"
	"github.com/launchs-org/paas-v3/src/github/service"
	workloadmodel "github.com/launchs-org/paas-v3/src/workload/model"
)

// LinkUseCase は、controller が使う手順(service が満たす)。
type LinkUseCase interface {
	Create(ctx context.Context, userID string, projectID string, input service.CreateInput) (service.View, error)
	List(ctx context.Context, userID string, projectID string) ([]service.View, error)
	Get(ctx context.Context, userID string, projectID string, linkID string) (service.View, error)
	SetAutoUpdate(ctx context.Context, userID string, projectID string, linkID string, autoUpdate bool) (service.View, error)
	Retry(ctx context.Context, userID string, projectID string, linkID string) (service.View, error)
	Unlink(ctx context.Context, userID string, projectID string, linkID string) error
}

// LinkController は、結び付けの API の入口。
type LinkController struct {
	// useCase は、手順。
	useCase LinkUseCase
}

// NewLinkController は、controller を作る。
func NewLinkController(useCase LinkUseCase) *LinkController {
	return &LinkController{useCase: useCase}
}

// Register は、API を登録する。
func (ctrl *LinkController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	route := func(pattern string, handler httpx.Handler) {
		mux.Handle(pattern, requireUser(httpx.Wrap(handler)))
	}
	base := "/api/v1/projects/{project_id}/github/links"
	route("POST "+base, ctrl.create)
	route("GET "+base, ctrl.list)
	route("GET "+base+"/{link_id}", ctrl.get)
	route("PATCH "+base+"/{link_id}", ctrl.update)
	route("POST "+base+"/{link_id}/retry", ctrl.retry)
	route("DELETE "+base+"/{link_id}", ctrl.unlink)
}

// createBody は、結び付けを作る本文(画面の質問の答え)。
type createBody struct {
	// Repository と Branch は、質問 1(リポジトリ)。
	Repository string `json:"repository"`
	Branch     string `json:"branch"`
	// Name は、ワークロードの名前。
	Name string `json:"name"`
	// Folder は、質問 2(フォルダ)。Method と Dockerfile は、質問 3(組み立て方)。
	Folder     string `json:"folder"`
	Method     string `json:"method"`
	Dockerfile string `json:"dockerfile"`
	// Env は、質問 4(.env)。Files は、質問 5(設定ファイル)。
	Env   []model.EnvVar `json:"env"`
	Files []model.File   `json:"files"`
	// Public は、質問 6(外への公開)。Internal は、質問 7(内部の通信)。Data は、質問 8(データ)。
	Public   *model.PublicAccess   `json:"public"`
	Internal *model.InternalAccess `json:"internal"`
	Data     []model.Data          `json:"data"`
	// CPU はコアの数、MemoryMB はメモリ(MB)。省くと既定(0.25 コア、256 MB)。
	CPU      float64 `json:"cpu"`
	MemoryMB int     `json:"memory_mb"`
	// Count は、最初に動かす台数(省くと 1)。
	Count int `json:"count"`
	// Launch は、ビルドの後にすること(workload、job、spec)。Command は、job のときのコマンド。
	Launch  string `json:"launch"`
	Command string `json:"command"`
	// AutoUpdate は、push のたびに入れ替えるか(省くと true)。
	AutoUpdate *bool `json:"auto_update"`
}

// toInput は、本文を service の入力にする。
func (body createBody) toInput() service.CreateInput {
	setup := model.Setup{Name: body.Name, Folder: body.Folder, Method: model.BuildMethod(body.Method), Dockerfile: body.Dockerfile, Env: body.Env, Files: body.Files,
		Public: body.Public, Internal: body.Internal, Data: body.Data, CPUMillis: workloadmodel.CoresToMillis(body.CPU), MemoryMB: body.MemoryMB, Count: body.Count, Launch: body.Launch, Command: body.Command}
	return service.CreateInput{Repository: body.Repository, Branch: body.Branch, Setup: setup, AutoUpdate: body.AutoUpdate == nil || *body.AutoUpdate}
}

// create は、結び付けを作る。
func (ctrl *LinkController) create(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	var body createBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	view, createError := ctrl.useCase.Create(request.Context(), userID, request.PathValue("project_id"), body.toInput())
	if createError != nil {
		return createError
	}
	return httpx.WriteJSON(writer, http.StatusCreated, view)
}

// list は、プロジェクトの結び付けを返す。
func (ctrl *LinkController) list(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	views, listError := ctrl.useCase.List(request.Context(), userID, request.PathValue("project_id"))
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": views})
}

// get は、結び付けを 1 つ返す。
func (ctrl *LinkController) get(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	view, getError := ctrl.useCase.Get(request.Context(), userID, request.PathValue("project_id"), request.PathValue("link_id"))
	if getError != nil {
		return getError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// updateBody は、結び付けを変える本文。
type updateBody struct {
	// AutoUpdate は、push のたびに入れ替えるか。
	AutoUpdate *bool `json:"auto_update"`
}

// update は、自動更新を切り替える。
func (ctrl *LinkController) update(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	var body updateBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	if body.AutoUpdate == nil {
		return invalid("auto_update を指定してください")
	}
	view, setError := ctrl.useCase.SetAutoUpdate(request.Context(), userID, request.PathValue("project_id"), request.PathValue("link_id"), *body.AutoUpdate)
	if setError != nil {
		return setError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// retry は、失敗した結び付けをやり直す。
func (ctrl *LinkController) retry(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	view, retryError := ctrl.useCase.Retry(request.Context(), userID, request.PathValue("project_id"), request.PathValue("link_id"))
	if retryError != nil {
		return retryError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// unlink は、結び付けを解除する(ワークロードと、リポジトリの workflow は残る)。
func (ctrl *LinkController) unlink(writer http.ResponseWriter, request *http.Request) error {
	userID, userError := userOf(request)
	if userError != nil {
		return userError
	}
	if unlinkError := ctrl.useCase.Unlink(request.Context(), userID, request.PathValue("project_id"), request.PathValue("link_id")); unlinkError != nil {
		return unlinkError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// invalid は、入力の誤り(400)のエラーを作る。
func invalid(message string) error { return apperror.InvalidRequest(message) }
