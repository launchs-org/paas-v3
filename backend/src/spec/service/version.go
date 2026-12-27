package service

import (
	"context"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/runtime"
	"github.com/launchs-org/paas-v3/src/spec/model"
	"github.com/launchs-org/paas-v3/src/spec/repository"
)

// maxListedVersions は、一覧に出す版の数。
const maxListedVersions = 100

// VersionView は、画面に出す版 1 つ。環境変数と設定ファイルは、名前と場所だけ。
type VersionView struct {
	Version     int            `json:"version"`
	Image       string         `json:"image"`
	Source      string         `json:"source"`
	Commit      string         `json:"commit"`
	FromVersion int            `json:"from_version"`
	Command     []string       `json:"command"`
	Args        []string       `json:"args"`
	Ports       []runtime.Port `json:"ports"`
	EnvNames    []string       `json:"env_names"`
	FilePaths   []string       `json:"file_paths"`
	CreatedAt   string         `json:"created_at"`
	// ImageDeleted は、イメージを掃除で消したか。SizeBytes は、圧縮後の大きさ。
	ImageDeleted bool  `json:"image_deleted"`
	SizeBytes    int64 `json:"size_bytes"`
}

// Versions は、spec の版を新しい順に返す。
func (svc *SpecService) Versions(ctx context.Context, userID string, projectID string, specID string) ([]VersionView, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return nil, loadError
	}
	versions, listError := svc.store.Versions(ctx, spec.ID, maxListedVersions)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	views := make([]VersionView, 0, len(versions))
	for _, version := range versions {
		content, openError := svc.open(repository.Spec{Ciphertext: version.Ciphertext})
		if openError != nil {
			return nil, openError
		}
		view := VersionView{ImageDeleted: version.ImageDeleted, SizeBytes: version.SizeBytes, Version: version.Version, Image: content.Image, Source: version.Source, Commit: version.CommitSha, FromVersion: version.FromVersion,
			Command: append([]string{}, content.Command...), Args: append([]string{}, content.Args...), Ports: append([]runtime.Port{}, content.Ports...),
			EnvNames: []string{}, FilePaths: []string{}, CreatedAt: version.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")}
		for _, env := range content.Env {
			view.EnvNames = append(view.EnvNames, env.Name)
		}
		for _, file := range content.Files {
			view.FilePaths = append(view.FilePaths, file.Path)
		}
		views = append(views, view)
	}
	return views, nil
}

// Restore は、古い版の中身で新しい版を作る(版は書き換えない)。
func (svc *SpecService) Restore(ctx context.Context, userID string, projectID string, specID string, version int) (UpdateResult, error) {
	spec, loadError := svc.load(ctx, userID, projectID, specID)
	if loadError != nil {
		return UpdateResult{}, loadError
	}
	content, contentError := svc.usableContent(ctx, spec.ID, version)
	if contentError != nil {
		return UpdateResult{}, contentError
	}
	added, saveError := svc.saveVersion(ctx, spec.ID, content, repository.NewVersion{Source: repository.SourceManual, From: version})
	if saveError != nil {
		return UpdateResult{}, saveError
	}
	return svc.published(ctx, rollout{userID: userID, projectID: projectID, specID: spec.ID, version: added})
}

// WorkloadSpec は、ワークロードが使っている spec の版と、上書き。
type WorkloadSpec struct {
	SpecID        string          `json:"spec_id"`
	SpecName      string          `json:"spec_name"`
	Applied       int             `json:"applied_version"`
	Latest        int             `json:"latest_version"`
	Follow        bool            `json:"auto_update"`
	FailedVersion int             `json:"failed_version"`
	Overrides     model.Overrides `json:"overrides"`
}

// OfWorkloadView は、ワークロードの版の状態を返す。spec を使っていなければ 404。
func (svc *SpecService) OfWorkloadView(ctx context.Context, userID string, projectID string, workloadID string) (WorkloadSpec, error) {
	now, stateError := svc.workloads.State(ctx, userID, projectID, workloadID)
	if stateError != nil {
		return WorkloadSpec{}, stateError
	}
	state, findError := svc.store.State(ctx, projectID, workloadID)
	if findError != nil {
		return WorkloadSpec{}, convert(findError)
	}
	spec, specError := svc.store.Find(ctx, projectID, state.SpecID)
	if specError != nil {
		return WorkloadSpec{}, convert(specError)
	}
	applied, appliedError := svc.store.AppliedVersion(ctx, workloadID, now.SpecVersion)
	if appliedError != nil {
		return WorkloadSpec{}, apperror.Internal(appliedError)
	}
	view := WorkloadSpec{SpecID: spec.ID, SpecName: spec.Name, Applied: applied, Latest: spec.Version, Follow: state.Follow, FailedVersion: state.FailedVersion, Overrides: model.Diff(runtime.SpecInput{}, runtime.SpecInput{})}
	if applied > 0 {
		base, baseError := svc.versionContent(ctx, spec.ID, applied)
		if baseError != nil {
			return WorkloadSpec{}, baseError
		}
		current, currentError := svc.workloads.Values(ctx, userID, projectID, workloadID)
		if currentError != nil {
			return WorkloadSpec{}, currentError
		}
		view.Overrides = model.Diff(base, current)
	}
	return view, nil
}

// SetAutoUpdate は、自動の入れ替えを切り替える。オンにすると、失敗した版の記録を消して、最新の版にする。
func (svc *SpecService) SetAutoUpdate(ctx context.Context, userID string, projectID string, workloadID string, enabled bool) error {
	if _, projectError := svc.projects.Require(ctx, userID, projectID); projectError != nil {
		return projectError
	}
	state, findError := svc.store.State(ctx, projectID, workloadID)
	if findError != nil {
		return convert(findError)
	}
	state.Follow = enabled
	if enabled {
		state.FailedVersion = 0
	}
	if saveError := svc.store.SetState(ctx, state); saveError != nil {
		return apperror.Internal(saveError)
	}
	return nil
}

// Replacement は、版に入れ直すイメージ。
type Replacement struct {
	ProjectID string
	SpecID    string
	Version   int
	Image     string
}

// ReplaceImage は、作り直したイメージを版に入れる。
func (svc *SpecService) ReplaceImage(ctx context.Context, target Replacement) error {
	spec, findError := svc.store.Find(ctx, target.ProjectID, target.SpecID)
	if findError != nil {
		return convert(findError)
	}
	content, contentError := svc.versionContent(ctx, spec.ID, target.Version)
	if contentError != nil {
		return contentError
	}
	content.Image = target.Image
	sealed, _, sealError := svc.seal(content)
	if sealError != nil {
		return sealError
	}
	if replaceError := svc.store.ReplaceImage(ctx, spec.ID, target.Version, repository.NewVersion{Image: target.Image, Ciphertext: sealed}); replaceError != nil {
		return apperror.Internal(replaceError)
	}
	return nil
}

// MarkBuilt は、ビルドが作った spec の最初の版に、commit を記録する(後で「もう一度ビルド」できるように)。
func (svc *SpecService) MarkBuilt(ctx context.Context, specID string, commit string) error {
	if markError := svc.store.MarkBuilt(ctx, specID, 1, commit); markError != nil {
		return apperror.Internal(markError)
	}
	return nil
}
