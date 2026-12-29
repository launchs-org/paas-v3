import { useState } from 'react'
import { useApi } from '@/api/hooks'
import type { Workload } from '@/api/types'
import { LogViewer } from '@/components/launchs/log-viewer'
import { PageHeader } from '@/components/launchs/ui'
import { WorkloadPicker } from '@/components/launchs/workload-picker'
import { useParams } from '@/lib/router'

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

  const scope = <WorkloadPicker all workloads={workloads} value={workloadId} onChange={setSelected} className="border-b border-line px-3 py-2.5" />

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
