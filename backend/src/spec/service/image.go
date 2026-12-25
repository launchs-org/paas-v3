package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/repository"
)

// addVersion は、今の版に変更を当てた、新しい版を保存して、番号を返す。
func (svc *SpecService) addVersion(ctx context.Context, spec repository.Spec, change func(content *runtime.SpecInput) error) (int, error) {
	content, openError := svc.open(spec)
	if openError != nil {
		return 0, openError
	}
	if changeError := change(&content); changeError != nil {
		return 0, apperror.InvalidRequest(changeError.Error())
	}
	sealed, template, sealError := svc.seal(content)
	if sealError != nil {
		return 0, sealError
	}
	version, addError := svc.store.AddVersion(ctx, spec.ID, template.Image, sealed)
	if addError != nil {
		return 0, convert(addError)
	}
	return version, nil
}

// PushImage は、ワークロードの spec のイメージを新しくして、その spec を使うワークロードを入れ替える(GitHub への push で呼ぶ)。
// ワークロードに spec が無ければ false を返し、何もしない。同じイメージの版がもうあれば、版は足さずに入れ替えだけをやり直す。
// 入れ替えられなかったものがあれば、最初の原因を返す。
func (svc *SpecService) PushImage(ctx context.Context, userID string, projectID string, workloadID string, image string) (bool, error) {
	users, usersError := svc.store.Users(ctx, projectID)
	if usersError != nil {
		return false, apperror.Internal(usersError)
	}
	specID := ""
	for _, user := range users {
		if user.WorkloadID == workloadID {
			specID = user.SpecID
		}
	}
	if specID == "" {
		return false, nil
	}
	spec, findError := svc.store.Find(ctx, projectID, specID)
	if findError != nil {
		return false, convert(findError)
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return false, openError
	}
	change := func(current *runtime.SpecInput) error {
		current.Image = image
		return nil
	}
	version := spec.Version
	if content.Image != image {
		added, addError := svc.addVersion(ctx, spec, change)
		if addError != nil {
			return false, addError
		}
		version = added
	}
	next := rollout{userID: userID, projectID: projectID, specID: specID, version: version, change: change}
	for _, user := range users {
		if user.SpecID == specID && user.Follow {
			if _, replaceError := svc.replace(ctx, next, user.WorkloadID); replaceError != nil {
				return true, replaceError
			}
		}
	}
	return true, nil
}
