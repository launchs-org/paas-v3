import { useApi } from '@/api/hooks'
import type { Workload } from '@/api/types'
import { TermLink } from '@/components/launchs/controls'
import { LogViewer } from '@/components/launchs/log-viewer'
import { PageHeader } from '@/components/launchs/ui'
import { useParams } from '@/lib/router'

export default function LogsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const { data } = useApi<{ items: Workload[] }>(`/projects/${projectId}/workloads`)
  const sources = (data?.items ?? []).map((workload) => ({ id: workload.id, label: workload.name }))
  return (
    <div className="mx-auto flex h-[calc(100dvh-48px)] min-h-[540px] w-full max-w-[1600px] flex-col px-4 py-6 lg:px-6">
      <div className="shrink-0">
        <PageHeader
          title="ログ"
          description="動いているワークロードが出した、直近 24 時間の記録です。エラーの行は赤で出ます。新しい行が届くと、自動で流れていきます。"
          terms={<TermLink term="ログ" />}
        />
      </div>
      <LogViewer fill path={`/projects/${projectId}/logs`} sources={sources} />
    </div>
  )
}
