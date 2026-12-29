import { Play, Square } from 'lucide-react'
import { useState } from 'react'
import type { BuildList } from '@/api/builds'
import { errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { pipelineActive, pipelineErrorText, pipelinesApi, type Pipeline, type PipelineRun } from '@/api/pipelines'
import { ConfirmDialog, NoticeDialog } from '@/components/launchs/dialog'
import { BuildFlow } from '@/components/launchs/build-flow'
import { PipelineConsole } from '@/components/launchs/pipeline-console'
import { PipelineStateMark } from '@/components/launchs/pipeline-state'
import { Callout, EmptyState, ErrorBlock, LoadingBlock, PageHeader } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { dateTime } from '@/lib/format'
import { Link, useParams, useRouter } from '@/lib/router'
import { cn } from '@/lib/utils'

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
    refreshInterval: (latest) => (latest?.items.some((item) => pipelineActive(item.state)) ? 800 : 4000),
    dedupingInterval: 400,
  })
  const runs = runList?.items ?? []
  // 実行中は、実行と同じ間隔で読み直す(終わった後に、spec と公開の結果が入る)。
  const { data: buildList } = useApi<BuildList>(`/projects/${projectId}/builds`, {
    refreshInterval: runs.some((item) => pipelineActive(item.state)) ? 2000 : 4000,
  })
  const build = buildList?.items.find((item) => item.id === pipelineId)
  // URL に回の指定が無ければ、いちばん新しい回を出す。
  const run = params.rid ? runs.find((item) => item.id === params.rid) : runs[0]
  const [confirmCancel, setConfirmCancel] = useState(false)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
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
    <div className="mx-auto w-full max-w-[100rem] px-4 py-6 lg:px-6">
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
      {build && <BuildFlow projectId={projectId} build={build} run={runs[0]} />}

      {build && (
        <div className="mb-4 rounded-card border border-line bg-surface px-4 py-3 text-[0.84375rem] shadow-card">
          <p className="font-mono text-[0.8125rem]">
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
        <div className="grid gap-4 lg:grid-cols-[13.75rem_minmax(0,1fr)]">
          <nav aria-label="実行の記録" className="scroll-thin max-h-[70dvh] space-y-1 overflow-auto">
            {runs.map((item) => (
              <Link
                key={item.id}
                href={`${base}/${pipelineId}/runs/${item.id}`}
                aria-current={item.id === run?.id ? 'page' : undefined}
                className={cn('block rounded-lg border px-3 py-2', item.id === run?.id ? 'border-accent bg-accent-soft/60' : 'border-line bg-surface hover:bg-subtle')}
              >
                <span className="flex items-center justify-between gap-2">
                  <span className="font-mono text-[0.8125rem] font-semibold">#{item.number}</span>
                  <PipelineStateMark state={item.state} />
                </span>
                <span className="mt-0.5 block text-[0.75rem] text-muted-foreground tnum">{dateTime(item.created_at)}</span>
              </Link>
            ))}
          </nav>

          {!run ? (
            <EmptyState title="この実行の記録はありません。" description="古い記録は、新しい 20 回分を残して消えます。" />
          ) : (
            <section aria-label={`#${run.number} の内容`} className="min-w-0 space-y-3">
              {/* 実行の状態は左の一覧に出ているので、ここには理由だけを出す */}
              {run.reason && <p className="text-[0.84375rem] text-muted-foreground">{run.reason}</p>}
              {run.state === 'queued' || run.state === 'starting' ? <Callout tone="info">基盤に渡しています。しばらくお待ちください。</Callout> : null}
              <PipelineConsole key={run.id} run={run} path={`${base}/${pipelineId}/runs/${run.id}`} />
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
