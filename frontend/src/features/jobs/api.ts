// ジョブの API を呼ぶ所は、このファイルだけ。
// 段階 4 の backend の API ができるまでは、`available` を false にして、画面は「準備中」と書いて押せないようにする。
// つなぐときは、このファイルの中身だけを本物の呼び出しに変える(画面の部品は変えない)。

/** ジョブを動かすきっかけ */
export type JobTrigger =
  | { kind: "manual" }
  | { kind: "once"; at: string }
  | { kind: "repeat"; every: "hour"; minute: number }
  | { kind: "repeat"; every: "day"; time: string }
  | { kind: "repeat"; every: "week"; day: string; time: string }
  | { kind: "repeat"; every: "cron"; cron: string }

/** ジョブの定義 */
export interface JobDef {
  id: string
  name: string
  workloadId: string
  workloadName: string
  command: string
  trigger: JobTrigger
  enabled: boolean
}

/** 作る、変えるときの入力(id は変えるときだけ) */
export type JobInput = Omit<JobDef, "id" | "workloadName" | "enabled"> & { id?: string; enabled?: boolean }

/** 実行の記録 1 件 */
export interface JobRun {
  id: string
  startedAt: string
  jobName: string
  workloadName: string
  how: "manual" | "schedule"
  ok: boolean
}

/** ジョブの呼び出し */
export interface JobsApi {
  /** 連携の API があるか。false の間、画面は押せない */
  available: boolean
  list: (projectId: string) => Promise<JobDef[]>
  runs: (projectId: string) => Promise<JobRun[]>
  save: (projectId: string, input: JobInput) => Promise<void>
  remove: (projectId: string, jobId: string) => Promise<void>
  run: (projectId: string, jobId: string) => Promise<void>
  setEnabled: (projectId: string, jobId: string, enabled: boolean) => Promise<void>
}

/** まだ API が無いことを知らせるエラー */
const NOT_READY = "ジョブは準備中です。"

/** 段階 4 の API ができるまでの、何もしない実装 */
export const jobsApi: JobsApi = {
  available: false,
  list: () => Promise.reject(new Error(NOT_READY)),
  runs: () => Promise.reject(new Error(NOT_READY)),
  save: () => Promise.reject(new Error(NOT_READY)),
  remove: () => Promise.reject(new Error(NOT_READY)),
  run: () => Promise.reject(new Error(NOT_READY)),
  setEnabled: () => Promise.reject(new Error(NOT_READY)),
}
