package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/github/model"
)

// ActionsVerifier は、GitHub Actions の OIDC token の確認(client.ActionsVerifier が満たす)。
type ActionsVerifier interface {
	Verify(ctx context.Context, token string) (model.ActionsClaims, error)
}

// HookService は、workflow からの「ビルドが終わった」知らせを受ける。
type HookService struct {
	// verifier は、token の確認。links は、結び付けの保存先。instanceID は、この PaaS の ID。clock は、今の時刻。
	verifier   ActionsVerifier
	links      LinkStore
	instanceID string
	clock      func() time.Time
}

// NewHookService は、サービスを作る。
func NewHookService(verifier ActionsVerifier, links LinkStore, instanceID string, clock func() time.Time) *HookService {
	return &HookService{verifier: verifier, links: links, instanceID: instanceID, clock: clock}
}

// Notify は、知らせを受け付ける。署名、発行者、宛先(audience)、期限、リポジトリの番号、workflow のパス、ブランチを確かめ、
// 該当する結び付けを「すぐ見回る」対象にするだけで、状態は書き換えない(入れ替えは、見回りが GitHub の実行を読んで行う)。
// 認められない token と、該当する結び付けが無い token は、区別せず 401 にする(結び付けの有無を、外から探れないようにするため)。
func (svc *HookService) Notify(ctx context.Context, token string) error {
	claims, verifyError := svc.verifier.Verify(ctx, token)
	if verifyError != nil {
		slog.WarnContext(ctx, "workflow の知らせを認められませんでした", "error", verifyError.Error())
		return apperror.Unauthorized()
	}
	branch, managed := claims.ManagedBranch(svc.instanceID)
	if !managed {
		slog.WarnContext(ctx, "この PaaS の workflow ではない知らせを断りました", "repository_id", claims.RepositoryID)
		return apperror.Unauthorized()
	}
	marked, markError := svc.links.MarkNotified(ctx, claims.RepositoryID, branch, svc.clock())
	if markError != nil {
		return apperror.Internal(markError)
	}
	if marked == 0 {
		return apperror.Unauthorized()
	}
	return nil
}
