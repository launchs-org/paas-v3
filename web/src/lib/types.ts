// 付録 B の型のうち、画面で使うもの。

export interface User {
  id: string
  user_name: string
  role: 'user' | 'admin'
  must_change_password: boolean
}

export interface LoginEvent {
  kind: 'signup' | 'login'
  result: 'success' | 'failure'
  reason: string
  ip: string
  user_agent: string
  occurred_at: string
}

export interface Project {
  id: string
  name: string
  status: 'creating' | 'active' | 'deleting'
  created_at: string
}

export interface Limits {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  volume_mb: number
  cpu_millis: number
  memory_mb: number
}

export interface Usage {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  cpu_millis: number
  memory_mb: number
}

export interface Quota {
  limits: Limits
  usage: Usage
}

export interface Port {
  name: string
  port: number
  protocol: 'http' | 'tcp' | 'udp'
}

export interface Mount {
  volume: string
  path: string
  read_only?: boolean
}

export interface Problem {
  code: string
  title: string
  causes: string[]
  next_steps: string[]
}

export type WorkloadStatus = 'preparing' | 'running' | 'problem' | 'stopped' | 'deleting'

export interface Workload {
  id: string
  name: string
  image: string
  status: WorkloadStatus
  runtime_status: string
  count: number
  ready_count: number
  spec_version: number
  observed_spec_version: number | null
  reflected: boolean
  cpu: number
  memory_mb: number
  ports: Port[]
  mounts: Mount[]
  command: string[]
  args: string[]
  env_names: string[]
  file_paths: string[]
  urls: string[]
  internal_address: string
  problems: Problem[]
  created_at: string
  origin: { kind: 'image' | 'template' | 'github'; repository: string; template_id: string; template_name: string }
  database: boolean
  last_reflected_at: string | null
}

export interface WorkloadVersion {
  version: number
  image: string
  cpu: number
  memory_mb: number
  current: boolean
  created_at: string
  changes: { kind: string; text: string }[]
}

export interface EnvRow {
  name: string
  value: string
  secret: boolean
}

export interface FileRow {
  path: string
  content: string
  secret: boolean
}

export interface Container {
  name: string
  state: 'running' | 'starting' | 'terminated'
  restarts: number
  started_at: string
  spec_version: number
  reason?: string
  exit_code?: number
}

export interface ScalingEvent {
  time: string
  state: string
  count: number
  version: number
}

/** 画面用にワークロードへ付け足すモックの情報 */
export interface WorkloadExtra {
  env: EnvRow[]
  files: FileRow[]
  versions: WorkloadVersion[]
  containers: Container[]
  scaling_events: ScalingEvent[]
  terminated: Container[]
  spec_id: string
  github: { repository: string; branch: string; auto_update: boolean; commit: string } | null
  created_label: string
  database_links: string[]
}

export type WorkloadDetail = Workload & WorkloadExtra

export interface LogEntry {
  partial: boolean
  time: string
  workload_id?: string
  workload_name?: string
  instance: string
  spec_version: number
  stream: 'stdout' | 'stderr'
  message: string
}

export interface ResourcePoint {
  time: string
  instances: number
  cpu_millis_avg: number
  cpu_millis_max: number
  memory_bytes_avg: number
  memory_bytes_max: number
}

export interface ResourceSeries {
  resources: { cpu_millis: number; memory_mib: number }
  points: ResourcePoint[]
}

export type RouteStatus = 'creating' | 'ready' | 'deleting'

export interface RoutePath {
  id: string
  path: string
  workload_id: string
  workload_name: string
  port: string
  status: RouteStatus
  reason: string
}

export interface Route {
  /** 自動で割り当てる名前。あとから変えられない */
  name: string
  host: string
  url: string
  /** 追加で設定できる `<name>-run.<domain>` の URL。未設定なら null */
  alias: string | null
  alias_url: string | null
  paths: RoutePath[]
}

export interface AccessLogEntry {
  time: string
  workload_id: string
  method: string
  host: string
  path: string
  status: number
  duration_ms: number
  sent_bytes: number
  client_ip: string | null
}

export interface AccessLogs {
  items: AccessLogEntry[]
  has_more: boolean
}

export interface Mounted {
  workload_id: string
  workload_name: string
  path: string
  read_only: boolean
}

export interface Volume {
  id: string
  name: string
  size_mb: number
  shared: boolean
  status: 'creating' | 'ready' | 'resizing' | 'deleting'
  reason: string
  mounted_by: Mounted[]
  created_at: string
}

export interface RouteUse {
  host: string
  path: string
}

export interface ServiceUse {
  workload_id: string
  workload_name: string
}

export interface Service {
  workload_id: string
  workload_name: string
  name: string
  port: number
  protocol: string
  address: string
  /** このサービスを名前で呼んでいる同じプロジェクトのワークロード */
  used_by_workloads: ServiceUse[]
  used_by_routes: RouteUse[]
}

export interface SpecTemplate {
  id: string
  name: string
  version: number
  image: string
  command: string[]
  args: string[]
  ports: Port[]
  data_paths: string[]
  env_names: string[]
  file_paths: string[]
  workloads: { id: string; name: string; follow: boolean }[]
  updated_at: string
  github?: { repository: string; branch: string }
}

export interface SpecDraft {
  id: string
  name: string
  saved_minutes_ago: number
}

export interface SpecBuild {
  id: string
  name: string
  state: string
}

export type ScheduleKind = 'manual' | 'once' | 'hourly' | 'daily' | 'weekly' | 'cron'
export type RunState = 'queued' | 'starting' | 'running' | 'succeeded' | 'failed' | 'skipped' | 'cancelled'

export interface JobDef {
  id: string
  name: string
  spec_id: string
  spec_name: string
  spec_exists: boolean
  cpu: number
  memory_mb: number
  command: string
  schedule: { kind: ScheduleKind; text: string }
  enabled: boolean
  next_run_at: string | null
  last_run: { id: string; state: RunState; reason: string; exit_code: number | null; created_at: string } | null
}

export interface JobRun {
  id: string
  job_id: string
  job_name: string
  spec_name: string
  trigger: 'manual' | 'schedule'
  state: RunState
  reason: string
  exit_code: number | null
  created_at: string
}

export interface TemplateOption {
  value: string
  label: string
}

export interface TemplateVariable {
  name: string
  label: string
  type: 'string' | 'integer' | 'password' | 'choice' | 'boolean'
  default: string | null
  generate: boolean
  length?: number
  min_length?: number
  max_length?: number
  min?: number
  max?: number
  options?: TemplateOption[]
}

export interface TemplateSummary {
  workloads: number
  volumes: number
  routes: number
}

export interface TemplateItem {
  id: string
  name: string
  description: string
  icon: string
  category: string
  version: string
  summary: TemplateSummary
}

export interface TemplateWorkload {
  name: string
  cpu: number
  memory_mb: number
  env_names: string[]
  file_paths: string[]
  ports: Port[]
  database: boolean
}

export interface TemplateVolume {
  name: string
  size_mb: number
}

export interface TemplateDetail extends TemplateItem {
  variables: TemplateVariable[]
  notes: string
  readme: string
  workloads: TemplateWorkload[]
  volumes: TemplateVolume[]
}

export interface GithubRepo {
  id: number
  full_name: string
  default_branch: string
  description: string | null
  language: string | null
  pushed_at: string | null
  private: boolean
  archived: boolean
}

export interface GithubFolder {
  path: string
  kinds: string[]
}

export interface GithubBuildStep {
  name: string
  status: 'pending' | 'running' | 'done' | 'failed'
}

export interface GithubLink {
  id: string
  repository: string
  branch: string
  folder: string
  method: 'dockerfile' | 'railpack'
  workload_name: string
  auto_update: boolean
  status: 'building' | 'deploying' | 'live' | 'failed'
  message: string
  steps: GithubBuildStep[]
  failed_step: string
  commit: string
  created_at: string
}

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
}

export interface AdminUser {
  id: string
  user_name: string
  role: 'user' | 'admin'
  status: 'active' | 'banned'
  locked: boolean
  must_change_password: boolean
  projects: number
  workloads: number
  created_at: string
}

export interface AdminInvitation {
  id: string
  note: string
  status: 'active' | 'used' | 'expired' | 'revoked'
  created_at: string
  expires_at: string
  used_by: string | null
}

export interface AdminLoginEvent {
  id: number
  user_name: string
  kind: 'signup' | 'login'
  result: 'success' | 'failure'
  reason: string
  ip: string
  occurred_at: string
}

export interface AdminWorkload {
  id: string
  name: string
  project_name: string
  user_name: string
  cpu: number
  memory_mb: number
  count: number
  created_at: string
}

export interface AdminBlock {
  id: string
  network: string
  reason: string
  created_at: string
  expires_at: string | null
}

export interface SuspiciousIp {
  ip: string
  failures: number
  successes: number
  user_names: number
  last_seen: string
  blocked: boolean
}

export interface AdminAuditLog {
  id: number
  time: string
  actor_name: string
  action: string
  target: string
  detail: string
  ip: string
}

export interface Term {
  name: string
  description: string
  why: string
  example: string
}
