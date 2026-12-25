"use client"

// spec の中身(イメージと環境変数)を直す窓と、今あるワークロードに適用する窓

import { useState } from "react"
import { Dialog } from "@/components/Dialog"
import { ErrorLine, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { envToText, parseEnvLines } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Workload } from "@/lib/types"
import type { SpecTemplate, SpecValues } from "./api"

/** 中身を直す窓。保存すると新しい版になり、使っているワークロードに反映する */
export function EditDialog({ projectId, spec, onClose }: { projectId: string; spec: SpecTemplate; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const path = "/projects/" + projectId + "/specs/" + spec.id
  const { data: values } = useApi<SpecValues>(path + "/values", { refreshInterval: 0, revalidateOnFocus: false })
  const [image, setImage] = useState(spec.image)
  const [env, setEnv] = useState<string | null>(null)
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const text = env ?? envToText(values?.env ?? [])
  const parsed = parseEnvLines(text)
  const followers = spec.workloads.filter((workload) => workload.follow)

  const save = async () => {
    setBusy(true)
    setFailure("")
    try {
      const change = { image, ...(env === null ? {} : { env: parsed }) }
      const result = await api.patch<{ failed: string[] }>(path, change)
      await refresh()
      if (result.failed.length === 0) return onClose()
      setFailure("保存しました。次のワークロードは入れ替えられませんでした: " + result.failed.join("、"))
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setBusy(false)
  }
  return (
    <Dialog label="spec を直す" onClose={onClose}>
      <h2>{spec.name + " を直す"}</h2>
      <label>
        イメージ
        <input value={image} onChange={(event) => setImage(event.target.value.trim())} />
      </label>
      {!values && <Loading />}
      {values && (
        <label>
          環境変数(1 行に「名前=値」)
          <textarea className="mono" rows={6} value={text} onChange={(event) => setEnv(event.target.value)} />
        </label>
      )}
      {!parsed && <ErrorLine>「名前=値」の形になっていない行があります。</ErrorLine>}
      <p className="notice">{followers.length > 0 ? "保存すると、" + followers.map((workload) => workload.name).join("、") + " が新しい版に入れ替わります。" : "この spec から自動で入れ替わるワークロードはありません。"}</p>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          閉じる
        </button>
        <button className="btn primary" disabled={busy || !values || !parsed || !image} onClick={save}>
          新しい版にする
        </button>
      </div>
    </Dialog>
  )
}

/** 今あるワークロードを、この spec にする窓 */
export function ApplyDialog({ projectId, spec, onClose }: { projectId: string; spec: SpecTemplate; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const { data } = useApi<{ items: Workload[] }>("/projects/" + projectId + "/workloads")
  const [target, setTarget] = useState("")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  return (
    <Dialog label="適用する" onClose={onClose}>
      <h2>{spec.name + " を適用する"}</h2>
      <p>選んだワークロードの中身が、この spec の v{spec.version} になります。大きさと台数は、そのままです。</p>
      <label>
        ワークロード
        <select value={target} onChange={(event) => setTarget(event.target.value)}>
          <option value="">選んでください</option>
          {(data?.items ?? []).map((workload) => (
            <option key={workload.id} value={workload.id}>
              {workload.name}
            </option>
          ))}
        </select>
      </label>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={!target || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await api.post("/projects/" + projectId + "/specs/" + spec.id + "/apply", { workload_id: target })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          適用する
        </button>
      </div>
    </Dialog>
  )
}
