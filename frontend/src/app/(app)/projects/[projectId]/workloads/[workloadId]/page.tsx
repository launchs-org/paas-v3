import { Suspense } from "react"
import { WorkloadDetail } from "@/features/workloads/WorkloadDetail"

/** ワークロード 1 つの画面 */
export default async function WorkloadPage({ params }: { params: Promise<{ projectId: string; workloadId: string }> }) {
  const { projectId, workloadId } = await params
  return (
    <Suspense>
      <WorkloadDetail projectId={projectId} workloadId={workloadId} />
    </Suspense>
  )
}
