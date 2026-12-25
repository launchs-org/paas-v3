"use client"

// マウントのタブ(v2 と同じ): ボリュームと場所の表を直して、反映する

import { useState } from "react"
import { useDialogs } from "@/components/Dialog"
import { ErrorLine } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { pathOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Volume } from "@/lib/types"
import type { TabProps } from "@/features/workloads/tabs"
import { ApplyBar, diffByKey, RemoveButton } from "./parts"

/** マウントの 1 行 */
interface Row {
  volume: string
  path: string
}

/** マウントのタブ */
export function MountsTab({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data } = useApi<{ items: Volume[] }>("/projects/" + projectId + "/volumes")
  const [draft, setDraft] = useState<Row[] | null>(null)
  const [busy, setBusy] = useState(false)
  const current: Row[] = workload.mounts.map((mount) => ({ volume: mount.volume, path: mount.path }))
  const rows = draft ?? current
  const byName = (list: Row[]) => new Map(list.map((row) => [row.volume, row.path]))
  const diff = diffByKey(byName(current), byName(rows), "ボリューム")
  const bad = rows.some((row) => !row.volume || !pathOk(row.path)) || new Set(rows.map((row) => row.volume)).size !== rows.length || new Set(rows.map((row) => row.path)).size !== rows.length
  const put = (index: number, patch: Partial<Row>) => setDraft(rows.map((row, at) => (at === index ? { ...row, ...patch } : row)))

  const send = async () => {
    const ok = await dialogs.confirm({ title: "反映しますか?", body: diff.join(" / ") + "。起動し直します。ボリュームのデータは残ります。", label: "反映する" })
    if (!ok) return
    setBusy(true)
    const mounts = "/projects/" + projectId + "/workloads/" + workload.id + "/mounts/"
    try {
      // 外すものと、場所を変えるものを先に外してから、つなぐ。
      for (const old of current) {
        if (byName(rows).get(old.volume) !== old.path) await api.del(mounts + encodeURIComponent(old.volume))
      }
      for (const row of rows) {
        if (byName(current).get(row.volume) !== row.path) await api.put(mounts + encodeURIComponent(row.volume), { path: row.path })
      }
      setDraft(null)
    } catch (caught) {
      await dialogs.alert("反映できませんでした", errorText(caught))
    }
    await refresh()
    setBusy(false)
  }
  return (
    <>
      <ApplyBar diff={diff} busy={busy} disabled={bad} onDiscard={() => setDraft(null)} onApply={send} />
      <section className="card pad">
        <div className="cardrow">
          <h2 className="grow">ボリュームマウント</h2>
          <button className="btn" onClick={() => setDraft([...rows, { volume: "", path: "" }])}>
            ＋ 追加
          </button>
        </div>
        {rows.length === 0 && <p className="sub">マウントはありません。</p>}
        {rows.map((row, index) => (
          <div className="kvrow" key={index}>
            <select aria-label="ボリューム" value={row.volume} onChange={(event) => put(index, { volume: event.target.value })}>
              <option value="">ボリュームを選ぶ</option>
              {(data?.items ?? []).map((volume) => (
                <option key={volume.id} value={volume.name}>
                  {volume.name}
                </option>
              ))}
            </select>
            <input className="mono" aria-label="マウントするパス" placeholder="/app/data" value={row.path} onChange={(event) => put(index, { path: event.target.value.trim() })} />
            <RemoveButton label="このマウントを外す" onClick={() => setDraft(rows.filter((_, at) => at !== index))} />
          </div>
        ))}
        {draft && bad && <ErrorLine>ボリュームを選び、/ で始まる場所を、重ならないように入れてください。</ErrorLine>}
        <p className="sub">ワークロードを削除しても、ボリュームは残ります。</p>
      </section>
    </>
  )
}
