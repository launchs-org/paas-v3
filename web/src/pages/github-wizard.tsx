// GitHub から追加するウィザードの画面

import { GithubWizard } from '@/components/launchs/github-wizard'
import { useParams, useSearchParams } from '@/lib/router'

export default function GithubWizardPage() {
  const { id } = useParams<{ id: string }>()
  const draft = useSearchParams().get('draft')
  // 下書きを開き直すときは、入力を作り直す。
  return <GithubWizard key={draft ?? ''} projectId={id as string} />
}
