import { Plus, Search, Trash2 } from 'lucide-react'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { ALIAS_PATTERN, routeApi } from '@/api/routes'
import { useHostSuffix } from '@/api/session'
import type { AccessLogs, Route, RoutePath, Workload } from '@/api/types'
import { AccessLogTable } from '@/components/launchs/access-log'
import { Segmented, CopyButton, Field, Select, TermLink } from '@/components/launchs/controls'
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
import { cn } from '@/lib/utils'

function hasHttpPort(workload: Workload) {
  return workload.ports.some((port) => port.protocol === 'http')
}

/** ポートの名前を、番号つきで見せる */
function portLabel(workloads: Workload[], workloadId: string, portName: string) {
  const port = workloads.find((item) => item.id === workloadId)?.ports.find((port) => port.name === portName)
  return port ? `${portName}(${port.port})` : portName
}

/** 画面で一度に読む件数。これより多いときは、新しい方から表示する */
const LOG_LIMIT = 2000

type LogRange = '1h' | '6h' | '24h' | '7d'

/** 公開 URL のアクセスログ */
function RouteLogs({ projectId, route }: { projectId: string; route: Route }) {
  // 記録は 7 日分を保存しているので、最初は全部を見せる。
  const [range, setRange] = useState<LogRange>('7d')
  const { data, error } = useApi<AccessLogs>(
    `/projects/${projectId}/routes/${encodeURIComponent(route.name)}/access-logs?range=${range}&limit=${LOG_LIMIT}`,
    // 件数が多いので、ほかの画面より間を空けて読み直す。
    { refreshInterval: 10000, keepPreviousData: true },
  )
  const names = new Map(route.paths.map((item) => [item.workload_id, item.workload_name]))
  return (
    <div className="space-y-2.5">
      <div className="flex flex-wrap items-center gap-2">
        <Segmented
          ariaLabel="期間"
          size="xs"
          value={range}
          onChange={setRange}
          options={[
            { value: '1h', label: '1 時間' },
            { value: '6h', label: '6 時間' },
            { value: '24h', label: '24 時間' },
            { value: '7d', label: '7 日' },
          ]}
        />
        {data?.has_more && (
          <span className="text-[12.5px] text-muted-foreground">
            新しい方から {LOG_LIMIT.toLocaleString('ja-JP')} 件までを表示しています。
          </span>
        )}
      </div>
      {!data ? (
        <p className="py-6 text-center text-[13.5px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : (
        <AccessLogTable entries={data.items} workloadName={(id) => names.get(id) ?? '今は無いワークロード'} />
      )}
    </div>
  )
}

export default function RoutesPage() {
  const projectId = useParams<{ id: string }>().id as string
  const refresh = useRefresh(projectId)
  const actions = routeApi(projectId)
  const { data, error } = useApi<{ items: Route[] }>(`/projects/${projectId}/routes`)
  const { data: workloadList } = useApi<{ items: Workload[] }>(`/projects/${projectId}/workloads`)
  const routes = data?.items ?? []
  const workloads = workloadList?.items ?? []
  const httpWorkloads = workloads.filter(hasHttpPort)
  const nonTargetWorkloads = workloads.filter((workload) => workload.ports.length > 0 && !hasHttpPort(workload))
  const [tabByRoute, setTabByRoute] = useState<Record<string, 'paths' | 'logs'>>({})
  const [query, setQuery] = useState('')
  const [destFilter, setDestFilter] = useState<string>('all')
  const [createOpen, setCreateOpen] = useState(false)
  const [addPathFor, setAddPathFor] = useState<Route | null>(null)
  const [removePath, setRemovePath] = useState<{ routeName: string; path: RoutePath } | null>(null)
  const [removeRoute, setRemoveRoute] = useState<Route | null>(null)
  const [pendingDest, setPendingDest] = useState<{ routeName: string; pathId: string; workloadId: string } | null>(null)
  const [aliasFor, setAliasFor] = useState<Route | null>(null)
  const [removeAlias, setRemoveAlias] = useState<Route | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const keyword = query.trim().toLowerCase()
  const filtered = routes.filter((route) => {
    if (destFilter !== 'all' && !route.paths.some((path) => path.workload_id === destFilter)) return false
    if (!keyword) return true
    const haystack = [route.host, route.alias, ...route.paths.flatMap((path) => [path.path, path.workload_name, path.port])].join(' ').toLowerCase()
    return haystack.includes(keyword)
  })

  /** 操作を送って、結果を窓で知らせる */
  async function run(action: () => Promise<unknown>, done: { title: string; body: string }) {
    try {
      await action()
      await refresh()
      setNotice(done)
    } catch (caught) {
      await refresh()
      setNotice({ title: '失敗しました', body: errorText(caught) })
    }
  }

  /** 届け先のワークロードの、最初の HTTP のポート */
  function targetOf(workloadId: string) {
    const port = workloads.find((workload) => workload.id === workloadId)?.ports.find((port) => port.protocol === 'http')
    return { workload_id: workloadId, port: port?.name ?? '' }
  }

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

      {!data ? (
        <p role="status" className="py-10 text-center text-[14px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : routes.length === 0 ? (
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
                onChange={(event) => setQuery(event.target.value)}
                placeholder="URL・パス・ワークロードで探す"
                aria-label="ルートを探す"
                className={cn(inputClass, 'pl-8')}
              />
            </div>
            <Select
              aria-label="届け先のワークロードで絞り込む"
              value={destFilter}
              onChange={(event) => setDestFilter(event.target.value)}
              className="w-full sm:w-[240px]"
            >
              <option value="all">すべての届け先</option>
              {httpWorkloads.map((workload) => (
                <option key={workload.id} value={workload.id}>
                  {workload.name}
                </option>
              ))}
            </Select>
            <span className="text-[13px] text-muted-foreground tnum">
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
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[14px] text-muted-foreground">
              条件に合うルートはありません。
            </p>
          ) : (
            <div className="space-y-4">
              {filtered.map((route) => {
                const tab = tabByRoute[route.name] ?? 'paths'
                const ready = route.paths.every((item) => item.status === 'ready')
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
                          <span className="rounded-md bg-subtle px-1.5 py-px text-[11.5px] font-medium text-muted-foreground">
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
                              className="inline-flex max-w-full items-center font-mono text-[14px] font-medium text-accent underline-offset-4 hover:underline"
                            >
                              <span className="truncate">{route.alias_url}</span>
                            </a>
                            <span className="rounded-md bg-accent-soft px-1.5 py-px font-mono text-[11.5px] font-medium text-accent">
                              -run
                            </span>
                            <CopyButton value={route.alias_url} />
                            <Button variant="ghost" size="xs" className="text-muted-foreground hover:text-danger" onClick={() => setRemoveAlias(route)}>
                              外す
                            </Button>
                          </div>
                        )}
                        {!route.alias && (
                          <Button variant="ghost" size="xs" onClick={() => setAliasFor(route)}>
                            <Plus className="size-3.5" aria-hidden />
                            好きな名前の URL を足す
                          </Button>
                        )}
                        <div className="flex flex-wrap items-center gap-2 text-[12.5px] text-muted-foreground">
                          <span className={cn('inline-flex items-center gap-1.5', ready ? 'text-success' : 'text-warning')}>
                            <span className={cn('inline-block size-1.5 rounded-full', ready ? 'bg-success' : 'bg-warning')} aria-hidden />
                            {ready ? '公開中' : route.paths.some((item) => item.status === 'deleting') ? '削除中' : (route.paths.find((item) => item.status !== 'ready')?.reason || '準備しています')}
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
                            'relative h-9 px-2.5 text-[13.5px] font-medium transition-colors',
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
                                      <Mono className="text-[13.5px] font-medium">{path.path}</Mono>
                                    </Td>
                                    <Td>
                                      <Select
                                        aria-label={`${path.path} の届け先`}
                                        value={path.workload_id}
                                        className="max-w-[280px] [&_select]:h-8 [&_select]:text-[13.5px]"
                                        onChange={(event) => {
                                          if (event.target.value === path.workload_id) return
                                          setPendingDest({ routeName: route.name, pathId: path.id, workloadId: event.target.value })
                                        }}
                                      >
                                        {httpWorkloads.map((workload) => (
                                          <option key={workload.id} value={workload.id}>
                                            {workload.name}
                                            {workload.status === 'problem' ? '（問題あり）' : ''}
                                          </option>
                                        ))}
                                      </Select>
                                    </Td>
                                    <Td>
                                      <Mono className="text-muted-foreground">{portLabel(workloads, path.workload_id, path.port)}</Mono>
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
                            <p className="text-[12.5px] text-muted-foreground">
                              <TermLink term="パス">パス</TermLink>ごとに、届け先を決めます。HTTP のポートを持つワークロードだけが選べます（UDP や TCP だけのワークロードには届けられません）。
                            </p>
                            <Button variant="outline" size="sm" onClick={() => setAddPathFor(route)}>
                              <Plus className="size-3.5" aria-hidden />
                              パスを追加する
                            </Button>
                          </div>
                        </>
                      ) : (
                        <RouteLogs projectId={projectId} route={route} />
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
        workloads={workloads}
        onCreate={(body) => void run(() => actions.create(body), { title: 'ルートを作成しています', body: 'この操作には時間がかかります。' })}
      />

      {/* パスを追加 */}
      {addPathFor && (
        <AddPathDialog
          route={routes.find((route) => route.name === addPathFor.name) ?? addPathFor}
          workloads={httpWorkloads}
          others={nonTargetWorkloads}
          onClose={() => setAddPathFor(null)}
          onAdd={(path, workloadId) => {
            const name = addPathFor.name
            setAddPathFor(null)
            void run(() => actions.addPath(name, { path, ...targetOf(workloadId) }), { title: 'パスを追加しました', body: `${path} へのアクセスが、新しい届け先に届きます。` })
          }}
        />
      )}

      {aliasFor && (
        <AliasDialog
          route={aliasFor}
          onClose={() => setAliasFor(null)}
          onSet={(alias) => {
            const name = aliasFor.name
            setAliasFor(null)
            void run(() => actions.setAlias(name, alias), { title: 'URL を追加しています', body: 'この操作には時間がかかります。' })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(removeAlias)}
        onOpenChange={(open) => !open && setRemoveAlias(null)}
        title="この URL を外しますか？"
        confirmLabel="外す"
        onConfirm={() => {
          if (!removeAlias) return
          void run(() => actions.removeAlias(removeAlias.name), { title: 'URL を解除しました', body: '自動の URL は、そのまま使えます。' })
        }}
      >
        {removeAlias && (
          <p>
            <Mono>{removeAlias.alias}</Mono> では開けなくなります。
          </p>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(removePath)}
        onOpenChange={(open) => !open && setRemovePath(null)}
        title="このパスを削除しますか？"
        confirmLabel="削除する"
        onConfirm={() => {
          if (!removePath) return
          void run(() => actions.removePath(removePath.routeName, removePath.path.id), {
            title: 'パスを削除しました',
            body: `${removePath.path.path} へのアクセスは、届かなくなりました。`,
          })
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
          void run(() => actions.remove(removeRoute.name), { title: 'ルートを削除しました', body: '外から開けなくなりました。ワークロードは動いたままです。' })
        }}
      >
        {removeRoute && (
          <p>
            <Mono>{removeRoute.alias || removeRoute.host}</Mono> で外から開けなくなります。{removeRoute.alias && (
              <>
                <Mono>{removeRoute.host}</Mono> も同じです。
              </>
            )}{' '}
            パス {removeRoute.paths.map((item) => item.path).join('、')} と届け先の設定も一緒に消えます。ワークロードとデータは残ります。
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
          const change = pendingDest
          setPendingDest(null)
          void run(() => actions.retarget(change.routeName, change.pathId, targetOf(change.workloadId)), { title: '届け先を変更しました', body: '次のアクセスから、新しい届け先に届きます。' })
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
  workloads,
  others,
  onClose,
  onAdd,
}: {
  route: Route
  workloads: Workload[]
  others: Workload[]
  onClose: () => void
  onAdd: (path: string, workloadId: string) => void
}) {
  const [path, setPath] = useState('')
  const [workloadId, setWorkloadId] = useState(workloads[0]?.id ?? '')
  const [touched, setTouched] = useState(false)

  const pathError =
    path.trim() === ''
      ? 'パスを入れてください。'
      : !path.trim().startsWith('/')
        ? 'パスは / で始めてください（例: /api）。'
        : /\s/.test(path.trim())
          ? 'パスに空白は入れられません。'
          : route.paths.some((item) => item.path === path.trim())
            ? '同じパスがすでにあります。'
            : ''

  return (
    <Dialog
      open
      onOpenChange={(next) => !next && onClose()}
      title={`${route.alias || route.host} にパスを追加する`}
      description="同じ公開 URL の中で、パスごとに別のワークロードへ届けられます。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button
            variant="primary"
            size="md"
            disabled={workloads.length === 0}
            onClick={() => {
              setTouched(true)
              if (pathError || !workloadId) return
              onAdd(path.trim(), workloadId)
            }}
          >
            追加する
          </Button>
        </>
      }
    >
      {workloads.length === 0 ? (
        <Callout tone="info">届け先にできるワークロードがありません。HTTP のポートを持つワークロードを追加してください。</Callout>
      ) : (
        <div className="space-y-3.5">
          <Field label="パス" htmlFor="path-value" error={touched ? pathError : ''} hint="例: /api">
            <input
              id="path-value"
              value={path}
              data-autofocus
              spellCheck={false}
              onChange={(event) => setPath(event.target.value)}
              className={cn(inputClass, 'font-mono text-[13.5px]')}
            />
          </Field>
          <Field label="届け先のワークロード" htmlFor="path-workload">
            <Select id="path-workload" value={workloadId} onChange={(event) => setWorkloadId(event.target.value)}>
              {workloads.map((workload) => (
                <option key={workload.id} value={workload.id}>
                  {workload.name}
                </option>
              ))}
            </Select>
          </Field>
          {others.length > 0 && (
            <p className="text-[12.5px] leading-relaxed text-muted-foreground">
              UDP や TCP だけのワークロード（{others.map((workload) => workload.name).join('、')}）には届けられません。
            </p>
          )}
        </div>
      )}
    </Dialog>
  )
}

function AliasDialog({ route, onClose, onSet }: { route: Route; onClose: () => void; onSet: (alias: string) => void }) {
  const suffix = useHostSuffix()
  const [alias, setAlias] = useState('')
  const [touched, setTouched] = useState(false)
  const value = alias.trim().toLowerCase()
  const error = ALIAS_PATTERN.test(value) ? '' : '英小文字で始め、英小文字・数字・ハイフンで 40 文字までにしてください（例: attendance）。'
  return (
    <Dialog
      open
      onOpenChange={(next) => !next && onClose()}
      title="好きな名前の URL を足す"
      description={`${route.host} と同じ内容を、もう 1 つの URL でも開けるようにします。`}
      width="sm"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button
            variant="primary"
            size="md"
            onClick={() => {
              setTouched(true)
              if (!error) onSet(value)
            }}
          >
            足す
          </Button>
        </>
      }
    >
      <Field label="名前" htmlFor="alias-name" error={touched ? error : ''} hint={value ? `${value}${suffix} を足します。` : `後ろに ${suffix} が付きます。`}>
        <input
          id="alias-name"
          value={alias}
          data-autofocus
          spellCheck={false}
          autoComplete="off"
          onChange={(event) => setAlias(event.target.value)}
          className={cn(inputClass, 'font-mono text-[13.5px]')}
        />
      </Field>
    </Dialog>
  )
}
