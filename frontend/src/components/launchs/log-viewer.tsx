import { ArrowDownToLine, Download, Eraser, Maximize2, Minimize2, Radio, Search, WrapText } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { errorText } from '@/api/client'
import { fetchAll, useRecentLogs } from '@/api/logs'
import { downloadText } from '@/lib/download'
import { Button } from '@/components/ui/button'
import { Select, Toggle } from '@/components/launchs/controls'
import { Dot, inputClass } from '@/components/launchs/ui'
import { clock } from '@/lib/format'
import { cn } from '@/lib/utils'

/** Pod の名前から、間の長い文字を省いて「ワークロード名-末尾」にする(台数が増えても見分けられるように) */
function shortenSource(name: string) {
  return name.replace(/-[a-z0-9]{6,10}(-[a-z0-9]{5})$/, '$1')
}

const INSTANCE_COLORS = ['text-accent', 'text-success', 'text-warning', 'text-kwork', 'text-ksvc', 'text-kroute']

export function LogViewer({
  path,
  sources,
  maxRows = 500,
  className,
  initialLive = true,
  fill = false,
  pods = [],
}: {
  /** ログを読む API のパス */
  path: string
  sources?: { id: string; label: string }[]
  maxRows?: number
  className?: string
  initialLive?: boolean
  fill?: boolean
  /** 分かっている Pod(動いているものと、終わったもの)。ログの行にだけある Pod は、自動で足す */
  pods?: { id: string; ended: boolean }[]
}) {
  const [source, setSource] = useState('all')
  const [query, setQuery] = useState('')
  const [instance, setInstance] = useState('all')
  const [live, setLive] = useState(initialLive)
  const [wrap, setWrap] = useState(true)
  const [clearedAt, setClearedAt] = useState('')
  const [expanded, setExpanded] = useState(false)
  const [atBottom, setAtBottom] = useState(true)
  const scrollRef = useRef<HTMLDivElement>(null)
  const [exporting, setExporting] = useState(false)
  const [exportFailure, setExportFailure] = useState('')

  /** 選んだ Pod のログを読む API のパス */
  function pathOf(pod: string) {
    return pod === 'all' ? path : `${path}?instance=${encodeURIComponent(pod)}`
  }

  /** 保存されている直近 7 日のログを、テキストで保存する(選んでいるワークロードと Pod だけ) */
  async function exportLogs() {
    setExporting(true)
    setExportFailure('')
    try {
      const all = await fetchAll(pathOf(instance))
      const lines = all
        .filter((entry) => source === 'all' || entry.workload_id === source)
        .map((entry) => `${entry.time} ${entry.instance} ${entry.stream} ${entry.message}`)
      downloadText('logs.txt', lines.join('\n') + '\n', 'text/plain;charset=utf-8')
    } catch (caught) {
      setExportFailure(errorText(caught))
    } finally {
      setExporting(false)
    }
  }
  // Pod の一覧は、絞らない読み出しから作る。選んだ Pod の行はサーバーで絞って読む
  // (画面で絞ると、よく書く Pod に押し出されて、静かな Pod や終わった Pod の行が出ないため)。
  const every = useRecentLogs(path, live)
  const picked = useRecentLogs(instance === 'all' ? null : pathOf(instance), live)
  const { data, error } = instance === 'all' ? every : picked
  const entries = data ?? []
  const cleared = clearedAt !== ''

  const sourceOptions = sources ?? []
  // 分かっている Pod と、届いた行にある Pod。終わった Pod は後ろに並べる。
  const ended = new Set(pods.filter((pod) => pod.ended).map((pod) => pod.id))
  for (const pod of pods) if (!pod.ended) ended.delete(pod.id)
  const instances = Array.from(new Set([...pods.map((pod) => pod.id), ...(every.data ?? []).map((entry) => entry.instance)])).sort(
    (first, second) => Number(ended.has(first)) - Number(ended.has(second)) || first.localeCompare(second),
  )
  const colorOf = (name: string) => INSTANCE_COLORS[instances.indexOf(name) % INSTANCE_COLORS.length]
  const word = query.trim().toLowerCase()
  const rows = entries.filter(
    (entry) =>
      (source === 'all' || entry.workload_id === source) &&
      (!clearedAt || entry.time > clearedAt) &&
      (!word || entry.message.toLowerCase().includes(word) || entry.instance.toLowerCase().includes(word)),
  )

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
          <label className="flex cursor-pointer items-center gap-1.5 text-[13px] text-muted-foreground">
            <Toggle checked={live} onChange={setLive} label="自動で流れる" />
            <span className="inline-flex items-center gap-1">
              <Radio className={cn('size-3.5', live ? 'text-success' : 'text-faint')} aria-hidden />
              自動で流れる
            </span>
          </label>
          <Button
            variant={wrap ? 'soft' : 'ghost'}
            size="xs"
            onClick={() => setWrap((value) => !value)}
            aria-pressed={wrap}
            title={wrap ? '折り返さないようにする' : '右端で折り返す'}
          >
            <WrapText className="size-3.5" aria-hidden />
            折り返し
          </Button>
          <Button variant="ghost" size="xs" onClick={() => setExpanded((value) => !value)} title={expanded ? '元の大きさに戻す' : '大きく開く'}>
            {expanded ? <Minimize2 className="size-3.5" aria-hidden /> : <Maximize2 className="size-3.5" aria-hidden />}
            {expanded ? 'もどす' : '展開'}
          </Button>
          <Button
            variant="ghost"
            size="xs"
            onClick={() => setClearedAt(entries.at(-1)?.time ?? new Date().toISOString())}
            title="画面の行を消す（記録は残ります）"
          >
            <Eraser className="size-3.5" aria-hidden />
            消す
          </Button>

          <Button variant="ghost" size="xs" disabled={exporting} onClick={() => void exportLogs()} title="直近 7 日のログを、テキストで保存する">
            <Download className="size-3.5" aria-hidden />
            {exporting ? '書き出し中...' : '書き出す'}
          </Button>
          {exportFailure && (
            <span role="alert" className="text-[12.5px] text-danger">
              {exportFailure}
            </span>
          )}

          <div className="ml-auto flex flex-wrap items-center gap-2">
            {sourceOptions.length > 1 && (
              <Select
                aria-label="表示するワークロード"
                value={source}
                onChange={(event) => setSource(event.target.value)}
                className="w-[152px] [&_select]:h-7 [&_select]:text-[13px]"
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
                onChange={(event) => setQuery(event.target.value)}
                placeholder="語で絞り込む"
                aria-label="ログを語で絞り込む"
                className={cn(inputClass, 'h-7 w-[168px] pl-7 text-[13px]')}
              />
            </div>
          </div>
        </div>

        {/* Pod の選択 */}
        {instances.length > 0 && (
          <div role="group" aria-label="表示する Pod" className="no-scrollbar flex shrink-0 items-center gap-1.5 overflow-x-auto border-b border-line px-2.5 py-1.5">
            {['all', ...instances].map((name) => (
              <button
                key={name}
                type="button"
                aria-pressed={instance === name}
                title={name === 'all' ? undefined : name}
                onClick={() => setInstance(name)}
                className={cn(
                  'inline-flex h-7 shrink-0 items-center gap-1.5 rounded-full border px-2.5 text-[12.5px] whitespace-nowrap transition-colors',
                  instance === name ? 'border-accent bg-accent-soft font-medium text-accent' : 'border-line text-muted-foreground hover:bg-subtle hover:text-foreground',
                )}
              >
                {name === 'all' ? (
                  'すべての Pod'
                ) : (
                  <>
                    <span className={cn('size-2 rounded-full', ended.has(name) ? 'bg-faint' : 'bg-success')} aria-hidden />
                    <span className="font-mono">{shortenSource(name)}</span>
                    {ended.has(name) && <span className="text-faint">終了</span>}
                  </>
                )}
              </button>
            ))}
          </div>
        )}

        {/* 流れ */}
        <div
          ref={scrollRef}
          onScroll={handleScroll}
          role="log"
          aria-live={live ? 'polite' : 'off'}
          aria-label="ログの流れ"
          className={cn(
            'scroll-thin overflow-y-auto bg-surface font-mono text-[13px] leading-[1.75]',
            expanded || fill ? 'min-h-0 flex-1' : 'h-[min(64vh,760px)] min-h-[380px]',
            !wrap && 'overflow-x-auto',
          )}
        >
          {visible.length === 0 ? (
            <p className="px-3.5 py-8 text-center font-sans text-[13.5px] text-muted-foreground">
              {error && !data
                ? errorText(error)
                : !data
                  ? '読み込んでいます...'
                  : cleared
                    ? '画面を消しました。新しい行が届くと、ここにまた出ます。'
                    : entries.length === 0
                      ? 'まだログはありません。'
                      : '条件に合う行はありません。'}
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
                  <span className="shrink-0 text-faint tnum">{clock(entry.time)}</span>
                  <button
                    type="button"
                    onClick={() => setInstance((current) => (current === entry.instance ? 'all' : entry.instance))}
                    className={cn('w-[150px] shrink-0 self-start truncate text-left hover:underline', colorOf(entry.instance))}
                    title={`${entry.instance}(押すと、この Pod だけにする)`}
                  >
                    {shortenSource(entry.instance)}
                  </button>
                  <span className={cn('min-w-0', entry.stream === 'stderr' ? 'text-danger' : 'text-foreground')}>{entry.message}</span>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* 量の表示 */}
        <div className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-t border-line bg-inset/60 px-3 py-1.5 text-[12.5px] text-muted-foreground">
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
