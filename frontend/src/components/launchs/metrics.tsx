import { Cpu, MemoryStick } from 'lucide-react'
import { useId, useState } from 'react'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { Usage } from '@/api/types'
import { Segmented } from '@/components/launchs/controls'
import { Dot } from '@/components/launchs/ui'
import { clock, dateTime } from '@/lib/format'
import { cn, formatCpu } from '@/lib/utils'

type Period = '1h' | '6h' | '24h' | '7d'

const PERIODS: { value: Period; label: string }[] = [
  { value: '1h', label: '1 時間' },
  { value: '6h', label: '6 時間' },
  { value: '24h', label: '24 時間' },
  { value: '7d', label: '7 日' },
]

interface ChartPoint {
  time: string
  avg: number
  max: number
}

function Chart({
  title,
  icon,
  points,
  limit,
  formatValue,
  axisFormat,
}: {
  title: string
  icon: React.ReactNode
  points: ChartPoint[]
  limit: number
  formatValue: (value: number) => string
  axisFormat: (value: number) => string
}) {
  const [hover, setHover] = useState<number | null>(null)
  const gradientId = 'g' + useId().replace(/[^a-zA-Z0-9]/g, '')
  const WValue = 600
  const HValue = 150
  const count = points.length
  const peak = Math.max(...points.map((item) => item.max), limit)
  const yMax = peak * 1.08 || 1

  const posX = (index: number) => (count <= 1 ? 0 : (index / (count - 1)) * WValue)
  const posY = (value: number) => HValue - (value / yMax) * HValue

  const linePath = (key: 'avg' | 'max') =>
    points.map((item, index) => `${index === 0 ? 'M' : 'L'}${posX(index).toFixed(1)},${posY(item[key]).toFixed(1)}`).join(' ')
  const areaPath = `${linePath('avg')} L${WValue},${HValue} L0,${HValue} Z`

  const labelIndexes = count === 0 ? [] : [0, Math.round((count - 1) / 3), Math.round(((count - 1) * 2) / 3), count - 1]
  const latest = points[count - 1]
  const hovered = hover !== null ? points[hover] : null

  function handleMove(event: React.PointerEvent<HTMLDivElement>) {
    const rect = event.currentTarget.getBoundingClientRect()
    const ratio = Math.min(1, Math.max(0, (event.clientX - rect.left) / rect.width))
    setHover(Math.round(ratio * (count - 1)))
  }

  return (
    <div>
      <div className="mb-2 flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
        <div className="flex items-center gap-1.5 text-[0.84375rem] font-medium text-foreground">
          <span className="text-muted-foreground">{icon}</span>
          {title}
        </div>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[0.78125rem] text-muted-foreground">
          <span className="inline-flex items-center gap-1.5">
            <span className="inline-block h-[2px] w-3.5 rounded-full bg-accent" aria-hidden />
            平均
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="inline-block h-0 w-3.5 border-t border-dashed border-muted-foreground" aria-hidden />
            最大
          </span>
          <span className="inline-flex items-center gap-1.5">
            <span className="inline-block h-0 w-3.5 border-t border-dotted border-warning" aria-hidden />
            線 {formatValue(limit)}
          </span>
        </div>
      </div>

      <div className="flex gap-2">
        <div className="flex h-[9.375rem] w-11 shrink-0 flex-col justify-between py-0.5 text-right text-[0.71875rem] leading-none text-faint tnum">
          <span>{axisFormat(yMax)}</span>
          <span>{axisFormat(yMax / 2)}</span>
          <span>0</span>
        </div>

        <div className="min-w-0 flex-1">
          <div
            className="relative h-[9.375rem] touch-none select-none"
            onPointerMove={handleMove}
            onPointerLeave={() => setHover(null)}
          >
            <svg
              viewBox={`0 0 ${WValue} ${HValue}`}
              preserveAspectRatio="none"
              className="absolute inset-0 h-full w-full overflow-visible"
              role="img"
              aria-label={`${title}の推移。平均 ${latest ? formatValue(latest.avg) : '—'}、最大 ${latest ? formatValue(latest.max) : '—'}、上限 ${formatValue(limit)}`}
            >
              <defs>
                <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stopColor="var(--accent)" stopOpacity="0.18" />
                  <stop offset="100%" stopColor="var(--accent)" stopOpacity="0" />
                </linearGradient>
              </defs>
              {[0.25, 0.5, 0.75, 1].map((frac) => (
                <line
                  key={frac}
                  x1={0}
                  x2={WValue}
                  y1={HValue - frac * HValue}
                  y2={HValue - frac * HValue}
                  stroke="var(--line)"
                  strokeWidth={1}
                  vectorEffect="non-scaling-stroke"
                />
              ))}
              <line
                x1={0}
                x2={WValue}
                y1={posY(limit)}
                y2={posY(limit)}
                stroke="var(--warning)"
                strokeWidth={1.2}
                strokeDasharray="2 4"
                strokeLinecap="round"
                vectorEffect="non-scaling-stroke"
                opacity={0.8}
              />
              <path d={areaPath} fill={`url(#${gradientId})`} />
              <path
                d={linePath('max')}
                fill="none"
                stroke="var(--muted-foreground)"
                strokeWidth={1.2}
                strokeDasharray="4 3"
                vectorEffect="non-scaling-stroke"
                opacity={0.75}
              />
              <path
                d={linePath('avg')}
                fill="none"
                stroke="var(--accent)"
                strokeWidth={1.9}
                strokeLinejoin="round"
                strokeLinecap="round"
                vectorEffect="non-scaling-stroke"
              />
              {hover !== null && hovered && (
                <line
                  x1={posX(hover)}
                  x2={posX(hover)}
                  y1={0}
                  y2={HValue}
                  stroke="var(--muted-foreground)"
                  strokeWidth={1}
                  vectorEffect="non-scaling-stroke"
                  opacity={0.45}
                />
              )}
            </svg>

            {hover !== null && hovered && (
              <>
                <span
                  className="pointer-events-none absolute size-2 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-surface bg-accent shadow"
                  style={{ left: `${(posX(hover) / WValue) * 100}%`, top: `${(posY(hovered.avg) / HValue) * 100}%` }}
                  aria-hidden
                />
                <div
                  className="pointer-events-none absolute top-1 z-10 min-w-[7.75rem] -translate-x-1/2 rounded-lg border border-line bg-surface px-2.5 py-1.5 text-[0.78125rem] leading-snug shadow-float"
                  style={{ left: `${Math.min(88, Math.max(12, (posX(hover) / WValue) * 100))}%` }}
                >
                  <p className="text-[0.71875rem] text-muted-foreground tnum">{hovered.time}</p>
                  <p className="mt-0.5 flex items-center justify-between gap-3">
                    <span className="text-muted-foreground">平均</span>
                    <span className="font-medium tnum">{formatValue(hovered.avg)}</span>
                  </p>
                  <p className="flex items-center justify-between gap-3">
                    <span className="text-muted-foreground">最大</span>
                    <span className="tnum">{formatValue(hovered.max)}</span>
                  </p>
                </div>
              </>
            )}
          </div>

          <div className="mt-1.5 flex justify-between text-[0.71875rem] text-faint tnum">
            {labelIndexes.map((index, indexItem) => (
              <span key={`${index}-${indexItem}`}>{points[index]?.time}</span>
            ))}
          </div>
        </div>
      </div>
    </div>
  )
}

function ChartSkeleton() {
  return (
    <div className="space-y-4" aria-hidden>
      {[0, 1].map((row) => (
        <div key={row}>
          <div className="mb-2 flex items-center justify-between">
            <div className="ls-shimmer h-3.5 w-24 rounded" />
            <div className="ls-shimmer h-3 w-40 rounded" />
          </div>
          <div className="ls-shimmer h-[9.375rem] rounded-lg" />
        </div>
      ))}
    </div>
  )
}

export function MetricsPanel({
  projectId,
  workloadId,
  defaultPeriod = '1h',
  className,
}: {
  projectId: string
  workloadId: string
  defaultPeriod?: Period
  className?: string
}) {
  const [period, setPeriod] = useState<Period>(defaultPeriod)
  const { data, error } = useApi<Usage>(`/projects/${projectId}/workloads/${workloadId}/usage?range=${period}`, { refreshInterval: 10000, keepPreviousData: true })
  const loading = !data && !error
  const series = data && data.points.length > 0 ? data : null
  const timeLabel = (value: string) => (period === '7d' ? dateTime(value) : clock(value).slice(0, 5))
  const cpuPoints: ChartPoint[] = (series?.points ?? []).map((item) => ({ time: timeLabel(item.time), avg: item.cpu_millis_avg, max: item.cpu_millis_max }))
  const memPoints: ChartPoint[] = (series?.points ?? []).map((item) => ({ time: timeLabel(item.time), avg: item.memory_bytes_avg, max: item.memory_bytes_max }))
  // 値は、動いていた全台の合計。線は、いまの台数ぶんの量。
  const instances = Math.max(1, series?.points.at(-1)?.instances ?? 1)

  return (
    <div className={className}>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <Segmented ariaLabel="表示する時間の長さ" size="xs" value={period} onChange={setPeriod} options={PERIODS} />
        <span className="text-[0.78125rem] text-muted-foreground">動いている全台の合計です</span>
      </div>

      <div aria-busy={loading} aria-live="polite">
        {loading ? (
          <>
            <span className="sr-only">グラフを読み込んでいます...</span>
            <ChartSkeleton />
          </>
        ) : !series ? (
          <div className="rounded-xl border border-dashed border-line bg-inset px-4 py-9 text-center">
            <p className="text-[0.875rem] font-medium text-foreground">{error ? errorText(error) : 'この期間の数字はありません。'}</p>
            <p className="mt-1 text-[0.84375rem] text-muted-foreground">動き始めてから、1 分ほどで出ます。</p>
          </div>
        ) : (
          <div className="space-y-5">
            <Chart
              title="CPU"
              icon={<Cpu className="size-3.5" aria-hidden />}
              points={cpuPoints}
              limit={series.resources.cpu_millis * instances}
              formatValue={(value) => `${formatCpu(Math.round((value / 1000) * 100) / 100)} コア`}
              axisFormat={(value) => formatCpu(Math.round((value / 1000) * 100) / 100)}
            />
            <Chart
              title="メモリ"
              icon={<MemoryStick className="size-3.5" aria-hidden />}
              points={memPoints}
              limit={series.resources.memory_mib * 1024 * 1024 * instances}
              formatValue={(value) => `${Math.round(value / 1024 / 1024).toLocaleString('ja-JP')} MB`}
              axisFormat={(value) => `${Math.round(value / 1024 / 1024).toLocaleString('ja-JP')}`}
            />
          </div>
        )}
      </div>

      {!loading && series && (
        <p className="mt-3 flex flex-wrap items-center gap-x-2 gap-y-1 text-[0.78125rem] text-muted-foreground">
          <span>点線は、CPU は確保している量、メモリは上限です（台数ぶん）</span>
          <Dot />
          <span>グラフに重ねると、その時刻の値が出ます</span>
        </p>
      )}
    </div>
  )
}

/** 小さな数値の並び（カードの下などに置く要約） */
export function MetricSummary({ label, value, tone }: { label: string; value: string; tone?: 'accent' | 'warn' | 'muted' }) {
  return (
    <div className={cn('min-w-0')}>
      <p className="text-[0.75rem] text-muted-foreground">{label}</p>
      <p className={cn('mt-0.5 truncate text-[0.875rem] font-medium tnum', tone === 'warn' ? 'text-warning' : tone === 'muted' ? 'text-muted-foreground' : 'text-foreground')}>
        {value}
      </p>
    </div>
  )
}
