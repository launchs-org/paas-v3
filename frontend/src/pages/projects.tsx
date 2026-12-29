import { ArrowUpRight, Plus } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import useSWR from 'swr'
import { api, errorText } from '@/api/client'
import { takeReturn } from '@/api/github'
import { useProjects, useQuota } from '@/api/session'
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
  ToneDot,
  inputClass,
} from '@/components/launchs/ui'
import { ProgressBeam } from '@/components/launchs/progress-beam'
import { BlurFade } from '@/components/ui/blur-fade'
import { Button } from '@/components/ui/button'
import { MagicCard } from '@/components/ui/magic-card'
import { NumberTicker } from '@/components/ui/number-ticker'
import { percent } from '@/lib/utils'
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

/** プロジェクト 1 つのカード。全体が、そのプロジェクトへのリンク */
function ProjectCard({ row, delay }: { row: Row; delay: number }) {
  const state = projectState(row)
  return (
    <BlurFade delay={delay} className="h-full">
      <Link href={`/projects/${row.id}`} className="relative block h-full rounded-card transition-transform duration-200 hover:-translate-y-0.5">
        <MagicCard
          className="h-full rounded-card shadow-raise"
          gradientColor="var(--accent-soft)"
          gradientOpacity={0.7}
          gradientSize={260}
          gradientFrom="var(--kind-route)"
          gradientTo="var(--kind-service)"
        >
          <div className="flex h-full min-h-[10.5rem] flex-col p-5">
            <p className="truncate text-[1.0625rem] font-semibold tracking-tight text-foreground">{row.name}</p>
            <p className="mt-0.5 text-[0.78125rem] text-muted-foreground">{new Date(row.created_at).toLocaleDateString('ja-JP')} に作成</p>
            <div className="mt-4 flex flex-wrap content-start gap-1.5">
              {row.names.length === 0 ? (
                <span className="text-[0.8125rem] text-faint">ワークロードはありません</span>
              ) : (
                row.names.map((name, position) => (
                  <span key={name} className="inline-flex items-center gap-1.5 rounded-full border border-line bg-inset px-2 py-0.5 font-mono text-[0.75rem]">
                    <ToneDot tone={row.statuses[position] === 'running' ? 'success' : row.statuses[position] === 'problem' ? 'warning' : 'muted'} />
                    {name}
                  </span>
                ))
              )}
            </div>
            <div className="mt-auto flex items-center justify-between pt-4">
              {state.status === 'empty' ? (
                <span className="text-[0.8125rem] text-muted-foreground">{state.label}</span>
              ) : (
                <StatusMark status={state.status} label={state.label} />
              )}
              <ArrowUpRight className="size-4 text-faint" aria-hidden />
            </div>
          </div>
        </MagicCard>
        {state.status === 'preparing' && <ProgressBeam />}
      </Link>
    </BlurFade>
  )
}

/** 自分の使っている量と、上限 */
function QuotaStrip() {
  const { data } = useQuota()
  if (!data) return null
  const { limits, usage } = data
  const items = [
    { label: 'プロジェクト', used: usage.projects, limit: limits.projects, unit: '個' },
    { label: 'ワークロード', used: usage.workloads, limit: limits.workloads, unit: '個' },
    { label: 'CPU', used: usage.cpu_millis / 1000, limit: limits.cpu_millis / 1000, unit: 'コア', places: 2 },
    { label: 'メモリ', used: usage.memory_mb, limit: limits.memory_mb, unit: 'MB' },
  ]
  return (
    <dl className="mb-5 grid grid-cols-2 gap-px overflow-hidden rounded-card border border-line bg-line shadow-card lg:grid-cols-4">
      {items.map((item) => (
        <div key={item.label} className="bg-surface px-4 py-3">
          <dt className="text-[0.78125rem] text-muted-foreground">{item.label}</dt>
          <dd className="mt-0.5 flex items-baseline gap-1">
            {/* 0 は数え上げる必要が無いので、そのまま書く */}
            {item.used === 0 ? (
              <span className="text-[1.5rem] font-bold tnum">0</span>
            ) : (
              <NumberTicker value={item.used} decimalPlaces={Number.isInteger(item.used) ? 0 : item.places} className="text-[1.5rem] font-bold tracking-tight text-foreground dark:text-foreground" />
            )}
            <span className="text-[0.78125rem] text-muted-foreground tnum">
              / {item.limit.toLocaleString('ja-JP')} {item.unit}
            </span>
          </dd>
          <div className="mt-2 h-1 overflow-hidden rounded-full bg-subtle" aria-hidden>
            <div className="ls-bar h-full rounded-full bg-linear-to-r from-kroute via-kwork to-ksvc" style={{ width: `${percent(item.used, item.limit)}%` }} />
          </div>
        </div>
      ))}
    </dl>
  )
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
  // プロジェクトごとのワークロードを、まとめて読む(一覧の状態に使う)。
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
    <div className="mx-auto w-full max-w-[87.5rem] px-4 py-6 lg:px-6">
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
            <label htmlFor="project-name" className="text-[0.84375rem] font-medium">
              プロジェクトの名前
            </label>
            <div className="mt-1.5 flex flex-wrap items-start gap-2">
              <div className="min-w-[13.75rem] flex-1">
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

      <QuotaStrip />

      {loadError && !data ? (
        <Callout tone="danger" title="読み込めませんでした。">{errorText(loadError)}</Callout>
      ) : !data ? (
        <p role="status" className="py-10 text-center text-[0.875rem] text-muted-foreground">読み込んでいます...</p>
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
        <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {rows.map((row, index) => (
            <li key={row.id} className="min-w-0">
              <ProjectCard row={row} delay={Math.min(index, 8) * 0.05} />
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
