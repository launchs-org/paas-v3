import { Plus, Search } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { Project, Route, Workload, WorkloadStatus } from '@/api/types'
import { dateTime } from '@/lib/format'
import { Segmented, TermLink } from '@/components/launchs/controls'
import {
  Callout,
  EmptyState,
  PageHeader,
  StatusMark,
  TableWrap,
  Td,
  Th,
  inputClass,
} from '@/components/launchs/ui'
import { buttonClass } from '@/components/ui/button'
import { LabelList } from '@/components/launchs/labels'
import { cn } from '@/lib/utils'

type Filter = 'all' | WorkloadStatus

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
          このプロジェクトは準備中です。準備が終わると、ワークロードを追加できるようになります。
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
            <TableWrap>
              <table>
                <thead>
                  <tr>
                    <Th>名前</Th>
                    <Th className="w-[116px]">状態</Th>
                    <Th>公開 URL</Th>
                    <Th>中身</Th>
                    <Th className="w-[120px]">最後の反映</Th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((workload) => {
                    const route = routes.find((route) => route.paths.some((item) => item.workload_id === workload.id))
                    const path = route?.paths.find((item) => item.workload_id === workload.id)
                    const origin =
                      workload.origin.kind === 'github'
                        ? workload.origin.repository
                        : workload.origin.kind === 'template'
                          ? `テンプレート: ${workload.origin.template_name}`
                          : workload.database
                            ? 'データベース'
                            : workload.image
                    return (
                      <tr key={workload.id} className="border-t border-line transition-colors hover:bg-inset/70">
                        <Td>
                          <Link
                            href={`/projects/${projectId}/workloads/${workload.id}`}
                            className="font-mono text-[13.5px] font-semibold text-foreground underline-offset-4 hover:underline"
                          >
                            {workload.name}
                          </Link>
                          <p className="mt-0.5 text-[12.5px] text-muted-foreground">{workload.image}</p>
                          <div className="mt-1.5">
                            <LabelList labels={workload.labels} />
                          </div>
                        </Td>
                        <Td>
                          <StatusMark status={workload.status} />
                        </Td>
                        <Td className="text-[13px]">
                          {path && route ? (
                            <Link href={`/projects/${projectId}/routes`} className="font-mono text-accent underline-offset-2 hover:underline">
                              {route.alias || route.host}
                              {path.path === '/' ? '' : path.path}
                            </Link>
                          ) : (
                            <span className="text-muted-foreground">外には公開していません</span>
                          )}
                        </Td>
                        <Td className="text-[13.5px] text-muted-foreground">{origin}</Td>
                        <Td className="text-[13px] text-muted-foreground">{workload.last_reflected_at ? dateTime(workload.last_reflected_at) : 'まだありません'}</Td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </TableWrap>
          )}
        </>
      )}

    </div>
  )
}
