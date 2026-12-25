import { errorText } from '@/api/client'
import { useWorkloadDetail } from '@/api/workload'
import { EmptyState } from '@/components/launchs/ui'
import { WorkloadPanel } from '@/components/launchs/workload-panel'
import { useParams, useSearchParams } from '@/lib/router'

export default function WorkloadDetailPage() {
  const params = useParams<{ id: string; wid: string }>()
  const projectId = params.id as string
  const tab = useSearchParams().get('tab')
  const { detail, error } = useWorkloadDetail(projectId, params.wid as string)

  return (
    <div className="mx-auto w-full max-w-[1400px] px-4 py-6 lg:px-6">
      {detail ? (
        <WorkloadPanel key={detail.id} workload={detail} projectId={projectId} variant="page" initialTab={tab === 'logs' ? 'logs' : 'overview'} />
      ) : error ? (
        <EmptyState title="開けませんでした" description={errorText(error)} />
      ) : (
        <p role="status" className="py-16 text-center text-[13px] text-muted-foreground">読み込んでいます...</p>
      )}
    </div>
  )
}
