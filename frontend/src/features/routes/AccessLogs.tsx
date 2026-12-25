"use client"

// 公開 URL に届いた呼びかけの記録(アクセスログ)

import { useDeferredValue, useState } from "react"
import { PeriodSelect } from "@/components/PeriodSelect"
import { LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { AccessLogs, Route } from "@/lib/types"

/** 1 回に見せる数と、「もっと見る」で広げられる上限(API の上限と同じ) */
const FIRST = 100
const MOST = 1000

/** 応答の番号の意味。色だけに頼らず、言葉でも伝える */
function statusText(status: number): { text: string; className: string } {
  if (status >= 500) return { text: "アプリのエラー", className: "err" }
  if (status === 404) return { text: "見つからない", className: "st-degraded" }
  if (status >= 400) return { text: "呼びかけの間違い", className: "st-degraded" }
  if (status >= 300) return { text: "別の場所へ", className: "sub" }
  return { text: "成功", className: "sub" }
}

/** かかった時間の文 */
function durationText(milliseconds: number): string {
  if (milliseconds >= 1000) return (milliseconds / 1000).toFixed(1) + " 秒"
  return (milliseconds < 10 ? milliseconds.toFixed(1) : Math.round(milliseconds)) + " ミリ秒"
}

/** 記録の表 */
function AccessTable({ route, logs }: { route: Route; logs: AccessLogs }) {
  const names = new Map(route.paths.map((path) => [path.workload_id, path.workload_name]))
  return (
    <div className="scrollx logwrap">
      <table>
        <thead>
          <tr>
            <th scope="col">時刻</th>
            <th scope="col">結果</th>
            <th scope="col">呼びかけ</th>
            <th scope="col">かかった時間</th>
            <th scope="col">届け先</th>
            <th scope="col">相手の IP</th>
          </tr>
        </thead>
        <tbody>
          {logs.items.map((entry, index) => {
            const result = statusText(entry.status)
            return (
              <tr key={entry.time + index}>
                <td>{new Date(entry.time).toLocaleString("ja-JP", { month: "numeric", day: "numeric", hour: "2-digit", minute: "2-digit", second: "2-digit" })}</td>
                <td>
                  <strong>{entry.status}</strong> <span className={result.className}>{result.text}</span>
                </td>
                <td className="path">
                  <code>{entry.method + " " + entry.path}</code>
                </td>
                <td>{durationText(entry.duration_ms)}</td>
                <td>{names.get(entry.workload_id) ?? "今は無いワークロード"}</td>
                <td>{entry.client_ip ?? ""}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

/** アクセスログのタブ */
export function AccessLogTab({ projectId, route }: { projectId: string; route: Route }) {
  const [range, setRange] = useState("1h")
  const [status, setStatus] = useState("")
  const [path, setPath] = useState("")
  const [limit, setLimit] = useState(FIRST)
  const typed = useDeferredValue(path.trim())
  const query = new URLSearchParams({ range, limit: String(limit) })
  if (status) query.set("status", status)
  if (typed) query.set("path", typed)
  // たくさん出しているときは、読んでいる所が動かないように、読み直さない。
  const { data, error, isLoading, mutate } = useApi<AccessLogs>("/projects/" + projectId + "/routes/" + route.name + "/access-logs?" + query, { refreshInterval: limit === FIRST ? 5000 : 0, keepPreviousData: true })
  return (
    <div className="cardbody">
      <PeriodSelect value={range} onChange={setRange} />
      <div className="filters">
        <label>
          結果
          <select value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="">すべて</option>
            <option value="2xx">成功(200 番台)</option>
            <option value="3xx">別の場所へ(300 番台)</option>
            <option value="4xx">呼びかけの間違い(400 番台)</option>
            <option value="5xx">アプリのエラー(500 番台)</option>
          </select>
        </label>
        <label style={{ flex: "1 1 200px" }}>
          パスの始まり
          <input type="search" value={path} onChange={(event) => setPath(event.target.value)} placeholder="/api" />
        </label>
      </div>
      {error && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && !error && data.items.length === 0 && <p className="notice">{status || typed ? "当てはまる呼びかけはありません。" : "この期間に届いた呼びかけはありません。URL を開くと、数秒でここに出ます。"}</p>}
      {data && !error && data.items.length > 0 && (
        <div className={isLoading ? "stale" : undefined}>
          <AccessTable route={route} logs={data} />
        </div>
      )}
      {data?.has_more && !error && (limit < MOST ? (
        <div>
          <button className="btn" onClick={() => setLimit(MOST)}>
            もっと見る
          </button>
        </div>
      ) : (
        <p className="sub">{"新しい方から " + MOST + " 件までです。期間や条件を狭めると、古いものも見られます。"}</p>
      ))}
      <p className="sub">URL の ? から後ろは、秘密の値が入ることがあるので、残していません。</p>
    </div>
  )
}
