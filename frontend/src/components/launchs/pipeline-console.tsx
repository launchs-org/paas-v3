import { ArrowDownToLine, Download, Maximize2, Minimize2, Search, WrapText } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { api, errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { PipelineRun, PipelineRunStep, PipelineStepLogs, PipelineStepState } from '@/api/pipelines'
import { Toggle } from '@/components/launchs/controls'
import { PipelineStateMark } from '@/components/launchs/pipeline-state'
import { inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { downloadText } from '@/lib/download'
import { clock } from '@/lib/format'
import { cn } from '@/lib/utils'

/** ログを読み直す間隔と、step が終わった後も読み直す時間(ログは少し遅れて届く)。ミリ秒 */
const LOG_POLL_MS = 500
const LOG_TRAILING_MS = 30_000

/** 上の線の色 */
const BAR: Record<PipelineStepState, string> = {
  pending: 'bg-line',
  running: 'bg-accent animate-pulse',
  succeeded: 'bg-success',
  failed: 'bg-danger',
  skipped: 'bg-line',
  cancelled: 'bg-faint',
}

/** かかった時間。動いている間は、今までの時間 */
function elapsed(step: PipelineRunStep): string {
  if (!step.started_at) return ''
  const end = step.finished_at ? new Date(step.finished_at).getTime() : Date.now()
  const total = Math.max(0, Math.round((end - new Date(step.started_at).getTime()) / 1000))
  if (total < 60) return `${total} 秒`
  const minutes = Math.floor(total / 60)
  return minutes < 60 ? `${minutes} 分 ${total % 60} 秒` : `${Math.floor(minutes / 60)} 時間 ${minutes % 60} 分`
}

/** 動いていない step と、まだ始まっていない step はログが無い */
function hasLog(step: PipelineRunStep) {
  return step.state !== 'pending' && step.state !== 'skipped'
}

/** step 1 つの区切りの線と、その下のログ */
function StepSection({ path, step, index, word, wrap }: { path: string; step: PipelineRunStep; index: number; word: string; wrap: boolean }) {
  const { data, error } = useApi<PipelineStepLogs>(hasLog(step) ? path : null, {
    refreshInterval: () =>
      step.state === 'running' || (step.finished_at && Date.now() - new Date(step.finished_at).getTime() < LOG_TRAILING_MS) ? LOG_POLL_MS : 0,
    // 既定の 2 秒のままだと、短い間隔の読み直しが捨てられる。
    dedupingInterval: LOG_POLL_MS / 2,
  })
  const items = data?.items ?? []
  const lines = word ? items.filter((line) => line.message.toLowerCase().includes(word)) : items
  let empty = ''
  if (step.state === 'skipped') empty = '実行しませんでした。'
  else if (step.state === 'pending') empty = '順番を待っています。'
  else if (!data) empty = error ? errorText(error) : '読み込んでいます...'
  else if (items.length === 0) empty = step.state === 'running' ? 'まだ出力がありません。' : '記録された行はありません(ログは保存期間を過ぎると消えます)。'
  else if (lines.length === 0) empty = '条件に合う行はありません。'

  return (
    <section id={`step-${index}`} aria-label={`${step.name} のログ`} className="border-t-2 border-line first:border-t-0">
      {/* 長いログを読んでいる間も、どの step かが分かるように、区切りは上に残す */}
      <header className="sticky top-0 z-10 flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-line bg-inset px-3.5 py-1.5 font-sans">
        <span className="text-[12.5px] text-faint tnum">{index + 1}</span>
        <span className="font-mono text-[13.5px] font-semibold">{step.name}</span>
        <span className="min-w-0 flex-1 truncate font-mono text-[12px] text-muted-foreground" title={step.command}>
          {step.spec_name}・{step.command}
        </span>
        <PipelineStateMark state={step.state} />
        <span className="w-[88px] text-right text-[12.5px] text-muted-foreground tnum">{elapsed(step)}</span>
      </header>
      <div className="py-1.5">
        {data?.truncated && <p className="px-3.5 text-muted-foreground">長いので、最後の部分だけを出しています。</p>}
        {empty && <p className="px-3.5 font-sans text-[13px] text-muted-foreground">{empty}</p>}
        {lines.map((line, row) => (
          <div key={row} className={cn('flex gap-3 px-3.5 hover:bg-inset/80', wrap ? 'break-words whitespace-pre-wrap' : 'whitespace-pre')}>
            <span className="shrink-0 text-faint tnum">{clock(line.time)}</span>
            <span className={cn('min-w-0', line.stream === 'stderr' ? 'text-danger' : 'text-foreground')}>{line.message}</span>
          </div>
        ))}
        {(step.reason || typeof step.exit_code === 'number' || step.output) && (
          <div className="px-3.5 pt-1 text-[12.5px] text-muted-foreground">
            {typeof step.exit_code === 'number' && <p className="tnum">終了コード {step.exit_code}</p>}
            {step.reason && <p className={step.state === 'failed' ? 'text-danger' : undefined}>{step.reason}</p>}
            {step.output && <p className="break-all whitespace-pre-wrap">出力: {step.output}</p>}
          </div>
        )}
      </div>
    </section>
  )
}

/** 実行 1 回の進み具合の線と、全部の step のログを順に流すコンソール */
export function PipelineConsole({ run, path }: { run: PipelineRun; path: string }) {
  const [query, setQuery] = useState('')
  const [wrap, setWrap] = useState(true)
  const [expanded, setExpanded] = useState(false)
  const [following, setFollowing] = useState(true)
  const [exporting, setExporting] = useState(false)
  const [failure, setFailure] = useState('')
  const box = useRef<HTMLDivElement>(null)
  const content = useRef<HTMLDivElement>(null)

  // 行は step ごとに別々に届くので、中身の高さが変わるたびに、いちばん下へ送る。
  useEffect(() => {
    if (!following || !content.current) return
    const observer = new ResizeObserver(() => {
      if (box.current) box.current.scrollTop = box.current.scrollHeight
    })
    observer.observe(content.current)
    return () => observer.disconnect()
  }, [following])

  /** 押した step の区切りまで動かす(自動で下へ送るのは止める) */
  function jumpTo(index: number) {
    const target = box.current?.querySelector<HTMLElement>(`#step-${index}`)
    if (!box.current || !target) return
    setFollowing(false)
    box.current.scrollTop += target.getBoundingClientRect().top - box.current.getBoundingClientRect().top
  }

  /** 全部の step のログを、1 つのテキストで保存する */
  async function exportLogs() {
    setExporting(true)
    setFailure('')
    try {
      const parts: string[] = []
      for (const [index, step] of run.steps.entries()) {
        parts.push(`===== ${index + 1} ${step.name} =====`)
        if (!hasLog(step)) continue
        const logs = await api.get<PipelineStepLogs>(`${path}/steps/${index}/logs`)
        parts.push(...logs.items.map((line) => `${line.time} ${line.stream} ${line.message}`))
      }
      downloadText(`${run.pipeline_name}-${run.number}.txt`, parts.join('\n') + '\n', 'text/plain;charset=utf-8')
    } catch (caught) {
      setFailure(errorText(caught))
    } finally {
      setExporting(false)
    }
  }

  return (
    <div className="flex flex-col">
      {expanded && <button type="button" aria-label="展開を閉じる" className="fixed inset-0 z-[60] bg-black/40" onClick={() => setExpanded(false)} />}
      <div
        className={cn(
          'flex min-h-0 flex-col overflow-hidden rounded-card border border-line bg-surface shadow-card',
          expanded && 'fixed inset-2 z-[65] shadow-float sm:inset-6',
        )}
      >
        {/* 進み具合: step ごとの線 */}
        <ol aria-label="進み具合" className="flex gap-1.5 overflow-x-auto border-b border-line px-3 pt-3 pb-2">
          {run.steps.map((step, index) => (
            <li key={step.name} className="min-w-[120px] flex-1">
              <button type="button" onClick={() => jumpTo(index)} className="block w-full rounded text-left hover:bg-subtle" title={`${step.name} のログへ移る`}>
                <span className={cn('block h-1.5 rounded-full', BAR[step.state])} aria-hidden />
                <span className="mt-1.5 flex items-center justify-between gap-2">
                  <span className="truncate font-mono text-[12.5px] font-semibold">{step.name}</span>
                  <PipelineStateMark state={step.state} className="text-[12px]" />
                </span>
                <span className="block h-[18px] text-[12px] text-muted-foreground tnum">{elapsed(step)}</span>
              </button>
            </li>
          ))}
        </ol>

        {/* 操作の列 */}
        <div className="flex flex-wrap items-center gap-2 border-b border-line bg-inset/60 px-2.5 py-2">
          <Button variant={following ? 'ghost' : 'outline'} size="xs" onClick={() => setFollowing(true)} title="いちばん新しい行に戻る">
            <ArrowDownToLine className="size-3.5" aria-hidden />
            いまに追える
          </Button>
          <label className="flex cursor-pointer items-center gap-1.5 text-[13px] text-muted-foreground">
            <Toggle checked={following} onChange={setFollowing} label="自動スクロール" />
            自動スクロール
          </label>
          <Button variant={wrap ? 'soft' : 'ghost'} size="xs" onClick={() => setWrap((value) => !value)} aria-pressed={wrap}>
            <WrapText className="size-3.5" aria-hidden />
            折り返し
          </Button>
          <Button variant="ghost" size="xs" onClick={() => setExpanded((value) => !value)}>
            {expanded ? <Minimize2 className="size-3.5" aria-hidden /> : <Maximize2 className="size-3.5" aria-hidden />}
            {expanded ? 'もどす' : '展開'}
          </Button>
          <Button variant="ghost" size="xs" disabled={exporting} onClick={() => void exportLogs()}>
            <Download className="size-3.5" aria-hidden />
            {exporting ? '書き出し中...' : '書き出す'}
          </Button>
          {failure && (
            <span role="alert" className="text-[12.5px] text-danger">
              {failure}
            </span>
          )}
          <div className="relative ml-auto">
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

        <div
          ref={box}
          role="log"
          tabIndex={0}
          aria-label="ログの流れ"
          onScroll={(event) => {
            const element = event.currentTarget
            setFollowing(element.scrollHeight - element.scrollTop - element.clientHeight < 28)
          }}
          className={cn(
            'scroll-thin overflow-auto bg-surface font-mono text-[13px] leading-[1.75]',
            expanded ? 'min-h-0 flex-1' : 'h-[min(64vh,760px)] min-h-[380px]',
          )}
        >
          <div ref={content}>
            {run.steps.map((step, index) => (
              <StepSection key={`${run.id}-${step.name}`} path={`${path}/steps/${index}/logs`} step={step} index={index} word={query.trim().toLowerCase()} wrap={wrap} />
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}
