// Package httpx は、controller が共通で使う HTTP の道具(JSON の読み書き、エラーの返し方、ログイン中の利用者の受け渡し)を持つ。
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"

	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// maxBodyBytes は、要求の本文の上限。env と files が 1MiB までなので、余裕を持たせる。
const maxBodyBytes = 2 << 20

// Handler は、エラーを返せる HTTP の処理。Wrap で http.HandlerFunc にする。
type Handler func(writer http.ResponseWriter, request *http.Request) error

// Wrap は、Handler が返したエラーを、API のエラーの形で返す http.HandlerFunc にする。
// 想定外のエラーは、詳細をログにだけ残し、利用者には汎用の文を返す。
func Wrap(handler Handler) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if handleError := handler(writer, request); handleError != nil {
			WriteError(request.Context(), writer, handleError)
		}
	}
}

// errorBody は、エラーの応答の本文。
type errorBody struct {
	Error errorPayload `json:"error"`
}

// errorPayload は、エラーの中身。
type errorPayload struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details []apperror.Detail `json:"details,omitempty"`
}

// WriteError は、エラーを JSON で返す。apperror でないものは 500 にする。
func WriteError(ctx context.Context, writer http.ResponseWriter, err error) {
	apiError, ok := apperror.As(err)
	if !ok {
		apiError = apperror.Internal(err)
	}
	if apiError.Status >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "処理に失敗しました", "code", apiError.Code, "error", apiError.Error())
	}
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.WriteHeader(apiError.Status)
	_ = json.NewEncoder(writer).Encode(errorBody{Error: errorPayload{Code: apiError.Code, Message: apiError.Message, Details: apiError.Details}}) // 応答を書き始めた後の失敗は、打つ手が無い
}

// WriteJSON は、状態と本文を JSON で返す。
func WriteJSON(writer http.ResponseWriter, status int, body any) error {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if body == nil {
		return nil
	}
	if encodeError := json.NewEncoder(writer).Encode(body); encodeError != nil {
		return apperror.Internal(encodeError)
	}
	return nil
}

// WriteSecretJSON は、秘密の値を含む本文を、キャッシュさせずに返す。
func WriteSecretJSON(writer http.ResponseWriter, status int, body any) error {
	writer.Header().Set("Cache-Control", "no-store")
	return WriteJSON(writer, status, body)
}

// DecodeJSON は、要求の本文を JSON として読む。知らない項目、余分な内容、大きすぎる本文は 400 にする。
func DecodeJSON(request *http.Request, destination any) error {
	if request.Body == nil {
		return apperror.InvalidRequest("本文が空です")
	}
	decoder := json.NewDecoder(io.LimitReader(request.Body, maxBodyBytes+1))
	decoder.DisallowUnknownFields()
	if decodeError := decoder.Decode(destination); decodeError != nil {
		return apperror.InvalidRequest("入力の形が正しくありません")
	}
	if decoder.More() {
		return apperror.InvalidRequest("入力の形が正しくありません")
	}
	return nil
}

// DecodeOptionalJSON は、本文が空でもよい要求の本文を読む。
func DecodeOptionalJSON(request *http.Request, destination any) error {
	if request.ContentLength == 0 {
		return nil
	}
	if decodeError := DecodeJSON(request, destination); decodeError != nil {
		if errors.Is(decodeError, io.EOF) {
			return nil
		}
		return decodeError
	}
	return nil
}

// userKey は、context に入れるログイン中の利用者のキー(他のパッケージの値と衝突させないため、独自の型にする)。
type userKey struct{}

// User は、ログイン中の利用者。認証の middleware が context に入れる。
type User struct {
	// ID は、利用者の ID。
	ID string
	// Name は、ユーザー名。
	Name string
	// Role は、user か admin。
	Role string
	// MustChangePassword は、パスワードの変更が要るか。
	MustChangePassword bool
	// Token は、API トークンで認証したときの中身。画面のログインなら nil。
	Token *TokenAccess
}

// TokenAccess は、API トークンに許された範囲。
type TokenAccess struct {
	// Name と Scope は、トークンの名前と権限(read か write)。
	Name  string
	Scope string
	// ProjectIDs は、対象のプロジェクト。空は全部。
	ProjectIDs []string
	// ExpiresAt は、期限(RFC 3339)。空は無期限。
	ExpiresAt string
}

// Sees は、このプロジェクトを見せてよいか(対象を絞ったトークンには、ほかを出さない)。
func (user User) Sees(projectID string) bool {
	return user.Token == nil || len(user.Token.ProjectIDs) == 0 || slices.Contains(user.Token.ProjectIDs, projectID)
}

// WithUser は、利用者を入れた context を返す。
func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

// UserFrom は、context からログイン中の利用者を取り出す。ログインしていなければ 401 のエラー。
func UserFrom(ctx context.Context) (User, error) {
	user, ok := ctx.Value(userKey{}).(User)
	if !ok {
		return User{}, apperror.Unauthorized()
	}
	return user, nil
}
