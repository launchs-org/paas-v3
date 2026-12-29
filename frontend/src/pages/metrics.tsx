// メトリクスの画面。ワークロードを選んで、CPU とメモリと通信の量を見る。

import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { Workload } from '@/api/types'
import { MetricsPanel } from '@/components/launchs/metrics'
import { EmptyState, PageHeader } from '@/components/launchs/ui'
import { WorkloadPicker } from '@/components/launchs/workload-picker'
import { useParams } from '@/lib/router'

export default function MetricsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const { data, error } = useApi<{ items: Workload[] }>(`/projects/${projectId}/workloads`)
  const workloads = data?.items ?? []
  const [selected, setSelected] = useState('')
  const workload = workloads.find((item) => item.id === selected) ?? workloads[0]

  return (
    <div className="mx-auto w-full max-w-[100rem] px-4 py-6 lg:px-6">
      <PageHeader guide="metrics" title="メトリクス" />
      {!data ? (
        <p role="status" className="py-10 text-center text-[0.875rem] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : !workload ? (
        <EmptyState title="まだワークロードがありません。" description="ワークロードを追加すると、使っている量がここに出ます。" />
      ) : (
        <>
          <WorkloadPicker workloads={workloads} value={workload.id} onChange={setSelected} className="mb-5" />
          <MetricsPanel key={workload.id} projectId={projectId} workloadId={workload.id} />
        </>
      )}
    </div>
  )
}
