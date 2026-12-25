import { useParams } from '@/lib/router'
import { EmptyState } from '@/components/launchs/ui'
import { WorkloadPanel } from '@/components/launchs/workload-panel'
import { CURRENT_PROJECT_ID, findWorkload } from '@/lib/mock'

export default function WorkloadDetailPage() {
  const params = useParams<{ id: string; wid: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const workload = findWorkload(params?.wid ?? '')

  return (
    <div className="mx-auto w-full max-w-[1400px] px-4 py-6 lg:px-6">
      {!workload ? (
        <EmptyState title="見つかりません" description="このワークロードは、もうありません。" />
      ) : (
        <WorkloadPanel key={workload.id} workload={workload} projectId={projectId} variant="page" />
      )}
    </div>
  )
}
