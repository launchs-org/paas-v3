"use client"

// ワークロードの中の、概要以外のタブ(ボリューム、ネットワーク、ログ、履歴)

import Link from "next/link"
import { useEffect, useRef, useState } from "react"
import useSWR from "swr"
import { Terms, useDialogs } from "@/components/Dialog"
import { CopyButton, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { ago, clock, sizeText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { LogEntry, LogPage, Route, Service, Volume, Workload, WorkloadValues, WorkloadVersion } from "@/lib/types"
import { GrowDialog, MountDialog } from "@/features/volumes/dialogs"
import { ServiceDialog } from "@/features/services/ServiceList"

/** タブに渡す、プロジェクトとワークロード */
export interface TabProps {
  projectId: string
  workload: Workload
}

/** ボリュームのタブ: つないでいるボリューム */
export function VolumeTab({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data } = useApi<{ items: Volume[] }>("/projects/" + projectId + "/volumes")
  const { data: workloads } = useApi<{ items: Workload[] }>("/projects/" + projectId + "/workloads")
  const [grow, setGrow] = useState<Volume | null>(null)
  const [mounting, setMounting] = useState(false)
  const volumes = data?.items ?? []
  const mine = volumes.filter((volume) => volume.mounted_by.some((mounted) => mounted.workload_id === workload.id))
  return (
    <section className="card">
      <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
        <h2 style={{ flex: 1 }}>つないでいるボリューム</h2>
      </div>
      <div className="cardbody">
        <Terms items={[{ term: "volume" }, { term: "mount" }]} />
        {data && mine.length === 0 && <p className="sub">まだありません。起動し直すと、中に書いたファイルは消えます。</p>}
        {mine.map((volume) => {
          const mounted = volume.mounted_by.find((item) => item.workload_id === workload.id)
          return (
            <div className="vrow" key={volume.id}>
              <strong>{volume.name}</strong>
              <code style={{ flex: "1 1 160px", overflowWrap: "anywhere" }}>{mounted?.path}</code>
              <span>{volume.size_mb + " MB"}</span>
              <button className="btn" aria-label={volume.name + " の容量を増やす"} onClick={() => setGrow(volume)}>
                容量を増やす
              </button>
              <button
                className="btn"
                aria-label={volume.name + " を外す"}
                onClick={async () => {
                  const ok = await dialogs.confirm({
                    title: volume.name + " を外しますか?",
                    body: workload.name + " から " + mounted?.path + " が見えなくなり、起動し直します。ボリュームのデータは残ります。",
                    label: "外す",
                  })
                  if (!ok) return
                  try {
                    await api.del("/projects/" + projectId + "/workloads/" + workload.id + "/mounts/" + encodeURIComponent(volume.name))
                    await refresh()
                  } catch (caught) {
                    await dialogs.alert("外せませんでした", errorText(caught))
                  }
                }}
              >
                外す
              </button>
            </div>
          )
        })}
        <div>
          <button className="btn" onClick={() => setMounting(true)}>
            ＋ ボリュームをつなぐ
          </button>
        </div>
      </div>
      {grow && <GrowDialog projectId={projectId} volume={grow} onClose={() => setGrow(null)} />}
      {mounting && <MountDialog projectId={projectId} workload={workload} workloads={workloads?.items ?? []} volumes={volumes} onClose={() => setMounting(false)} />}
    </section>
  )
}

/** ネットワークのタブ: サービスとルート */
export function NetworkTab({ projectId, workload }: TabProps) {
  const { data: services } = useApi<{ items: Service[] }>("/projects/" + projectId + "/services")
  const { data: routes } = useApi<{ items: Route[] }>("/projects/" + projectId + "/routes")
  const [adding, setAdding] = useState(false)
  const mine = (services?.items ?? []).filter((service) => service.workload_id === workload.id)
  const myRoutes = (routes?.items ?? []).flatMap((route) =>
    route.paths.filter((path) => path.workload_id === workload.id).map((path) => ({ route, path })),
  )
  return (
    <>
      <section className="card">
        <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
          <h2 style={{ flex: 1 }}>サービス(プロジェクトの中での接続先)</h2>
        </div>
        <div className="cardbody">
          <Terms items={[{ term: "service" }, { term: "dns", label: "内部の名前とは" }]} />
          {services && mine.length === 0 && <p className="sub">サービスはありません。</p>}
          {mine.map((service) => (
            <div className="vrow" key={service.name}>
              <code style={{ flex: 1, overflowWrap: "anywhere" }}>{service.address}</code>
              <span className="sub">{service.protocol.toUpperCase()}</span>
              <CopyButton text={service.address} ariaLabel={service.address + " をコピー"} />
            </div>
          ))}
          <div>
            <button className="btn" onClick={() => setAdding(true)}>
              ＋ サービスを作る
            </button>
          </div>
        </div>
      </section>
      <section className="card">
        <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
          <h2 style={{ flex: 1 }}>ルート(外からの公開 URL)</h2>
        </div>
        <div className="cardbody">
          {routes && myRoutes.length === 0 && <p className="sub">外には公開していません。</p>}
          {myRoutes.map(({ route, path }) => {
            const url = route.url.replace(/\/$/, "") + (path.path === "/" ? "" : path.path)
            return (
              <div className="vrow" key={path.id}>
                <a href={url} target="_blank" rel="noopener noreferrer" style={{ flex: 1, overflowWrap: "anywhere" }}>
                  {url}
                </a>
              </div>
            )
          })}
          <div>
            <Link className="btn" href={"/projects/" + projectId + "/routes"}>
              ルートを開く
            </Link>
          </div>
        </div>
      </section>
      {!workload.database && <DatabaseCard projectId={projectId} workload={workload} />}
      {adding && <ServiceDialog projectId={projectId} workloads={[workload]} fixed={workload} services={services?.items ?? []} onClose={() => setAdding(false)} />}
    </>
  )
}

/** 「データベースにつなぐ」: 同じプロジェクトのデータベースの接続先(DATABASE_HOST と DATABASE_PORT)を、環境変数に足す(見本の canLink) */
function DatabaseCard({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data: workloads } = useApi<{ items: Workload[] }>("/projects/" + projectId + "/workloads")
  const { data: values } = useApi<WorkloadValues>("/projects/" + projectId + "/workloads/" + workload.id + "/values", { refreshInterval: 0 })
  const databases = (workloads?.items ?? []).filter((item) => item.database && item.id !== workload.id)
  const currentHost = values?.env.find((item) => item.name === "DATABASE_HOST")?.value
  return (
    <section className="card">
      <div className="cardhead">
        <h2>データベースにつなぐ</h2>
      </div>
      <div className="cardbody">
        {workloads && databases.length === 0 && (
          <>
            <p className="sub">このプロジェクトには、まだデータベースがありません。</p>
            <div>
              <Link className="btn" href={"/projects/" + projectId + "/add"}>
                データベースを追加する
              </Link>
            </div>
          </>
        )}
        {databases.map((database) => {
          const linked = currentHost === database.name
          const port = database.ports[0]?.port
          return (
            <div key={database.id} style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
              <strong style={{ flex: "1 1 160px" }}>{database.name}</strong>
              {linked ? (
                <span className="st-running">✓ つながっています</span>
              ) : (
                <button
                  className="btn"
                  aria-label={database.name + " につなぐ"}
                  disabled={!values || !port}
                  onClick={async () => {
                    const ok = await dialogs.confirm({
                      title: database.name + " につなぎますか?",
                      body: "接続先(DATABASE_HOST と DATABASE_PORT)を環境変数に足して、" + workload.name + " を起動し直します。",
                      label: "つなぐ",
                    })
                    if (!ok) return
                    const keep = workload.env_names.filter((name) => name !== "DATABASE_HOST" && name !== "DATABASE_PORT").map((name) => ({ name }))
                    try {
                      await api.patch("/projects/" + projectId + "/workloads/" + workload.id, {
                        env: [...keep, { name: "DATABASE_HOST", value: database.name }, { name: "DATABASE_PORT", value: String(port) }],
                      })
                      await refresh()
                    } catch (caught) {
                      await dialogs.alert("つなげませんでした", errorText(caught))
                    }
                  }}
                >
                  つなぐ
                </button>
              )}
            </div>
          )
        })}
      </div>
    </section>
  )
}

/** ログの 1 行を、エラーとして目立たせるか */
export function looksLikeError(message: string): boolean {
  return /error|fatal|panic|exception|failed|refused/i.test(message)
}

/** 直近のログを、ページをたどって読む(古い順で、最後の 500 行) */
export async function fetchRecentLogs(path: string): Promise<LogEntry[]> {
  const since = new Date(Date.now() - 24 * 3600 * 1000).toISOString()
  let cursor: string | null = null
  let all: LogEntry[] = []
  for (let page = 0; page < 8; page++) {
    const query = new URLSearchParams({ limit: "500", since })
    if (cursor) query.set("cursor", cursor)
    const result: LogPage = await api.get<LogPage>(path + (path.includes("?") ? "&" : "?") + query.toString())
    all = all.concat(result.items)
    cursor = result.next_cursor
    if (!cursor) break
  }
  return all.slice(-500)
}

/** ログの表示(検索と、流れの一時停止つき) */
export function LogView({ path, names }: { path: string; names?: Record<string, string> }) {
  const [query, setQuery] = useState("")
  const [paused, setPaused] = useState(false)
  const { data, error } = useSWR(path ? "/api/v1" + path + "#recent" : null, () => fetchRecentLogs(path), {
    refreshInterval: paused ? 0 : 4000,
    shouldRetryOnError: false,
  })
  const box = useRef<HTMLDivElement>(null)
  const lines = (data ?? []).filter((line) => !query || line.message.toLowerCase().includes(query.toLowerCase()))
  useEffect(() => {
    if (!paused && box.current) box.current.scrollTop = box.current.scrollHeight
  }, [lines.length, paused])
  return (
    <section className="card pad">
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "flex-end" }}>
        <label style={{ flex: "1 1 240px" }}>
          ログを検索
          <input type="search" value={query} onChange={(event) => setQuery(event.target.value)} />
        </label>
        <button className="btn" onClick={() => setPaused(!paused)}>
          {paused ? "流れを再開する" : "一時停止する"}
        </button>
      </div>
      {error && <p className="err">{errorText(error)}</p>}
      {!data && !error && <Loading />}
      {data && lines.length === 0 && <p className="notice">{query ? "当てはまる行はありません。" : "まだログはありません。"}</p>}
      {lines.length > 0 && (
        <div className="log logwrap" ref={box} tabIndex={0} aria-label="ログ">
          {lines.map((line, index) => {
            const bad = looksLikeError(line.message)
            return (
              <div className={"line" + (bad ? " log-err" : "")} key={line.time + index}>
                <span className="when">{clock(line.time)}</span>
                {names && line.workload_id && <span className="sub">{names[line.workload_id] ?? ""}</span>}
                <span style={{ flex: "1 1 280px", overflowWrap: "anywhere" }}>{line.message}</span>
                <strong>{bad ? "エラー" : ""}</strong>
              </div>
            )
          })}
        </div>
      )}
    </section>
  )
}

/** ログのタブ */
export function LogTab({ projectId, workload }: TabProps) {
  return <LogView path={"/projects/" + projectId + "/workloads/" + workload.id + "/logs"} />
}

/** 履歴のタブ: スペックの版と、戻す操作 */
export function HistoryTab({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data } = useApi<{ items: WorkloadVersion[] }>("/projects/" + projectId + "/workloads/" + workload.id + "/versions")
  return (
    <section className="card">
      <div className="cardhead">
        <h2>スペックの履歴</h2>
      </div>
      <div className="cardbody">
        {!data && <Loading />}
        <ul className="events">
          {(data?.items ?? []).map((version) => (
            <li key={version.version}>
              <strong style={{ minWidth: 32 }}>{"v" + version.version}</strong>
              <span className="when">{ago(version.created_at)}</span>
              <span style={{ flex: "1 1 240px", overflowWrap: "anywhere" }}>
                {version.changes.length === 0 ? (
                  <>
                    {version.version === 1 ? "最初の版" : "設定は変わっていません"}
                    <span className="sub">{"(" + version.image + "・" + sizeText(version.cpu, version.memory_mb) + ")"}</span>
                  </>
                ) : (
                  <ul style={{ listStyle: "none", margin: 0, padding: 0 }} aria-label={"v" + version.version + " の変更"}>
                    {version.changes.map((change, index) => (
                      <li key={index} style={{ padding: 0 }}>
                        {change.text}
                      </li>
                    ))}
                  </ul>
                )}
              </span>
              {version.current ? (
                <span className="st-running">✓ 今の版</span>
              ) : (
                <button
                  className="btn"
                  onClick={async () => {
                    const ok = await dialogs.confirm({
                      title: "v" + version.version + " に戻しますか?",
                      body: "スペックを v" + version.version + " の内容に戻して、起動し直します。ボリュームのデータはそのままです。",
                      label: "この版に戻す",
                    })
                    if (!ok) return
                    try {
                      await api.post("/projects/" + projectId + "/workloads/" + workload.id + "/rollback", { version: version.version })
                      await refresh()
                    } catch (caught) {
                      await dialogs.alert("戻せませんでした", errorText(caught))
                    }
                  }}
                >
                  この版に戻す
                </button>
              )}
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}
