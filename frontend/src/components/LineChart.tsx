"use client"

// 時間に沿った 1 つの値の折れ線グラフ。線を指すか、矢印キーで、その時刻の値を読める。

import { useEffect, useRef, useState, type KeyboardEvent, type PointerEvent } from "react"

/** グラフの 1 つの点 */
export interface ChartPoint {
  /** 時刻(ミリ秒) */
  at: number
  value: number
  /** 指したときに出す補足の行 */
  notes: string[]
}

/** 描く所の余白と高さ(px) */
const HEIGHT = 200
const PAD = { top: 22, right: 12, bottom: 24, left: 76 }

/** 上限より少し大きい、切りのよい目盛りの間隔を選ぶ(1、2、5 の 10 倍ずつ) */
export function niceStep(max: number): number {
  const raw = max / 4
  const unit = Math.pow(10, Math.floor(Math.log10(raw)))
  return ([1, 2, 5, 10].find((times) => times * unit >= raw) ?? 10) * unit
}

/** 時刻の目盛りの文。1 日を超える範囲では、日付にする */
function timeLabel(at: number, long: boolean): string {
  return new Date(at).toLocaleString("ja-JP", long ? { month: "numeric", day: "numeric" } : { hour: "2-digit", minute: "2-digit" })
}

/** 点の間が空いている所で線を切る(止まっていた間を、つながって見せない) */
function segments(points: ChartPoint[], gap: number): ChartPoint[][] {
  const result: ChartPoint[][] = []
  points.forEach((point, index) => {
    if (index === 0 || point.at - points[index - 1].at > gap) result.push([])
    result[result.length - 1].push(point)
  })
  return result
}

/** 描く所の幅を測る(文字の大きさを、幅に合わせて伸び縮みさせないため) */
function useWidth() {
  const box = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  useEffect(() => {
    if (!box.current) return
    const observer = new ResizeObserver((entries) => setWidth(entries[0].contentRect.width))
    observer.observe(box.current)
    return () => observer.disconnect()
  }, [])
  return { box, width }
}

/** 折れ線グラフ。limit は、点線で引く目安(上限など) */
export function LineChart({ label, points, since, until, stepMs, format, limit, floor }: {
  label: string
  points: ChartPoint[]
  since: number
  until: number
  stepMs: number
  format: (value: number) => string
  limit?: { value: number; label: string }
  /** 縦の目盛りの、いちばん上の最小の値(ほとんど 0 のとき、ゆれを大きく見せない) */
  floor: number
}) {
  const { box, width } = useWidth()
  const [picked, setPicked] = useState<number | null>(null)
  const top = Math.max(floor, limit?.value ?? 0, ...points.map((point) => point.value))
  const step = niceStep(top)
  const ticks = Array.from({ length: Math.ceil(top / step - 1e-9) + 1 }, (_, index) => index * step)
  const highest = ticks[ticks.length - 1]
  const toX = (at: number) => PAD.left + ((at - since) / Math.max(1, until - since)) * (width - PAD.left - PAD.right)
  const toY = (value: number) => PAD.top + (1 - value / highest) * (HEIGHT - PAD.top - PAD.bottom)
  const base = toY(0)
  const line = (group: ChartPoint[]) => group.map((point, index) => (index ? "L" : "M") + toX(point.at).toFixed(1) + " " + toY(point.value).toFixed(1)).join("")
  const long = until - since > 24 * 3600 * 1000
  const times = [0, 1, 2, 3, 4].map((index) => since + ((until - since) * index) / 4).filter((_, index) => width > 480 || index % 2 === 0)
  const current = picked === null ? null : points[Math.min(picked, points.length - 1)]

  const pick = (event: PointerEvent) => {
    if (!box.current || points.length === 0) return
    const pointer = event.clientX - box.current.getBoundingClientRect().left
    let best = 0
    points.forEach((point, index) => {
      if (Math.abs(toX(point.at) - pointer) < Math.abs(toX(points[best].at) - pointer)) best = index
    })
    setPicked(best)
  }
  const move = (event: KeyboardEvent) => {
    const delta = event.key === "ArrowLeft" ? -1 : event.key === "ArrowRight" ? 1 : 0
    if (!delta || points.length === 0) return
    event.preventDefault()
    setPicked((before) => Math.min(points.length - 1, Math.max(0, (before ?? points.length) + delta)))
  }
  return (
    <div className="chart" ref={box} style={{ minHeight: HEIGHT }}>
      {width > 0 && (
        <svg height={HEIGHT} role="img" aria-label={label} tabIndex={0} onPointerMove={pick} onPointerDown={pick} onPointerLeave={() => setPicked(null)} onKeyDown={move} onBlur={() => setPicked(null)}>
          {ticks.map((tick) => (
            <g key={tick}>
              <line className="grid" x1={PAD.left} x2={width - PAD.right} y1={toY(tick)} y2={toY(tick)} />
              <text x={PAD.left - 8} y={toY(tick) + 4} textAnchor="end">
                {format(tick)}
              </text>
            </g>
          ))}
          {times.map((at, index) => (
            <text key={at} x={toX(at)} y={HEIGHT - 6} textAnchor={index === 0 ? "start" : index === times.length - 1 ? "end" : "middle"}>
              {timeLabel(at, long)}
            </text>
          ))}
          {limit && (
            <>
              <line className="limit" x1={PAD.left} x2={width - PAD.right} y1={toY(limit.value)} y2={toY(limit.value)} />
              <text x={width - PAD.right} y={toY(limit.value) - 6} textAnchor="end">
                {limit.label}
              </text>
            </>
          )}
          {segments(points, stepMs * 1.5).map((group) => (
            <g key={group[0].at}>
              {group.length > 1 ? (
                <>
                  <path className="wash" d={line(group) + "L" + toX(group[group.length - 1].at).toFixed(1) + " " + base + "L" + toX(group[0].at).toFixed(1) + " " + base + "Z"} />
                  <path className="series" d={line(group)} />
                </>
              ) : (
                <circle className="point" cx={toX(group[0].at)} cy={toY(group[0].value)} r={4} />
              )}
            </g>
          ))}
          {current && (
            <>
              <line className="hair" x1={toX(current.at)} x2={toX(current.at)} y1={PAD.top} y2={base} />
              <circle className="point" cx={toX(current.at)} cy={toY(current.value)} r={5} />
            </>
          )}
        </svg>
      )}
      {current && (
        <div className="tip" role="status" style={toX(current.at) > width / 2 ? { right: width - toX(current.at) + 10 } : { left: toX(current.at) + 10 }}>
          <strong>{format(current.value)}</strong>
          <div className="sub">{new Date(current.at).toLocaleString("ja-JP", { month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit", second: "2-digit" })}</div>
          {current.notes.map((note) => (
            <div className="sub" key={note}>
              {note}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
