"use client"

// サービスのタブ(v2 と同じ): 内部の名前、ポートの表、公開 URL、データベースへの接続

import Link from "next/link"
import { useState } from "react"
import { CopyButton, ErrorLine } from "@/components/ui"
import { portOk } from "@/lib/format"
import { useApi } from "@/lib/hooks"
import type { Port, Route } from "@/lib/types"
import { DatabaseCard, type TabProps } from "@/features/workloads/tabs"
import { useApply } from "./apply"
import { ApplyBar, diffByKey, RemoveButton } from "./parts"

const PORT_NAME = /^[a-z]([a-z0-9-]{0,13}[a-z0-9])?$/

/** 表の 1 行(番号は、入力の途中も持てるように文字) */
interface Row {
  name: string
  port: string
  protocol: Port["protocol"]
}

/** サービスのタブ */
export function ServiceTab({ projectId, workload }: TabProps) {
  const apply = useApply(projectId, workload)
  const { data: routes } = useApi<{ items: Route[] }>("/projects/" + projectId + "/routes")
  const [draft, setDraft] = useState<Row[] | null>(null)
  const current: Row[] = workload.ports.map((port) => ({ name: port.name, port: String(port.port), protocol: port.protocol }))
  const rows = draft ?? current
  const byName = (list: Row[]) => new Map(list.map((row) => [row.name, row.port + "/" + row.protocol]))
  const diff = diffByKey(byName(current), byName(rows), "ポート")
  const bad = rows.some((row) => !PORT_NAME.test(row.name) || !portOk(row.port)) || new Set(rows.map((row) => row.name)).size !== rows.length
  const put = (index: number, patch: Partial<Row>) => setDraft(rows.map((row, at) => (at === index ? { ...row, ...patch } : row)))
  const paths = (routes?.items ?? []).flatMap((route) => route.paths.filter((path) => path.workload_id === workload.id).map((path) => ({ route, path })))
  const send = async () => {
    if (await apply({ ports: rows.map((row) => ({ name: row.name, port: Number(row.port), protocol: row.protocol })) }, diff)) setDraft(null)
  }
  return (
    <>
      <ApplyBar diff={diff} disabled={bad} onDiscard={() => setDraft(null)} onApply={send} />
      {workload.internal_address && (
        <section className="card pad">
          <dl className="kv">
            <div>
              <dt>DNS(プロジェクトの中からの呼び先)</dt>
              <dd>
                <code>{workload.internal_address}</code> <CopyButton text={workload.internal_address} />
              </dd>
            </div>
          </dl>
        </section>
      )}
      <section className="card pad">
        <div className="cardrow">
          <h2 className="grow">公開ポート</h2>
          <button className="btn" onClick={() => setDraft([...rows, { name: rows.length === 0 ? "http" : "port" + (rows.length + 1), port: "8080", protocol: rows.length === 0 ? "http" : "tcp" }])}>
            ＋ 追加
          </button>
        </div>
        {rows.length === 0 && <p className="sub">ポートを公開すると、プロジェクトの中で使える名前が払い出されます。</p>}
        {rows.map((row, index) => (
          <div className="kvrow ports" key={index}>
            <input className="mono" aria-label="ポートの名前" value={row.name} onChange={(event) => put(index, { name: event.target.value.trim() })} />
            <input className="mono" aria-label={row.name + " の番号"} inputMode="numeric" value={row.port} onChange={(event) => put(index, { port: event.target.value.trim() })} />
            <select aria-label={row.name + " の種類"} value={row.protocol} onChange={(event) => put(index, { protocol: event.target.value as Port["protocol"] })}>
              <option value="http">HTTP</option>
              <option value="tcp">TCP</option>
              <option value="udp">UDP</option>
            </select>
            <RemoveButton label={row.name + " を外す"} onClick={() => setDraft(rows.filter((_, at) => at !== index))} />
          </div>
        ))}
        {draft && bad && <ErrorLine>名前は英小文字で始めて 15 文字まで、番号は 1〜65535 で入れてください。</ErrorLine>}
      </section>
      <section className="card pad">
        <div className="cardrow">
          <h2 className="grow">公開 URL</h2>
          <Link className="btn" href={"/projects/" + projectId + "/routes"}>
            ルートを開く
          </Link>
        </div>
        {paths.length === 0 && <p className="sub">外には公開していません。</p>}
        {paths.map(({ route, path }) => (
          <a key={path.id} href={route.url.replace(/\/$/, "") + path.path} target="_blank" rel="noopener noreferrer" style={{ overflowWrap: "anywhere" }}>
            {route.url.replace(/\/$/, "") + (path.path === "/" ? "" : path.path)}
          </a>
        ))}
      </section>
      {!workload.database && <DatabaseCard projectId={projectId} workload={workload} />}
    </>
  )
}
