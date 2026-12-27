// 管理者の API を呼ぶ所は、このファイルだけ(backend の /admin/*)。

import { api } from "@/api/client"

/** 管理者の画面のタブ */
export interface AdminTab {
  key: string
  label: string
}

/** タブの一覧 */
export const ADMIN_TABS: AdminTab[] = [
  { key: "overview", label: "概要" },
  { key: "users", label: "ユーザー" },
  { key: "invitations", label: "招待" },
  { key: "logins", label: "ログイン履歴" },
  { key: "workloads", label: "ワークロード" },
  { key: "limits", label: "上限" },
  { key: "security", label: "セキュリティ" },
  { key: "audit", label: "監査ログ" },
]

/** 概要の数 */
export interface AdminOverview {
  users: number
  active_users: number
  banned_users: number
  admins: number
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  job_runs_24h: number
  active_invitations: number
  blocked_ips: number
  registry_used_bytes: number
  registry_capacity_bytes: number
}

/** ユーザー 1 人 */
export interface AdminUser {
  id: string
  user_name: string
  role: "user" | "admin"
  status: "active" | "banned"
  locked: boolean
  locked_until: string | null
  must_change_password: boolean
  projects: number
  workloads: number
  created_at: string
}

/** 上限の値(無いものは、既定の値を使う) */
export interface QuotaValues {
  projects: number | null
  workloads: number | null
  volumes: number | null
  volume_total_mb: number | null
  volume_mb: number | null
  cpu_millis: number | null
  memory_mb: number | null
}

/** 既定の上限 */
export type QuotaDefaults = { [key in keyof QuotaValues]: number }

/** 1 人の上限と、使っている量 */
export interface UserQuota {
  limits: QuotaDefaults
  usage: Omit<QuotaDefaults, "volume_mb">
  overrides: QuotaValues
}

/** 招待 1 件(コードは含まない) */
export interface AdminInvitation {
  id: string
  note: string
  status: "active" | "used" | "expired" | "revoked"
  created_by: string | null
  created_at: string
  expires_at: string
  used_by: string | null
  used_at: string | null
  revoked_at: string | null
}

/** 作ったばかりの招待(コードは、このときだけ読める) */
export interface NewInvitation {
  id: string
  code: string
  expires_at: string
}

/** ログイン履歴 1 件 */
export interface AdminLoginEvent {
  id: number
  user_id: string | null
  user_name: string
  kind: "signup" | "login"
  result: "success" | "failure"
  reason: string | null
  ip: string
  user_agent: string
  occurred_at: string
}

/** 全ユーザーのワークロード 1 件 */
export interface AdminWorkload {
  id: string
  name: string
  project_id: string
  project_name: string
  user_id: string
  user_name: string
  cpu: number
  memory_mb: number
  count: number
  created_at: string
}

/** 怪しい IP */
export interface SuspiciousIp {
  ip: string
  failures: number
  successes: number
  user_names: number
  last_seen: string
  blocked: boolean
}

/** ブロック 1 件 */
export interface AdminBlock {
  id: string
  network: string
  reason: string
  created_by: string
  created_by_name: string
  created_at: string
  expires_at: string | null
}

/** 監査ログ 1 件 */
export interface AdminAuditLog {
  id: number
  time: string
  actor_id: string
  actor_name: string
  action: string
  target: string
  detail: string
  ip: string
}

/** ページ送りの応答 */
export interface Page<Item> {
  items: Item[]
  next_cursor: string | null
}

/** 検索の条件を、URL の query にする(空の値は入れない) */
function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) if (value !== undefined && value !== "") search.set(key, String(value))
  const text = search.toString()
  return text ? "?" + text : ""
}

/** 管理者の呼び出し */
export const adminApi = {
  overview: () => api.get<AdminOverview>("/admin/overview"),
  users: (search: string, cursor?: string) => api.get<Page<AdminUser>>("/admin/users" + query({ "q": search, limit: 50, cursor })),
  ban: (userId: string) => api.post("/admin/users/" + userId + "/ban"),
  unban: (userId: string) => api.post("/admin/users/" + userId + "/unban"),
  unlock: (userId: string) => api.post("/admin/users/" + userId + "/unlock"),
  setRole: (userId: string, role: "user" | "admin") => api.put("/admin/users/" + userId + "/role", { role }),
  /** 一時のパスワードを作る(応答の password は、このときだけ読める) */
  resetPassword: (userId: string) => api.post<{ password: string }>("/admin/users/" + userId + "/password-reset"),
  quota: (userId: string) => api.get<UserQuota>("/admin/users/" + userId + "/quota"),
  setQuota: (userId: string, values: QuotaValues) => api.put<UserQuota>("/admin/users/" + userId + "/quota", values),
  quotaDefaults: () => api.get<QuotaDefaults>("/admin/quota-defaults"),
  setQuotaDefaults: (values: QuotaDefaults) => api.put<QuotaDefaults>("/admin/quota-defaults", values),
  invitations: (cursor?: string) => api.get<Page<AdminInvitation>>("/admin/invitations" + query({ limit: 50, cursor })),
  createInvitation: (expiresInHours: number, note: string) => api.post<NewInvitation>("/admin/invitations", { expires_in_hours: expiresInHours, note }),
  revokeInvitation: (invitationId: string) => api.del("/admin/invitations/" + invitationId),
  loginEvents: (result: string, userName: string, cursor?: string) => api.get<Page<AdminLoginEvent>>("/admin/login-events" + query({ result, user_name: userName, limit: 50, cursor })),
  workloads: (search: string, cursor?: string) => api.get<Page<AdminWorkload>>("/admin/workloads" + query({ "q": search, limit: 50, cursor })),
  suspiciousIps: () => api.get<{ items: SuspiciousIp[] }>("/admin/security/suspicious-ips"),
  blocks: () => api.get<{ items: AdminBlock[] }>("/admin/security/blocked-ips"),
  block: (network: string, reason: string, expiresInHours?: number) => api.post<AdminBlock>("/admin/security/blocked-ips", { network, reason, ...(expiresInHours ? { expires_in_hours: expiresInHours } : {}) }),
  unblock: (blockId: string) => api.del("/admin/security/blocked-ips/" + blockId),
  auditLogs: (action: string, cursor?: string) => api.get<Page<AdminAuditLog>>("/admin/security/audit-logs" + query({ action, limit: 50, cursor })),
}
