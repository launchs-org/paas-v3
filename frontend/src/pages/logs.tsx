import { useState } from 'react'
import { useApi } from '@/api/hooks'
import type { Workload } from '@/api/types'
import { LogViewer } from '@/components/launchs/log-viewer'
import { PageHeader } from '@/components/launchs/ui'
import { useParams } from '@/lib/router'
import { cn } from '@/lib/utils'

export default function LogsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const base = `/projects/${projectId}`
  const { data } = useApi<{ items: Workload[] }>(base + '/workloads')
  const workloads = data?.items ?? []
  const [selected, setSelected] = useState('')
  // 選んでいるワークロードが消えたら、すべてに戻す。
  const workloadId = workloads.some((workload) => workload.id === selected) ? selected : ''
  const one = workloadId ? `${base}/workloads/${workloadId}` : null
  const instances = useApi<{ items: { id: string }[] }>(one && one + '/instances')
  const history = useApi<{ exits: { instance: string }[] }>(one && one + '/history')
  const pods = [
    ...(instances.data?.items ?? []).map((item) => ({ id: item.id, ended: false })),
    ...(history.data?.exits ?? []).map((exit) => ({ id: exit.instance, ended: true })),
  ]

  const scope = (
    <div role="group" aria-label="表示するワークロード" className="no-scrollbar flex shrink-0 items-center gap-1.5 overflow-x-auto border-b border-line px-2.5 py-1.5">
      <span className="shrink-0 pr-1 text-[12px] font-semibold text-muted-foreground">ワークロード</span>
      {[{ id: '', name: 'すべて' }, ...workloads].map((workload) => (
        <button
          key={workload.id}
          type="button"
          aria-pressed={workloadId === workload.id}
          onClick={() => setSelected(workload.id)}
          className={cn(
            'h-7 shrink-0 rounded-lg border px-2.5 text-[13px] whitespace-nowrap transition-colors',
            workloadId === workload.id ? 'border-accent bg-accent-soft font-medium text-accent' : 'border-line text-muted-foreground hover:bg-subtle hover:text-foreground',
          )}
        >
          {workload.name}
        </button>
      ))}
    </div>
  )

  return (
    <div className="mx-auto flex h-[calc(100dvh-104px)] min-h-[560px] w-full max-w-[1600px] flex-col px-4 py-6 md:h-[calc(100dvh-48px)] lg:px-6">
      <div className="shrink-0">
        <PageHeader guide="logs" title="ログ" />
      </div>
      {/* ワークロードを替えたら、Pod の選択は最初に戻す */}
      <LogViewer key={workloadId} fill scope={scope} showPods={workloadId !== ''} pods={pods} path={(one ?? base) + '/logs'} />
    </div>
  )
}
