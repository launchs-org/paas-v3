// パイプラインの API を呼ぶ所は、このファイルだけ(backend の /projects/{id}/pipelines)。

import { api, ApiError, errorText } from "@/api/client"

/** 作業用の領域(step の間でファイルを渡す) */
export interface Workspace {
  size_mb: number
  path: string
}

/** 定義の step */
export interface PipelineStep {
  name: string
  spec_id: string
  spec_name: string
  command: string
  cpu: number
  memory_mb: number
  retries: number
  timeout_seconds: number
  volumes: Record<string, string>
}

/** 実行の状態 */
export type PipelineRunState = "queued" | "starting" | "running" | "succeeded" | "failed" | "cancelled"

/** step の状態 */
export type PipelineStepState = "pending" | "running" | "succeeded" | "failed" | "skipped" | "cancelled"

/** 実行の step */
export interface PipelineRunStep {
  name: string
  spec_name: string
  command: string
  state: PipelineStepState
  reason: string
  exit_code: number | null
  output: string
  started_at: string | null
  finished_at: string | null
}

/** 実行 1 回 */
export interface PipelineRun {
  id: string
  pipeline_id: string
  pipeline_name: string
  number: number
  state: PipelineRunState
  reason: string
  created_at: string
  started_at: string | null
  finished_at: string | null
  steps: PipelineRunStep[]
}

/** パイプラインの定義 */
export interface Pipeline {
  id: string
  name: string
  /** 組み込み(リポジトリからのビルド)。変更できない */
  builtin: boolean
  timeout_seconds: number
  workspace: Workspace | null
  steps: PipelineStep[]
  last_run: PipelineRun | null
  created_at: string
  updated_at: string
}

/** 作る、変えるときの入力 */
export interface PipelineInput {
  name: string
  timeout_seconds: number
  workspace: Workspace | null
  steps: Omit<PipelineStep, "spec_name">[]
}

/** step のログ */
export interface PipelineStepLogs {
  items: { time: string; stream: string; message: string }[]
  truncated: boolean
}

/** 実行がまだ終わっていないか */
export function pipelineActive(state: PipelineRunState): boolean {
  return state === "queued" || state === "starting" || state === "running"
}

/** 409 などのエラーを、次にすることが分かる文にする */
export function pipelineErrorText(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case "pipeline_running":
        return "前の回がまだ動いています。完了を待つか、実行の画面で中止してから、もう一度試してください。"
      case "pipeline_busy":
        return "前の回の後片付けがまだ完了していません。少し待ってから、もう一度試してください。"
      case "pipeline_limit":
        return "パイプラインは 1 つのプロジェクトに 50 個までです。使わないものを削除してから、作ってください。"
      case "name_taken":
        return "同じ名前のパイプラインがあります。別の名前にしてください。"
      case "quota_exceeded":
        return error.message + " 使っていないものを減らしてから、もう一度試してください。"
      case "run_finished":
        return "この実行は、すでに完了しています。画面を読み込み直して、結果を確かめてください。"
      case "build_unavailable":
        return "この PaaS では、リポジトリからのビルドを使えません。管理者に確認してください。"
      case "not_found":
        return "使っている spec が見つかりません。画面を読み込み直してから、試してください。"
      default:
        return errorText(error)
    }
  }
  return errorText(error)
}

const base = (projectId: string) => "/projects/" + projectId + "/pipelines"

/** パイプラインの呼び出し */
export const pipelinesApi = {
  /** 実行の一覧(新しい順) */
  runs: (projectId: string, pipelineId: string) => api.get<{ items: PipelineRun[] }>(base(projectId) + "/" + pipelineId + "/runs"),
  /** 一覧 */
  list: (projectId: string) => api.get<{ items: Pipeline[] }>(base(projectId)),
  /** 作る */
  create: (projectId: string, input: PipelineInput) => api.post<Pipeline>(base(projectId), input),
  /** 丸ごと置きかえる */
  replace: (projectId: string, pipelineId: string, input: PipelineInput) => api.put<Pipeline>(base(projectId) + "/" + pipelineId, input),
  /** 削除する(実行の記録も消える) */
  remove: (projectId: string, pipelineId: string) => api.del(base(projectId) + "/" + pipelineId),
  /** 今すぐ 1 回実行する */
  run: (projectId: string, pipelineId: string) => api.post<PipelineRun>(base(projectId) + "/" + pipelineId + "/runs"),
  /** 中止する */
  cancel: (projectId: string, pipelineId: string, runId: string) => api.post<PipelineRun>(base(projectId) + "/" + pipelineId + "/runs/" + runId + "/cancel"),
}
