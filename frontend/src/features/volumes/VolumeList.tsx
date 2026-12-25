"use client"

// プロジェクトのボリュームの一覧(見本の volumes)

import Link from "next/link"
import { useState } from "react"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { Chips, ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId, useWorkloads } from "@/lib/project"
import type { Quota, Volume } from "@/lib/types"
import { GrowDialog, MountDialog, sizeOk } from "./dialogs"

/** ボリュームを作る窓 */
export function CreateDialog({ projectId, volumes, onClose }: { projectId: string; volumes: Volume[]; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const { data: quota } = useApi<Quota>("/quota", { refreshInterval: 0 })
  const max = quota?.limits.volume_mb ?? 5120
  const [name, setName] = useState("")
  const [size, setSize] = useState("1024")
  const [shared, setShared] = useState<"no" | "yes">("no")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const nameError = !/^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$/.test(name)
    ? "小文字の英字で始めて、英数字とハイフンで入れてください。"
    : volumes.some((item) => item.name === name)
      ? "この名前のボリュームがもうあります。"
      : ""
  const sizeBad = !sizeOk(size, 1024, max)
  return (
    <Dialog label="新しいボリューム" onClose={onClose}>
      <h2>新しいボリューム</h2>
      <label>
        名前
        <input value={name} onChange={(event) => setName(event.target.value.trim().toLowerCase())} placeholder="photo-data" />
      </label>
      {name && nameError && <ErrorLine>{nameError}</ErrorLine>}
      <label>
        容量(MB)
        <input className="short" inputMode="numeric" value={size} onChange={(event) => setSize(event.target.value.trim())} />
      </label>
      {sizeBad && <ErrorLine>{"1024 〜 " + max + " の、1024 の倍数で入れてください。"}</ErrorLine>}
      <div>
        <div className="lbl">使い方</div>
        <Chips
          value={shared}
          onPick={setShared}
          options={[
            { value: "no", label: "1 つのワークロードだけで使う" },
            { value: "yes", label: "複数で一緒に使う" },
          ]}
        />
      </div>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={!!nameError || sizeBad || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await api.post("/projects/" + projectId + "/volumes", { name, size_mb: Number(size), shared: shared === "yes" })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          作る
        </button>
      </div>
    </Dialog>
  )
}

/** ボリューム一覧の画面。only があれば、その 1 件だけを開いて出す(構成図のパネル) */
export function VolumeList({ only }: { only?: string }) {
  const projectId = useProjectId()
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data, error, mutate } = useApi<{ items: Volume[] }>("/projects/" + projectId + "/volumes")
  const { data: workloads } = useWorkloads()
  const { data: quota } = useApi<Quota>("/quota", { refreshInterval: 0 })
  const [open, setOpen] = useState<Record<string, boolean>>(only ? { [only]: true } : {})
  const [form, setForm] = useState(false)
  const [grow, setGrow] = useState<Volume | null>(null)
  const [mount, setMount] = useState<Volume | null>(null)
  const volumes = data?.items ?? []
  const shown = only ? volumes.filter((volume) => volume.id === only) : volumes
  const max = quota?.limits.volume_mb ?? 5120

  const unmount = async (volume: Volume, workloadId: string, workloadName: string, path: string) => {
    const ok = await dialogs.confirm({
      title: volume.name + " を外しますか?",
      body: workloadName + " から " + path + " が見えなくなり、起動し直します。ボリュームのデータは残ります。",
      label: "外す",
    })
    if (!ok) return
    try {
      await api.del("/projects/" + projectId + "/workloads/" + workloadId + "/mounts/" + encodeURIComponent(volume.name))
      await refresh()
    } catch (caught) {
      await dialogs.alert("外せませんでした", errorText(caught))
    }
  }
  const remove = async (volume: Volume) => {
    const ok = await dialogs.confirm({ title: volume.name + " を削除しますか?", body: "中のデータも消えます。元には戻せません。", label: "削除する" })
    if (!ok) return
    try {
      await api.del("/projects/" + projectId + "/volumes/" + volume.id)
      await refresh()
    } catch (caught) {
      await dialogs.alert("削除できませんでした", errorText(caught))
    }
  }

  return (
    <>
      {!only && (
      <>
      <div className="titlerow">
        <h1>ボリューム</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setForm(true)}>
          ＋ ボリュームを作る
        </button>
      </div>
      <div>
        <Terms items={[{ term: "volume" }, { term: "mount" }, { term: "size" }]} />
        <p className="sub">データを残しておく場所です。押すと、つないでいるワークロードが見られます。</p>
      </div>
      </>
      )}
      {form && <CreateDialog projectId={projectId} volumes={volumes} onClose={() => setForm(false)} />}
      {grow && <GrowDialog projectId={projectId} volume={grow} onClose={() => setGrow(null)} />}
      {mount && <MountDialog projectId={projectId} volume={mount} workloads={workloads?.items ?? []} volumes={volumes} onClose={() => setMount(null)} />}
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && volumes.length === 0 && (
        <section className="card pad">
          <p className="sub">ボリュームはまだありません。</p>
        </section>
      )}
      {shown.length > 0 && (
        <section className="card">
          {shown.map((volume) => {
            const free = volume.mounted_by.length === 0
            const opened = !!open[volume.id]
            return (
              <div className="vitem" key={volume.id}>
                <div className="vhead">
                  <button className="vopen" aria-expanded={opened} onClick={() => setOpen({ ...open, [volume.id]: !opened })}>
                    <svg className="chev" aria-hidden="true" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                      <path d="m9 5 7 7-7 7" />
                    </svg>
                    <strong className="vname">{volume.name}</strong>
                    <span className="vsize">{volume.size_mb + " MB"}</span>
                    <span className="sub">
                      {(volume.shared ? "共有" : "専用") + "・" + (free ? "つないでいません" : volume.mounted_by.length + " 件につないでいます")}
                      {volume.status !== "ready" ? "・" + (volume.status === "creating" ? "作っています" : volume.status === "resizing" ? "広げています" : "削除しています") : ""}
                    </span>
                  </button>
                  <button className="btn" aria-label={volume.name + " の容量を増やす"} disabled={volume.size_mb >= max} onClick={() => setGrow(volume)}>
                    容量を増やす
                  </button>
                </div>
                {opened && (
                  <div className="vbody">
                    <div className="lbl" style={{ margin: 0 }}>
                      つないでいるワークロード
                    </div>
                    {free && <p className="sub">まだどこにもつないでいません。</p>}
                    {volume.mounted_by.map((mounted) => (
                      <div className="vrow" key={mounted.workload_id}>
                        <Link className="link" href={"/projects/" + projectId + "/workloads/" + mounted.workload_id}>
                          {mounted.workload_name}
                        </Link>
                        <code style={{ flex: 1, overflowWrap: "anywhere" }}>{mounted.path}</code>
                        <button className="btn" aria-label={volume.name + " を " + mounted.workload_name + " から外す"} onClick={() => unmount(volume, mounted.workload_id, mounted.workload_name, mounted.path)}>
                          外す
                        </button>
                      </div>
                    ))}
                    <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
                      {(free || volume.shared) && (workloads?.items.length ?? 0) > 0 && (
                        <button className="btn" aria-label={volume.name + " をワークロードにつなぐ"} onClick={() => setMount(volume)}>
                          ＋ ワークロードにつなぐ
                        </button>
                      )}
                      {free && (
                        <button className="btn danger" aria-label={volume.name + " を削除"} onClick={() => remove(volume)}>
                          ボリュームを削除する
                        </button>
                      )}
                    </div>
                  </div>
                )}
              </div>
            )
          })}
        </section>
      )}
    </>
  )
}
