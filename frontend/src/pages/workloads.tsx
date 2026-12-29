import { Box, Database, ExternalLink, GitBranch, Globe, LayoutTemplate, Plus, Search } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { Project, Route, RoutePath, Workload, WorkloadStatus } from '@/api/types'
import { dateTime } from '@/lib/format'
import { Segmented, TermLink } from '@/components/launchs/controls'
import {
  Callout,
  EmptyState,
  PageHeader,
  StatusMark,
  inputClass,
} from '@/components/launchs/ui'
import { ProgressBeam } from '@/components/launchs/progress-beam'
import { BlurFade } from '@/components/ui/blur-fade'
import { buttonClass } from '@/components/ui/button'
import { MagicCard } from '@/components/ui/magic-card'
import { LabelList } from '@/components/launchs/labels'
import { cn, formatSize, shortImage } from '@/lib/utils'

type Filter = 'all' | WorkloadStatus

/** どこから作ったか。見出しの下に 1 行で出す */
function originOf(workload: Workload) {
  if (workload.origin.kind === 'github') return { icon: GitBranch, text: workload.origin.repository }
  if (workload.origin.kind === 'template') return { icon: LayoutTemplate, text: `テンプレート: ${workload.origin.template_name}` }
  if (workload.database) return { icon: Database, text: 'データベース' }
  return { icon: Box, text: 'イメージ' }
}

/** ワークロード 1 つのカード。全体が詳細へのリンクで、公開 URL だけは、そのサイトを開く */
function WorkloadCard({ projectId, workload, route, path }: { projectId: string; workload: Workload; route?: Route; path?: RoutePath }) {
  const origin = originOf(workload)
  const suffix = path && path.path !== '/' ? path.path : ''
  const labels = workload.labels.filter((label) => !label.system)
  return (
    <MagicCard
      className="h-full rounded-card shadow-raise"
      gradientColor="var(--accent-soft)"
      gradientOpacity={0.6}
      gradientSize={240}
      gradientFrom="var(--kind-route)"
      gradientTo="var(--kind-service)"
    >
      <article className="relative flex h-full min-h-[212px] flex-col p-5">
        <div className="flex items-start gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-kwork-soft text-kwork">
            <origin.icon className="size-5" aria-hidden />
          </span>
          <div className="min-w-0 flex-1">
            <h2 className="truncate font-mono text-[15px] font-semibold text-foreground">
              {/* after で、カード全体を押せるようにする */}
              <Link href={`/projects/${projectId}/workloads/${workload.id}`} title={workload.name} className="after:absolute after:inset-0">
                {workload.name}
              </Link>
            </h2>
            <p className="truncate text-[12.5px] text-muted-foreground">{origin.text}</p>
          </div>
          <StatusMark status={workload.status} variant="pill" />
        </div>

        <p className="mt-3 truncate font-mono text-[12px] text-faint" title={workload.image}>
          {shortImage(workload.image)}
        </p>

        <div className="mt-3">
          {path && route ? (
            <a
              href={(route.alias && route.alias_url ? route.alias_url : route.url) + suffix}
              target="_blank"
              rel="noreferrer"
              className="relative z-10 flex items-center gap-2 rounded-lg border border-accent-border bg-accent-soft/60 px-3 py-2 font-mono text-[12.5px] text-accent transition-colors hover:bg-accent-soft"
            >
              <Globe className="size-3.5 shrink-0" aria-hidden />
              <span className="truncate">{(route.alias || route.host) + suffix}</span>
              <ExternalLink className="ml-auto size-3.5 shrink-0" aria-hidden />
            </a>
          ) : (
            <p className="rounded-lg border border-dashed border-line px-3 py-2 text-[12.5px] text-muted-foreground">外には公開していません</p>
          )}
        </div>

        {labels.length > 0 && (
          <div className="mt-3">
            <LabelList labels={labels} />
          </div>
        )}

        <div className="mt-auto flex flex-wrap items-center justify-between gap-x-3 gap-y-1 pt-4 text-[12.5px] text-muted-foreground tnum">
          <span>
            {workload.ready_count} / {workload.count} 台、{formatSize(workload.cpu, workload.memory_mb)}
          </span>
          <span>{workload.last_reflected_at ? `${dateTime(workload.last_reflected_at)} に反映` : '反映はまだです'}</span>
        </div>
      </article>
      {workload.status === 'preparing' && <ProgressBeam />}
    </MagicCard>
  )
}

export default function WorkloadsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const { data: project } = useApi<Project>(`/projects/${projectId}`)
  const { data, error } = useApi<{ items: Workload[] }>(`/projects/${projectId}/workloads`)
  const { data: routeList } = useApi<{ items: Route[] }>(`/projects/${projectId}/routes`)
  const own = data?.items ?? []
  const routes = routeList?.items ?? []
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<Filter>('all')

  const keyword = query.trim().toLowerCase()
  const rows = own.filter((workload) => (filter === 'all' || workload.status === filter) && (!keyword || `${workload.name} ${workload.image} ${workload.labels.map((label) => label.name).join(' ')}`.toLowerCase().includes(keyword)))

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="ワークロード"
        description="動かしているアプリの一覧です。名前を押すと、中身や設定を開けます。"
        terms={
          <>
            <TermLink term="ワークロード" />
            <TermLink term="spec" />
          </>
        }
        actions={
          <Link href={`/projects/${projectId}/add`} className={buttonClass('primary', 'md')}>
            <Plus className="size-4" aria-hidden />
            ワークロードを追加する
          </Link>
        }
      />

      {project?.status === 'creating' && (
        <Callout tone="info" className="mb-4">
          プロジェクトを準備しています。この操作には時間がかかります。
        </Callout>
      )}

      {!data ? (
        <p role="status" className="py-10 text-center text-[14px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : own.length === 0 ? (
        <EmptyState
          title="まだ何も動いていません。"
          description="自分のコードか、テンプレートから追加します。"
          action={
            <Link href={`/projects/${projectId}/add`} className={buttonClass('primary', 'md')}>
              <Plus className="size-4" aria-hidden />
              ワークロードを追加する
            </Link>
          }
        />
      ) : (
        <>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative min-w-0 flex-1 sm:max-w-xs">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="名前・イメージ・ラベルで探す"
                aria-label="ワークロードを探す"
                className={cn(inputClass, 'pl-8')}
              />
            </div>
            <Segmented
              ariaLabel="状態で絞り込む"
              value={filter}
              onChange={setFilter}
              options={[
                { value: 'all', label: 'すべて' },
                { value: 'running', label: '稼働中' },
                { value: 'problem', label: '問題あり' },
                { value: 'preparing', label: '準備中' },
              ]}
            />
          </div>

          {rows.length === 0 ? (
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[14px] text-muted-foreground">
              条件に合うワークロードはありません。
            </p>
          ) : (
            <ul className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
              {rows.map((workload, index) => {
                const route = routes.find((candidate) => candidate.paths.some((item) => item.workload_id === workload.id))
                const path = route?.paths.find((item) => item.workload_id === workload.id)
                return (
                  <li key={workload.id}>
                    <BlurFade delay={Math.min(index, 8) * 0.05} className="h-full">
                      <WorkloadCard projectId={projectId} workload={workload} route={route} path={path} />
                    </BlurFade>
                  </li>
                )
              })}
            </ul>
          )}
        </>
      )}

    </div>
  )
}
