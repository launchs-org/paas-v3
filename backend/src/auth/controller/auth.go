// Package controller は、認証の HTTP の入口(登録、ログイン、ログアウト、パスワードの変更)と、
// 全部の API が使う確認(Origin、ログイン、パスワード変更の強制)を持つ。
package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/auth/service"
	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/httpx"
)

// CookieName は、セッションの Cookie の名前。
const CookieName = "launchs_session"

// AuthUseCase は、controller が使う認証の手順(service が満たす)。
type AuthUseCase interface {
	Signup(ctx context.Context, credentials service.Credentials, client service.Client) (service.LoggedIn, error)
	Login(ctx context.Context, credentials service.Credentials, client service.Client) (service.LoggedIn, error)
	Logout(ctx context.Context, token string) error
	Authenticate(ctx context.Context, token string) (model.User, error)
	ChangePassword(ctx context.Context, userID string, currentPassword string, newPassword string, currentToken string) error
	History(ctx context.Context, userID string) ([]service.HistoryEntry, error)
	SignupMode() string
}

// AuthController は、認証の HTTP の入口。
type AuthController struct {
	// useCase は、認証の手順。
	useCase AuthUseCase
	// secureCookie は、Cookie に Secure を付けるか。
	secureCookie bool
	// clientIP は、接続元の IP を取り出す。
	clientIP *ClientIP
	// publicURL は、画面が公開 URL を組み立てるのに使う設定。
	publicURL PublicURL
	// tokens は、API トークンの認証。UseTokens で入れる。
	tokens TokenAuthenticator
	// verifier は、人が操作しているかの確認。UseHumanVerifier で入れる(nil なら確認しない)。
	verifier HumanVerifier
	// siteKey は、確認の widget を画面に出すための公開の値。
	siteKey string
}

// PublicURL は、公開 URL(<名前>-run.<ドメイン>)の組み立てに要る、起動の設定。
// 画面は、backend と同じ値を二重に設定せず、ここから読む。
type PublicURL struct {
	// AppDomain は、公開 URL の後ろの部分。Scheme は、http か https。
	AppDomain string
	Scheme    string
}

// NewAuthController は、controller を作る。
func NewAuthController(useCase AuthUseCase, secureCookie bool, clientIP *ClientIP, publicURL PublicURL) *AuthController {
	return &AuthController{useCase: useCase, secureCookie: secureCookie, clientIP: clientIP, publicURL: publicURL}
}

// Register は、認証の API をルーターに登録する。ログインが要らないものは、ここで登録する。
func (ctrl *AuthController) Register(mux *http.ServeMux, requireUser func(http.Handler) http.Handler) {
	mux.HandleFunc("GET /api/v1/auth/config", httpx.Wrap(ctrl.config))
	mux.HandleFunc("POST /api/v1/auth/signup", httpx.Wrap(ctrl.signup))
	mux.HandleFunc("POST /api/v1/auth/login", httpx.Wrap(ctrl.login))
	mux.HandleFunc("POST /api/v1/auth/logout", httpx.Wrap(ctrl.logout))
	mux.Handle("GET /api/v1/auth/me", requireUser(httpx.Wrap(ctrl.me)))
	mux.Handle("POST /api/v1/auth/password", requireUser(httpx.Wrap(ctrl.changePassword)))
	mux.Handle("GET /api/v1/auth/login-history", requireUser(httpx.Wrap(ctrl.history)))
}

// credentialsBody は、登録とログインの本文。
type credentialsBody struct {
	UserName       string `json:"user_name"`
	Password       string `json:"password"`
	InvitationCode string `json:"invitation_code"`
	// TurnstileToken は、画面の確認の widget が返した値(確認を使う環境だけ)。
	TurnstileToken string `json:"turnstile_token"`
}

// userBody は、利用者の応答。パスワードのハッシュは出さない。
type userBody struct {
	ID                 string `json:"id"`
	UserName           string `json:"user_name"`
	Role               string `json:"role"`
	MustChangePassword bool   `json:"must_change_password"`
	// Token は、API トークンで呼んだときだけ入る。
	Token *tokenAccessBody `json:"token,omitempty"`
}

// tokenAccessBody は、呼んでいるトークンの範囲。expires_at が空なら無期限。
type tokenAccessBody struct {
	Name       string   `json:"name"`
	Scope      string   `json:"scope"`
	ProjectIDs []string `json:"project_ids"`
	ExpiresAt  string   `json:"expires_at"`
}

// toUserBody は、利用者を応答の形にする。
func toUserBody(user model.User) userBody {
	return userBody{ID: user.ID, UserName: user.UserName, Role: user.Role, MustChangePassword: user.MustChangePassword}
}

// config は、登録の受け付け方と、公開 URL の組み立て方を返す(画面が招待コードの欄と、公開 URL の見本を出すため)。
func (ctrl *AuthController) config(writer http.ResponseWriter, _ *http.Request) error {
	return httpx.WriteJSON(writer, http.StatusOK, map[string]string{"signup_mode": ctrl.useCase.SignupMode(), "app_domain": ctrl.publicURL.AppDomain, "url_scheme": ctrl.publicURL.Scheme, "turnstile_site_key": ctrl.siteKey})
}

// signup は、登録して、ログインした状態にする。
func (ctrl *AuthController) signup(writer http.ResponseWriter, request *http.Request) error {
	var body credentialsBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	if humanError := ctrl.requireHuman(request, body.TurnstileToken); humanError != nil {
		return humanError
	}
	logged, signupError := ctrl.useCase.Signup(request.Context(), service.Credentials{UserName: body.UserName, Password: body.Password, InvitationCode: body.InvitationCode}, ctrl.client(request))
	if signupError != nil {
		return signupError
	}
	ctrl.setCookie(writer, logged.Token, logged.ExpiresAt)
	return httpx.WriteSecretJSON(writer, http.StatusCreated, toUserBody(logged.User))
}

// login は、ログインする。
func (ctrl *AuthController) login(writer http.ResponseWriter, request *http.Request) error {
	var body credentialsBody
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	if humanError := ctrl.requireHuman(request, body.TurnstileToken); humanError != nil {
		return humanError
	}
	logged, loginError := ctrl.useCase.Login(request.Context(), service.Credentials{UserName: body.UserName, Password: body.Password}, ctrl.client(request))
	if loginError != nil {
		return loginError
	}
	ctrl.setCookie(writer, logged.Token, logged.ExpiresAt)
	return httpx.WriteSecretJSON(writer, http.StatusOK, toUserBody(logged.User))
}

// logout は、セッションを消して、Cookie を消す。
func (ctrl *AuthController) logout(writer http.ResponseWriter, request *http.Request) error {
	if cookie, cookieError := request.Cookie(CookieName); cookieError == nil {
		if logoutError := ctrl.useCase.Logout(request.Context(), cookie.Value); logoutError != nil {
			return logoutError
		}
	}
	ctrl.setCookie(writer, "", time.Unix(0, 0))
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// me は、ログイン中の利用者を返す。
func (ctrl *AuthController) me(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	body := userBody{ID: user.ID, UserName: user.Name, Role: user.Role, MustChangePassword: user.MustChangePassword}
	if user.Token != nil {
		body.Token = &tokenAccessBody{Name: user.Token.Name, Scope: user.Token.Scope, ProjectIDs: append([]string{}, user.Token.ProjectIDs...), ExpiresAt: user.Token.ExpiresAt}
	}
	return httpx.WriteSecretJSON(writer, http.StatusOK, body)
}

// changePassword は、パスワードを変える。
func (ctrl *AuthController) changePassword(writer http.ResponseWriter, request *http.Request) error {
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if decodeError := httpx.DecodeJSON(request, &body); decodeError != nil {
		return decodeError
	}
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	token := ""
	if cookie, cookieError := request.Cookie(CookieName); cookieError == nil {
		token = cookie.Value
	}
	if changeError := ctrl.useCase.ChangePassword(request.Context(), user.ID, body.CurrentPassword, body.NewPassword, token); changeError != nil {
		return changeError
	}
	writer.WriteHeader(http.StatusNoContent)
	return nil
}

// history は、本人のログイン履歴を返す。
func (ctrl *AuthController) history(writer http.ResponseWriter, request *http.Request) error {
	user, userError := httpx.UserFrom(request.Context())
	if userError != nil {
		return userError
	}
	entries, historyError := ctrl.useCase.History(request.Context(), user.ID)
	if historyError != nil {
		return historyError
	}
	items := make([]map[string]string, 0, len(entries))
	for _, entry := range entries {
		items = append(items, map[string]string{"kind": entry.Kind, "result": entry.Result, "reason": entry.Reason, "ip": entry.IP,
			"user_agent": entry.UserAgent, "occurred_at": entry.OccurredAt})
	}
	return httpx.WriteJSON(writer, http.StatusOK, map[string]any{"items": items})
}

// client は、要求の接続元を返す。
func (ctrl *AuthController) client(request *http.Request) service.Client {
	return service.Client{IP: ctrl.clientIP.Of(request), UserAgent: truncate(request.UserAgent(), 300)}
}

// setCookie は、セッションの Cookie を設定する(値が空なら消す)。JavaScript から読めず、他のサイトからの送信には付かない。
func (ctrl *AuthController) setCookie(writer http.ResponseWriter, token string, expiresAt time.Time) {
	// Secure は画面が https のときだけ付ける(開発の http でも動かすため)。HttpOnly と SameSite は常に付く。
	cookie := &http.Cookie{Name: CookieName, Value: token, Path: "/", HttpOnly: true, Secure: ctrl.secureCookie, SameSite: http.SameSiteLaxMode, Expires: expiresAt} //nolint:gosec // Secure を、画面の https のときだけ付ける設定にしているため
	if token == "" {
		cookie.MaxAge = -1
	}
	http.SetCookie(writer, cookie)
}

// truncate は、長すぎる文字列を切る(User-Agent で DB を膨らませないため)。
func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	return text[:limit]
}

// errPasswordChangeRequired は、パスワードの変更が済むまで他の操作ができないときのエラー。
func errPasswordChangeRequired() *apperror.Error {
	return apperror.New(http.StatusForbidden, "password_change_required", "先にパスワードを変更してください")
}
