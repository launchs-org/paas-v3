package controller

import (
	"net/http"

	"github.com/launchs-org/paas-v3/src/apitoken/model"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// start は、CLI の認可を始める。
func (ctrl *TokenController) start(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		ClientName string `json:"client_name"`
	}
	if decodeError := httpx.DecodeOptionalJSON(request, &body); decodeError != nil {
		return decodeError
	}
	started, startError := ctrl.useCase.Start(request.Context(), body.ClientName, ctrl.clientIP(request))
	if startError != nil {
		return startError
	}
	return httpx.WriteSecretJSON(writer, http.StatusCreated, map[string]any{
		"device_code": started.DeviceCode, "user_code": started.UserCode, "verification_url": started.URL,
		"expires_in": int(model.AuthorizationTTL.Seconds()), "interval": int(model.PollInterval.Seconds()),
	})
}

// exchange は、CLI がトークンを受け取る。
func (ctrl *TokenController) exchange(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		DeviceCode string `json:"device_code"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	issued, exchangeError := ctrl.useCase.Exchange(request.Context(), body.DeviceCode)
	if exchangeError != nil {
		return exchangeError
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, toBody(issued.Token, issued.Value))
}

// pending は、許可の画面に出す、認可の中身を返す。
func (ctrl *TokenController) pending(writer http.ResponseWriter, request *http.Request) error {
	authorization, pendingError := ctrl.useCase.Pending(request.Context(), request.PathValue("user_code"))
	if pendingError != nil {
		return pendingError
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{
		"user_code": authorization.UserCode, "client_name": authorization.ClientName, "ip": authorization.IP, "expires_at": authorization.ExpiresAt,
	})
}

// approve は、認可を許可する。
func (ctrl *TokenController) approve(writer http.ResponseWriter, request *http.Request) error {
	var body grantBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	if approveError := ctrl.useCase.Approve(request.Context(), user.ID, request.PathValue("user_code"), body.grant()); approveError != nil {
		return approveError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// deny は、認可を拒否する。
func (ctrl *TokenController) deny(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	if denyError := ctrl.useCase.Deny(request.Context(), user.ID, request.PathValue("user_code")); denyError != nil {
		return denyError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}
