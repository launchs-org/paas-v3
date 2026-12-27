package service

import (
	"context"
	"log/slog"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/model"
	"github.com/launchs-org/paas-v3/src/spec/repository"
	workloadservice "github.com/launchs-org/paas-v3/src/workload/service"
)

// rollout は、ワークロードに適用する spec の版。reset は、上書きを捨てて版のとおりにする。
type rollout struct {
	userID    string
	projectID string
	specID    string
	version   int
	reset     bool
}

// versionContent は、版の中身(秘密の値を含む)を返す。
func (svc *SpecService) versionContent(ctx context.Context, specID string, version int) (runtime.SpecInput, error) {
	stored, findError := svc.store.FindVersion(ctx, specID, version)
	if findError != nil {
		return runtime.SpecInput{}, convert(findError)
	}
	return svc.open(repository.Spec{Ciphertext: stored.Ciphertext})
}

// usableContent は、起動に使う版の中身を返す。イメージを消した版は断る。
func (svc *SpecService) usableContent(ctx context.Context, specID string, version int) (runtime.SpecInput, error) {
	stored, findError := svc.store.FindVersion(ctx, specID, version)
	if findError != nil {
		return runtime.SpecInput{}, convert(findError)
	}
	if stored.ImageDeleted {
		return runtime.SpecInput{}, apperror.Conflict("image_deleted", "この版のイメージは削除されています。版の一覧から、もう一度ビルドしてください")
	}
	return svc.open(repository.Spec{Ciphertext: stored.Ciphertext})
}

// replace は、ワークロードを版の内容にして(上書きは残す)、結び付けを記録する。
func (svc *SpecService) replace(ctx context.Context, next rollout, workloadID string) (workloadservice.View, error) {
	wanted, wantedError := svc.usableContent(ctx, next.specID, next.version)
	if wantedError != nil {
		return workloadservice.View{}, wantedError
	}
	now, stateError := svc.workloads.State(ctx, next.userID, next.projectID, workloadID)
	if stateError != nil {
		return workloadservice.View{}, stateError
	}
	applied, appliedError := svc.store.AppliedVersion(ctx, workloadID, now.SpecVersion)
	if appliedError != nil {
		return workloadservice.View{}, apperror.Internal(appliedError)
	}
	// 元の版が分からなければ、適用する版を元にする(イメージだけが替わり、他の違いはすべて残る)。
	base := wanted
	if applied > 0 && applied != next.version {
		if content, baseError := svc.versionContent(ctx, next.specID, applied); baseError == nil {
			base = content
		}
	}
	view, mutateError := svc.workloads.Mutate(ctx, next.userID, next.projectID, workloadID, func(current *runtime.SpecInput) error {
		if next.reset {
			*current = model.Merge(*current, *current, wanted)
			return nil
		}
		*current = model.Merge(base, *current, wanted)
		return nil
	})
	if mutateError != nil {
		return workloadservice.View{}, mutateError
	}
	if linkError := svc.store.Link(ctx, workloadID, next.specID, next.version, view.SpecVersion); linkError != nil {
		return workloadservice.View{}, apperror.Internal(linkError)
	}
	return view, nil
}

// autoReplace は、自動の入れ替えを 1 つ行い、起動の結果を後で確かめるために、途中の版を記録する。
func (svc *SpecService) autoReplace(ctx context.Context, next rollout, state repository.State) error {
	if _, replaceError := svc.replace(ctx, next, state.WorkloadID); replaceError != nil {
		// 中身が誤りで断られた版は、何度送っても同じなので、失敗として記録して試し直さない。
		if apperror.IsInvalidRequest(replaceError) {
			state.FailedVersion, state.RollingVersion = next.version, 0
			if saveError := svc.store.SetState(ctx, state); saveError != nil {
				return apperror.Internal(saveError)
			}
		}
		return replaceError
	}
	state.RollingVersion = next.version
	if saveError := svc.store.SetState(ctx, state); saveError != nil {
		return apperror.Internal(saveError)
	}
	return nil
}

// UpdateResult は、spec を直した結果。
type UpdateResult struct {
	// Spec は、直した後の spec。
	Spec View `json:"spec"`
	// Failed は、新しい版に入れ替えられなかったワークロードの名前。
	Failed []string `json:"failed"`
}

// Update は、変えた項目を当てた新しい版を作り、自動で入れ替えるワークロードに適用する。
func (svc *SpecService) Update(ctx context.Context, userID string, projectID string, specID string, change func(content *runtime.SpecInput) error) (UpdateResult, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return UpdateResult{}, loadError
	}
	version, saveError := svc.addVersion(ctx, spec, change, repository.NewVersion{Source: repository.SourceManual})
	if saveError != nil {
		return UpdateResult{}, saveError
	}
	return svc.published(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: version})
}

// published は、できた版を自動のものに適用して、結果を返す。
func (svc *SpecService) published(ctx context.Context, next rollout) (UpdateResult, error) {
	failed, _, propagateError := svc.propagate(ctx, next)
	if propagateError != nil {
		return UpdateResult{}, propagateError
	}
	view, getError := svc.Get(ctx, next.userID, next.projectID, next.specID)
	return UpdateResult{Spec: view, Failed: failed}, getError
}

// propagate は、この spec を使っていて、自動で入れ替えるワークロードに、版を適用する。
// 適用できなかった名前と、最初の原因を返す。1 つが失敗しても、残りは続ける。
func (svc *SpecService) propagate(ctx context.Context, next rollout) ([]string, error, error) {
	users, usersError := svc.store.Users(ctx, next.projectID)
	if usersError != nil {
		return nil, nil, apperror.Internal(usersError)
	}
	failed := []string{}
	var firstError error
	for _, user := range users {
		// 適用済みのものには重ねて送らない。起動に失敗した版は、自動では試し直さない。
		if user.SpecID != next.specID || !user.Follow || user.Applied >= next.version || user.FailedVersion >= next.version {
			continue
		}
		state, stateError := svc.store.State(ctx, next.projectID, user.WorkloadID)
		if stateError == nil {
			stateError = svc.autoReplace(ctx, next, state)
		}
		if stateError != nil {
			slog.WarnContext(ctx, "spec の新しい版に入れ替えられません", "workload_id", user.WorkloadID, "error", stateError.Error())
			failed = append(failed, user.Name)
			if firstError == nil {
				firstError = stateError
			}
		}
	}
	return failed, firstError, nil
}
