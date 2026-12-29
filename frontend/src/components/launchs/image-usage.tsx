// プロジェクトのイメージの使用量。
import { useApi } from '@/api/hooks'
import { Card, CardHeader } from '@/components/launchs/ui'
import { cn } from '@/lib/utils'

interface ImageUsage {
  used_bytes: number
  limit_bytes: number
  image_limit_bytes: number
}

const megabytes = (bytes: number) => `${Math.round(bytes / 1048576).toLocaleString('ja-JP')} MB`

export function ImageUsageCard({ projectId }: { projectId: string }) {
  const { data } = useApi<ImageUsage>(`/projects/${projectId}/image-usage`)
  // レジストリが無い PaaS では、上限が 0 で返る。
  if (!data || data.limit_bytes === 0) return null
  const ratio = Math.min(1, data.used_bytes / data.limit_bytes)
  return (
    <Card>
      <CardHeader title="イメージの容量" description={`ビルドしたイメージの合計です(圧縮後)。1 つ ${megabytes(data.image_limit_bytes)} まで。足りなくなると、使っていない古いものから削除します。`} />
      <div className="px-4 pb-4">
        <p className="text-[0.875rem] tnum">
          {megabytes(data.used_bytes)} / {megabytes(data.limit_bytes)}
        </p>
        <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-subtle">
          <div className={cn('h-full rounded-full', ratio >= 0.8 ? 'bg-warning' : 'bg-accent')} style={{ width: `${ratio * 100}%` }} />
        </div>
      </div>
    </Card>
  )
}
