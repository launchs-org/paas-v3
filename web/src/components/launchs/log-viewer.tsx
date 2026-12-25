import { ArrowDownToLine, Eraser, Maximize2, Minimize2, Radio, Search, WrapText } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Select, Toggle } from '@/components/launchs/controls'
import { Dot, inputClass } from '@/components/launchs/ui'
import type { LogEntry } from '@/lib/types'
import { cn } from '@/lib/utils'

const LIVE_POOL: { workload_id: string; stream: 'stdout' | 'stderr'; message: string }[] = [
  { workload_id: 'wl-web', stream: 'stdout', message: 'GET / 200 41ms' },
  { workload_id: 'wl-web', stream: 'stdout', message: 'GET /attendance 200 37ms' },
  { workload_id: 'wl-api', stream: 'stdout', message: 'INFO:     127.0.0.1:51241 - "GET /events HTTP/1.1" 200 OK' },
  { workload_id: 'wl-db', stream: 'stdout', message: '[Note] [Entrypoint]: ready for connections. port: 3306' },
  { workload_id: 'wl-api', stream: 'stdout', message: 'INFO:     127.0.0.1:51242 - "POST /attendance HTTP/1.1" 201 Created' },
  { workload_id: 'wl-worker', stream: 'stderr', message: 'Error: 起動に失敗しました (終了コード 1)' },
]

function nowTime() {
  const now = new Date()
  return [now.getHours(), now.getMinutes(), now.getSeconds()].map((n) => String(n).padStart(2, '0')).join(':')
}

function shortenSource(name: string) {
  return name
    .replace('attendance-', '')
    .replace('reminder-', 'rem-')
    .slice(0, 12)
}

export function LogViewer({
  entries,
  sources,
  maxRows = 2000,
  className,
  initialLive = true,
  fill = false,
}: {
  entries: LogEntry[]
  sources?: { id: string; label: string }[]
  maxRows?: number
  className?: string
  initialLive?: boolean
  fill?: boolean
}) {
  const [source, setSource] = useState('all')
  const [query, setQuery] = useState('')
  const [live, setLive] = useState(initialLive)
  const [wrap, setWrap] = useState(true)
  const [cleared, setCleared] = useState(false)
  const [expanded, setExpanded] = useState(false)
  const [extra, setExtra] = useState<LogEntry[]>([])
  const [atBottom, setAtBottom] = useState(true)
  const scrollRef = useRef<HTMLDivElement>(null)
  const tickRef = useRef(0)

  const sourceOptions = useMemo(() => {
    if (sources) return sources
    const map = new Map<string, string>()
    entries.forEach((entry) => {
      if (entry.workload_id && entry.workload_name) map.set(entry.workload_id, entry.workload_name)
    })
    return Array.from(map, ([id, label]) => ({ id, label }))
  }, [sources, entries])

  useEffect(() => {
    if (!live) return
    const timer = window.setInterval(() => {
      const pick = LIVE_POOL[tickRef.current % LIVE_POOL.length]
      tickRef.current += 1
      const base = entries.find((e) => e.workload_id === pick.workload_id)
      setExtra((prev) =>
        [
          ...prev,
          {
            partial: false,
            time: nowTime(),
            workload_id: pick.workload_id,
            workload_name: base?.workload_name,
            instance: base ? `${base.instance.split('-').slice(0, -1).join('-')}-${Math.random().toString(36).slice(2, 5)}` : 'live',
            spec_version: base?.spec_version ?? 1,
            stream: pick.stream,
            message: pick.message,
          },
        ].slice(-40),
      )
    }, 3200)
    return () => window.clearInterval(timer)
  }, [live, entries])

  const rows = useMemo(() => {
    if (cleared) return extra.filter((e) => source === 'all' || e.workload_id === source)
    const base = entries.filter((entry) => source === 'all' || entry.workload_id === source)
    const all = [...base, ...extra.filter((e) => source === 'all' || e.workload_id === source)]
    const q = query.trim().toLowerCase()
    const searched = q
      ? all.filter((e) => e.message.toLowerCase().includes(q) || e.instance.toLowerCase().includes(q))
      : all
    return searched.slice(-maxRows)
  }, [entries, extra, source, query, cleared, maxRows])

  const visible = rows.slice(-maxRows)

  useEffect(() => {
    if (!atBottom) return
    const el = scrollRef.current
    if (!el) return
    el.scrollTop = el.scrollHeight
  }, [visible.length, atBottom, expanded])

  function handleScroll() {
    const el = scrollRef.current
    if (!el) return
    const near = el.scrollHeight - el.scrollTop - el.clientHeight < 28
    if (near !== atBottom) setAtBottom(near)
  }

  function jumpToBottom() {
    const el = scrollRef.current
    if (!el) return
    el.scrollTop = el.scrollHeight
    setAtBottom(true)
  }

  return (
    <div className={cn('flex flex-col', fill && 'min-h-0 flex-1', className)}>
      {expanded && <button type="button" aria-label="展開を閉じる" className="fixed inset-0 z-[60] bg-black/40" onClick={() => setExpanded(false)} />}
      <div
        className={cn(
          'flex min-h-0 flex-col overflow-hidden rounded-card border border-line bg-surface shadow-card',
          fill && 'flex-1',
          expanded && 'fixed inset-2 z-[65] shadow-float sm:inset-6',
        )}
      >
        {/* 操作の列 */}
        <div className="flex flex-wrap items-center gap-x-2 gap-y-2 border-b border-line bg-inset/60 px-2.5 py-2">
          <div className="flex items-center gap-1.5">
            <Button variant={atBottom ? 'ghost' : 'outline'} size="xs" onClick={jumpToBottom} title="いちばん新しい行に戻る">
              <ArrowDownToLine className="size-3.5" aria-hidden />
              いまに追える
            </Button>
          </div>
          <label className="flex cursor-pointer items-center gap-1.5 text-[12px] text-muted-foreground">
            <Toggle checked={live} onChange={setLive} label="自動で流れる" />
            <span className="inline-flex items-center gap-1">
              <Radio className={cn('size-3.5', live ? 'text-success' : 'text-faint')} aria-hidden />
              自動で流れる
            </span>
          </label>
          <Button
            variant={wrap ? 'soft' : 'ghost'}
            size="xs"
            onClick={() => setWrap((v) => !v)}
            aria-pressed={wrap}
            title={wrap ? '折り返さないようにする' : '右端で折り返す'}
          >
            <WrapText className="size-3.5" aria-hidden />
            折り返し
          </Button>
          <Button variant="ghost" size="xs" onClick={() => setExpanded((v) => !v)} title={expanded ? '元の大きさに戻す' : '大きく開く'}>
            {expanded ? <Minimize2 className="size-3.5" aria-hidden /> : <Maximize2 className="size-3.5" aria-hidden />}
            {expanded ? 'もどす' : '展開'}
          </Button>
          <Button
            variant="ghost"
            size="xs"
            onClick={() => {
              setCleared(true)
              setExtra([])
            }}
            title="画面の行を消す（記録は残ります）"
          >
            <Eraser className="size-3.5" aria-hidden />
            消す
          </Button>

          <div className="ml-auto flex flex-wrap items-center gap-2">
            {sourceOptions.length > 1 && (
              <Select
                aria-label="表示するワークロード"
                value={source}
                onChange={(e) => setSource(e.target.value)}
                className="w-[152px] [&_select]:h-7 [&_select]:text-[12px]"
              >
                <option value="all">すべてのワークロード</option>
                {sourceOptions.map((option) => (
                  <option key={option.id} value={option.id}>
                    {option.label}
                  </option>
                ))}
              </Select>
            )}
            <div className="relative">
              <Search className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
              <input
                type="search"
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="語で絞り込む"
                aria-label="ログを語で絞り込む"
                className={cn(inputClass, 'h-7 w-[168px] pl-7 text-[12px]')}
              />
            </div>
          </div>
        </div>

        {/* 流れ */}
        <div
          ref={scrollRef}
          onScroll={handleScroll}
          role="log"
          aria-live={live ? 'polite' : 'off'}
          aria-label="ログの流れ"
          className={cn(
            'scroll-thin overflow-y-auto bg-surface font-mono text-[12px] leading-[1.75]',
            expanded || fill ? 'min-h-0 flex-1' : 'h-[320px]',
            !wrap && 'overflow-x-auto',
          )}
        >
          {visible.length === 0 ? (
            <p className="px-3.5 py-8 text-center font-sans text-[12.5px] text-muted-foreground">
              {cleared ? '画面を消しました。新しい行が届くと、ここにまた出ます。' : '条件に合う行はありません。'}
            </p>
          ) : (
            <div className="py-1.5">
              {visible.map((entry, index) => (
                <div
                  key={`${entry.time}-${entry.instance}-${index}`}
                  className={cn(
                    'group flex gap-3 px-3.5 hover:bg-inset/80',
                    wrap ? 'whitespace-pre-wrap break-words' : 'whitespace-pre',
                  )}
                >
                  <span className="shrink-0 text-faint tnum">{entry.time}</span>
                  <span className="w-[92px] shrink-0 truncate text-muted-foreground" title={entry.instance}>
                    {shortenSource(entry.instance)}
                  </span>
                  <span className={cn('min-w-0', entry.stream === 'stderr' ? 'text-danger' : 'text-foreground')}>{entry.message}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* 量の表示 */}
        <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-t border-line bg-inset/60 px-3 py-1.5 text-[11.5px] text-muted-foreground">
          <span className="inline-flex items-center gap-2">
            <span className="inline-flex items-center gap-1">
              <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
              自動で流れる: {live ? 'オン' : 'オフ'}
            </span>
            <Dot />
            <span>折り返し: {wrap ? 'あり' : 'なし'}</span>
          </span>
          <span className="tnum">
            {query.trim() ? `${rows.length.toLocaleString('ja-JP')} 行が条件に一致` : `${visible.length.toLocaleString('ja-JP')} 行`}
            <Dot />
            表示できる量 {maxRows.toLocaleString('ja-JP')} 行
          </span>
        </div>
      </div>
    </div>
  )
}
