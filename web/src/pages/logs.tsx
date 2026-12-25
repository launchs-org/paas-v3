import { TermLink } from '@/components/launchs/controls'
import { LogViewer } from '@/components/launchs/log-viewer'
import { PageHeader } from '@/components/launchs/ui'
import { logs, workloads } from '@/lib/mock'

export default function LogsPage() {
  const sources = workloads.map((w) => ({ id: w.id, label: w.name }))
  return (
    <div className="mx-auto flex h-[calc(100dvh-88px)] min-h-[540px] w-full max-w-[1600px] flex-col px-4 py-6 lg:px-6">
      <div className="shrink-0">
        <PageHeader
          title="ログ"
          description="動いているワークロードが出した記録です。エラーの行は赤で出ます。新しい行が届くと、自動で流れていきます。"
          terms={<TermLink term="ログ" />}
        />
      </div>
      <LogViewer fill entries={logs} sources={sources} />
    </div>
  )
}
