// backend の API(backend/docs/openapi.yaml)の応答と要求の型。画面が使う項目だけを書く。

/** すべてのエラーの形 */
export interface ErrorBody {
  error: { code: string; message: string; details?: { field: string; message: string }[] }
}

/** ログイン中の利用者 */
export interface User {
  id: string
  user_name: string
  role: "user" | "admin"
  must_change_password: boolean
}

/** ログインの履歴 1 件 */
export interface LoginEvent {
  kind: "signup" | "login"
  result: "success" | "failure"
  reason: string
  ip: string
  user_agent: string
  occurred_at: string
}

/** プロジェクト */
export interface Project {
  id: string
  name: string
  status: "creating" | "active" | "deleting"
  created_at: string
}

/** 上限(CPU は 1000 = 1 コア) */
export interface Limits {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  cpu_millis: number
  memory_mb: number
  volume_mb: number
}

/** 使用量 */
export interface Usage {
  projects: number
  workloads: number
  volumes: number
  volume_total_mb: number
  cpu_millis: number
  memory_mb: number
}

/** 上限と使用量 */
export interface Quota {
  limits: Limits
  usage: Usage
}

/** ワークロードのポート */
export interface Port {
  name: string
  port: number
  protocol: "http" | "tcp" | "udp"
}

/** ボリュームのつなぎ先 */
export interface Mount {
  volume: string
  path: string
  read_only?: boolean
}

/** 状態の理由(初心者向けの文) */
export interface Problem {
  code: string
  title: string
  causes: string[]
  next_steps: string[]
}

/** ワークロードの画面向けの状態 */
export type WorkloadStatus = "preparing" | "running" | "problem" | "stopped" | "deleting"

/** ワークロード */
/** ワークロードのラベル。system はシステムが付けたもの(外せない) */
export interface Label {
  name: string
  system: boolean
}

export interface Workload {
  labels: Label[]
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
  /** どこから作ったか(作ったときの記録で決まる) */
  origin: { kind: "image" | "template" | "github"; repository: string; template_id: string; template_name: string }
  /** テンプレートの定義でデータベースとされたワークロードか */
  database: boolean
  /** 最後に反映が済んだ版を送った時刻(まだ反映が済んでいなければ null) */
  last_reflected_at: string | null
}

/** 環境変数の入力(値を省くと今の値を残す) */
export interface EnvInput {
  name: string
  value?: string | null
}

/** 設定ファイルの入力(中身を省くと今の中身を残す) */
export interface FileInput {
  path: string
  content?: string | null
}

/** ワークロードを作る要求 */
export interface CreateWorkloadRequest {
  name: string
  image: string
  cpu?: number
  memory_mb?: number
  count?: number
  env?: EnvInput[]
  files?: FileInput[]
  ports?: Port[]
}

/** ワークロードを変える要求(送った項目だけが変わる) */
export interface UpdateWorkloadRequest {
  image?: string
  cpu?: number
  memory_mb?: number
  env?: EnvInput[]
  files?: FileInput[]
  ports?: Port[]
}

/** 環境変数と設定ファイルの値(秘密を含む) */
export interface WorkloadValues {
  env: { name: string; value: string; secret: boolean }[]
  files: { path: string; content: string; secret: boolean }[]
}

/** スペックの版 */
export interface WorkloadVersion {
  version: number
  image: string
  cpu: number
  memory_mb: number
  current: boolean
  created_at: string
  /** 1 つ前の版から何を変えたか(最初の版は空。値は含まない) */
  changes: { kind: string; text: string }[]
}

/** ログ 1 行 */
export interface LogEntry {
  partial: boolean
  time: string
  workload_id?: string
  instance: string
  spec_version: number
  stream: "stdout" | "stderr"
  message: string
}

/** ログの 1 ページ */
export interface LogPage {
  items: LogEntry[]
  next_cursor: string | null
}

/** ボリュームをつないでいるワークロード */
export interface Mounted {
  workload_id: string
  workload_name: string
  path: string
  read_only: boolean
}

/** ボリューム */
export interface Volume {
  id: string
  name: string
  size_mb: number
  shared: boolean
  status: "creating" | "ready" | "resizing" | "deleting"
  reason: string
  mounted_by: Mounted[]
  created_at: string
}

/** ルートがサービスを使っている印 */
export interface RouteUse {
  host: string
  path: string
}

/** サービス(ワークロードのポートの見え方) */
export interface Service {
  workload_id: string
  workload_name: string
  name: string
  port: number
  protocol: string
  address: string
  /** クラスタの中の IP(引けないときは空) */
  ip: string
  used_by_routes: RouteUse[]
}

/** 公開 URL の中のパス 1 つ */
export interface RoutePath {
  id: string
  path: string
  workload_id: string
  workload_name: string
  port: string
  status: "creating" | "ready" | "deleting"
  reason: string
}

/** 公開 URL(host ごとにまとめたルート) */
export interface Route {
  name: string
  host: string
  url: string
  /** 利用者が足した host と URL(無ければ空) */
  alias: string
  alias_url: string
  paths: RoutePath[]
}

/** 使用量のグラフの 1 つの点(値は、動いていた全台の合計) */
export interface UsagePoint {
  time: string
  instances: number
  cpu_millis_avg: number
  cpu_millis_max: number
  memory_bytes_avg: number
  memory_bytes_max: number
  received_bytes: number | null
  sent_bytes: number | null
}

/** 使用量のグラフ */
export interface Usage {
  since: string
  until: string
  step_seconds: number
  /** 1 台に割り当てた量。CPU は確保した量(上限ではない)、メモリは上限 */
  resources: { cpu_millis: number; memory_mib: number }
  points: UsagePoint[]
}

/** 公開 URL に届いた呼びかけ 1 件 */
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

/** アクセスログ(新しい順)。has_more は、件数の上限で切ったか */
export interface AccessLogs {
  items: AccessLogEntry[]
  has_more: boolean
}

/** テンプレートの選択肢 */
export interface TemplateOption {
  value: string
  label: string
}

/** テンプレートの入力項目 */
export interface TemplateVariable {
  name: string
  label: string
  type: "string" | "integer" | "password" | "choice" | "boolean"
  default: string | null
  pattern?: string
  min_length?: number
  max_length?: number
  min?: number
  max?: number
  generate: boolean
  length?: number
  options?: TemplateOption[]
}

/** テンプレートの中身の数 */
export interface TemplateSummary {
  workloads: number
  volumes: number
  routes: number
}

/** テンプレートの一覧の 1 件 */
export interface TemplateItem {
  id: string
  name: string
  description: string
  icon: string
  category: string
  version: string
  summary: TemplateSummary
}

/** テンプレートが作るワークロード 1 つ(既定の大きさ。環境変数は名前だけ) */
export interface TemplateWorkload {
  name: string
  cpu: number
  memory_mb: number
  env_names: string[]
  file_paths: string[]
  ports: Port[]
  database: boolean
}

/** テンプレートが作るボリューム 1 つ(既定の容量) */
export interface TemplateVolume {
  name: string
  size_mb: number
}

/** テンプレートの詳細 */
export interface TemplateDetail extends TemplateItem {
  variables: TemplateVariable[]
  notes: string
  readme: string
  needs_name: boolean
  workloads: TemplateWorkload[]
  volumes: TemplateVolume[]
}

/** 「詳しい設定」(ワークロードごと、ボリュームごと。キーはテンプレートの中の名前) */
export interface TemplateOverrides {
  workloads: Record<string, { cpu?: number; memory_mb?: number; env?: { name: string; value: string }[]; files?: { path: string; content: string }[] }>
  volumes: Record<string, { size_mb?: number }>
}

/** テンプレートを適用する要求 */
export interface ApplyTemplateRequest {
  template_id: string
  name?: string
  values?: Record<string, string>
  overrides?: TemplateOverrides
}

/** 適用の手順 1 つ */
export interface ApplyStep {
  kind: "volume" | "workload" | "route"
  name: string
  status: "pending" | "running" | "done" | "failed"
  error?: string
  resource_id?: string
}

/** テンプレートの適用 */
export interface TemplateApply {
  id: string
  template_id: string
  name: string
  status: "running" | "succeeded" | "failed"
  error: string
  steps: ApplyStep[]
  done: number
  total: number
  created_at: string
}

/** 適用で使った値と案内(自動で作ったパスワードを含む) */
export interface TemplateApplyValues {
  values: Record<string, string>
  notes: string
}
