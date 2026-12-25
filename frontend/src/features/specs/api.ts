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
