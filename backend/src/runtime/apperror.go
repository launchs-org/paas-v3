package runtime

import (
	"errors"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// ToAppError は、runtime のエラーを、利用者に返すエラーにする。
// 入力の誤り(400)、対象が無い(404)、今の状態と合わない(409)は、runtime の code と日本語の説明をそのまま使う。
// runtime に届かない、runtime が 5xx を返す、PaaS の鍵が通らないなどは、利用者のせいではないので 502 にして、詳細はログにだけ残す。
func ToAppError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apperror.As(err); ok {
		return err
	}
	var runtimeError *Error
	if !errors.As(err, &runtimeError) {
		return apperror.RuntimeUnavailable(err)
	}
	switch runtimeError.Status {
	case http.StatusBadRequest:
		details := make([]apperror.Detail, 0, len(runtimeError.Details))
		for _, detail := range runtimeError.Details {
			details = append(details, apperror.Detail{Field: detail.Field, Message: detail.Message})
		}
		return apperror.New(http.StatusBadRequest, runtimeCode(runtimeError, "invalid_request"), runtimeError.Message).WithDetails(details)
	case http.StatusNotFound:
		return apperror.NotFound()
	case http.StatusConflict:
		return apperror.Conflict(runtimeCode(runtimeError, "conflict"), runtimeError.Message)
	case http.StatusBadGateway:
		return apperror.New(http.StatusBadGateway, runtimeCode(runtimeError, "registry_unavailable"), runtimeError.Message)
	default:
		return apperror.RuntimeUnavailable(err)
	}
}

// runtimeCode は、runtime の code を返す(無ければ既定)。
func runtimeCode(runtimeError *Error, fallback string) string {
	if runtimeError.Code != "" {
		return runtimeError.Code
	}
	return fallback
}
