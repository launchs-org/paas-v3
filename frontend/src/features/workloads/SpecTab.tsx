"use client"

// スペックのタブ: このワークロードが使っている spec と、今の中身。直すのは spec の画面(共有しているため)

import Link from "next/link"
import { useState } from "react"
import { useDialogs } from "@/components/Dialog"
import { Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { useApi, useRefresh } from "@/lib/hooks"
import type { SpecTemplate } from "@/features/specs/api"
import type { TabProps } from "./tabs"

/** 名前の並び。無ければ「なし」 */
function listText(items: string[]): string {
  return items.length > 0 ? items.join("、") : "なし"
}

/** スペックのタブ */
export function SpecTab({ projectId, workload }: TabProps) {
  const base = "/projects/" + projectId
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const [busy, setBusy] = useState(false)
  const { data } = useApi<{ items: SpecTemplate[] }>(base + "/specs")
  const spec = data?.items.find((item) => item.workloads.some((used) => used.id === workload.id))
  const follow = spec?.workloads.find((used) => used.id === workload.id)?.follow
  const rows: [string, string][] = [
    ["イメージ", workload.image],
    ["ポート", listText(workload.ports.map((port) => port.port + "(" + port.protocol.toUpperCase() + ")"))],
    ["環境変数", listText(workload.env_names)],
    ["設定ファイル", listText(workload.file_paths)],
    ["ボリューム", listText(workload.mounts.map((mount) => mount.volume + " → " + mount.path))],
  ]
  const useLatest = async () => {
    if (!spec) return
    const ok = await dialogs.confirm({ title: "spec の今の版にしますか?", body: workload.name + " の中身が " + spec.name + " の v" + spec.version + " になり、起動し直します。大きさと台数は、そのままです。", label: "今の版にする" })
    if (!ok) return
    setBusy(true)
    try {
      await api.post(base + "/specs/" + spec.id + "/apply", { workload_id: workload.id })
      await refresh()
    } catch (caught) {
      await dialogs.alert("適用できませんでした", errorText(caught))
    }
    setBusy(false)
  }
  return (
    <section className="card">
      <div className="cardhead" style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
        <h2 style={{ flex: "1 1 200px" }}>{spec ? "spec: " + spec.name + "(v" + spec.version + ")" : "spec"}</h2>
        {spec && (
          <Link className="btn" href={base + "/specs?edit=" + spec.id}>
            spec を直す
          </Link>
        )}
      </div>
      <div className="cardbody">
        {!data && <Loading />}
        {data && !spec && <p className="notice">このワークロードには、spec がありません。</p>}
        {spec && follow === false && (
          <div className="notice">
            <p>古い版に戻したので、spec の新しい版には自動で入れ替わりません。</p>
            <button className="btn" disabled={busy} onClick={useLatest}>
              今の版にする
            </button>
          </div>
        )}
        <dl className="addr" style={{ margin: "0 -16px -16px" }}>
          {rows.map(([key, value]) => (
            <div key={key}>
              <dt style={{ width: 120 }}>{key}</dt>
              <dd style={{ flex: 1, overflowWrap: "anywhere" }}>{value}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  )
}
