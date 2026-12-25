// GitHub から追加したあとの、準備の進み具合の画面

import { ArrowLeft } from 'lucide-react'
import { GithubProgress } from '@/components/launchs/github-progress'
import { Link, useParams } from '@/lib/router'

export default function GithubBuildPage() {
  const params = useParams<{ id: string; linkId: string }>()
  const projectId = params.id as string
  const linkId = params.linkId as string
  return (
    <div className="mx-auto max-w-[860px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        追加の最初に戻る
      </Link>
      <h1 className="mb-3 text-[20px] leading-tight font-semibold tracking-tight">ワークロードを追加する</h1>
      <GithubProgress key={linkId} projectId={projectId} linkId={linkId} />
    </div>
  )
}
