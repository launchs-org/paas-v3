import { ChevronDown, Eye, EyeOff, Search } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Segmented } from '@/components/launchs/controls'
import { Dot, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import type { AccessLogEntry } from '@/api/types'
import { cn, formatBytes } from '@/lib/utils'

type StatusFilter = 'all' | '2xx' | '3xx' | '4xx' | '5xx'

/** 何日分も並ぶので、日付と秒まで出す */
function logTime(value: string) {
  return new Date(value).toLocaleString('ja-JP', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function statusTone(status: number) {
  if (status >= 500) return 'text-danger font-medium'
  if (status >= 400) return 'text-warning font-medium'
  if (status >= 300) return 'text-accent font-medium'
  return 'text-success'
}

export function AccessLogTable({
  entries,
  workloadName,
  compact = false,
}: {
  entries: AccessLogEntry[]
  workloadName?: (id: string) => string
  compact?: boolean
}) {
  const [filter, setFilter] = useState<StatusFilter>('all')
  const [query, setQuery] = useState('')
  const [showIp, setShowIp] = useState(false)
  const [openId, setOpenId] = useState<string | null>(null)
  const [limit, setLimit] = useState(compact ? 8 : 12)

  const filtered = useMemo(() => {
    const keyword = query.trim().toLowerCase()
    return entries.filter((entry) => {
      if (filter !== 'all' && !String(entry.status).startsWith(filter[0])) return false
      if (keyword && !`${entry.path} ${entry.method} ${entry.host}`.toLowerCase().includes(keyword)) return false
      return true
    })
  }, [entries, filter, query])

  const visible = filtered.slice(0, limit)

  return (
    <div>
      <div className="mb-2.5 flex flex-wrap items-center gap-2">
        <Segmented
          ariaLabel="状態で絞り込む"
          size="xs"
          value={filter}
          onChange={setFilter}
          options={[
            { value: 'all', label: 'すべて' },
            { value: '2xx', label: '2xx' },
            { value: '3xx', label: '3xx' },
            { value: '4xx', label: '4xx' },
            { value: '5xx', label: '5xx' },
          ]}
        />
        <div className="relative min-w-0 flex-1 sm:max-w-[13.75rem]">
          <Search className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="パスで絞り込む"
            aria-label="パスで絞り込む"
            className={cn(inputClass, 'h-7 pl-7 text-[0.8125rem]')}
          />
        </div>
        <Button
          variant={showIp ? 'soft' : 'ghost'}
          size="xs"
          aria-pressed={showIp}
          onClick={() => setShowIp((value) => !value)}
          title="接続元 IP の表示を切り替える"
          className="ml-auto"
        >
          {showIp ? <Eye className="size-3.5" aria-hidden /> : <EyeOff className="size-3.5" aria-hidden />}
          接続元 IP を{showIp ? '隠す' : '表示する'}
        </Button>
      </div>

      {visible.length === 0 ? (
        <p className="rounded-xl border border-dashed border-line bg-inset px-4 py-8 text-center text-[0.84375rem] text-muted-foreground">
          条件に合うアクセスはありません。
        </p>
      ) : (
        <TableWrap className="shadow-none">
          <table className="w-full border-collapse">
            <thead>
              <tr className="bg-inset/70">
                <Th className="w-[7.375rem]">時刻</Th>
                <Th className="w-[3.375rem]">方法</Th>
                <Th>パス</Th>
                <Th className="w-[3.375rem] text-right">状態</Th>
                <Th className="w-[4.625rem] text-right">かかった時間</Th>
                {!compact && <Th className="w-[5.375rem] text-right">送った量</Th>}
                <Th className="w-[7.25rem]">接続元</Th>
                <Th className="w-[2.125rem]">
                  <span className="sr-only">詳細</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {visible.map((entry, index) => {
                const id = `${entry.time}-${entry.path}-${index}`
                const open = openId === id
                return (
                  <RowGroup key={id}>
                    <tr
                      className={cn(
                        'border-t border-line transition-colors',
                        open ? 'bg-accent-soft/40' : 'hover:bg-inset/70',
                      )}
                    >
                      <Td className="text-[0.8125rem] text-muted-foreground tnum whitespace-nowrap">{logTime(entry.time)}</Td>
                      <Td className="font-mono text-[0.78125rem] font-medium">{entry.method}</Td>
                      <Td className="max-w-[15rem]">
                        <span className="block truncate font-mono text-[0.8125rem]" title={entry.path}>
                          {entry.path}
                        </span>
                      </Td>
                      <Td className={cn('text-right text-[0.8125rem] tnum', statusTone(entry.status))}>{entry.status}</Td>
                      <Td className={cn('text-right text-[0.8125rem] tnum', entry.duration_ms > 1000 && 'text-warning')}>
                        {entry.duration_ms.toLocaleString('ja-JP')} ms
                      </Td>
                      {!compact && <Td className="text-right text-[0.8125rem] text-muted-foreground tnum">{formatBytes(entry.sent_bytes)}</Td>}
                      <Td className="font-mono text-[0.78125rem] text-muted-foreground">
                        {entry.client_ip ? (showIp ? entry.client_ip : '•••.•••.•••.•••') : '隠しています'}
                      </Td>
                      <Td className="pr-2">
                        <button
                          type="button"
                          onClick={() => setOpenId(open ? null : id)}
                          aria-expanded={open}
                          aria-label={open ? '詳細を閉じる' : '詳細を開く'}
                          className="grid size-6 place-items-center rounded-md text-faint transition-colors hover:bg-subtle hover:text-foreground"
                        >
                          <ChevronDown className={cn('size-3.5 transition-transform', open && 'rotate-180')} aria-hidden />
                        </button>
                      </Td>
                    </tr>
                    {open && (
                      <tr className="border-t border-line bg-inset/70">
                        <td colSpan={compact ? 7 : 8} className="px-3 py-3">
                          <dl className="grid grid-cols-2 gap-x-5 gap-y-2 text-[0.8125rem] sm:grid-cols-4">
                            <Detail label="時刻" value={logTime(entry.time)} />
                            <Detail label="方法" value={entry.method} mono />
                            <Detail label="ホスト" value={entry.host} mono />
                            <Detail label="パス" value={entry.path} mono />
                            <Detail label="届け先" value={workloadName ? workloadName(entry.workload_id) : entry.workload_id} />
                            <Detail label="状態" value={String(entry.status)} />
                            <Detail label="かかった時間" value={`${entry.duration_ms.toLocaleString('ja-JP')} ms`} />
                            <Detail label="送った量" value={formatBytes(entry.sent_bytes)} />
                            <Detail
                              label="接続元 IP"
                              value={entry.client_ip ? (showIp ? entry.client_ip : `${entry.client_ip.replace(/\d+$/, '')}•••`) : '隠しています'}
                              mono
                            />
                          </dl>
                        </td>
                      </tr>
                    )}
                  </RowGroup>
                )
              })}
            </tbody>
          </table>
        </TableWrap>
      )}

      <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2 text-[0.78125rem] text-muted-foreground">
        <span className="tnum">
          {visible.length.toLocaleString('ja-JP')} / {filtered.length.toLocaleString('ja-JP')} 件
          <Dot />
          新しいものから並んでいます
        </span>
        {limit < filtered.length && (
          <Button variant="outline" size="xs" onClick={() => setLimit((count) => count + 50)}>
            あと {Math.min(50, filtered.length - limit)} 件を見る
          </Button>
        )}
      </div>
    </div>
  )
}

function RowGroup({ children }: { children: React.ReactNode }) {
  return <>{children}</>
}

function Detail({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div className="min-w-0">
      <dt className="text-[0.75rem] text-muted-foreground">{label}</dt>
      <dd className={cn('mt-0.5 truncate text-foreground', mono && 'font-mono text-[0.78125rem]')} title={value}>
        {value}
      </dd>
    </div>
  )
}
