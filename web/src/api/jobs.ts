// ジョブの API を呼ぶ所は、このファイルだけ(backend の /projects/{id}/jobs と job-runs)。

import { api, ApiError, errorText } from "@/api/client"

/** 予定の種類(日本時間で動く) */
export type ScheduleKind = "manual" | "once" | "hourly" | "daily" | "weekly" | "cron"

/** 曜日(英字 3 文字) */
export type Weekday = "sun" | "mon" | "tue" | "wed" | "thu" | "fri" | "sat"

/** 予定。種類ごとに、使う項目だけが入る */
export interface JobSchedule {
  kind: ScheduleKind
  at: string | null
  minute: number | null
  time: string | null
  weekday: Weekday | null
  cron: string | null
  /** 画面に出す説明(日本語) */
  text: string
}

/** 実行の状態 */
export type RunState = "queued" | "starting" | "running" | "succeeded" | "failed" | "skipped" | "cancelled"

/** ジョブの、いちばん新しい実行(一覧に出す要約) */
export interface JobLastRun {
  id: string
  state: RunState
  reason: string
  exit_code: number | null
  created_at: string
}

/** ジョブの定義 */
export interface JobDef {
  id: string
  name: string
  spec_id: string
  spec_name: string
  spec_exists: boolean
  cpu: number
  memory_mb: number
  volumes: Record<string, string>
  command: string
  schedule: JobSchedule
  enabled: boolean
  next_run_at: string | null
  last_run: JobLastRun | null
  created_at: string
}

/** 作る、変えるときの入力。予定は、種類に合う項目だけを入れる */
export interface JobInput {
  name: string
  spec_id: string
  command: string
  cpu: number
  memory_mb: number
  volumes: Record<string, string>
  schedule: { kind: ScheduleKind; at?: string; minute?: number; time?: string; weekday?: Weekday; cron?: string }
}

/** 実行の記録 1 件 */
export interface JobRun {
  id: string
  job_id: string
  job_name: string
  spec_name: string
  command: string
  trigger: "manual" | "schedule"
  scheduled_for: string | null
  state: RunState
  reason: string
  exit_code: number | null
  cpu: number
  memory_mb: number
  created_at: string
  started_at: string | null
  finished_at: string | null
  logs_saved: boolean
}

/** 実行のログの 1 行 */
export interface JobLogLine {
  time: string
  stream: string
  message: string
}

/** 実行のログ。source が live なら動いている最中の分で、saved なら終わったあとに保存した分 */
export interface JobLogs {
  items: JobLogLine[]
  truncated: boolean
  source: "saved" | "live"
}

/** 実行がまだ終わっていないか */
export function runActive(state: RunState): boolean {
  return state === "queued" || state === "starting" || state === "running"
}

/** 409 などのエラーを、次にすることが分かる文にする(code は backend が返す、変わらない文字列) */
export function jobErrorText(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case "job_running":
        return "前の回がまだ動いています。終わるのを待つか、下の「実行の記録」で止めてから、もう一度試してください。"
      case "job_busy":
        return "前の回の後片付けがまだ終わっていません。少し待ってから、もう一度試してください。"
      case "job_limit":
        return "ジョブは 1 つのプロジェクトに 50 個までです。使わないジョブを削除してから、作ってください。"
      case "name_taken":
        return "同じ名前のジョブがあります。別の名前にしてください。"
      case "quota_exceeded":
        return error.message + " 使っていないものを減らしてから、もう一度試してください。"
      case "spec_missing":
        return "ジョブの spec が見つかりません。「変える」から、別の spec を選んで保存してください。"
      case "secret_unavailable":
        return "環境変数や設定ファイルの値を読めませんでした。spec の画面で入れ直してから試してください。"
      case "run_finished":
        return "この実行は、もう終わっています。「実行の記録」を読み込み直して、結果を確かめてください。"
      default:
        return errorText(error)
    }
  }
  return errorText(error)
}

/** ジョブの呼び出し */
export const jobsApi = {
  /** ジョブの一覧 */
  list: (projectId: string) => api.get<{ items: JobDef[] }>("/projects/" + projectId + "/jobs").then((result) => result.items),
  /** 実行の記録(新しい順) */
  runs: (projectId: string) => api.get<{ items: JobRun[] }>("/projects/" + projectId + "/job-runs").then((result) => result.items),
  /** ジョブを作る */
  create: (projectId: string, input: JobInput) => api.post<JobDef>("/projects/" + projectId + "/jobs", input),
  /** ジョブを丸ごと置きかえる(変える) */
  replace: (projectId: string, jobId: string, input: JobInput) => api.put<JobDef>("/projects/" + projectId + "/jobs/" + jobId, input),
  /** ジョブを削除する(実行の記録は残る) */
  remove: (projectId: string, jobId: string) => api.del("/projects/" + projectId + "/jobs/" + jobId),
  /** 今すぐ 1 回動かす */
  run: (projectId: string, jobId: string) => api.post<JobRun>("/projects/" + projectId + "/jobs/" + jobId + "/runs"),
  /** 予定を休む */
  pause: (projectId: string, jobId: string) => api.post<JobDef>("/projects/" + projectId + "/jobs/" + jobId + "/pause"),
  /** 予定を再開する */
  resume: (projectId: string, jobId: string) => api.post<JobDef>("/projects/" + projectId + "/jobs/" + jobId + "/resume"),
  /** 動いている実行を止める */
  cancel: (projectId: string, jobId: string, runId: string) => api.post<JobRun>("/projects/" + projectId + "/jobs/" + jobId + "/runs/" + runId + "/cancel"),
  /** 実行のログ */
  logs: (projectId: string, jobId: string, runId: string) => api.get<JobLogs>("/projects/" + projectId + "/jobs/" + jobId + "/runs/" + runId + "/logs"),
}
