package controller

import (
	"net"
	"net/http"
	"net/netip"
	"strings"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// ClientIP は、要求の接続元の IP を取り出す。信頼できるプロキシから来たときだけ X-Forwarded-For を使う。
type ClientIP struct {
	// trusted は、X-Forwarded-For を信じる接続元。
	trusted []netip.Prefix
}

// NewClientIP は、IP を取り出す道具を作る。
func NewClientIP(trusted []netip.Prefix) *ClientIP { return &ClientIP{trusted: trusted} }

// Of は、接続元の IP の文字列を返す。
func (clientIP *ClientIP) Of(request *http.Request) string {
	host, _, splitError := net.SplitHostPort(request.RemoteAddr)
	if splitError != nil {
		host = request.RemoteAddr
	}
	remote, parseError := netip.ParseAddr(host)
	if parseError != nil || !clientIP.isTrusted(remote) {
		return host
	}
	forwarded := request.Header.Get("X-Forwarded-For")
	parts := strings.Split(forwarded, ",")
	for index := len(parts) - 1; index >= 0; index-- {
		candidate, candidateError := netip.ParseAddr(strings.TrimSpace(parts[index]))
		if candidateError != nil {
			continue
		}
		if !clientIP.isTrusted(candidate) {
			return candidate.String()
		}
	}
	return host
}

// isTrusted は、アドレスが信頼するプロキシの範囲か。
func (clientIP *ClientIP) isTrusted(address netip.Addr) bool {
	for _, prefix := range clientIP.trusted {
		if prefix.Contains(address) {
			return true
		}
	}
	return false
}

// OriginGuard は、変更の要求(POST など)の Origin が画面の origin と同じことを確かめる(CSRF の対策)。
// ブラウザは、変更の要求に必ず Origin を付けるので、無い要求と違う要求は断る。
func OriginGuard(publicOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch request.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(writer, request)
				return
			default:
			}
			// GitHub Actions の workflow からの知らせは、ブラウザではないので Origin を持たない(認証は OIDC の token)。
			// レジストリの token の口には、ノード(containerd)が先に POST を試す。403 ではなく 405 を返せば GET に切り替える。
			if strings.HasPrefix(request.URL.Path, "/api/v1/github/hooks/") || request.URL.Path == "/api/v1/registry/token" {
				next.ServeHTTP(writer, request)
				return
			}
			// CLI の認可の開始と受け取りは、ログインの前の端末が呼ぶ(Cookie を使わない)。
			// Authorization: Bearer の要求は、Cookie を見ずにトークンで認証する。他のサイトは、このヘッダーを勝手に付けられない(CORS を許していない)。
			if _, hasToken := bearerToken(request); hasToken || request.URL.Path == "/api/v1/cli/authorizations" || request.URL.Path == "/api/v1/cli/authorizations/token" {
				next.ServeHTTP(writer, request)
				return
			}
			if request.Header.Get("Origin") != publicOrigin {
				httpx.WriteError(request.Context(), writer, apperror.Forbidden("この操作は、画面からだけできます"))
				return
			}
			next.ServeHTTP(writer, request)
		})
	}
}

// RequireUser は、Cookie のセッションを確かめて、利用者を context に入れる。ログインしていなければ 401。
// 一時のパスワードでログインした人は、パスワードを変えるまで、変更とログアウト以外を使えない。
func (ctrl *AuthController) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		// トークンのヘッダーがある要求は、Cookie を見ない(Origin の確認を外しているため)。
		if value, hasToken := bearerToken(request); hasToken {
			ctrl.requireToken(writer, request, value, next)
			return
		}
		cookie, cookieError := request.Cookie(CookieName)
		if cookieError != nil {
			httpx.WriteError(request.Context(), writer, apperror.Unauthorized())
			return
		}
		user, authError := ctrl.useCase.Authenticate(request.Context(), cookie.Value)
		if authError != nil {
			httpx.WriteError(request.Context(), writer, authError)
			return
		}
		if user.MustChangePassword && !allowedBeforePasswordChange(request.URL.Path) {
			httpx.WriteError(request.Context(), writer, errPasswordChangeRequired())
			return
		}
		ctx := httpx.WithUser(request.Context(), httpx.User{ID: user.ID, Name: user.UserName, Role: user.Role, MustChangePassword: user.MustChangePassword})
		next.ServeHTTP(writer, request.WithContext(ctx))
	})
}

// allowedBeforePasswordChange は、パスワードの変更が済む前でも使える API か。
func allowedBeforePasswordChange(path string) bool {
	return path == "/api/v1/auth/me" || path == "/api/v1/auth/password" || path == "/api/v1/auth/logout"
}
