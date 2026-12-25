// Package service は、ウィザードの下書き(途中で閉じても続きから始められるようにするもの)を扱う。
package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/launchs-org/paas-v3/src/base/apperror"
	"github.com/launchs-org/paas-v3/src/base/ids"
	"github.com/launchs-org/paas-v3/src/base/secretbox"
	"github.com/launchs-org/paas-v3/src/draft/repository"
	projectmodel "github.com/launchs-org/paas-v3/src/project/model"
)

// maxStateBytes は、下書き 1 つの大きさの上限。
const maxStateBytes = 2 << 20

// ProjectGuard は、プロジェクトの確認(project の service が満たす)。
type ProjectGuard interface {
	Require(ctx context.Context, userID string, projectID string) (projectmodel.Project, error)
}

// Store は、下書きの保存先(repository が満たす)。
type Store interface {
	List(ctx context.Context, projectID string) ([]repository.Draft, error)
	Find(ctx context.Context, projectID string, draftID string) (repository.Draft, error)
	Create(ctx context.Context, draft repository.Draft) error
	Replace(ctx context.Context, draft repository.Draft) error
	Delete(ctx context.Context, projectID string, draftID string) error
}

// DraftService は、下書きの手順を持つ。
type DraftService struct {
	// projects は、プロジェクトの確認。store は、保存先。
	projects ProjectGuard
	store    Store
	// box は、内容の暗号化(環境変数と設定ファイルの値を含むため)。
	box *secretbox.Box
}

// NewDraftService は、サービスを作る。
func NewDraftService(projects ProjectGuard, store Store, box *secretbox.Box) *DraftService {
	return &DraftService{projects: projects, store: store, box: box}
}

// Summary は、一覧の 1 件。
type Summary struct {
	// ID と Title は、ID と名前。UpdatedAt は、最後に保存した時刻(RFC 3339)。
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

// View は、下書きの中身。State は、画面が保存した内容そのもの。
type View struct {
	Summary
	// State は、画面の内容。
	State json.RawMessage `json:"state"`
}

// Input は、保存する内容。
type Input struct {
	// Title は、一覧に出す名前。State は、画面の内容。
	Title string
	State json.RawMessage
}

// summaryOf は、下書きを一覧の形にする。
func summaryOf(draft repository.Draft) Summary {
	return Summary{ID: draft.ID, Title: draft.Title, UpdatedAt: draft.UpdatedAt.UTC().Format(time.RFC3339)}
}

// List は、プロジェクトの下書きを返す。
func (svc *DraftService) List(ctx context.Context, userID string, projectID string) ([]Summary, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return nil, projectError
	}
	drafts, listError := svc.store.List(ctx, project.ID)
	if listError != nil {
		return nil, apperror.Internal(listError)
	}
	summaries := make([]Summary, 0, len(drafts))
	for _, draft := range drafts {
		summaries = append(summaries, summaryOf(draft))
	}
	return summaries, nil
}

// Get は、下書きを中身ごと返す。
func (svc *DraftService) Get(ctx context.Context, userID string, projectID string, draftID string) (View, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return View{}, projectError
	}
	draft, findError := svc.store.Find(ctx, project.ID, draftID)
	if findError != nil {
		return View{}, convert(findError)
	}
	state, openError := svc.box.Open(draft.Ciphertext)
	if openError != nil {
		return View{}, apperror.Conflict("draft_unreadable", "下書きを読めません。消して、もう一度始めてください")
	}
	return View{Summary: summaryOf(draft), State: state}, nil
}

// prepare は、保存する内容を確かめて、暗号化する。
func (svc *DraftService) prepare(input Input) (string, []byte, error) {
	title := []rune(strings.TrimSpace(input.Title))
	if len(title) == 0 || len(title) > 100 {
		return "", nil, apperror.InvalidRequest("下書きの名前は 1〜100 文字にしてください")
	}
	if len(input.State) == 0 || len(input.State) > maxStateBytes || !json.Valid(input.State) {
		return "", nil, apperror.InvalidRequest("下書きの内容が正しくありません")
	}
	sealed, sealError := svc.box.Seal(input.State)
	if sealError != nil {
		return "", nil, apperror.Internal(sealError)
	}
	return string(title), sealed, nil
}

// Create は、下書きを作る。
func (svc *DraftService) Create(ctx context.Context, userID string, projectID string, input Input) (Summary, error) {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return Summary{}, projectError
	}
	title, sealed, prepareError := svc.prepare(input)
	if prepareError != nil {
		return Summary{}, prepareError
	}
	draft := repository.Draft{ID: ids.New(), ProjectID: project.ID, UserID: userID, Title: title, Ciphertext: sealed}
	if createError := svc.store.Create(ctx, draft); createError != nil {
		return Summary{}, convert(createError)
	}
	saved, findError := svc.store.Find(ctx, project.ID, draft.ID)
	if findError != nil {
		return Summary{}, convert(findError)
	}
	return summaryOf(saved), nil
}

// Replace は、下書きを置き換える。
func (svc *DraftService) Replace(ctx context.Context, userID string, projectID string, draftID string, input Input) error {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	if _, findError := svc.store.Find(ctx, project.ID, draftID); findError != nil {
		return convert(findError)
	}
	title, sealed, prepareError := svc.prepare(input)
	if prepareError != nil {
		return prepareError
	}
	return convert(svc.store.Replace(ctx, repository.Draft{ID: draftID, ProjectID: project.ID, Title: title, Ciphertext: sealed}))
}

// Delete は、下書きを消す。
func (svc *DraftService) Delete(ctx context.Context, userID string, projectID string, draftID string) error {
	project, projectError := svc.projects.Require(ctx, userID, projectID)
	if projectError != nil {
		return projectError
	}
	if _, findError := svc.store.Find(ctx, project.ID, draftID); findError != nil {
		return convert(findError)
	}
	return convert(svc.store.Delete(ctx, project.ID, draftID))
}

// convert は、保存先のエラーを、利用者に返すエラーにする(nil は nil)。
func convert(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound()
	case errors.Is(err, repository.ErrTooMany):
		return apperror.Conflict("draft_limit", "下書きは 20 個までです。使わないものを消してください")
	default:
		return apperror.Internal(err)
	}
}
