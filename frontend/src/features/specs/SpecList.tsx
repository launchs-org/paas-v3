"use client"

// spec の一覧: 何を動かすかのひな形。ここから起動、適用、直す、削除をする。

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useState } from "react"
import { useDialogs } from "@/components/Dialog"
import { LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { ago } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { SpecTemplate } from "./api"
import { ApplyDialog, EditDialog } from "./EditDialog"
import { LaunchDialog } from "./LaunchDialog"
import { Pending, RepoLink } from "./Pending"

/** 開いている窓 */
type Open = { kind: "launch" | "apply" | "edit"; spec: SpecTemplate } | null

/** spec 1 つ分の枠 */
function SpecCard({ projectId, spec, open }: { projectId: string; spec: SpecTemplate; open: (value: Open) => void }) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const base = "/projects/" + projectId
  const remove = async () => {
    const ok = await dialogs.confirm({ title: spec.name + " を削除しますか?", body: "すべての版を消します。元に戻せません。", label: "削除する" })
    if (!ok) return
    try {
      await api.del(base + "/specs/" + spec.id)
      await refresh()
    } catch (caught) {
      await dialogs.alert("削除できませんでした", errorText(caught))
    }
  }
  const summary = [
    spec.ports.length > 0 ? "ポート " + spec.ports.map((port) => port.port).join("、") : "",
    spec.env_names.length > 0 ? "環境変数 " + spec.env_names.length + " 件" : "",
    spec.file_paths.length > 0 ? "設定ファイル " + spec.file_paths.length + " 件" : "",
    spec.data_paths.length > 0 ? "データ " + spec.data_paths.join("、") : "",
  ].filter(Boolean)
  return (
    <section className="card">
      <div className="cardhead" style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
        <h2 style={{ flex: "1 1 200px" }}>{spec.name}</h2>
        <span className="sub">{"v" + spec.version + "・" + ago(spec.updated_at) + "に更新"}</span>
      </div>
      <div className="cardbody">
        <code style={{ overflowWrap: "anywhere" }}>{spec.image || "(イメージは中身に保存されています)"}</code>
        {summary.length > 0 && <p className="sub">{summary.join(" / ")}</p>}
        <RepoLink projectId={projectId} specId={spec.id} />
        <p>
          使っているワークロード:{" "}
          {spec.workloads.length === 0 && <span className="sub">なし</span>}
          {spec.workloads.map((workload) => (
            <span key={workload.id} style={{ marginRight: 12 }}>
              <Link href={base + "/workloads/" + workload.id}>{workload.name}</Link>
              {!workload.follow && <span className="sub">(自動の入れ替えは停止中)</span>}
            </span>
          ))}
        </p>
        <div className="actions">
          <button className="btn primary" onClick={() => open({ kind: "launch", spec })}>
            起動する
          </button>
          <Link className="btn" href={base + "/jobs?spec=" + spec.id}>
            ジョブにする
          </Link>
          <button className="btn" onClick={() => open({ kind: "apply", spec })}>
            適用する
          </button>
          <button className="btn" onClick={() => open({ kind: "edit", spec })}>
            直す
          </button>
          <span style={{ flex: 1 }} />
          <button className="btn danger" disabled={spec.workloads.length > 0} title={spec.workloads.length > 0 ? "使っているワークロードがあるので、削除できません" : undefined} onClick={remove}>
            削除する
          </button>
        </div>
      </div>
    </section>
  )
}

/** spec の一覧の画面 */
export function SpecList() {
  const projectId = useProjectId()
  const { data, error, mutate } = useApi<{ items: SpecTemplate[] }>("/projects/" + projectId + "/specs")
  // ワークロードの画面の「spec を直す」から来たときは、その spec の窓を開く。
  const router = useRouter()
  const wanted = useSearchParams().get("edit")
  const [chosen, setOpen] = useState<Open>(null)
  const linked = data?.items.find((spec) => spec.id === wanted)
  const open: Open = chosen ?? (linked ? { kind: "edit", spec: linked } : null)
  const close = () => {
    setOpen(null)
    if (wanted) router.replace("/projects/" + projectId + "/specs")
  }
  return (
    <>
      <div className="titlerow">
        <h1>spec</h1>
        <span style={{ flex: 1 }} />
        <Link className="btn primary" href={"/projects/" + projectId + "/add"}>
          ＋ 新しく作る
        </Link>
      </div>
      <p className="sub">何を動かすか(イメージ、環境変数、ポートなど)をまとめたものです。大きさと台数は、起動するときに決めます。</p>
      <Pending projectId={projectId} />
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && data.items.length === 0 && (
        <section className="card pad">
          <p className="sub">spec はまだありません。</p>
        </section>
      )}
      {(data?.items ?? []).map((spec) => (
        <SpecCard key={spec.id} projectId={projectId} spec={spec} open={setOpen} />
      ))}
      {open?.kind === "launch" && <LaunchDialog projectId={projectId} spec={open.spec} onClose={close} />}
      {open?.kind === "apply" && <ApplyDialog projectId={projectId} spec={open.spec} onClose={close} />}
      {open?.kind === "edit" && <EditDialog projectId={projectId} spec={open.spec} onClose={close} />}
    </>
  )
}
