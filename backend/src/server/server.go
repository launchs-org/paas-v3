// Package server は、HTTP サーバーの組み立て(ルーター、共通の確認、見回り)を持つ。
package server

import (
	"context"
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// Registrar は、API をルーターに登録する controller。
type Registrar interface {
	Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler)
}

// Healthchecker は、依存先(DB と runtime)につながるかを確かめる。
type Healthchecker interface {
	Check(ctx context.Context) error
}

// New は、ルーターを作る。変更の要求は Origin を確かめる。
func New(origin func(http.Handler) http.Handler, requireUser func(http.Handler) http.Handler, health Healthchecker, registrars ...Registrar) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(writer http.ResponseWriter, request *http.Request) {
		checkContext, cancel := context.WithTimeout(request.Context(), 3*time.Second)
		defer cancel()
		if checkError := health.Check(checkContext); checkError != nil {
			httpx.WriteError(request.Context(), writer, checkError)
			return
		}
		_ = httpx.WriteJSON(writer, http.StatusOK, map[string]string{"status": "ok"}) //nolint:errcheck // 応答を書き始めた後の失敗は、打つ手が無い
	})
	for _, registrar := range registrars {
		registrar.Register(mux, requireUser)
	}
	return origin(securityHeaders(mux))
}

// securityHeaders は、応答に、基本の守りのヘッダーを付ける。
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(writer, request)
	})
}
