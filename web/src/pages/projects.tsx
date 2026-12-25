import { Plus, TriangleAlert } from 'lucide-react'
import { Link } from '@/lib/router'
import { useRouter } from '@/lib/router'
import { useEffect, useMemo, useState } from 'react'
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
import { CURRENT_PROJECT_ID, projects as seedProjects, workloads } from '@/lib/mock'
import type { Project, WorkloadStatus } from '@/lib/types'

interface Row extends Project {
  names: string[]
  statuses: WorkloadStatus[]
}

function projectState(row: Row): { label: string; status: WorkloadStatus | 'empty' } {
  if (row.status === 'creating') return { label: '準備しています', status: 'preparing' }
  if (row.status === 'deleting') return { label: '削除中', status: 'deleting' }
  if (row.statuses.length === 0) return { label: 'まだ何もありません', status: 'empty' }
  if (row.statuses.includes('problem')) return { label: '問題あり', status: 'problem' }
  if (row.statuses.some((s) => s !== 'running')) return { label: '準備中のものがあります', status: 'preparing' }
  return { label: 'すべて稼働中', status: 'running' }
}

export default function ProjectsPage() {
  const router = useRouter()
  const [rows, setRows] = useState<Row[]>(() =>
    seedProjects.map((project) => {
      const own = project.id === CURRENT_PROJECT_ID ? workloads : []
      return { ...project, names: own.map((w) => w.name), statuses: own.map((w) => w.status) }
    }),
  )
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('')
  const [touched, setTouched] = useState(false)
  const [notice, setNotice] = useState<{ tone: 'success' | 'warn' | 'danger'; title: string; body: string } | null>(null)

  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const github = params.get('github')
    if (github === 'connected') setNotice({ tone: 'success', title: 'GitHub とつながりました。', body: 'リポジトリを選ぶ画面から続けられます。' })
    if (github === 'denied') setNotice({ tone: 'warn', title: 'GitHub の許可が取り消されました。', body: 'もう一度お試しください。' })
    if (github === 'error') setNotice({ tone: 'danger', title: 'GitHub とつなげませんでした。', body: '時間をおいて、もう一度お試しください。' })
  }, [])

  const error = useMemo(() => {
    const trimmed = name.trim()
    if (trimmed === '') return '名前を入れてください。'
    if (trimmed.length > 40) return '名前は 40 文字までにしてください。'
    if (rows.some((row) => row.name === trimmed)) return '同じ名前のプロジェクトがすでにあります。'
    return ''
  }, [name, rows])

  function create() {
    setTouched(true)
    if (error) return
    const trimmed = name.trim()
    const id = `prj-${Date.now().toString(36)}`
    setRows((prev) => [{ id, name: trimmed, status: 'creating', created_at: 'たった今', names: [], statuses: [] }, ...prev])
    setCreating(false)
    setName('')
    setTouched(false)
    window.setTimeout(() => {
      setRows((prev) => prev.map((row) => (row.id === id ? { ...row, status: 'active' } : row)))
    }, 4000)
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
            onSubmit={(e) => {
              e.preventDefault()
              create()
            }}
          >
            <label htmlFor="project-name" className="text-[12.5px] font-medium">
              プロジェクトの名前
            </label>
            <div className="mt-1.5 flex flex-wrap items-start gap-2">
              <div className="min-w-[220px] flex-1">
                <input
                  id="project-name"
                  value={name}
                  autoFocus
                  onChange={(e) => setName(e.target.value)}
                  placeholder="例: サークルの出欠アプリ"
                  aria-invalid={Boolean(touched && error) || undefined}
                  className={inputClass}
                />
                <FieldError>{touched ? error : ''}</FieldError>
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
                  やめる
                </Button>
                <Button type="submit" variant="primary" size="md">
                  作る
                </Button>
              </div>
            </div>
          </form>
        </Card>
      )}

      {rows.length === 0 ? (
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
                      <p className="mt-0.5 text-[11.5px] text-muted-foreground">{row.created_at} に作成</p>
                    </Td>
                    <Td>
                      {row.names.length === 0 ? (
                        <span className="text-muted-foreground">なし</span>
                      ) : (
                        <span className="flex flex-wrap gap-1.5">
                          {row.names.map((n) => (
                            <span key={n} className="rounded-md border border-line bg-inset px-1.5 py-0.5 font-mono text-[11.5px]">
                              {n}
                            </span>
                          ))}
                        </span>
                      )}
                    </Td>
                    <Td className="text-right text-muted-foreground tnum">{row.names.length}</Td>
                    <Td>
                      {state.status === 'empty' ? (
                        <span className="text-[12.5px] text-muted-foreground">{state.label}</span>
                      ) : state.status === 'problem' ? (
                        <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-warning">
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
