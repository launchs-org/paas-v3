package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/runtime"
)

// Content は、spec の名前と今の版の中身(秘密の値を含む)を返す。持ち主の確認は、呼ぶ側がプロジェクトで済ませる(見回りからも使うため)。
func (svc *SpecService) Content(ctx context.Context, projectID string, specID string) (string, runtime.SpecInput, error) {
	spec, findError := svc.store.Find(ctx, projectID, specID)
	if findError != nil {
		return "", runtime.SpecInput{}, convert(findError)
	}
	content, openError := svc.open(spec)
	return spec.Name, content, openError
}
