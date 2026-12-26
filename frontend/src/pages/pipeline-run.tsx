import { Play, Square } from 'lucide-react'
import { useLayoutEffect, useRef, useState } from 'react'
import type { BuildList } from '@/api/builds'
import { errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { pipelineActive, pipelineErrorText, pipelinesApi, type Pipeline, type PipelineRun, type PipelineRunStep, type PipelineStepLogs } from '@/api/pipelines'
import { ConfirmDialog, NoticeDialog } from '@/components/launchs/dialog'
import { PipelineStateMark } from '@/components/launchs/pipeline-state'
import { Callout, EmptyState, ErrorBlock, LoadingBlock, PageHeader } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { dateTime } from '@/lib/format'
import { Link, useParams, useRouter } from '@/lib/router'
import { cn } from '@/lib/utils'

/** かかった時間。動いている間は、今までの時間 */
function elapsed(step: PipelineRunStep): string {
  if (!step.started_at) return ''
  const end = step.finished_at ? new Date(step.finished_at).getTime() : Date.now()
  const total = Math.max(0, Math.round((end - new Date(step.started_at).getTime()) / 1000))
  if (total < 60) return `${total} 秒`
  const minutes = Math.floor(total / 60)
  return minutes < 60 ? `${minutes} 分 ${total % 60} 秒` : `${Math.floor(minutes / 60)} 時間 ${minutes % 60} 分`
}

/** ログを読み直す間隔と、step が終わった後も読み直す時間(ログは少し遅れて届く)。ミリ秒 */
const LOG_POLL_MS = 1500
const LOG_TRAILING_MS = 30_000

/** step 1 つのログ。いちばん下を見ている間は、新しい行に合わせて自動で下へ送る */
function StepLog({ path, step }: { path: string; step: PipelineRunStep }) {
  const { data, error } = useApi<PipelineStepLogs>(path, {
    refreshInterval: () => (step.state === 'running' || (step.finished_at && Date.now() - new Date(step.finished_at).getTime() < LOG_TRAILING_MS) ? LOG_POLL_MS : 0),
  })
  const box = useRef<HTMLDivElement>(null)
  // 上へ戻って読んでいる間は、勝手に下へ送らない。
  const [following, setFollowing] = useState(true)
  useLayoutEffect(() => {
    if (following && box.current) box.current.scrollTop = box.current.scrollHeight
  }, [data, following])
  const lines = (data?.items ?? []).map((line) => line.message)
  if (!data) lines.push(error ? errorText(error) : '読み込んでいます...')
  else if (lines.length === 0) lines.push(step.state === 'running' ? 'まだ出力がありません。' : '記録された行はありません(ログは保存期間を過ぎると消えます)。')
  return (
    <div className="relative">
    <div
      ref={box}
      onScroll={(event) => {
        const element = event.currentTarget
        setFollowing(element.scrollHeight - element.scrollTop - element.clientHeight < 28)
      }}
      role="log" tabIndex={0} aria-label={`${step.name} のログ`} className="scroll-thin max-h-[50dvh] overflow-auto rounded-xl border border-line bg-terminal py-2.5 font-mono text-[13px] leading-[1.7] text-terminal-fg">
      {data?.truncated && <p className="px-3.5 text-terminal-muted">長いので、最後の部分だけを出しています。</p>}
      <div className="w-max min-w-full">
        {lines.map((line, index) => (
          <div key={index} className="flex gap-3 px-3.5 whitespace-pre">
            <span className="w-8 shrink-0 text-right text-terminal-muted/50 select-none tnum" aria-hidden>
              {index + 1}
            </span>
            <span>{line}</span>
          </div>
        ))}
      </div>
    </div>
    {!following && (
      <Button variant="outline" size="xs" className="absolute right-3 bottom-3 bg-surface" onClick={() => setFollowing(true)}>
        いちばん下へ
      </Button>
    )}
    </div>
  )
}

export default function PipelineRunPage() {
  const params = useParams<{ id: string; pid: string; rid: string }>()
  const projectId = params.id as string
  const pipelineId = params.pid as string
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const base = `/projects/${projectId}/pipelines`
  const { data: pipeline, error: pipelineError } = useApi<Pipeline>(`${base}/${pipelineId}`)
  // 動いている間は、状態を短い間隔で読み直す。
  const { data: runList } = useApi<{ items: PipelineRun[] }>(`${base}/${pipelineId}/runs`, {
    refreshInterval: (latest) => (latest?.items.some((item) => pipelineActive(item.state)) ? 2000 : 4000),
  })
  const runs = runList?.items ?? []
  // 実行中は、実行と同じ間隔で読み直す(終わった後に、spec と公開の結果が入る)。
  const { data: buildList } = useApi<BuildList>(`/projects/${projectId}/builds`, {
    refreshInterval: runs.some((item) => pipelineActive(item.state)) ? 2000 : 4000,
  })
  const build = buildList?.items.find((item) => item.id === pipelineId)
  // URL に回の指定が無ければ、いちばん新しい回を出す。
  const run = params.rid ? runs.find((item) => item.id === params.rid) : runs[0]
  const [opened, setOpened] = useState<{ run: string; index: number } | null>(null)
  const [confirmCancel, setConfirmCancel] = useState(false)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
  // 何も選んでいなければ、動いている step か、失敗した step のログを開いておく。
  const automatic = run ? run.steps.findIndex((step) => step.state === 'running' || step.state === 'failed') : -1
  const openIndex = run && opened?.run === run.id ? opened.index : automatic

  async function send(action: () => Promise<unknown>) {
    try {
      await action()
      await refresh()
    } catch (caught) {
      await refresh()
      setNotice({ title: '失敗しました', body: pipelineErrorText(caught) })
    }
  }

  const busy = runs.some((item) => pipelineActive(item.state))

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title={pipeline?.name ?? 'パイプライン'}
        back={{ href: base, label: 'パイプライン' }}
        description={run ? `#${run.number}・${dateTime(run.created_at)} に実行` : undefined}
        actions={
          <>
            {run && pipelineActive(run.state) && (
              <Button variant="danger-outline" size="md" onClick={() => setConfirmCancel(true)}>
                <Square className="size-3.5" aria-hidden />
                中止
              </Button>
            )}
            <Button
              variant="primary"
              size="md"
              disabled={!pipeline || busy}
              onClick={() =>
                void send(async () => {
                  const started = await pipelinesApi.run(projectId, pipelineId)
                  await refresh()
                  router.push(`${base}/${pipelineId}/runs/${started.id}`)
                })
              }
            >
              <Play className="size-3.5" aria-hidden />
              実行
            </Button>
          </>
        }
      />

      {build && (
        <div className="mb-4 rounded-card border border-line bg-surface px-4 py-3 text-[13.5px] shadow-card">
          <p className="font-mono text-[13px]">
            github.com/{build.repository}({build.branch})・{build.method === 'railpack' ? 'Railpack' : build.dockerfile}
          </p>
          {build.spec_id ? (
            <p className="mt-1">
              ビルドできた spec:{' '}
              <Link href={`/projects/${projectId}/specs`} className="font-semibold text-accent hover:underline">
                {build.name}
              </Link>
              (spec の画面から起動できます)
            </p>
          ) : (
            <p className="mt-1 text-muted-foreground">ビルドが成功すると、spec「{build.name}」ができます。</p>
          )}
          {build.publish_error && <p className="mt-1 text-danger">{build.publish_error}</p>}
        </div>
      )}

      {pipelineError ? (
        <ErrorBlock reason={errorText(pipelineError)} />
      ) : !runList ? (
        <LoadingBlock />
      ) : runs.length === 0 ? (
        <EmptyState title="まだ実行していません。" description="「実行」を押すと、step を上から順に実行します。" />
      ) : (
        <div className="grid gap-4 lg:grid-cols-[220px_minmax(0,1fr)]">
          <nav aria-label="実行の記録" className="scroll-thin max-h-[70dvh] space-y-1 overflow-auto">
            {runs.map((item) => (
              <Link
                key={item.id}
                href={`${base}/${pipelineId}/runs/${item.id}`}
                aria-current={item.id === run?.id ? 'page' : undefined}
                className={cn('block rounded-lg border px-3 py-2', item.id === run?.id ? 'border-accent bg-accent-soft/60' : 'border-line bg-surface hover:bg-subtle')}
              >
                <span className="flex items-center justify-between gap-2">
                  <span className="font-mono text-[13px] font-semibold">#{item.number}</span>
                  <PipelineStateMark state={item.state} />
                </span>
                <span className="mt-0.5 block text-[12px] text-muted-foreground tnum">{dateTime(item.created_at)}</span>
              </Link>
            ))}
          </nav>

          {!run ? (
            <EmptyState title="この実行の記録はありません。" description="古い記録は、新しい 20 回分を残して消えます。" />
          ) : (
            <section aria-label={`#${run.number} の内容`} className="min-w-0 space-y-3">
              {/* 実行の状態は左の一覧に出ているので、ここには理由だけを出す */}
              {run.reason && <p className="text-[13.5px] text-muted-foreground">{run.reason}</p>}
              {run.state === 'queued' || run.state === 'starting' ? <Callout tone="info">基盤に渡しています。しばらくお待ちください。</Callout> : null}
              <ol className="space-y-2">
                {run.steps.map((step, index) => {
                  const open = openIndex === index
                  const hasLog = step.state !== 'pending' && step.state !== 'skipped'
                  return (
                    <li key={step.name} className="rounded-card border border-line bg-surface shadow-card">
                      <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 px-4 py-3">
                        <span className="w-5 text-[12.5px] text-faint tnum">{index + 1}</span>
                        <span className="min-w-0 flex-1">
                          <span className="block font-mono text-[14px] font-semibold">{step.name}</span>
                          <span className="block truncate font-mono text-[12px] text-muted-foreground" title={step.command}>
                            {step.spec_name}・{step.command}
                          </span>
                        </span>
                        <PipelineStateMark state={step.state} />
                        <span className="w-[88px] text-right text-[12.5px] text-muted-foreground tnum">{elapsed(step)}</span>
                        <Button variant="ghost" size="xs" disabled={!hasLog} aria-expanded={open} onClick={() => setOpened({ run: run.id, index: open ? -1 : index })}>
                          {open ? 'ログを閉じる' : 'ログ'}
                        </Button>
                      </div>
                      {(step.reason || typeof step.exit_code === 'number' || step.output) && (
                        <div className="border-t border-line px-4 py-2 text-[12.5px] text-muted-foreground">
                          {typeof step.exit_code === 'number' && <p className="tnum">終了コード {step.exit_code}</p>}
                          {step.reason && <p>{step.reason}</p>}
                          {step.output && <p className="font-mono break-all whitespace-pre-wrap">出力: {step.output}</p>}
                        </div>
                      )}
                      {open && hasLog && (
                        <div className="border-t border-line p-3">
                          <StepLog path={`${base}/${pipelineId}/runs/${run.id}/steps/${index}/logs`} step={step} />
                        </div>
                      )}
                    </li>
                  )
                })}
              </ol>
            </section>
          )}
        </div>
      )}

      <ConfirmDialog
        open={confirmCancel}
        onOpenChange={setConfirmCancel}
        title="この実行を中止しますか？"
        confirmLabel="中止する"
        onConfirm={() => {
          if (run) void send(() => pipelinesApi.cancel(projectId, pipelineId, run.id))
        }}
      >
        動いている step を止めます。残りの step は実行しません。
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}
