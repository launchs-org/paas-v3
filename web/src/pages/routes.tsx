import { Plus, Search, Trash2 } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import { AccessLogTable } from '@/components/launchs/access-log'
import { CopyButton, Field, Select, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import { NewRouteDialog } from '@/components/launchs/topology-dialogs'
import {
  Callout,
  EmptyState,
  Mono,
  PageHeader,
  TableWrap,
  Td,
  Th,
  inputClass,
} from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { accessLogsFor, routes as seedRoutes, workloads } from '@/lib/mock'
import type { Route, RoutePath } from '@/lib/types'
import { cn } from '@/lib/utils'

const httpWorkloads = workloads.filter((w) => w.ports.some((p) => p.protocol === 'http'))
const nonTargetWorkloads = workloads.filter((w) => w.ports.length > 0 && !w.ports.some((p) => p.protocol === 'http'))

function portLabel(workloadId: string) {
  const w = workloads.find((item) => item.id === workloadId)
  const port = w?.ports.find((p) => p.protocol === 'http')
  return w && port ? `${port.name}(${port.port})` : '—'
}

export default function RoutesPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? 'prj-attendance'
  const [routes, setRoutes] = useState<Route[]>(() => seedRoutes.map((r) => ({ ...r, paths: r.paths.map((p) => ({ ...p })) })))
  const [tabByRoute, setTabByRoute] = useState<Record<string, 'paths' | 'logs'>>({})
  const [query, setQuery] = useState('')
  const [destFilter, setDestFilter] = useState<string>('all')
  const [createOpen, setCreateOpen] = useState(false)
  const [addPathFor, setAddPathFor] = useState<Route | null>(null)
  const [removePath, setRemovePath] = useState<{ routeName: string; path: RoutePath } | null>(null)
  const [removeRoute, setRemoveRoute] = useState<Route | null>(null)
  const [pendingDest, setPendingDest] = useState<{ routeName: string; pathId: string; workloadId: string } | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return routes.filter((route) => {
      if (destFilter !== 'all' && !route.paths.some((path) => path.workload_id === destFilter)) return false
      if (!q) return true
      const haystack = [
        route.host,
        route.alias ?? '',
        ...route.paths.flatMap((path) => [path.path, path.workload_name, path.port]),
      ]
        .join(' ')
        .toLowerCase()
      return haystack.includes(q)
    })
  }, [routes, query, destFilter])

  const filtering = query.trim() !== '' || destFilter !== 'all'

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="ルート"
        description="外から来たアクセスを、どのワークロードのどこへ届けるかという道です。パスごとに届け先を決めます。"
        terms={
          <>
            <TermLink term="ルート" />
            <TermLink term="公開" />
            <TermLink term="パス" />
          </>
        }
        actions={
          <Button variant="primary" size="md" onClick={() => setCreateOpen(true)}>
            <Plus className="size-4" aria-hidden />
            ルートを作る
          </Button>
        }
      />

      {routes.length === 0 ? (
        <EmptyState
          title="ルートはまだありません。"
          description="外には何も公開していません。ルートを作って、はじめて URL で開けるようになります。"
          action={
            <Button variant="primary" size="md" onClick={() => setCreateOpen(true)}>
              <Plus className="size-4" aria-hidden />
              ルートを作る
            </Button>
          }
        />
      ) : (
        <>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative min-w-0 flex-1 sm:max-w-sm">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="URL・パス・ワークロードで探す"
                aria-label="ルートを探す"
                className={cn(inputClass, 'pl-8')}
              />
            </div>
            <Select
              aria-label="届け先のワークロードで絞り込む"
              value={destFilter}
              onChange={(e) => setDestFilter(e.target.value)}
              className="w-full sm:w-[240px]"
            >
              <option value="all">すべての届け先</option>
              {httpWorkloads.map((w) => (
                <option key={w.id} value={w.id}>
                  {w.name}
                </option>
              ))}
            </Select>
            <span className="text-[12px] text-muted-foreground tnum">
              {filtered.length} / {routes.length} 件
            </span>
            {filtering && (
              <Button
                variant="ghost"
                size="xs"
                onClick={() => {
                  setQuery('')
                  setDestFilter('all')
                }}
              >
                絞り込みを消す
              </Button>
            )}
          </div>

          {filtered.length === 0 ? (
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[13px] text-muted-foreground">
              条件に合うルートはありません。
            </p>
          ) : (
            <div className="space-y-4">
              {filtered.map((route) => {
                const tab = tabByRoute[route.name] ?? 'paths'
                const logs = accessLogsFor(route.host)
                return (
                  <section key={route.name} className="overflow-hidden rounded-card border border-line bg-surface shadow-card">
                    <div className="flex flex-wrap items-start gap-x-3 gap-y-2 border-b border-line px-4 py-3">
                      <div className="min-w-0 flex-1 space-y-1">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                          <a
                            href={route.url}
                            target="_blank"
                            rel="noreferrer"
                            className="inline-flex max-w-full items-center font-mono text-[13.5px] font-semibold text-accent underline-offset-4 hover:underline"
                          >
                            <span className="truncate">{route.url}</span>
                          </a>
                          <span className="rounded-md bg-subtle px-1.5 py-px text-[10.5px] font-medium text-muted-foreground">
                            自動で割り当て
                          </span>
                          <CopyButton value={route.url} />
                        </div>
                        {route.alias && route.alias_url && (
                          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                            <a
                              href={route.alias_url}
                              target="_blank"
                              rel="noreferrer"
                              className="inline-flex max-w-full items-center font-mono text-[13px] font-medium text-accent underline-offset-4 hover:underline"
                            >
                              <span className="truncate">{route.alias_url}</span>
                            </a>
                            <span className="rounded-md bg-accent-soft px-1.5 py-px font-mono text-[10.5px] font-medium text-accent">
                              -run
                            </span>
                            <CopyButton value={route.alias_url} />
                          </div>
                        )}
                        <div className="flex flex-wrap items-center gap-2 text-[11.5px] text-muted-foreground">
                          <span className="inline-flex items-center gap-1.5 text-success">
                            <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
                            公開中
                          </span>
                          <span>パス {route.paths.length} 件</span>
                        </div>
                      </div>
                      <div className="flex items-center gap-1.5">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-muted-foreground hover:text-danger"
                          onClick={() => setRemoveRoute(route)}
                        >
                          <Trash2 className="size-3.5" aria-hidden />
                          ルートを削除する
                        </Button>
                      </div>
                    </div>

                    <div className="flex items-center gap-1 border-b border-line px-3">
                      {(
                        [
                          ['paths', `パス（${route.paths.length}）`],
                          ['logs', 'アクセスログ'],
                        ] as const
                      ).map(([key, label]) => (
                        <button
                          key={key}
                          type="button"
                          onClick={() => setTabByRoute((prev) => ({ ...prev, [route.name]: key }))}
                          aria-current={tab === key ? 'page' : undefined}
                          className={cn(
                            'relative h-9 px-2.5 text-[12.5px] font-medium transition-colors',
                            tab === key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
                          )}
                        >
                          {label}
                          {tab === key && <span className="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground" aria-hidden />}
                        </button>
                      ))}
                    </div>

                    <div className="px-4 py-3.5">
                      {tab === 'paths' ? (
                        <>
                          <TableWrap className="shadow-none">
                            <table>
                              <thead>
                                <tr className="bg-inset/70">
                                  <Th className="w-[180px]">パス</Th>
                                  <Th>届け先のワークロード</Th>
                                  <Th className="w-[116px]">ポート</Th>
                                  <Th className="w-[64px]">
                                    <span className="sr-only">削除</span>
                                  </Th>
                                </tr>
                              </thead>
                              <tbody>
                                {route.paths.map((path) => (
                                  <tr key={path.id} className="border-t border-line">
                                    <Td>
                                      <Mono className="text-[12.5px] font-medium">{path.path}</Mono>
                                    </Td>
                                    <Td>
                                      <Select
                                        aria-label={`${path.path} の届け先`}
                                        value={path.workload_id}
                                        className="max-w-[280px] [&_select]:h-8 [&_select]:text-[12.5px]"
                                        onChange={(e) => {
                                          if (e.target.value === path.workload_id) return
                                          setPendingDest({ routeName: route.name, pathId: path.id, workloadId: e.target.value })
                                        }}
                                      >
                                        {httpWorkloads.map((w) => (
                                          <option key={w.id} value={w.id}>
                                            {w.name}
                                            {w.status === 'problem' ? '（問題あり）' : ''}
                                          </option>
                                        ))}
                                      </Select>
                                    </Td>
                                    <Td>
                                      <Mono className="text-muted-foreground">{path.port}</Mono>
                                    </Td>
                                    <Td>
                                      <button
                                        type="button"
                                        aria-label={`${path.path} を削除`}
                                        onClick={() => setRemovePath({ routeName: route.name, path })}
                                        className="grid size-7 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                                      >
                                        <Trash2 className="size-3.5" aria-hidden />
                                      </button>
                                    </Td>
                                  </tr>
                                ))}
                              </tbody>
                            </table>
                          </TableWrap>
                          <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2">
                            <p className="text-[11.5px] text-muted-foreground">
                              <TermLink term="パス">パス</TermLink>ごとに、届け先を決めます。HTTP のポートを持つワークロードだけが選べます（UDP や TCP だけのワークロードには届けられません）。
                            </p>
                            <Button variant="outline" size="sm" onClick={() => setAddPathFor(route)}>
                              <Plus className="size-3.5" aria-hidden />
                              パスを追加する
                            </Button>
                          </div>
                        </>
                      ) : (
                        <AccessLogTable entries={logs} workloadName={(id) => workloads.find((w) => w.id === id)?.name ?? id} />
                      )}
                    </div>
                  </section>
                )
              })}
            </div>
          )}
        </>
      )}

      {/* ルートを作る */}
      <NewRouteDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        existingHosts={routes.flatMap((route) => [route.host, ...(route.alias ? [route.alias] : [])])}
        workloads={workloads}
        onCreate={(route) => {
          setRoutes((prev) => [...prev, route])
          setNotice({
            title: 'ルートを作りました',
            body: `${
              route.alias_url ? `${route.alias_url} と ${route.url}` : route.url
            } が、いま作った届け先に届くようになりました。`,
          })
        }}
      />

      {/* パスを追加 */}
      {addPathFor && (
        <AddPathDialog
          route={routes.find((r) => r.name === addPathFor.name) ?? addPathFor}
          onClose={() => setAddPathFor(null)}
          onAdd={(path) => {
            setRoutes((prev) => prev.map((r) => (r.name === addPathFor.name ? { ...r, paths: [...r.paths, path] } : r)))
            setAddPathFor(null)
            setNotice({ title: 'パスを追加しました', body: `${path.path} へのアクセスが、${path.workload_name} に届くようになりました。` })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(removePath)}
        onOpenChange={(open) => !open && setRemovePath(null)}
        title="このパスを削除しますか？"
        confirmLabel="削除する"
        onConfirm={() => {
          if (!removePath) return
          setRoutes((prev) =>
            prev.map((r) => (r.name === removePath.routeName ? { ...r, paths: r.paths.filter((p) => p.id !== removePath.path.id) } : r)),
          )
          setNotice({ title: 'パスを削除しました', body: `${removePath.path.path} へのアクセスは、届かなくなりました。` })
        }}
      >
        {removePath && (
          <p>
            <Mono>{removePath.path.path}</Mono> へのアクセスが、<Mono>{removePath.path.workload_name}</Mono> に届かなくなります。
          </p>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(removeRoute)}
        onOpenChange={(open) => !open && setRemoveRoute(null)}
        title="ルートを削除しますか？"
        confirmLabel="削除する"
        onConfirm={() => {
          if (!removeRoute) return
          setRoutes((prev) => prev.filter((r) => r.name !== removeRoute.name))
          setNotice({
            title: 'ルートを削除しました',
            body: `${removeRoute.alias ?? removeRoute.host} は外から開けなくなりました。ワークロードは動いたままです。`,
          })
        }}
      >
        {removeRoute && (
          <p>
            <Mono>{removeRoute.alias ?? removeRoute.host}</Mono> で外から開けなくなります。{removeRoute.alias && (
              <>
                <Mono>{removeRoute.host}</Mono> も同じです。
              </>
            )}{' '}
            パス {removeRoute.paths.map((p) => p.path).join('、')} と届け先の設定も一緒に消えます。ワークロードとデータは残ります。
          </p>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(pendingDest)}
        onOpenChange={(open) => !open && setPendingDest(null)}
        title="届け先を変えますか？"
        confirmLabel="変える"
        tone="primary"
        onConfirm={() => {
          if (!pendingDest) return
          const target = workloads.find((w) => w.id === pendingDest.workloadId)
          setRoutes((prev) =>
            prev.map((r) =>
              r.name === pendingDest.routeName
                ? {
                    ...r,
                    paths: r.paths.map((p) =>
                      p.id === pendingDest.pathId
                        ? {
                            ...p,
                            workload_id: pendingDest.workloadId,
                            workload_name: target?.name ?? p.workload_name,
                            port: portLabel(pendingDest.workloadId),
                          }
                        : p,
                    ),
                  }
                : r,
            ),
          )
          setNotice({ title: '届け先を変えました', body: '次のアクセスから、新しい届け先に届きます。' })
          setPendingDest(null)
        }}
      >
        これまでの届け先には、もう届かなくなります。変わった瞬間から、新しい届け先に届くようになります。
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}

/* ----------------------------- 窓 ----------------------------- */

function AddPathDialog({
  route,
  onClose,
  onAdd,
}: {
  route: Route
  onClose: () => void
  onAdd: (path: RoutePath) => void
}) {
  const [path, setPath] = useState('')
  const [workloadId, setWorkloadId] = useState(httpWorkloads[0]?.id ?? '')
  const [touched, setTouched] = useState(false)

  const pathError =
    path.trim() === ''
      ? 'パスを入れてください。'
      : !path.trim().startsWith('/')
        ? 'パスは / で始めてください（例: /api）。'
        : /\s/.test(path.trim())
          ? 'パスに空白は入れられません。'
          : route.paths.some((p) => p.path === path.trim())
            ? '同じパスがすでにあります。'
            : ''

  return (
    <Dialog
      open
      onOpenChange={(next) => !next && onClose()}
      title={`${route.alias ?? route.host} にパスを追加する`}
      description="同じ公開 URL の中で、パスごとに別のワークロードへ届けられます。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            やめる
          </Button>
          <Button
            variant="primary"
            size="md"
            disabled={httpWorkloads.length === 0}
            onClick={() => {
              setTouched(true)
              if (pathError || !workloadId) return
              const target = workloads.find((w) => w.id === workloadId)!
              onAdd({
                id: `rp-${Date.now().toString(36)}`,
                path: path.trim(),
                workload_id: target.id,
                workload_name: target.name,
                port: portLabel(target.id),
                status: 'ready',
                reason: '',
              })
            }}
          >
            追加する
          </Button>
        </>
      }
    >
      {httpWorkloads.length === 0 ? (
        <Callout tone="info">届け先にできるワークロードがありません。HTTP のポートを持つワークロードを追加してください。</Callout>
      ) : (
        <div className="space-y-3.5">
          <Field label="パス" htmlFor="path-value" error={touched ? pathError : ''} hint="例: /api">
            <input
              id="path-value"
              value={path}
              data-autofocus
              spellCheck={false}
              onChange={(e) => setPath(e.target.value)}
              className={cn(inputClass, 'font-mono text-[12.5px]')}
            />
          </Field>
          <Field label="届け先のワークロード" htmlFor="path-workload">
            <Select id="path-workload" value={workloadId} onChange={(e) => setWorkloadId(e.target.value)}>
              {httpWorkloads.map((w) => (
                <option key={w.id} value={w.id}>
                  {w.name}（{portLabel(w.id)}）
                </option>
              ))}
            </Select>
          </Field>
          {nonTargetWorkloads.length > 0 && (
            <p className="text-[11.5px] leading-relaxed text-muted-foreground">
              UDP や TCP だけのワークロード（{nonTargetWorkloads.map((w) => w.name).join('、')}）には届けられません。
            </p>
          )}
        </div>
      )}
    </Dialog>
  )
}
