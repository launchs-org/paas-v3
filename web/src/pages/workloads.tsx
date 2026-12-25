import { Plus, Search } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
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
import { Button, buttonClass } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, getProject, routes, workloads } from '@/lib/mock'
import type { WorkloadStatus } from '@/lib/types'
import { cn } from '@/lib/utils'

type Filter = 'all' | WorkloadStatus

export default function WorkloadsPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const project = getProject(projectId)
  const own = projectId === CURRENT_PROJECT_ID ? workloads : []
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<Filter>('all')

  const rows = useMemo(() => {
    const q = query.trim().toLowerCase()
    return own.filter((w) => {
      if (filter !== 'all' && w.status !== filter) return false
      if (q && !`${w.name} ${w.image}`.toLowerCase().includes(q)) return false
      return true
    })
  }, [own, query, filter])

  const urlOf = (id: string) => routes.flatMap((r) => r.paths).find((p) => p.workload_id === id)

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

      {project.status === 'creating' && (
        <Callout tone="info" className="mb-4">
          このプロジェクトは準備中です。準備が終わると、ワークロードを追加できるようになります。
        </Callout>
      )}

      {own.length === 0 ? (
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
                onChange={(e) => setQuery(e.target.value)}
                placeholder="名前やイメージで探す"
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
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[13px] text-muted-foreground">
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
                  {rows.map((w) => {
                    const path = urlOf(w.id)
                    const route = routes.find((r) => r.paths.some((p) => p.workload_id === w.id))
                    const origin =
                      w.origin.kind === 'github'
                        ? w.origin.repository
                        : w.origin.kind === 'template'
                          ? `テンプレート: ${w.origin.template_name}`
                          : w.database
                            ? 'データベース'
                            : w.image
                    return (
                      <tr key={w.id} className="border-t border-line transition-colors hover:bg-inset/70">
                        <Td>
                          <Link
                            href={`/projects/${projectId}/workloads/${w.id}`}
                            className="font-mono text-[12.5px] font-semibold text-foreground underline-offset-4 hover:underline"
                          >
                            {w.name}
                          </Link>
                          <p className="mt-0.5 text-[11.5px] text-muted-foreground">{w.image}</p>
                        </Td>
                        <Td>
                          <StatusMark status={w.status} />
                        </Td>
                        <Td className="text-[12px]">
                          {path && route ? (
                            <Link href={`/projects/${projectId}/routes`} className="font-mono text-accent underline-offset-2 hover:underline">
                              {route.alias ?? route.host}
                              {path.path === '/' ? '' : path.path}
                            </Link>
                          ) : (
                            <span className="text-muted-foreground">外には公開していません</span>
                          )}
                        </Td>
                        <Td className="text-[12.5px] text-muted-foreground">{origin}</Td>
                        <Td className="text-[12px] text-muted-foreground">{w.last_reflected_at ?? 'まだありません'}</Td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </TableWrap>
          )}
        </>
      )}

      <div className="mt-6 flex justify-end">
        <Button variant="outline" size="sm" onClick={() => setQuery('')}>
          検索を消す
        </Button>
      </div>
    </div>
  )
}
