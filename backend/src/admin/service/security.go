package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/repository"
	"github.com/launchs-org/paas-v3/src/base/apperror"
)

// itoa は、整数を文字列にする。
func itoa(value int) string { return strconv.Itoa(value) }

// LoginEventView は、ログイン履歴 1 件の応答の形(全員分。失敗の理由も見える)。
type LoginEventView struct {
	// ID は、履歴の番号。UserID は、利用者(存在しないユーザー名への試行は null)。UserName は、試した名前(小文字)。
	ID       int64   `json:"id"`
	UserID   *string `json:"user_id"`
	UserName string  `json:"user_name"`
	// Kind は、signup か login。Result は、success か failure。Reason は、失敗の理由。
	Kind   string  `json:"kind"`
	Result string  `json:"result"`
	Reason *string `json:"reason"`
	// IP と UserAgent は、接続元。OccurredAt は、時刻。
	IP         string `json:"ip"`
	UserAgent  string `json:"user_agent"`
	OccurredAt string `json:"occurred_at"`
}

// ListLoginEvents は、全員のログイン履歴を新しい順に返す。
func (svc *AdminService) ListLoginEvents(ctx context.Context, result string, userName string, limit int, cursor string) (Page[LoginEventView], error) {
	size, limitError := pageLimit(limit)
	if limitError != nil {
		return Page[LoginEventView]{}, limitError
	}
	if result != "" && result != "success" && result != "failure" {
		return Page[LoginEventView]{}, apperror.InvalidRequest("result は success か failure にしてください")
	}
	cursorID, after, ok := numberCursor(cursor)
	if !ok {
		return Page[LoginEventView]{}, invalidCursor()
	}
	rows, listError := svc.store.LoginEvents(ctx, repository.LoginFilter{Result: result, UserName: userName}, size+1, cursorID, after)
	if listError != nil {
		return Page[LoginEventView]{}, convert(listError)
	}
	next := (*string)(nil)
	if len(rows) > size {
		rows = rows[:size]
		token := model.Cursor(strconv.FormatInt(rows[len(rows)-1].ID, 10))
		next = &token
	}
	views := make([]LoginEventView, 0, len(rows))
	for _, row := range rows {
		views = append(views, LoginEventView{ID: row.ID, UserID: row.UserID, UserName: row.UserName, Kind: row.Kind, Result: row.Result, Reason: row.Reason,
			IP: row.IP, UserAgent: row.UserAgent, OccurredAt: row.OccurredAt.UTC().Format(time.RFC3339)})
	}
	return Page[LoginEventView]{Items: views, NextCursor: next}, nil
}

// numberCursor は、番号の続きの印を読む。
func numberCursor(cursor string) (int64, bool, bool) {
	parts, ok := model.ParseCursor(cursor, 1)
	if !ok {
		return 0, false, false
	}
	if parts == nil {
		return 0, false, true
	}
	number, parseError := strconv.ParseInt(parts[0], 10, 64)
	return number, true, parseError == nil
}

// SuspiciousView は、失敗の多い IP の応答の形。
type SuspiciousView struct {
	// IP は、接続元。Failures と Successes は、期間内の失敗と成功の回数。UserNames は、試したユーザー名の数。
	IP        string `json:"ip"`
	Failures  int    `json:"failures"`
	Successes int    `json:"successes"`
	UserNames int    `json:"user_names"`
	// LastSeen は、最後の時刻。Blocked は、今ブロックされているか。
	LastSeen string `json:"last_seen"`
	Blocked  bool   `json:"blocked"`
}

// ListSuspicious は、期間(hours 時間)内に失敗が minFailures 回以上の IP を返す。省くと、24 時間と 5 回。
func (svc *AdminService) ListSuspicious(ctx context.Context, hours int, minFailures int) ([]SuspiciousView, error) {
	if hours == 0 {
		hours = 24
	}
	if minFailures == 0 {
		minFailures = 5
	}
	if hours < 1 || hours > 720 || minFailures < 1 || minFailures > 10000 {
		return nil, apperror.InvalidRequest("hours は 1 〜 720、min_failures は 1 〜 10000 にしてください")
	}
	rows, listError := svc.store.Suspicious(ctx, svc.clock().Add(-time.Duration(hours)*time.Hour), minFailures)
	if listError != nil {
		return nil, convert(listError)
	}
	views := make([]SuspiciousView, 0, len(rows))
	for _, row := range rows {
		views = append(views, SuspiciousView{IP: row.IP, Failures: row.Failures, Successes: row.Successes, UserNames: row.UserNames, LastSeen: row.LastSeen.UTC().Format(time.RFC3339), Blocked: row.Blocked})
	}
	return views, nil
}

// BlockView は、ブロック 1 件の応答の形。
type BlockView struct {
	// ID は、ブロックの ID。Network は、範囲(1 つの IP は /32 か /128)。Reason は、理由。
	ID      string `json:"id"`
	Network string `json:"network"`
	Reason  string `json:"reason"`
	// CreatedBy と CreatedByName は、ブロックした管理者。CreatedAt は、時刻。ExpiresAt は、期限(無ければ、解くまで)。
	CreatedBy     string  `json:"created_by"`
	CreatedByName string  `json:"created_by_name"`
	CreatedAt     string  `json:"created_at"`
	ExpiresAt     *string `json:"expires_at"`
}

// blockViewOf は、ブロックを応答の形にする。
func blockViewOf(row repository.BlockRow) BlockView {
	return BlockView{ID: row.ID, Network: row.Network, Reason: row.Reason, CreatedBy: row.CreatedBy, CreatedByName: row.CreatedByName,
		CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339), ExpiresAt: formatOptional(row.ExpiresAt)}
}

// ListBlocks は、期限内のブロックを返す。
func (svc *AdminService) ListBlocks(ctx context.Context) ([]BlockView, error) {
	rows, listError := svc.store.Blocks(ctx)
	if listError != nil {
		return nil, convert(listError)
	}
	views := make([]BlockView, 0, len(rows))
	for _, row := range rows {
		views = append(views, blockViewOf(row))
	}
	return views, nil
}

// AddBlock は、IP か範囲をブロックする。ブロックが効くのは、ログインと登録だけ(公開しているアプリには効かない)。
// 操作している自分の接続元を含む範囲は、締め出しを防ぐため断る(400)。
func (svc *AdminService) AddBlock(ctx context.Context, actor Actor, network string, reason string, expiresInHours int) (BlockView, error) {
	prefix, networkError := model.ParseNetwork(network)
	if networkError != nil {
		return BlockView{}, apperror.InvalidRequest(networkError.Error())
	}
	if model.Contains(prefix, actor.IP) {
		return BlockView{}, apperror.InvalidRequest("今、操作している自分の接続元を含むので、ブロックできません")
	}
	trimmed, reasonError := model.ValidateText(reason, model.MaxReasonBytes, model.ErrReason)
	if reasonError != nil {
		return BlockView{}, apperror.InvalidRequest(reasonError.Error())
	}
	if expiresInHours < 0 || expiresInHours > model.MaxBlockHours {
		return BlockView{}, apperror.InvalidRequest(fmt.Sprintf("expires_in_hours は 0 〜 %d にしてください(0 は、解くまで)", model.MaxBlockHours))
	}
	var expiresAt *time.Time
	if expiresInHours > 0 {
		until := svc.clock().Add(time.Duration(expiresInHours) * time.Hour)
		expiresAt = &until
	}
	blockID, addError := svc.store.AddBlock(ctx, prefix, trimmed, expiresAt, actor.entry(model.ActionIPBlock, prefix.String(), trimmed))
	if addError != nil {
		return BlockView{}, convert(addError)
	}
	return BlockView{ID: blockID, Network: prefix.String(), Reason: trimmed, CreatedBy: actor.ID, CreatedByName: actor.Name, CreatedAt: svc.clock().UTC().Format(time.RFC3339), ExpiresAt: formatOptional(expiresAt)}, nil
}

// RemoveBlock は、ブロックを解く。無ければ 404。
func (svc *AdminService) RemoveBlock(ctx context.Context, actor Actor, blockID string) error {
	return convert(svc.store.RemoveBlock(ctx, blockID, actor.entry(model.ActionIPUnblock, blockID, "")))
}

// AuditView は、監査ログ 1 件の応答の形。
type AuditView struct {
	// ID は、番号。Time は、時刻。ActorID と ActorName は、操作した管理者。
	ID        int64  `json:"id"`
	Time      string `json:"time"`
	ActorID   string `json:"actor_id"`
	ActorName string `json:"actor_name"`
	// Action は、操作の名前。Target は、対象。Detail は、補足(秘密の値は含まない)。IP は、操作した接続元。
	Action string `json:"action"`
	Target string `json:"target"`
	Detail string `json:"detail"`
	IP     string `json:"ip"`
}

// ListAudit は、監査ログを新しい順に返す。action で絞れる。
func (svc *AdminService) ListAudit(ctx context.Context, action string, limit int, cursor string) (Page[AuditView], error) {
	size, limitError := pageLimit(limit)
	if limitError != nil {
		return Page[AuditView]{}, limitError
	}
	cursorID, after, ok := numberCursor(cursor)
	if !ok {
		return Page[AuditView]{}, invalidCursor()
	}
	rows, listError := svc.store.AuditLogs(ctx, action, size+1, cursorID, after)
	if listError != nil {
		return Page[AuditView]{}, convert(listError)
	}
	next := (*string)(nil)
	if len(rows) > size {
		rows = rows[:size]
		token := model.Cursor(strconv.FormatInt(rows[len(rows)-1].ID, 10))
		next = &token
	}
	views := make([]AuditView, 0, len(rows))
	for _, row := range rows {
		views = append(views, AuditView{ID: row.ID, Time: row.OccurredAt.UTC().Format(time.RFC3339), ActorID: row.ActorID, ActorName: row.ActorName,
			Action: row.Action, Target: row.Target, Detail: row.Detail, IP: row.IP})
	}
	return Page[AuditView]{Items: views, NextCursor: next}, nil
}
