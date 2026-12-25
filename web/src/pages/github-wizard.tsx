// GitHub から追加するウィザードの画面

import { GithubWizard, type GithubReturnNotice, type GithubWizardState } from '@/components/launchs/github-wizard'
import { useParams, useSearchParams } from '@/lib/router'

const GITHUB_STATES: GithubWizardState[] = ['loading', 'error', 'unconfigured', 'disconnected', 'connected']
const NOTICES: Exclude<GithubReturnNotice, null>[] = ['connected', 'denied', 'failed']

export default function GithubWizardPage() {
  const { id } = useParams<{ id: string }>()
  const search = useSearchParams()
  const draft = search.get('draft')
  return (
    <GithubWizard
      key={draft ?? ''}
      projectId={id}
      initialGithubState={GITHUB_STATES.find((state) => state === search.get('github')) ?? 'connected'}
      initialNotice={NOTICES.find((item) => item === search.get('notice')) ?? null}
      resumeDraftId={draft}
    />
  )
}
