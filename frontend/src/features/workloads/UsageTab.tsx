"use client"

// 使用量のタブ: CPU とメモリを、どれだけ使っているか

import { useState } from "react"
import { LineChart, type ChartPoint } from "@/components/LineChart"
import { PeriodSelect } from "@/components/PeriodSelect"
import { LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { Usage, UsagePoint } from "@/lib/types"
import type { TabProps } from "./tabs"

/** 読み直す間隔。基盤が測るのは 10 秒ごとなので、それより細かくは読まない */
const USAGE_POLL_MS = 10000
const MIB = 1024 * 1024

/** CPU(1000 分の 1 コア)を「0.25 コア」のような文にする。目盛りと値で同じ書き方にする */
function cpuText(millis: number): string {
  // ごくわずかに動いているものを「0」と書くと、止まっているように見える。
  if (millis > 0 && millis < 0.1) return "0.0001 コア未満"
  return Number((millis / 1000).toFixed(millis < 10 ? 4 : 3)) + " コア"
}

/** メモリ(MB)の文 */
function memoryText(megabytes: number): string {
  return (megabytes < 10 ? Number(megabytes.toFixed(1)) : Math.round(megabytes)) + " MB"
}

/** グラフの点にする */
function toPoints(points: UsagePoint[], read: (point: UsagePoint) => { value: number; max: number }, format: (value: number) => string): ChartPoint[] {
  return points.map((point) => {
    const { value, max } = read(point)
    return { at: new Date(point.time).getTime(), value, notes: ["いちばん多いとき " + format(max), point.instances + " 台の合計"] }
  })
}

/** 1 つの値のグラフと、今の値と、期間の中の最大 */
function UsageCard({ title, note, usage, points, max, format, limit, floor }: {
  title: string
  note: string
  usage: Usage
  points: ChartPoint[]
  max: number
  format: (value: number) => string
  limit?: { value: number; label: string }
  floor: number
}) {
  return (
    <section className="card">
      <div className="cardhead">
        <h2>{title}</h2>
      </div>
      <div className="cardbody">
        <div className="now">
          <span>
            今 <strong>{format(points[points.length - 1].value)}</strong>
          </span>
          <span className="sub">{"この期間の最大 " + format(max)}</span>
        </div>
        <LineChart label={title + "の使用量のグラフ。左右の矢印キーで値を読めます"} points={points} since={new Date(usage.since).getTime()} until={new Date(usage.until).getTime()} stepMs={usage.step_seconds * 1000} format={format} limit={limit} floor={floor} />
        <p className="sub">{note}</p>
      </div>
    </section>
  )
}

/** グラフと同じ値の表(グラフを見られない人と、正確な値を知りたい人のため) */
function UsageTable({ points }: { points: UsagePoint[] }) {
  return (
    <details className="card pad">
      <summary>数字の表で見る</summary>
      <div className="scrollx logwrap">
        <table>
          <thead>
            <tr>
              <th scope="col">時刻</th>
              <th scope="col">台数</th>
              <th scope="col">CPU</th>
              <th scope="col">CPU の最大</th>
              <th scope="col">メモリ</th>
              <th scope="col">メモリの最大</th>
            </tr>
          </thead>
          <tbody>
            {[...points].reverse().map((point) => (
              <tr key={point.time}>
                <td>{new Date(point.time).toLocaleString("ja-JP")}</td>
                <td>{point.instances}</td>
                <td>{cpuText(point.cpu_millis_avg)}</td>
                <td>{cpuText(point.cpu_millis_max)}</td>
                <td>{memoryText(point.memory_bytes_avg / MIB)}</td>
                <td>{memoryText(point.memory_bytes_max / MIB)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  )
}

/** 使用量のタブ */
export function UsageTab({ projectId, workload }: TabProps) {
  const [range, setRange] = useState("1h")
  const { data, error, isLoading, mutate } = useApi<Usage>("/projects/" + projectId + "/workloads/" + workload.id + "/usage?range=" + range, { refreshInterval: USAGE_POLL_MS, keepPreviousData: true })
  const points = data?.points ?? []
  const last = points[points.length - 1]
  const memoryLimit = data && last ? data.resources.memory_mib * last.instances : 0
  const times = last && last.instances > 1 ? "(1 台 " + data?.resources.memory_mib + " MB × " + last.instances + " 台)" : ""
  return (
    <>
      <PeriodSelect value={range} onChange={setRange} />
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && points.length === 0 && (
        <section className="card pad">
          <p className="sub">この期間の記録はありません。動き始めてから、1 分ほどで出ます。</p>
        </section>
      )}
      {data && last && (
        <div className={isLoading ? "stale" : undefined} style={{ display: "flex", flexDirection: "column", gap: 16 }}>
          <UsageCard
            title="CPU"
            note={"1 台に " + cpuText(data.resources.cpu_millis) + " を確保しています。空きがあれば、それより多く使うこともあります。"}
            usage={data}
            points={toPoints(points, (point) => ({ value: point.cpu_millis_avg, max: point.cpu_millis_max }), cpuText)}
            max={Math.max(...points.map((point) => point.cpu_millis_max))}
            format={cpuText}
            floor={10}
          />
          <UsageCard
            title="メモリ"
            note="上限を超えると、ワークロードは止められて、起動し直します。上限に近いときは、スペックのタブで増やしてください。"
            usage={data}
            points={toPoints(points, (point) => ({ value: point.memory_bytes_avg / MIB, max: point.memory_bytes_max / MIB }), memoryText)}
            max={Math.max(...points.map((point) => point.memory_bytes_max)) / MIB}
            format={memoryText}
            limit={{ value: memoryLimit, label: "上限 " + memoryLimit + " MB" + times }}
            floor={1}
          />
          <UsageTable points={points} />
        </div>
      )}
    </>
  )
}
