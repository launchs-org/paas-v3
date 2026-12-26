import { ChevronRight, GitBranch, Play, Plus, Workflow } from 'lucide-react'
import { useState } from 'react'
import { buildsApi, type BuildList } from '@/api/builds'
import { errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { pipelineActive, pipelineErrorText, pipelinesApi, type Pipeline } from '@/api/pipelines'
import type { SpecTemplate } from '@/api/specs'
import type { Volume } from '@/api/types'
import { BuildDialog } from '@/components/launchs/build-dialog'
import { ConfirmDialog, NoticeDialog } from '@/components/launchs/dialog'
import { PipelineDialog } from '@/components/launchs/pipeline-dialog'
import { PipelineStateMark } from '@/components/launchs/pipeline-state'
import { EmptyState, PageHeader, TableWrap, Td, Th } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { dateTime } from '@/lib/format'
import { Link, useParams, useRouter } from '@/lib/router'

export default function PipelinesPage() {
  const projectId = useParams<{ id: string }>().id as string
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const { data, error } = useApi<{ items: Pipeline[] }>(`/projects/${projectId}/pipelines`)
  const { data: specList } = useApi<{ items: SpecTemplate[] }>(`/projects/${projectId}/specs`)
  const { data: volumeList } = useApi<{ items: Volume[] }>(`/projects/${projectId}/volumes`)
  const { data: buildList } = useApi<BuildList>(`/projects/${projectId}/builds`)
  const pipelines = data?.items ?? []
  const buildOf = (id: string) => buildList?.items.find((build) => build.id === id)
  const [building, setBuilding] = useState(false)
  const [dialog, setDialog] = useState<{ pipeline: Pipeline | null } | null>(null)
  const [runTarget, setRunTarget] = useState<Pipeline | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Pipeline | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
  const base = `/projects/${projectId}/pipelines`

  /** 操作を送る。うまくいかなければ、次にすることを窓で知らせる */
  async function send(action: () => Promise<unknown>) {
    try {
      await action()
      await refresh()
    } catch (caught) {
      await refresh()
      setNotice({ title: '失敗しました', body: pipelineErrorText(caught) })
    }
  }

  const createButton = (
    <div className="flex flex-wrap justify-center gap-2">
      {buildList?.available && (
        <Button variant="outline" size="md" onClick={() => setBuilding(true)}>
          <GitBranch className="size-4" aria-hidden />
          リポジトリからビルド
        </Button>
      )}
      <Button variant="primary" size="md" onClick={() => setDialog({ pipeline: null })}>
        <Plus className="size-4" aria-hidden />
        パイプラインを作る
      </Button>
    </div>
  )

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader title="パイプライン" description="いくつかの仕事を順番に実行する流れです。前の step が成功したら、次の step を始めます。" actions={createButton} />

      {!data ? (
        <p role="status" className="py-10 text-center text-[14px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : pipelines.length === 0 ? (
        <EmptyState icon={<Workflow className="size-5" aria-hidden />} title="パイプラインはまだありません。" description="データを集めてから送る、のような、順番のある仕事を作れます。" action={createButton} />
      ) : (
        <TableWrap>
          <table className="w-full">
            <thead>
              <tr>
                <Th>パイプライン</Th>
                <Th>step</Th>
                <Th>最後の実行</Th>
                <Th className="w-[260px]">操作</Th>
              </tr>
            </thead>
            <tbody>
              {pipelines.map((pipeline) => {
                const last = pipeline.last_run
                return (
                  <tr key={pipeline.id} className="border-t border-line transition-colors hover:bg-inset/70">
                    <Td>
                      <Link href={`${base}/${pipeline.id}`} className="font-mono text-[14px] font-semibold text-foreground hover:text-accent">
                        {pipeline.name}
                      </Link>
                      {pipeline.builtin && (
                        <>
                          <span className="ml-2 rounded-md bg-accent-soft px-1.5 py-0.5 text-[11.5px] font-medium text-accent">組み込み</span>
                          <span className="mt-0.5 block font-mono text-[12px] text-muted-foreground">
                            {buildOf(pipeline.id)?.repository}@{buildOf(pipeline.id)?.branch}
                          </span>
                        </>
                      )}
                    </Td>
                    <Td className="text-[13px]">
                      {pipeline.builtin && <span className="text-muted-foreground">取得 → ビルド → 保存</span>}
                      <span className={pipeline.builtin ? 'hidden' : 'block text-muted-foreground tnum'}>{pipeline.steps.length} 個</span>
                      <span className="mt-0.5 flex max-w-[460px] flex-wrap items-center gap-1 font-mono text-[12.5px] text-foreground">
                        {pipeline.steps.map((step, index) => (
                          <span key={step.name} className="inline-flex items-center gap-1">
                            {index > 0 && <ChevronRight className="size-3 text-faint" aria-hidden />}
                            {step.name}
                          </span>
                        ))}
                      </span>
                    </Td>
                    <Td>
                      {last ? (
                        <Link href={`${base}/${pipeline.id}/runs/${last.id}`} className="inline-block">
                          <PipelineStateMark state={last.state} />
                          <span className="mt-0.5 block text-[12.5px] text-muted-foreground tnum">
                            #{last.number}・{dateTime(last.created_at)}
                          </span>
                        </Link>
                      ) : (
                        <span className="text-[13px] text-muted-foreground">まだ実行していません</span>
                      )}
                    </Td>
                    <Td>
                      <div className="flex flex-wrap items-center gap-1">
                        <Button variant="primary" size="xs" disabled={Boolean(last && pipelineActive(last.state))} onClick={() => setRunTarget(pipeline)}>
                          <Play className="size-3" aria-hidden />
                          実行
                        </Button>
                        <Button variant="ghost" size="xs" onClick={() => router.push(`${base}/${pipeline.id}`)}>
                          実行の記録
                        </Button>
                        {!pipeline.builtin && (
                          <Button variant="ghost" size="xs" onClick={() => setDialog({ pipeline })}>
                            変える
                          </Button>
                        )}
                        <Button variant="ghost" size="xs" className="text-muted-foreground hover:text-danger" onClick={() => setDeleteTarget(pipeline)}>
                          {pipeline.builtin ? '登録を解除' : '削除'}
                        </Button>
                      </div>
                    </Td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </TableWrap>
      )}

      {building && (
        <BuildDialog
          onClose={() => setBuilding(false)}
          onSave={(input) =>
            void send(async () => {
              const created = await buildsApi.create(projectId, input)
              setBuilding(false)
              await refresh()
              router.push(`${base}/${created.build.id}/runs/${created.run.id}`)
            })
          }
        />
      )}

      {dialog && (
        <PipelineDialog
          pipeline={dialog.pipeline}
          specs={specList?.items ?? []}
          volumes={volumeList?.items ?? []}
          onClose={() => setDialog(null)}
          onSave={(input) => {
            const editing = dialog.pipeline
            // 断られたときに入力が消えないように、保存できてから窓を閉じる。
            void send(async () => {
              await (editing ? pipelinesApi.replace(projectId, editing.id, input) : pipelinesApi.create(projectId, input))
              setDialog(null)
            })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(runTarget)}
        onOpenChange={(open) => !open && setRunTarget(null)}
        title={runTarget ? `${runTarget.name} を実行しますか？` : ''}
        confirmLabel="実行する"
        tone="primary"
        onConfirm={() => {
          if (!runTarget) return
          const target = runTarget
          void send(async () => {
            const run = await pipelinesApi.run(projectId, target.id)
            router.push(`${base}/${target.id}/runs/${run.id}`)
          })
        }}
      >
        <p>今の spec の内容で、step を上から順に実行します。</p>
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title={deleteTarget ? `${deleteTarget.name} を${deleteTarget.builtin ? '登録から解除' : '削除'}しますか？` : ''}
        confirmLabel={deleteTarget?.builtin ? '解除する' : '削除する'}
        onConfirm={() => {
          if (!deleteTarget) return
          const target = deleteTarget
          void send(() => (target.builtin ? buildsApi.remove(projectId, target.id) : pipelinesApi.remove(projectId, target.id)))
        }}
      >
        {deleteTarget?.builtin ? 'ビルドの登録と実行の記録がなくなります。作った spec と、動いているものは残ります。' : '定義と、これまでの実行の記録がなくなります。'}
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}
