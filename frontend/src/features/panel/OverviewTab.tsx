"use client"

// 概要のタブ(v2 と同じ並び): スケール、コンテナ、公開 URL、GitHub、詳しいこと

import Link from "next/link"
import { useState } from "react"
import { useDialogs } from "@/components/Dialog"
import { CopyButton } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { ago, originText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { WorkloadGithubCard } from "@/features/github/GithubProgress"
import type { TabProps } from "@/features/workloads/tabs"
import { useSpecOf } from "./apply"

const MAX_COUNT = 5

/** 台数を −/＋ で変える枠 */
function ScaleCard({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const [picked, setPicked] = useState<number | null>(null)
  const wanted = picked ?? workload.count
  const change = async () => {
    try {
      await api.put("/projects/" + projectId + "/workloads/" + workload.id + "/count", { count: wanted })
      await refresh()
      setPicked(null)
    } catch (caught) {
      await dialogs.alert("台数を変えられませんでした", errorText(caught))
    }
  }
  return (
    <section className="card pad">
      <h2>スケール</h2>
      <div className="stepcount">
        <button className="btn ico" aria-label="台数を減らす" disabled={wanted <= 0} onClick={() => setPicked(wanted - 1)}>
          −
        </button>
        <div>
          <div className="big">{wanted}</div>
          <div className="sub">台</div>
        </div>
        <button className="btn ico" aria-label="台数を増やす" disabled={wanted >= MAX_COUNT} onClick={() => setPicked(wanted + 1)}>
          ＋
        </button>
      </div>
      {wanted === workload.count ? (
        <p className="sub">{"0〜" + MAX_COUNT + " 台(今は " + workload.ready_count + " 台が稼働中)"}</p>
      ) : (
        <div className="applybar">
          <span className="pdot" aria-hidden="true" />
          <strong className="grow">{workload.count + " → " + wanted + " に変更"}</strong>
          <button className="btn" onClick={() => setPicked(null)}>
            戻す
          </button>
          <button className="btn primary" onClick={change}>
            反映する
          </button>
        </div>
      )}
    </section>
  )
}

/** 動いているコンテナの一覧。押すとログを開く */
function Containers({ projectId, workload, openLogs }: TabProps & { openLogs: () => void }) {
  const { data } = useApi<{ items: { id: string; state: string; restarts: number; started_at: string | null }[] }>("/projects/" + projectId + "/workloads/" + workload.id + "/instances")
  const items = data?.items ?? []
  return (
    <section className="card pad">
      <h2>コンテナ</h2>
      {items.map((item) => (
        <button key={item.id} className="opt" onClick={openLogs}>
          <code className="grow">{item.id}</code>
          <span className={"badge st-" + (item.state === "running" ? "running" : "progressing")}>{item.state === "running" ? "● 稼働中" : "● 起動中"}</span>
          {item.restarts > 0 && <span className="sub">{"再起動 " + item.restarts + " 回"}</span>}
          <span className="sub">{item.started_at ? ago(item.started_at) : ""}</span>
        </button>
      ))}
      {data && items.length === 0 && <p className="sub">稼働中のコンテナはありません。</p>}
    </section>
  )
}

/** 概要のタブ */
export function OverviewTab({ projectId, workload, openLogs }: TabProps & { openLogs: () => void }) {
  const spec = useSpecOf(projectId, workload.id)
  const facts: [string, string][] = [
    ["中身", originText(workload)],
    ["スペックの版", "v" + workload.spec_version + (workload.reflected ? "" : "(反映中)")],
    ["作成", new Date(workload.created_at).toLocaleString("ja-JP")],
    ["環境変数", workload.env_names.length + " 件"],
    ["マウント", workload.mounts.length + " 件"],
    ["内部の名前", workload.internal_address || "なし"],
  ]
  return (
    <>
      <ScaleCard projectId={projectId} workload={workload} />
      <Containers projectId={projectId} workload={workload} openLogs={openLogs} />
      {workload.urls.length > 0 && (
        <section className="card pad">
          <h2>公開 URL</h2>
          {workload.urls.map((url) => (
            <div key={url} style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
              <a href={url} target="_blank" rel="noopener noreferrer" style={{ flex: 1, overflowWrap: "anywhere" }}>
                {url}
              </a>
              <CopyButton text={url} />
            </div>
          ))}
          {workload.ready_count === 0 && <p className="notice">まだ動き始めていないので、今は開けません。</p>}
        </section>
      )}
      {workload.origin.kind === "github" && <WorkloadGithubCard workloadId={workload.id} />}
      <section className="card pad">
        <dl className="kv">
          {facts.map(([key, value]) => (
            <div key={key}>
              <dt>{key}</dt>
              <dd>{value}</dd>
            </div>
          ))}
          {spec && (
            <div>
              <dt>spec</dt>
              <dd>
                <Link href={"/projects/" + projectId + "/specs"}>{spec.name + "(v" + spec.version + ")"}</Link>
              </dd>
            </div>
          )}
        </dl>
      </section>
    </>
  )
}
