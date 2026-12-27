package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/model"
	"github.com/launchs-org/paas-v3/src/spec/repository"
)

// addVersion は、最新の版に変更を当てた、新しい版を保存して、番号を返す。
func (svc *SpecService) addVersion(ctx context.Context, spec repository.Spec, change func(content *runtime.SpecInput) error, meta repository.NewVersion) (int, error) {
	content, openError := svc.open(spec)
	if openError != nil {
		return 0, openError
	}
	if changeError := change(&content); changeError != nil {
		return 0, apperror.InvalidRequest(changeError.Error())
	}
	return svc.saveVersion(ctx, spec.ID, content, meta)
}

// saveVersion は、中身を暗号化して、新しい版にする。
func (svc *SpecService) saveVersion(ctx context.Context, specID string, content runtime.SpecInput, meta repository.NewVersion) (int, error) {
	sealed, template, sealError := svc.seal(content)
	if sealError != nil {
		return 0, sealError
	}
	meta.Image, meta.Ciphertext = template.Image, sealed
	version, addError := svc.store.AddVersion(ctx, specID, meta)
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

// PushImage は、spec のイメージを新しくして、自動で入れ替えるワークロードに適用する(ビルドの後に呼ぶ)。
// 同じイメージの版がもうあれば、版は足さずに、まだその版になっていないものの適用だけをやり直す。
func (svc *SpecService) PushImage(ctx context.Context, userID string, projectID string, specID string, pushed model.Pushed) error {
	spec, findError := svc.store.Find(ctx, projectID, specID)
	if findError != nil {
		return convert(findError)
	}
	content, openError := svc.open(spec)
	if openError != nil {
		return openError
	}
	version := spec.Version
	if content.Image != pushed.Image {
		content.Image = pushed.Image
		added, addError := svc.saveVersion(ctx, spec.ID, content, repository.NewVersion{Source: repository.SourceBuild, Commit: pushed.Commit})
		if addError != nil {
			return addError
		}
		version = added
	}
	_, firstError, propagateError := svc.propagate(ctx, rollout{userID: userID, projectID: projectID, specID: specID, version: version})
	if propagateError != nil {
		return propagateError
	}
	return firstError
}
