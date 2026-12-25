import { ArrowRight, Globe, LoaderCircle, Plus, RefreshCw, Trash2, X } from 'lucide-react'
import { useMemo, useRef, useState } from 'react'
import { CopyButton, DiffBar, Segmented, Select, Toggle, type DiffRow } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import { Mono, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { accessLogsFor } from '@/lib/mock'
import type { AccessLogEntry, Route, RoutePath, WorkloadDetail } from '@/lib/types'
import { cn, formatBytes } from '@/lib/utils'

/* ----------------------------- 状態の小さな印 ----------------------------- */

function RouteStatus({ status }: { status: 'running' | 'preparing' }) {
  return (
    <span
      className={cn(
        'inline-flex h-5 items-center gap-1.5 rounded-full px-2 text-[11px] leading-none font-medium whitespace-nowrap',
        status === 'running' ? 'bg-success-soft text-success' : 'bg-accent-soft text-accent',
      )}
    >
      {status === 'running' ? (
        <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
      ) : (
        <LoaderCircle className="size-3 ls-spin" aria-hidden />
      )}
      {status === 'running' ? '稼働中' : '準備中'}
    </span>
  )
}

/* ----------------------------- アクセスログの分類 ----------------------------- */

const PERIODS = [
  { value: '1h', label: '1 時間', minutes: 60 },
  { value: '6h', label: '6 時間', minutes: 360 },
  { value: '24h', label: '24 時間', minutes: 1440 },
  { value: '7d', label: '7 日', minutes: 10080 },
] as const

type Period = (typeof PERIODS)[number]['value']

const RESULTS = [
  { value: 'all', label: 'すべて' },
  { value: '2xx', label: '成功(200 番台)' },
  { value: '3xx', label: '別の場所へ(300 番台)' },
  { value: '4xx', label: '呼びかけの間違い(400 番台)' },
  { value: '5xx', label: 'アプリのエラー(500 番台)' },
] as const

type Result = (typeof RESULTS)[number]['value']

function resultOf(status: number): Result {
  if (status >= 500) return '5xx'
  if (status >= 400) return '4xx'
  if (status >= 300) return '3xx'
  return '2xx'
}

function statusWord(status: number) {
  if (status >= 500) return { label: 'アプリのエラー', className: 'text-danger', dot: 'bg-danger' }
  if (status === 404) return { label: '見つからない', className: 'text-warning', dot: 'bg-warning' }
  if (status >= 400) return { label: '呼びかけの間違い', className: 'text-warning', dot: 'bg-warning' }
  if (status >= 300) return { label: '別の場所へ', className: 'text-accent', dot: 'bg-accent' }
  return { label: '成功', className: 'text-success', dot: 'bg-success' }
}

function timeToMinutes(time: string) {
  const [h, m, s] = time.split(':').map(Number)
  return (h || 0) * 60 + (m || 0) + (s || 0) / 60
}

/* ----------------------------- ルールの型 ----------------------------- */

interface RuleRow {
  id: string
  path: string
  target: string
}

function ruleFromPath(path: RoutePath): RuleRow {
  return { id: path.id, path: path.path, target: `${path.workload_id}|${path.port}` }
}

function targetLabel(workloads: WorkloadDetail[], target: string) {
  const [workloadId] = target.split('|')
  return workloads.find((w) => w.id === workloadId)?.name ?? '見つかりません'
}

/* ----------------------------- 本体 ----------------------------- */

export function RoutePanel({
  route,
  workloads,
  onClose,
  onDelete,
  onUpdate,
}: {
  route: Route
  workloads: WorkloadDetail[]
  onClose: () => void
  onDelete: () => void
  onUpdate: (route: Route) => void
}) {
  const initialRules = useMemo(() => route.paths.map(ruleFromPath), [route])
  const [rules, setRules] = useState<RuleRow[]>(initialRules)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [rulesTouched, setRulesTouched] = useState(false)
  const nextId = useRef(0)

  const targets = useMemo(
    () =>
      workloads.flatMap((workload) =>
        workload.ports
          .filter((port) => port.protocol === 'http')
          .map((port) => ({ value: `${workload.id}|${port.name}(${port.port})`, label: `${workload.name}(${port.port})` })),
      ),
    [workloads],
  )

  const ruleError = (rule: RuleRow): string => {
    const path = rule.path.trim()
    if (path === '') return 'パスを入れてください。'
    if (!path.startsWith('/')) return 'パスは / で始めてください。'
    if (rules.filter((r) => r.path.trim() === path).length > 1) return '同じパスがもうあります。'
    if (!targets.some((t) => t.value === rule.target)) return '届け先を選んでください。'
    return ''
  }
  const hasRuleError = rules.some((rule) => ruleError(rule) !== '')
  const rulesChanged =
    JSON.stringify(rules.map((r) => [r.path, r.target])) !== JSON.stringify(initialRules.map((r) => [r.path, r.target]))

  const diffRows: DiffRow[] = []
  if (rulesChanged) {
    const before = new Map(initialRules.map((rule) => [rule.id, rule]))
    const afterIds = new Set(rules.map((rule) => rule.id))
    rules.forEach((rule) => {
      const previous = before.get(rule.id)
      if (!previous) diffRows.push({ kind: 'added', text: `パス ${rule.path || '(未入力)'} を追加` })
      else if (previous.path !== rule.path || previous.target !== rule.target) {
        diffRows.push({ kind: 'changed', text: `パス ${previous.path} の届け先を変更` })
      }
    })
    initialRules.forEach((rule) => {
      if (!afterIds.has(rule.id)) diffRows.push({ kind: 'removed', text: `パス ${rule.path} を削除` })
    })
  }

  function applyRules() {
    setRulesTouched(true)
    if (hasRuleError) return
    const nextPaths: RoutePath[] = rules.map((rule) => {
      const existing = route.paths.find((path) => path.id === rule.id)
      const [workloadId] = rule.target.split('|')
      const workload = workloads.find((w) => w.id === workloadId)
      const portName = rule.target.split('|')[1] ?? ''
      return {
        id: rule.id,
        path: rule.path.trim(),
        workload_id: workloadId,
        workload_name: workload?.name ?? existing?.workload_name ?? '',
        port: portName,
        status: existing?.status ?? 'creating',
        reason: '',
      }
    })
    onUpdate({ ...route, paths: nextPaths })
    setRulesTouched(false)
  }

  /* -------------------------- アクセスログ -------------------------- */

  const entries = useMemo(() => accessLogsFor(route.host), [route.host])
  const [period, setPeriod] = useState<Period>('24h')
  const [result, setResult] = useState<Result>('all')
  const [pathPrefix, setPathPrefix] = useState('')
  const [filterOpen, setFilterOpen] = useState(true)
  const [autoRefresh, setAutoRefresh] = useState(true)
  const [limit, setLimit] = useState(100)
  const [refreshing, setRefreshing] = useState(false)

  const latestMinutes = useMemo(() => (entries.length ? Math.max(...entries.map((e) => timeToMinutes(e.time))) : 0), [entries])
  const periodMinutes = PERIODS.find((p) => p.value === period)?.minutes ?? 1440

  const periodEntries = useMemo(
    () => entries.filter((entry) => latestMinutes - timeToMinutes(entry.time) <= periodMinutes),
    [entries, latestMinutes, periodMinutes],
  )

  const filtered = useMemo(() => {
    const prefix = pathPrefix.trim()
    return periodEntries.filter((entry) => {
      if (result !== 'all' && resultOf(entry.status) !== result) return false
      if (prefix && !entry.path.startsWith(prefix)) return false
      return true
    })
  }, [periodEntries, result, pathPrefix])

  const visible = filtered.slice(0, limit)
  const workloadName = (id: string) => workloads.find((w) => w.id === id)?.name ?? id

  function refresh() {
    setRefreshing(true)
    window.setTimeout(() => setRefreshing(false), 550)
  }

  const routeStatus: 'running' | 'preparing' = route.paths.some((path) => path.status === 'creating')
    ? 'preparing'
    : 'running'

  return (
    <>
      <header className="flex items-start gap-2.5 border-b border-line px-4 py-3">
        <span className="mt-0.5 grid size-9 shrink-0 place-items-center rounded-[10px] bg-kroute-soft text-kroute">
          <Globe className="size-4.5" aria-hidden />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <h2 className="truncate font-mono text-[14px] font-semibold tracking-tight">{route.alias ?? route.host}</h2>
            <RouteStatus status={routeStatus} />
          </div>
        </div>
        <Button
          variant="ghost"
          size="xs"
          className="shrink-0 text-danger hover:bg-danger-soft hover:text-danger"
          onClick={() => setDeleteOpen(true)}
        >
          <Trash2 className="size-3.5" aria-hidden />
          削除
        </Button>
        <button
          type="button"
          onClick={onClose}
          aria-label="この窓を閉じる"
          className="-mt-0.5 -mr-1.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
        >
          <X className="size-4" aria-hidden />
        </button>
      </header>

      <div className="scroll-thin min-h-0 flex-1 space-y-3 overflow-y-auto px-4 py-3.5">
        {/* 公開 URL */}
        <section className="rounded-card border border-line bg-surface">
          <div className="border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">公開 URL</h3>
          </div>
          <div className="space-y-2 px-3.5 py-2.5">
            <div>
              <div className="flex items-center gap-1.5">
                <a
                  href={route.url}
                  target="_blank"
                  rel="noreferrer"
                  className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-accent hover:underline"
                >
                  {route.url}
                </a>
                <span className="shrink-0 rounded-md bg-subtle px-1.5 py-px text-[10.5px] font-medium text-muted-foreground">
                  自動で割り当て
                </span>
                <CopyButton value={route.url} />
              </div>
              <p className="mt-0.5 text-[11px] text-muted-foreground">この URL は変えられません。</p>
            </div>
            {route.alias && route.alias_url && (
              <div className="border-t border-line pt-2">
                <div className="flex items-center gap-1.5">
                  <a
                    href={route.alias_url}
                    target="_blank"
                    rel="noreferrer"
                    className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-accent hover:underline"
                  >
                    {route.alias_url}
                  </a>
                  <span className="shrink-0 rounded-md bg-accent-soft px-1.5 py-px font-mono text-[10.5px] font-medium text-accent">
                    -run
                  </span>
                  <CopyButton value={route.alias_url} />
                </div>
                <p className="mt-0.5 text-[11px] text-muted-foreground">追加で設定した URL です。</p>
              </div>
            )}
          </div>
        </section>

        {/* アクセスログ */}
        <section className="rounded-card border border-line bg-surface">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1.5 border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">アクセスログ</h3>
            <div className="ml-auto flex flex-wrap items-center gap-1.5">
              <Button
                variant={filterOpen ? 'soft' : 'ghost'}
                size="xs"
                aria-expanded={filterOpen}
                onClick={() => setFilterOpen((open) => !open)}
              >
                絞り込み
              </Button>
              <label className="flex cursor-pointer items-center gap-1.5 text-[11.5px] text-muted-foreground">
                <Toggle checked={autoRefresh} onChange={setAutoRefresh} label="5 秒ごとに自動で更新する" />
                自動更新 5 秒
              </label>
              <Button variant="ghost" size="xs" onClick={refresh}>
                <RefreshCw className={cn('size-3.5', refreshing && 'ls-spin')} aria-hidden />
                更新
              </Button>
            </div>
          </div>

          {filterOpen && (
            <div className="grid gap-2.5 border-b border-line bg-inset/60 px-3.5 py-2.5 sm:grid-cols-[auto_minmax(0,200px)_minmax(0,1fr)] sm:items-center">
              <Segmented
                ariaLabel="期間"
                size="xs"
                value={period}
                onChange={(value) => {
                  setPeriod(value)
                  setLimit(100)
                }}
                options={PERIODS.map((p) => ({ value: p.value, label: p.label }))}
              />
              <Select
                aria-label="結果で絞り込む"
                value={result}
                onChange={(event) => {
                  setResult(event.target.value as Result)
                  setLimit(100)
                }}
                className="[&>select]:h-7 [&>select]:text-[12px]"
              >
                {RESULTS.map((item) => (
                  <option key={item.value} value={item.value}>
                    {item.label}
                  </option>
                ))}
              </Select>
              <input
                type="search"
                value={pathPrefix}
                onChange={(event) => {
                  setPathPrefix(event.target.value)
                  setLimit(100)
                }}
                placeholder="パスの始まり(例: /api)"
                aria-label="パスの始まりで絞り込む"
                className={cn(inputClass, 'h-7 text-[12px]')}
              />
            </div>
          )}

          {visible.length === 0 ? (
            <p className="px-3.5 py-8 text-center text-[12.5px] leading-relaxed text-muted-foreground text-pretty">
              {periodEntries.length === 0
                ? 'この期間に届いた呼びかけはありません。URL を開くと、数秒でここに出ます。'
                : '当てはまる呼びかけはありません。'}
            </p>
          ) : (
            <div className="relative scroll-thin overflow-x-auto">
              <table className="w-full min-w-[690px] table-fixed text-left">
                <colgroup>
                  <col className="w-[70px]" />
                  <col className="w-[56px]" />
                  <col />
                  <col className="w-[138px]" />
                  <col className="w-[58px]" />
                  <col className="w-[92px]" />
                  <col className="w-[94px]" />
                  <col className="w-[64px]" />
                </colgroup>
                <thead>
                  <tr className="text-[11px] text-muted-foreground">
                    <th scope="col" className="px-1.5 py-1.5 font-medium">日時</th>
                    <th scope="col" className="px-1.5 py-1.5 font-medium">メソッド</th>
                    <th scope="col" className="px-1.5 py-1.5 font-medium">パス</th>
                    <th scope="col" className="px-1.5 py-1.5 font-medium">ステータス</th>
                    <th scope="col" className="px-1.5 py-1.5 text-right font-medium">かかった時間</th>
                    <th scope="col" className="px-1.5 py-1.5 font-medium">届け先</th>
                    <th scope="col" className="px-1.5 py-1.5 font-medium">相手の IP</th>
                    <th scope="col" className="px-1.5 py-1.5 text-right font-medium">サイズ</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {visible.map((entry, index) => {
                    const word = statusWord(entry.status)
                    return (
                      <tr key={`${entry.time}-${entry.path}-${index}`} className="text-[11px]">
                        <td className="truncate px-1.5 py-1.5 font-mono whitespace-nowrap text-muted-foreground tnum">{entry.time}</td>
                        <td className="px-1.5 py-1.5">
                          <span className="inline-block rounded border border-line bg-subtle px-1 py-px font-mono text-[10px] font-medium text-foreground">
                            {entry.method}
                          </span>
                        </td>
                        <td className="truncate px-1.5 py-1.5 font-mono text-foreground" title={entry.path}>
                          {entry.path}
                        </td>
                        <td className="px-1.5 py-1.5 whitespace-nowrap">
                          <span className={cn('inline-flex items-center gap-1 font-medium', word.className)}>
                            <span className={cn('inline-block size-1.5 shrink-0 rounded-full', word.dot)} aria-hidden />
                            {word.label}
                          </span>
                          <span className="ml-1 font-mono text-[10px] text-faint tnum">{entry.status}</span>
                        </td>
                        <td className="px-1.5 py-1.5 text-right font-mono whitespace-nowrap text-muted-foreground tnum">{entry.duration_ms} ms</td>
                        <td className="truncate px-1.5 py-1.5 font-mono text-muted-foreground" title={workloadName(entry.workload_id)}>
                          {workloadName(entry.workload_id)}
                        </td>
                        <td className="truncate px-1.5 py-1.5 font-mono text-muted-foreground" title={entry.client_ip ?? undefined}>
                          {entry.client_ip ?? '—'}
                        </td>
                        <td className="truncate px-1.5 py-1.5 text-right font-mono text-muted-foreground tnum">
                          {formatBytes(entry.sent_bytes)}
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}

          <div className="flex flex-wrap items-center gap-x-3 gap-y-1.5 border-t border-line px-3.5 py-2 text-[11.5px] text-muted-foreground">
            <span className="tnum">{filtered.length} 件</span>
            {filtered.length > limit && limit < 1000 && (
              <Button variant="outline" size="xs" onClick={() => setLimit((value) => Math.min(1000, value + 100))}>
                もっと見る
              </Button>
            )}
            <span className="text-pretty">新しい方から 1000 件までです。期間や条件を狭めると、古いものも見られます。</span>
            <span className="basis-full">URL の ? から後ろは、秘密の値が入ることがあるので、残していません。</span>
          </div>
        </section>

        {/* ルール */}
        <section className="rounded-card border border-line bg-surface">
          <div className="flex items-center justify-between gap-2 border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">ルール</h3>
            <Button
              variant="outline"
              size="xs"
              onClick={() => {
                nextId.current += 1
                setRules((current) => [
                  ...current,
                  { id: `new-${Date.now()}-${nextId.current}`, path: '', target: targets[0]?.value ?? '' },
                ])
              }}
            >
              <Plus className="size-3.5" aria-hidden />
              ルール追加
            </Button>
          </div>

          <div className="space-y-2 px-3.5 py-3">
            {rulesChanged && (
              <DiffBar
                rows={diffRows}
                onDiscard={() => {
                  setRules(initialRules)
                  setRulesTouched(false)
                }}
                onApply={applyRules}
                applyDisabled={hasRuleError}
                className="static"
              />
            )}
            {rules.length === 0 ? (
              <p className="py-3 text-center text-[12.5px] text-muted-foreground">ルールがありません。</p>
            ) : (
              <ul className="space-y-1.5">
                {rules.map((rule) => {
                  const initial = initialRules.find((item) => item.id === rule.id)
                  const changed = !initial || initial.path !== rule.path || initial.target !== rule.target
                  const error = rulesTouched ? ruleError(rule) : ''
                  return (
                    <li
                      key={rule.id}
                      className={cn(
                        'rounded-xl border px-2 py-2',
                        error ? 'border-danger-border bg-danger-soft/40' : changed ? 'border-warning/35 bg-warning-soft/40' : 'border-line bg-inset/60',
                      )}
                    >
                      <div className="flex flex-wrap items-center gap-1.5">
                        <input
                          value={rule.path}
                          onChange={(event) =>
                            setRules((current) => current.map((item) => (item.id === rule.id ? { ...item, path: event.target.value } : item)))
                          }
                          onBlur={() => setRulesTouched(true)}
                          aria-label="パス"
                          placeholder="/docs"
                          spellCheck={false}
                          className={cn(inputClass, 'h-8 w-[132px] font-mono text-[12px]')}
                        />
                        <ArrowRight className="size-3.5 shrink-0 text-faint" aria-hidden />
                        <Select
                          aria-label={`${rule.path || 'このパス'} の届け先`}
                          value={rule.target}
                          onChange={(event) =>
                            setRules((current) => current.map((item) => (item.id === rule.id ? { ...item, target: event.target.value } : item)))
                          }
                          className="min-w-0 flex-1 [&>select]:h-8 [&>select]:text-[12px]"
                        >
                          {targets.map((target) => (
                            <option key={target.value} value={target.value}>
                              {target.label}
                            </option>
                          ))}
                        </Select>
                        <button
                          type="button"
                          aria-label={`${rule.path || 'このルール'} を削除`}
                          onClick={() => setRules((current) => current.filter((item) => item.id !== rule.id))}
                          className="grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                        >
                          <X className="size-3.5" aria-hidden />
                        </button>
                      </div>
                      {error && (
                        <p role="alert" className="mt-1.5 text-[11.5px] text-danger">
                          {error}
                        </p>
                      )}
                      {!error && !changed && (
                        <p className="mt-1.5 text-[11px] text-muted-foreground">
                          <Mono>{targetLabel(workloads, rule.target)}</Mono> へ届けます
                        </p>
                      )}
                    </li>
                  )
                })}
              </ul>
            )}
            <p className="text-[11.5px] leading-relaxed text-muted-foreground">
              パスごとに、届け先を決めます(HTTP のみ)。
            </p>
          </div>
        </section>
      </div>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="ルートを削除しますか?"
        confirmLabel="削除する"
        onConfirm={onDelete}
      >
        <p>
            <Mono>{route.alias ?? route.host}</Mono> を外します。{route.alias && (
              <>
                <Mono>{route.host}</Mono> も同じです。
              </>
            )}{' '}
            パスごとの届け先の設定もなくなります。ワークロードはそのまま残ります。
        </p>
      </ConfirmDialog>
    </>
  )
}
