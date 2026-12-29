// リポジトリからのビルドが、公開まで今どこにいるかを 1 本で出す。
// ビルド → spec の版 → ワークロード → 公開 URL の順に、それぞれの画面へ行ける。
import { ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import type { Build } from '@/api/builds'
import { useApi } from '@/api/hooks'
import type { PipelineRun } from '@/api/pipelines'
import type { SpecTemplate } from '@/api/specs'
import type { Workload } from '@/api/types'
import { pipelineActive } from '@/api/pipelines'
import { ToneDot } from '@/components/launchs/ui'
import { Link } from '@/lib/router'

type Tone = 'success' | 'accent' | 'danger' | 'muted'

function Stage({ tone, title, children }: { tone: Tone; title: string; children: ReactNode }) {
  return (
    <div className="min-w-0 flex-1 rounded-xl border border-line bg-surface px-3 py-2.5">
      <p className="flex items-center gap-1.5 text-[0.75rem] font-semibold text-muted-foreground">
        <ToneDot tone={tone} />
        {title}
      </p>
      <div className="mt-1 text-[0.84375rem] break-all">{children}</div>
    </div>
  )
}

export function BuildFlow({ projectId, build, run }: { projectId: string; build: Build; run?: PipelineRun }) {
  const base = `/projects/${projectId}`
  const { data: specs } = useApi<{ items: SpecTemplate[] }>(`${base}/specs`)
  const { data: workloads } = useApi<{ items: Workload[] }>(`${base}/workloads`)
  const spec = specs?.items.find((item) => item.id === build.spec_id)
  const used = (spec?.workloads ?? []).map((ref) => workloads?.items.find((item) => item.id === ref.id)).filter((item): item is Workload => Boolean(item))
  const urls = used.flatMap((workload) => workload.urls ?? [])
  const running = used.filter((workload) => workload.status === 'running').length
  const link = 'text-accent underline-offset-4 hover:underline'
  const arrow = <ChevronRight className="hidden size-4 shrink-0 self-center text-faint sm:block" aria-hidden />

  const buildTone: Tone = !run ? 'muted' : pipelineActive(run.state) ? 'accent' : run.state === 'succeeded' ? 'success' : 'danger'
  const buildText = !run ? '未実行' : pipelineActive(run.state) ? '実行中' : run.state === 'succeeded' ? '完了' : '失敗'

  return (
    <div className="mb-4">
      <div className="flex flex-col gap-2 sm:flex-row">
        <Stage tone={buildTone} title="ビルド">
          {buildText}
          <span className="block text-[0.78125rem] text-muted-foreground">
            {build.repository}({build.branch})
          </span>
        </Stage>
        {arrow}
        <Stage tone={spec ? 'success' : 'muted'} title="spec">
          {spec ? (
            <Link href={`${base}/specs`} className={link}>
              {spec.name} v{spec.version}
            </Link>
          ) : (
            <span className="text-muted-foreground">ビルドが完了すると作られます</span>
          )}
        </Stage>
        {arrow}
        <Stage tone={used.length === 0 ? 'muted' : running === used.length ? 'success' : 'accent'} title="ワークロード">
          {used.length === 0 ? (
            spec ? (
              <Link href={`${base}/specs`} className={link}>
                spec の画面から起動する
              </Link>
            ) : (
              <span className="text-muted-foreground">まだありません</span>
            )
          ) : (
            used.map((workload) => (
              <Link key={workload.id} href={`${base}/workloads/${workload.id}`} className={`${link} mr-2`}>
                {workload.name}
              </Link>
            ))
          )}
        </Stage>
        {arrow}
        <Stage tone={urls.length > 0 && running > 0 ? 'success' : 'muted'} title="公開 URL">
          {urls.length === 0 ? (
            used.length > 0 ? (
              <Link href={`${base}/routes`} className={link}>
                ルートで公開する
              </Link>
            ) : (
              <span className="text-muted-foreground">まだありません</span>
            )
          ) : (
            urls.map((url) => (
              <a key={url} href={url} target="_blank" rel="noreferrer" className={`${link} block`}>
                {url}
              </a>
            ))
          )}
        </Stage>
      </div>
      {build.publish_error && <p className="mt-2 text-[0.84375rem] text-danger">{build.publish_error}</p>}
    </div>
  )
}
