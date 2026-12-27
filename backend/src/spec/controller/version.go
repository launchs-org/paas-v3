package controller

import (
	"net/http"
	"strconv"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// versions は、spec の版の一覧を返す。
func (ctrl *SpecController) versions(writer http.ResponseWriter, request *http.Request, at target) error {
	versions, listError := ctrl.useCase.Versions(request.Context(), at.userID, at.projectID, at.specID)
	if listError != nil {
		return listError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": versions})
}

// restore は、古い版の中身で、新しい版を作る。
func (ctrl *SpecController) restore(writer http.ResponseWriter, request *http.Request, at target) error {
	version, parseError := strconv.Atoi(at.version)
	if parseError != nil || version < 1 {
		return apperror.InvalidRequest("版の番号は 1 以上にしてください")
	}
	result, restoreError := ctrl.useCase.Restore(request.Context(), at.userID, at.projectID, at.specID, version)
	if restoreError != nil {
		return restoreError
	}
	return httpx.WriteJSON(writer, http.StatusAccepted, result)
}

// ofWorkload は、ワークロードの版の状態と、上書きを返す。
func (ctrl *SpecController) ofWorkload(writer http.ResponseWriter, request *http.Request, at target) error {
	view, viewError := ctrl.useCase.OfWorkloadView(request.Context(), at.userID, at.projectID, at.workloadID)
	if viewError != nil {
		return viewError
	}
	return httpx.WriteJSON(writer, http.StatusOK, view)
}

// autoUpdate は、自動の入れ替えを切り替える。
func (ctrl *SpecController) autoUpdate(writer http.ResponseWriter, request *http.Request, at target) error {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	if setError := ctrl.useCase.SetAutoUpdate(request.Context(), at.userID, at.projectID, at.workloadID, body.Enabled); setError != nil {
		return setError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}
