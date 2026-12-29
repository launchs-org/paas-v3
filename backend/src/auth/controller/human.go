package controller

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// HumanVerifier は、登録とログインの前に、人が操作しているかを確かめる(turnstile が満たす)。
type HumanVerifier interface {
	Verify(ctx context.Context, token string, ip string) (bool, error)
}

// UseHumanVerifier は、確認を使うようにする(組み立てのときに 1 回呼ぶ)。siteKey は画面に渡す公開の値。
func (ctrl *AuthController) UseHumanVerifier(verifier HumanVerifier, siteKey string) {
	ctrl.verifier = verifier
	ctrl.siteKey = siteKey
}

// requireHuman は、確認を使う設定のときに、通っていない要求を断る。
// パスワードを確かめる前に呼ぶ(総当たりで、パスワードの正誤が分からないようにするため)。
func (ctrl *AuthController) requireHuman(request *http.Request, token string) error {
	if ctrl.verifier == nil {
		return nil
	}
	passed, verifyError := ctrl.verifier.Verify(request.Context(), token, ctrl.clientIP.Of(request))
	if verifyError != nil {
		// 確かめられないときは通さない。原因は利用者に出さず、ログに残す(秘密の鍵と token は含まない)。
		slog.ErrorContext(request.Context(), "turnstile の確認に失敗しました", "error", verifyError)
		return apperror.New(http.StatusServiceUnavailable, "verification_unavailable", "確認のサービスに接続できません。少し待ってから、もう一度試してください")
	}
	if !passed {
		return apperror.New(http.StatusForbidden, "verification_failed", "人による操作の確認ができませんでした。もう一度試してください")
	}
	return nil
}
