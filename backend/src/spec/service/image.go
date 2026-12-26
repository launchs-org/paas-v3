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

// OfWorkload は、ワークロードが使っている spec の ID を返す(無ければ空)。
func (svc *SpecService) OfWorkload(ctx context.Context, projectID string, workloadID string) (string, error) {
	users, usersError := svc.store.Users(ctx, projectID)
	if usersError != nil {
		return "", apperror.Internal(usersError)
	}
	for _, user := range users {
		if user.WorkloadID == workloadID {
			return user.SpecID, nil
		}
	}
	return "", nil
}

// PushImage は、spec のイメージを新しくして、その spec を使うワークロードを入れ替える(GitHub への push で呼ぶ)。
// 同じイメージの版がもうあれば、版は足さずに、まだその版になっていないものの入れ替えだけをやり直す。
// 入れ替えられなかったものがあっても残りは続けて、最初の原因を返す。
func (svc *SpecService) PushImage(ctx context.Context, userID string, projectID string, specID string, image string) error {
	spec, findError := svc.store.Find(ctx, projectID, specID)
	if findError != nil {
		return convert(findError)
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return openError
	}
	change := func(current *runtime.SpecInput) error {
		current.Image = image
		return nil
	}
	version := spec.Version
	if content.Image != image {
		added, addError := svc.addVersion(ctx, spec, change)
		if addError != nil {
			return addError
		}
		version = added
	}
	users, usersError := svc.store.Users(ctx, projectID)
	if usersError != nil {
		return apperror.Internal(usersError)
	}
	next := rollout{userID: userID, projectID: projectID, specID: specID, version: version, change: change}
	var firstError error
	for _, user := range users {
		// 反映済みのものには、重ねて送らない(やり直しのたびに、runtime の版が増えるため)。
		if user.SpecID != specID || !user.Follow || user.Applied >= version {
			continue
		}
		if _, replaceError := svc.replace(ctx, next, user.WorkloadID); replaceError != nil && firstError == nil {
			firstError = replaceError
		}
	}
	return firstError
}
