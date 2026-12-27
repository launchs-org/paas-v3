package service

import (
	"context"
	"time"

	"github.com/launchs-org/paas-v3/src/admin/model"
	"github.com/launchs-org/paas-v3/src/admin/repository"
)

// OverviewView は、全体の概要の応答の形。
type OverviewView struct {
	// Users 以下は、利用者の数。
	Users       int `json:"users"`
	ActiveUsers int `json:"active_users"`
	BannedUsers int `json:"banned_users"`
	Admins      int `json:"admins"`
	// Projects は、状態(creating、active、deleting)ごとのプロジェクトの数。
	Projects map[string]int `json:"projects"`
	// Workloads と Volumes と VolumeTotalMB は、台帳の数。
	Workloads     int `json:"workloads"`
	Volumes       int `json:"volumes"`
	VolumeTotalMB int `json:"volume_total_mb"`
	// JobRuns24h は、直近 24 時間のジョブの実行を、状態ごとに数えたもの。
	JobRuns24h map[string]int `json:"job_runs_24h"`
	// ActiveInvitations は、有効な招待の数。BlockedIPs は、今のブロックの数。
	ActiveInvitations int `json:"active_invitations"`
	BlockedIPs        int `json:"blocked_ips"`
	// RegistryUsedBytes は、残っているイメージの合計。RegistryCapacityBytes は、レジストリのディスクの大きさ。
	RegistryUsedBytes     int64 `json:"registry_used_bytes"`
	RegistryCapacityBytes int64 `json:"registry_capacity_bytes"`
}

// Overview は、全体の概要を返す。
func (svc *AdminService) Overview(ctx context.Context) (OverviewView, error) {
	row, overviewError := svc.store.Overview(ctx)
	if overviewError != nil {
		return OverviewView{}, convert(overviewError)
	}
	projects, projectsError := svc.store.ProjectCounts(ctx)
	if projectsError != nil {
		return OverviewView{}, convert(projectsError)
	}
	runs, runsError := svc.store.RunCounts(ctx, svc.clock().Add(-24*time.Hour))
	if runsError != nil {
		return OverviewView{}, convert(runsError)
	}
	view := OverviewView{Users: row.Users, ActiveUsers: row.ActiveUsers, BannedUsers: row.BannedUsers, Admins: row.Admins, Projects: map[string]int{}, Workloads: row.Workloads,
		Volumes: row.Volumes, VolumeTotalMB: row.VolumeTotalMB, JobRuns24h: map[string]int{}, ActiveInvitations: row.Invitations, BlockedIPs: row.BlockedIPs,
		RegistryUsedBytes: row.RegistryBytes, RegistryCapacityBytes: svc.registryCapacity}
	for _, count := range projects {
		view.Projects[count.State] = count.Count
	}
	for _, count := range runs {
		view.JobRuns24h[count.State] = count.Count
	}
	return view, nil
}

// WorkloadView は、全員のワークロード 1 件の応答の形(台帳の値。状態は、持ち主のプロジェクトの画面で見る)。
type WorkloadView struct {
	// ID と Name は、ワークロード。ProjectID と ProjectName は、プロジェクト。UserID と UserName は、持ち主。
	ID          string `json:"id"`
	Name        string `json:"name"`
	ProjectID   string `json:"project_id"`
	ProjectName string `json:"project_name"`
	UserID      string `json:"user_id"`
	UserName    string `json:"user_name"`
	// CPU はコアの数(1 台分)、MemoryMB はメモリ(1 台分)、Count は台数。
	CPU       float64 `json:"cpu"`
	MemoryMB  int     `json:"memory_mb"`
	Count     int     `json:"count"`
	CreatedAt string  `json:"created_at"`
}

// ListWorkloads は、全員のワークロードを新しい順に返す。
func (svc *AdminService) ListWorkloads(ctx context.Context, query string, userID string, limit int, cursor string) (Page[WorkloadView], error) {
	size, limitError := pageLimit(limit)
	if limitError != nil {
		return Page[WorkloadView]{}, limitError
	}
	cursorTime, cursorID, after, ok := model.ParseTimeCursor(cursor)
	if !ok {
		return Page[WorkloadView]{}, invalidCursor()
	}
	rows, listError := svc.store.Workloads(ctx, repository.WorkloadFilter{Query: query, UserID: userID}, repository.PageQuery{Limit: size + 1, After: after, CursorTime: cursorTime, CursorID: cursorID})
	if listError != nil {
		return Page[WorkloadView]{}, convert(listError)
	}
	next := (*string)(nil)
	if len(rows) > size {
		rows = rows[:size]
		last := rows[len(rows)-1]
		token := model.Cursor(last.CreatedAt.UTC().Format(time.RFC3339Nano), last.ID)
		next = &token
	}
	views := make([]WorkloadView, 0, len(rows))
	for _, row := range rows {
		views = append(views, WorkloadView{ID: row.ID, Name: row.Name, ProjectID: row.ProjectID, ProjectName: row.ProjectName, UserID: row.UserID, UserName: row.UserName,
			CPU: float64(row.CPUMillis) / 1000, MemoryMB: row.MemoryMB, Count: row.Count, CreatedAt: row.CreatedAt.UTC().Format(time.RFC3339)})
	}
	return Page[WorkloadView]{Items: views, NextCursor: next}, nil
}
