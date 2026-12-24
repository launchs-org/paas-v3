package service

import (
	"context"
	"time"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/repository"
	authmodel "github.com/launchs-org/paas-v3/src/auth/model"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// InvitationView は、招待 1 つの応答の形。コードは含まない(作った応答でだけ分かる)。
type InvitationView struct {
	// ID と Note は、招待の ID とメモ。
	ID   string `json:"id"`
	Note string `json:"note"`
	// Status は、active、used、expired、revoked。
	Status string `json:"status"`
	// CreatedBy は、作った管理者の ID。
	CreatedBy *string `json:"created_by"`
	// CreatedAt 以下は、時刻。
	CreatedAt string  `json:"created_at"`
	ExpiresAt string  `json:"expires_at"`
	UsedBy    *string `json:"used_by"`
	UsedAt    *string `json:"used_at"`
	RevokedAt *string `json:"revoked_at"`
}

// NewInvitation は、招待を作った応答(コードは、この応答でだけ分かる)。
type NewInvitation struct {
	// ID は、招待の ID。Code は、登録のときに使うコード。ExpiresAt は、期限。
	ID        string `json:"id"`
	Code      string `json:"code"`
	ExpiresAt string `json:"expires_at"`
}

// formatOptional は、時刻があれば文字列にする。
func formatOptional(moment *time.Time) *string {
	if moment == nil {
		return nil
	}
	text := moment.UTC().Format(time.RFC3339)
	return &text
}

// invitationStatus は、招待の状態を返す(取り消し、使用済み、期限切れ、有効の順に見る)。
func invitationStatus(row repository.InvitationRow, now time.Time) string {
	switch {
	case row.RevokedAt != nil:
		return "revoked"
	case row.UsedAt != nil:
		return "used"
	case !row.ExpiresAt.After(now):
		return "expired"
	default:
		return "active"
	}
}

// CreateInvitation は、招待を作る。expiresInHours を省く(0)と 168(7 日)、上限は 720。コードは、ここで返すだけで、DB にはハッシュしか残さない。
func (svc *AdminService) CreateInvitation(ctx context.Context, actor Actor, expiresInHours int, note string) (NewInvitation, error) {
	if expiresInHours == 0 {
		expiresInHours = model.DefaultInvitationHours
	}
	if expiresInHours < 1 || expiresInHours > model.MaxInvitationHours {
		return NewInvitation{}, apperror.InvalidRequest("expires_in_hours は 1 〜 720 にしてください")
	}
	trimmed, noteError := model.ValidateText(note, model.MaxNoteBytes, model.ErrNote)
	if noteError != nil {
		return NewInvitation{}, apperror.InvalidRequest(noteError.Error())
	}
	code, codeError := svc.credentials.NewInvitationCode()
	if codeError != nil {
		return NewInvitation{}, codeError
	}
	expiresAt := svc.clock().Add(time.Duration(expiresInHours) * time.Hour)
	invitationID, createError := svc.store.CreateInvitation(ctx, authmodel.HashSessionToken(code), trimmed, expiresAt, actor.entry(model.ActionInvitationNew, "", "expires_in_hours="+itoa(expiresInHours)))
	if createError != nil {
		return NewInvitation{}, convert(createError)
	}
	return NewInvitation{ID: invitationID, Code: code, ExpiresAt: expiresAt.UTC().Format(time.RFC3339)}, nil
}

// ListInvitations は、招待を新しい順に返す。
func (svc *AdminService) ListInvitations(ctx context.Context, limit int, cursor string) (Page[InvitationView], error) {
	size, limitError := pageLimit(limit)
	if limitError != nil {
		return Page[InvitationView]{}, limitError
	}
	cursorTime, cursorID, after, ok := model.ParseTimeCursor(cursor)
	if !ok {
		return Page[InvitationView]{}, invalidCursor()
	}
	rows, listError := svc.store.Invitations(ctx, repository.PageQuery{Limit: size + 1, After: after, CursorTime: cursorTime, CursorID: cursorID})
	if listError != nil {
		return Page[InvitationView]{}, convert(listError)
	}
	next := (*string)(nil)
	if len(rows) > size {
		rows = rows[:size]
		last := rows[len(rows)-1]
		token := model.Cursor(last.CreatedAt.UTC().Format(time.RFC3339Nano), last.ID)
		next = &token
	}
	now := svc.clock()
	views := make([]InvitationView, 0, len(rows))
	for _, row := range rows {
		views = append(views, InvitationView{ID: row.ID, Note: row.Note, Status: invitationStatus(row, now), CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339),
			ExpiresAt: row.ExpiresAt.UTC().Format(time.RFC3339), UsedBy: row.UsedBy, UsedAt: formatOptional(row.UsedAt), RevokedAt: formatOptional(row.RevokedAt)})
	}
	return Page[InvitationView]{Items: views, NextCursor: next}, nil
}

// RevokeInvitation は、有効な招待を取り消す。無ければ 404、有効でなければ 409。
func (svc *AdminService) RevokeInvitation(ctx context.Context, actor Actor, invitationID string) error {
	return convert(svc.store.RevokeInvitation(ctx, invitationID, actor.entry(model.ActionInvitationRevoke, invitationID, "")))
}
