"use client"

// ボリュームの窓: 容量を増やす、ワークロードにつなぐ(ボリュームの画面と、ワークロードの画面の両方で使う)

import { useState } from "react"
import { Dialog } from "@/components/Dialog"
import { ErrorLine } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { pathOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Quota, Volume, Workload } from "@/lib/types"

/** 容量が 1024 MB の倍数で、下限から上限の間か */
export function sizeOk(value: string, min: number, max: number): boolean {
  return /^[0-9]{1,6}$/.test(value) && Number(value) % 1024 === 0 && Number(value) >= min && Number(value) <= max
}

/** 容量を増やす窓。増やしたあと、小さくはできない */
export function GrowDialog({ projectId, volume, onClose }: { projectId: string; volume: Volume; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const { data: quota } = useApi<Quota>("/quota", { refreshInterval: 0 })
  const max = quota?.limits.volume_mb ?? 5120
  const [size, setSize] = useState(String(Math.min(max, volume.size_mb + 1024)))
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const bad = !sizeOk(size, volume.size_mb + 1024, max)
  return (
    <Dialog label={volume.name + " の容量を増やす"} onClose={onClose}>
      <h2>{volume.name + " の容量を増やす"}</h2>
      <p>今の容量は {volume.size_mb} MB です。増やしたあと、小さくすることはできません。</p>
      <label>
        新しい容量(MB)
        <input className="short" inputMode="numeric" value={size} onChange={(event) => setSize(event.target.value.trim())} />
      </label>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
        {[1024, 2048, 4096]
          .filter((step) => volume.size_mb + step <= max)
          .map((step) => (
            <button key={step} className="btn chip" onClick={() => setSize(String(volume.size_mb + step))}>
              {"+" + step + " MB"}
            </button>
          ))}
      </div>
      {bad && <ErrorLine>{volume.size_mb + 1024 + " 〜 " + max + " の、1024 の倍数で入れてください。小さくはできません。"}</ErrorLine>}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={bad || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await api.patch("/projects/" + projectId + "/volumes/" + volume.id, { size_mb: Number(size) })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          増やす
        </button>
      </div>
    </Dialog>
  )
}

/** ボリュームをワークロードにつなぐ窓。ワークロードが決まっていれば、ボリュームを選ぶ。ボリュームが決まっていれば、ワークロードを選ぶ */
export function MountDialog({
  projectId,
  workload,
  volume,
  workloads,
  volumes,
  onClose,
}: {
  projectId: string
  workload?: Workload
  volume?: Volume
  workloads: Workload[]
  volumes: Volume[]
  onClose: () => void
}) {
  const refresh = useRefresh(projectId)
  const candidates = volumes.filter((item) => (item.mounted_by.length === 0 || item.shared) && !(workload && item.mounted_by.some((mounted) => mounted.workload_id === workload.id)))
  const [pickedVolume, setPickedVolume] = useState(volume?.name ?? candidates[0]?.name ?? "")
  const [pickedWorkload, setPickedWorkload] = useState(workload?.id ?? workloads[0]?.id ?? "")
  const [path, setPath] = useState("")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const target = workloads.find((item) => item.id === pickedWorkload)
  const dup = target?.mounts.some((mount) => mount.path === path) ?? false
  const bad = !pickedVolume || !pickedWorkload || !pathOk(path) || dup
  const title = workload ? workload.name + " にボリュームをつなぐ" : (volume?.name ?? "") + " をワークロードにつなぐ"
  return (
    <Dialog label={title} onClose={onClose}>
      <h2>{title}</h2>
      {workload ? (
        <div>
          <div className="lbl">つなぐボリューム</div>
          {candidates.length === 0 && <p className="notice">つなげるボリュームがありません。先にボリュームのタブで作ってください。</p>}
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
            {candidates.map((item) => (
              <button key={item.id} className="btn chip" aria-pressed={item.name === pickedVolume} onClick={() => setPickedVolume(item.name)}>
                {item.name + "(" + item.size_mb + " MB)"}
              </button>
            ))}
          </div>
        </div>
      ) : (
        <div>
          <div className="lbl">つなぐワークロード</div>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
            {workloads.map((item) => (
              <button key={item.id} className="btn chip" aria-pressed={item.id === pickedWorkload} onClick={() => setPickedWorkload(item.id)}>
                {item.name}
              </button>
            ))}
          </div>
        </div>
      )}
      <label>
        マウントするパス
        <input value={path} onChange={(event) => setPath(event.target.value.trim())} placeholder="/app/data" />
      </label>
      {path && !pathOk(path) && <ErrorLine>/ で始まるフォルダの場所を入れてください。</ErrorLine>}
      {dup && <ErrorLine>このワークロードは、同じ場所に別のボリュームをつないでいます。</ErrorLine>}
      <p className="sub">つなぐとスペックの新しい版ができて、ワークロードが起動し直します。</p>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={bad || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await api.put("/projects/" + projectId + "/workloads/" + pickedWorkload + "/mounts/" + encodeURIComponent(pickedVolume), { path })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          つなぐ
        </button>
      </div>
    </Dialog>
  )
}
