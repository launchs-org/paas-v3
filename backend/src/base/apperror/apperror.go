// Package apperror は、API が利用者に返すエラーの型を持つ。
// 層をまたいで「何が悪かったか」を運ぶために使い、HTTP の状態と code への対応は、ここだけが持つ。
package apperror

import (
	"errors"
	"net/http"
)

// Detail は、入力の誤りの項目ごとの理由。
type Detail struct {
	// Field は、誤りのある項目の場所(例: env[0].name)。
	Field string `json:"field"`
	// Message は、理由。
	Message string `json:"message"`
}

// Error は、利用者に返すエラー1つ。HTTP の状態、変わらない code、人が読む文、項目ごとの理由を持つ。
type Error struct {
	// Status は、HTTP の状態。
	Status int
	// Code は、画面やスクリプトが判断に使う、変わらない文字列。
	Code string
	// Message は、人が読む日本語の文。秘密の値を入れない。
	Message string
	// Details は、入力の誤りの項目ごとの理由(無ければ空)。
	Details []Detail
	// cause は、ログのために持つ元のエラー(利用者には返さない)。
	cause error
}

// Error は、error インターフェースの実装。
func (apiError *Error) Error() string {
	if apiError.cause != nil {
		return apiError.Message + ": " + apiError.cause.Error()
	}
	return apiError.Message
}

// Unwrap は、元のエラーを返す(errors.Is と errors.As のため)。
func (apiError *Error) Unwrap() error { return apiError.cause }

// WithCause は、ログに残す元のエラーを付けた写しを返す。
func (apiError *Error) WithCause(cause error) *Error {
	copied := *apiError
	copied.cause = cause
	return &copied
}

// WithDetails は、項目ごとの理由を付けた写しを返す。
func (apiError *Error) WithDetails(details []Detail) *Error {
	copied := *apiError
	copied.Details = details
	return &copied
}

// New は、エラーを作る。
func New(status int, code string, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// InvalidRequest は、入力が不正(400)。
func InvalidRequest(message string) *Error {
	return New(http.StatusBadRequest, "invalid_request", message)
}

// IsInvalidRequest は、入力の誤り(400)として断られたかを返す。同じ入力を送り直しても、結果は変わらない。
func IsInvalidRequest(err error) bool {
	var apiError *Error
	return errors.As(err, &apiError) && apiError.Status == http.StatusBadRequest
}

// Rejected は、400 で、画面や CLI が種類を見分けられる code を持つエラー。
func Rejected(code string, message string) *Error {
	return New(http.StatusBadRequest, code, message)
}

// Unauthorized は、ログインが必要か、ログインに失敗した(401)。理由は区別しない。
func Unauthorized() *Error {
	return New(http.StatusUnauthorized, "unauthorized", "ログインが必要です")
}

// Forbidden は、権限が無い(403)。
func Forbidden(message string) *Error {
	return New(http.StatusForbidden, "forbidden", message)
}

// NotFound は、対象が無いか、他人のもの(404)。有無を区別させない。
func NotFound() *Error {
	return New(http.StatusNotFound, "not_found", "見つかりません")
}

// Conflict は、今の状態と合わない(409)。
func Conflict(code string, message string) *Error {
	return New(http.StatusConflict, code, message)
}

// TooManyRequests は、回数の超過(429)。
func TooManyRequests(message string) *Error {
	return New(http.StatusTooManyRequests, "rate_limited", message)
}

// Internal は、想定外の失敗(500)。利用者には詳細を返さない。
func Internal(cause error) *Error {
	return New(http.StatusInternalServerError, "internal_error", "処理できませんでした。しばらくしてからやり直してください").WithCause(cause)
}

// NotSupported は、実行基盤が対応していないため、まだ使えない(501)。
func NotSupported(message string) *Error {
	return New(http.StatusNotImplemented, "not_available", message)
}

// RuntimeUnavailable は、実行基盤に問い合わせられない(502)。
func RuntimeUnavailable(cause error) *Error {
	return New(http.StatusBadGateway, "runtime_unavailable", "アプリを動かす基盤につながりません。しばらくしてからやり直してください").WithCause(cause)
}

// As は、エラーの連なりから *Error を取り出す。無ければ false。
func As(err error) (*Error, bool) {
	var apiError *Error
	if errors.As(err, &apiError) {
		return apiError, true
	}
	return nil, false
}
