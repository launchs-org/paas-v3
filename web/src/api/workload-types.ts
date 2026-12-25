// ワークロードの詳細の画面で使う行の型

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

export interface ContainerInfo {
  name: string
  state: string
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
