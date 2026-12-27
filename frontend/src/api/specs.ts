// spec(何を動かすかのひな形)の型

/** spec 1 つ */
export interface SpecTemplate {
  id: string
  name: string
  version: number
  image: string
  command: string[]
  args: string[]
  ports: { name: string; port: number; protocol: "http" | "tcp" | "udp" }[]
  data_paths: string[]
  env_names: string[]
  file_paths: string[]
  workloads: { id: string; name: string; follow: boolean }[]
  updated_at: string
}

/** 環境変数と設定ファイル(値つき) */
export interface SpecValues {
  env: { name: string; value: string }[]
  files: { path: string; content: string }[]
}

/** spec の版 1 つ */
export interface SpecVersion {
  version: number
  image: string
  source: "manual" | "build"
  commit: string
  from_version: number
  command: string[]
  args: string[]
  ports: SpecTemplate["ports"]
  env_names: string[]
  file_paths: string[]
  created_at: string
  image_deleted: boolean
  size_bytes: number
}

/** ワークロードが使っている spec の版と、上書き */
export interface WorkloadSpecState {
  spec_id: string
  spec_name: string
  applied_version: number
  latest_version: number
  auto_update: boolean
  failed_version: number
  overrides: { env: string[]; files: string[]; ports: string[]; command: boolean; health_check: boolean }
}
