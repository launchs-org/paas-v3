import { Link } from '@/lib/router'
import { useParams, useSearchParams } from '@/lib/router'
import { useEffect, useState } from 'react'
import { ArrowLeft } from 'lucide-react'
import { GithubProgress, type ProgressInitial } from '@/components/launchs/github-progress'
import { getActiveLink, type WizardLink } from '@/lib/github-wizard-store'
import { githubLink } from '@/lib/mock'

const DEFAULT_LINK: WizardLink = {
  id: githubLink.id,
  name: githubLink.workload_name,
  repository: githubLink.repository,
  branch: githubLink.branch,
  publish: true,
  hostName: 'attendance',
  runMode: 'workload',
}

export default function GithubBuildPage() {
  const params = useParams<{ id: string; linkId: string }>()
  const searchParams = useSearchParams()
  const projectId = params?.id ?? 'prj-attendance'
  const linkId = params?.linkId ?? githubLink.id

  const [link, setLink] = useState<WizardLink>(DEFAULT_LINK)
  useEffect(() => {
    const active = getActiveLink(linkId)
    if (active) setLink(active)
  }, [linkId])

  const stateParam = searchParams.get('state')
  const initialState: ProgressInitial =
    stateParam === 'failed' ? 'failed' : stateParam === 'starting-failed' ? 'starting-failed' : 'building'

  return (
    <div className="mx-auto max-w-[860px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        追加の最初に戻る
      </Link>

      <div className="mb-3">
        <h1 className="text-[20px] leading-tight font-semibold tracking-tight">ワークロードを追加する</h1>
      </div>

      <GithubProgress
        key={`${linkId}-${stateParam ?? 'building'}`}
        projectId={projectId}
        name={link.name}
        repository={link.repository}
        branch={link.branch}
        publish={link.publish}
        hostName={link.hostName}
        runMode={link.runMode}
        initialState={initialState}
      />
    </div>
  )
}
