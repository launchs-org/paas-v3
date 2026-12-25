// ワークロード 1 つ分の、画面に要る情報と操作

import type { ContainerInfo, EnvRow, FileRow, ScalingEvent } from './workload-types'
import { api } from './client'
import type { GithubLink } from './github'
import { useApi } from './hooks'
import type { SpecTemplate } from './specs'
import type { Route, Volume, Workload, WorkloadValues, WorkloadVersion } from './types'
import { dateTime } from '@/lib/format'

export type { ContainerInfo, EnvRow, FileRow, ScalingEvent }

export type WorkloadDetail = Workload & {
  env: EnvRow[]
  files: FileRow[]
  versions: WorkloadVersion[]
  containers: ContainerInfo[]
  terminated: ContainerInfo[]
  scaling_events: ScalingEvent[]
  /** このワークロードが使っている spec(無ければ null) */
  spec: SpecTemplate | null
  github: GithubLink | null
  routes: Route[]
  volumes: Volume[]
  /** 同じプロジェクトのデータベース */
  databases: Workload[]
}

interface Instance {
  id: string
  spec_version: number
  state: string
  restarts: number
  started_at: string | null
}

interface History {
  events: { time: string; status: string; ready_count: number; count: number | null; spec_version: number; reasons: { title?: string; message?: string }[] }[]
  exits: { instance: string; spec_version: number; finished_at: string; exit_code: number | null; reason: string }[]
}

const STATUS_LABEL: Record<string, string> = { running: '稼働中', preparing: '準備中', problem: '問題あり', stopped: '停止中', deleting: '削除中', degraded: '一部が停止', failed: '失敗', pending: '準備中' }

/** 詳細の画面に要るものを、まとめて読む。値(env とファイル)が読めるまでは null */
export function useWorkloadDetail(projectId: string, workloadId: string) {
  const base = `/projects/${projectId}`
  const one = `${base}/workloads/${workloadId}`
  const workload = useApi<Workload>(one)
  const values = useApi<WorkloadValues>(one + '/values')
  const versions = useApi<{ items: WorkloadVersion[] }>(one + '/versions')
  const instances = useApi<{ items: Instance[] }>(one + '/instances')
  const history = useApi<History>(one + '/history')
  const specs = useApi<{ items: SpecTemplate[] }>(base + '/specs')
  const links = useApi<{ items: GithubLink[] }>(base + '/github/links')
  const routes = useApi<{ items: Route[] }>(base + '/routes')
  const volumes = useApi<{ items: Volume[] }>(base + '/volumes')
  const workloads = useApi<{ items: Workload[] }>(base + '/workloads')

  let detail: WorkloadDetail | null = null
  if (workload.data && values.data) {
    detail = {
      ...workload.data,
      env: values.data.env,
      files: values.data.files,
      versions: versions.data?.items ?? [],
      containers: (instances.data?.items ?? []).map((item) => ({
        name: item.id,
        state: item.state,
        restarts: item.restarts,
        spec_version: item.spec_version,
        started_at: item.started_at ? dateTime(item.started_at) : '—',
      })),
      terminated: (history.data?.exits ?? []).map((exit) => ({
        name: exit.instance,
        state: 'terminated',
        restarts: 0,
        spec_version: exit.spec_version,
        started_at: dateTime(exit.finished_at),
        reason: exit.reason,
        exit_code: exit.exit_code ?? undefined,
      })),
      scaling_events: (history.data?.events ?? []).map((event) => ({
        time: dateTime(event.time),
        state: STATUS_LABEL[event.status] ?? event.status,
        count: event.ready_count,
        version: event.spec_version,
      })),
      spec: specs.data?.items.find((spec) => spec.workloads.some((used) => used.id === workloadId)) ?? null,
      github: links.data?.items.find((link) => link.workload_id === workloadId) ?? null,
      routes: routes.data?.items ?? [],
      volumes: volumes.data?.items ?? [],
      databases: (workloads.data?.items ?? []).filter((item) => item.database && item.id !== workloadId),
    }
  }
  return { detail, error: workload.error ?? values.error }
}

/** 画面で直した内容(送った項目だけが変わる) */
export interface WorkloadChange {
  cpu?: number
  memory_mb?: number
  command?: string[]
  args?: string[]
  env?: { name: string; value?: string }[]
  files?: { path: string; content?: string }[]
  ports?: Workload['ports']
}

export function workloadApi(projectId: string, workloadId: string) {
  const one = `/projects/${projectId}/workloads/${workloadId}`
  return {
    scale: (count: number) => api.put(one + '/count', { count }),
    stop: () => api.post(one + '/stop'),
    start: () => api.post(one + '/start'),
    restart: () => api.post(one + '/restart'),
    remove: () => api.del(one),
    setLabels: (labels: string[]) => api.put(one + '/labels', { labels }),
    rollback: (version: number) => api.post(one + '/rollback', { version }),
    update: (change: WorkloadChange) => api.patch(one, change),
    mount: (volume: string, path: string) => api.put(`${one}/mounts/${encodeURIComponent(volume)}`, { path }),
    unmount: (volume: string) => api.del(`${one}/mounts/${encodeURIComponent(volume)}`),
  }
}
