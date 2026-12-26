import { Plus, TriangleAlert } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import useSWR from 'swr'
import { api, errorText } from '@/api/client'
import { takeReturn } from '@/api/github'
import { useProjects } from '@/api/session'
import type { Workload } from '@/api/types'
import { Link, useRouter, useSearchParams } from '@/lib/router'
import { TermLink } from '@/components/launchs/controls'
import {
  Callout,
  Card,
  EmptyState,
  FieldError,
  PageHeader,
  StatusMark,
  TableWrap,
  Td,
  Th,
  inputClass,
} from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import type { Project, WorkloadStatus } from '@/api/types'

interface Row extends Project {
  names: string[]
  statuses: WorkloadStatus[]
}

function projectState(row: Row): { label: string; status: WorkloadStatus | 'empty' } {
  if (row.status === 'creating') return { label: '準備しています', status: 'preparing' }
  if (row.status === 'deleting') return { label: '削除中', status: 'deleting' }
  if (row.statuses.length === 0) return { label: 'まだ何もありません', status: 'empty' }
  if (row.statuses.includes('problem')) return { label: '問題あり', status: 'problem' }
  if (row.statuses.some((text) => text !== 'running')) return { label: '準備中のものがあります', status: 'preparing' }
  return { label: 'すべて稼働中', status: 'running' }
}

export default function ProjectsPage() {
  const router = useRouter()
  const { data, error: loadError } = useProjects()
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('')
  const [touched, setTouched] = useState(false)
  const [failure, setFailure] = useState('')
  const [busy, setBusy] = useState(false)
  const returned = useSearchParams().get('github')
  // プロジェクトごとのワークロードを、まとめて読む(一覧の「ようす」に使う)。
  const active = (data?.items ?? []).filter((project) => project.status === 'active')
  const { data: workloads } = useSWR(
    active.length > 0 ? ['project-workloads', ...active.map((project) => project.id)] : null,
    () => Promise.all(active.map(async (project) => [project.id, (await api.get<{ items: Workload[] }>('/projects/' + project.id + '/workloads')).items] as const)).then((pairs) => new Map(pairs)),
    { refreshInterval: 10000 },
  )
  const rows: Row[] = (data?.items ?? []).map((project) => {
    const own = workloads?.get(project.id) ?? []
    return { ...project, names: own.map((workload) => workload.name), statuses: own.map((workload) => workload.status) }
  })
  const notice =
    returned === 'connected'
      ? ({ tone: 'success', title: 'GitHub とつながりました。', body: 'プロジェクトを開いて、リポジトリを選ぶ画面から続けられます。' } as const)
      : returned === 'denied'
        ? ({ tone: 'warn', title: 'GitHub で許可されませんでした。', body: 'もう一度お試しください。' } as const)
        : returned === 'error'
          ? ({ tone: 'danger', title: 'GitHub とつなげませんでした。', body: '時間をおいて、もう一度お試しください。' } as const)
          : null

  // GitHub の許可の画面から戻ったときは、始めた画面へ戻す。
  useEffect(() => {
    if (!returned) return
    const path = takeReturn()
    if (path) router.replace(path + '?notice=' + encodeURIComponent(returned === 'error' ? 'failed' : returned))
  }, [returned, router])

  const error = useMemo(() => {
    const trimmed = name.trim()
    if (trimmed === '') return '名前を入れてください。'
    if (trimmed.length > 40) return '名前は 40 文字までにしてください。'
    if (rows.some((row) => row.name === trimmed)) return '同じ名前のプロジェクトがすでにあります。'
    return ''
  }, [name, rows])

  async function create() {
    setTouched(true)
    if (error || busy) return
    setBusy(true)
    setFailure('')
    try {
      const project = await api.post<Project>('/projects', { name: name.trim() })
      router.push(`/projects/${project.id}`)
    } catch (caught) {
      setFailure(errorText(caught))
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto w-full max-w-[1400px] px-4 py-6 lg:px-6">
      <PageHeader
        title="プロジェクト"
        description="アプリと、そのデータや公開 URL をまとめる場所です。1 つのプロジェクトの中で、いくつものワークロードを動かせます。"
        terms={<TermLink term="プロジェクト" />}
        actions={
          <Button variant="primary" size="md" onClick={() => setCreating(true)} disabled={creating}>
            <Plus className="size-4" aria-hidden />
            プロジェクトを作る
          </Button>
        }
      />

      {notice && (
        <Callout tone={notice.tone} title={notice.title} className="mb-4">
          {notice.body}
        </Callout>
      )}

      {creating && (
        <Card className="mb-4 p-4">
          <form
            onSubmit={(event) => {
              event.preventDefault()
              create()
            }}
          >
            <label htmlFor="project-name" className="text-[13.5px] font-medium">
              プロジェクトの名前
            </label>
            <div className="mt-1.5 flex flex-wrap items-start gap-2">
              <div className="min-w-[220px] flex-1">
                <input
                  id="project-name"
                  value={name}
                  autoFocus
                  onChange={(event) => setName(event.target.value)}
                  placeholder="例: サークルの出欠アプリ"
                  aria-invalid={Boolean(touched && error) || undefined}
                  className={inputClass}
                />
                <FieldError>{(touched ? error : '') || failure}</FieldError>
              </div>
              <div className="flex gap-1.5">
                <Button
                  variant="ghost"
                  size="md"
                  onClick={() => {
                    setCreating(false)
                    setTouched(false)
                    setName('')
                  }}
                >
                  キャンセル
                </Button>
                <Button type="submit" variant="primary" size="md">
                  作る
                </Button>
              </div>
            </div>
          </form>
        </Card>
      )}

      {loadError && !data ? (
        <Callout tone="danger" title="読み込めませんでした。">{errorText(loadError)}</Callout>
      ) : !data ? (
        <p role="status" className="py-10 text-center text-[14px] text-muted-foreground">読み込んでいます...</p>
      ) : rows.length === 0 ? (
        <EmptyState
          title="まだプロジェクトがありません。"
          description="「プロジェクトを作る」から始めます。"
          action={
            <Button variant="primary" size="md" onClick={() => setCreating(true)}>
              <Plus className="size-4" aria-hidden />
              プロジェクトを作る
            </Button>
          }
        />
      ) : (
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th>プロジェクト</Th>
                <Th>ワークロード</Th>
                <Th className="w-[64px] text-right">数</Th>
                <Th className="w-[196px]">ようす</Th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => {
                const state = projectState(row)
                return (
                  <tr key={row.id} className="border-t border-line transition-colors hover:bg-inset/70">
                    <Td>
                      <Link
                        href={`/projects/${row.id}`}
                        className="text-[13.5px] font-medium text-foreground underline-offset-4 hover:underline"
                      >
                        {row.name}
                      </Link>
                      <p className="mt-0.5 text-[12.5px] text-muted-foreground">{new Date(row.created_at).toLocaleDateString('ja-JP')} に作成</p>
                    </Td>
                    <Td>
                      {row.names.length === 0 ? (
                        <span className="text-muted-foreground">なし</span>
                      ) : (
                        <span className="flex flex-wrap gap-1.5">
                          {row.names.map((count) => (
                            <span key={count} className="rounded-md border border-line bg-inset px-1.5 py-0.5 font-mono text-[12.5px]">
                              {count}
                            </span>
                          ))}
                        </span>
                      )}
                    </Td>
                    <Td className="text-right text-muted-foreground tnum">{row.names.length}</Td>
                    <Td>
                      {state.status === 'empty' ? (
                        <span className="text-[13.5px] text-muted-foreground">{state.label}</span>
                      ) : state.status === 'problem' ? (
                        <span className="inline-flex items-center gap-1.5 text-[13.5px] font-medium text-warning">
                          <TriangleAlert className="size-3.5" aria-hidden />
                          {state.label}
                        </span>
                      ) : (
                        <StatusMark status={state.status} label={state.label} />
                      )}
                    </Td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </TableWrap>
      )}
    </div>
  )
}
