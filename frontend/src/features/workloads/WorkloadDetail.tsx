"use client"

// ワークロード 1 つの画面(見本の app): 状態、操作、変更の下書き、8 つのタブ

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useDialogs } from "@/components/Dialog"
import { LoadFailed, Loading, StatusBadge } from "@/components/ui"
import { ApiError, api, errorText } from "@/lib/api"
import { sizeText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Workload } from "@/lib/types"
import { KindIcon } from "@/features/diagram/KindIcon"
import { ConfigTab, FilesTab } from "@/features/panel/ConfigTab"
import { LogsTab } from "@/features/panel/LogsTab"
import { MountsTab } from "@/features/panel/MountsTab"
import { OverviewTab } from "@/features/panel/OverviewTab"
import { ServiceTab } from "@/features/panel/ServiceTab"
import { ScaleTab } from "./ScaleTab"
import { HistoryTab } from "./tabs"
import { UsageTab } from "./UsageTab"

/** タブの名前と、URL の tab の値(並びは v2 のパネルと同じ。最後の 2 つは、あとから足したもの) */
const TABS = [
  { key: "info", label: "概要" },
  { key: "spec", label: "起動設定" },
  { key: "vol", label: "マウント" },
  { key: "files", label: "設定ファイル" },
  { key: "net", label: "サービス" },
  { key: "usage", label: "メトリクス" },
  { key: "log", label: "ログ" },
  { key: "scale", label: "スケーリング" },
  { key: "hist", label: "更新履歴" },
]

/** 構成図の右のパネルに出すときの、タブの URL と、閉じる動き */
export interface DetailPanel {
  hrefOf: (tab: string) => string
  close: () => void
}

/** ワークロードの画面全体。panel があれば、構成図の右のパネルとして出す */
export function WorkloadDetail({ projectId, workloadId, panel }: { projectId: string; workloadId: string; panel?: DetailPanel }) {
  const router = useRouter()
  const search = useSearchParams()
  const tab = TABS.some((item) => item.key === search.get("tab")) ? (search.get("tab") as string) : "info"
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const base = "/projects/" + projectId + "/workloads/" + workloadId
  const { data: workload, error, mutate } = useApi<Workload>(base)
  if (error && !workload) {
    const missing = error instanceof ApiError && error.status === 404
    return missing ? (
      <section className="card pad">
        <h2>見つかりません</h2>
        <p className="sub">このワークロードは、もうありません。</p>
        <div>
          <Link className="btn" href={"/projects/" + projectId + "/workloads"}>
            ワークロードの一覧へ
          </Link>
        </div>
      </section>
    ) : (
      <LoadFailed message={errorText(error)} retry={() => mutate()} />
    )
  }
  if (!workload) return <Loading />

  const hrefOf = (key: string) => (panel ? panel.hrefOf(key) : "/projects/" + projectId + "/workloads/" + workloadId + "?tab=" + key)
  const goTab = (key: string) => router.push(hrefOf(key), { scroll: false })
  const running = workload.status !== "stopped" && workload.status !== "deleting"
  const act = async (title: string, body: string, label: string, path: string) => {
    const ok = await dialogs.confirm({ title, body, label })
    if (!ok) return
    try {
      await api.post(base + path)
      await refresh()
    } catch (caught) {
      await dialogs.alert("うまくいきませんでした", errorText(caught))
    }
  }

  const remove = async () => {
    const ok = await dialogs.confirm({
      title: "ワークロードを削除しますか?",
      body: "消えるもの:" + workload.name + "、そのサービス、スペックの履歴。残るもの:ボリュームのデータ。公開 URL がこのワークロードを向いていると、削除できません。",
      label: "削除する",
    })
    if (!ok) return
    try {
      await api.del(base)
      await refresh()
      if (panel) panel.close()
      else router.push("/projects/" + projectId + "/workloads")
    } catch (caught) {
      await dialogs.alert(caught instanceof ApiError && caught.status === 409 ? "まだ削除できません" : "削除できませんでした", errorText(caught))
    }
  }
  const start = async () => {
    try {
      await api.post(base + "/start")
      await refresh()
    } catch (caught) {
      await dialogs.alert("うまくいきませんでした", errorText(caught))
    }
  }

  return (
    <>
      {!panel && (
        <div>
          <Link className="link" href={"/projects/" + projectId + "/workloads"}>
            ← ワークロードの一覧
          </Link>
        </div>
      )}
      <header className="phead">
        <KindIcon kind="workload" />
        <div className="ptitle">
          <div className="pname">
            <h1>{workload.name}</h1>
            <StatusBadge status={workload.status} />
            <span className="pill">{sizeText(workload.cpu, workload.memory_mb)}</span>
          </div>
          <div className="sub mono">{workload.image}</div>
        </div>
        {running && (
          <>
            <button className="btn" onClick={() => act("ワークロードを止めますか?", "止めている間は URL を開けません。いつでも、もう一度始められます。", "止める", "/stop")}>
              止める
            </button>
            <button className="btn" onClick={() => act("起動し直しますか?", "少しの間、URL を開けなくなります。データは消えません。", "起動し直す", "/restart")}>
              起動し直す
            </button>
          </>
        )}
        {workload.status === "stopped" && (
          <button className="btn" onClick={start}>
            もう一度始める
          </button>
        )}
        <button className="btn danger" onClick={remove}>
          削除
        </button>
        {panel && (
          <button className="btn ghost ico" aria-label="閉じる" onClick={panel.close}>
            <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        )}
      </header>
      {workload.status === "problem" && workload.problems.length > 0 && (
        <div className="fail" role="alert">
          {workload.problems.map((problem) => (
            <div key={problem.code} style={{ display: "flex", flexDirection: "column", gap: 8 }}>
              <strong>{"何が起きたか:" + problem.title}</strong>
              {problem.causes.length > 0 && <p>{"考えられる理由:" + problem.causes.join("、")}</p>}
              {problem.next_steps.length > 0 && <p>{"次にすること:" + problem.next_steps.join("、")}</p>}
            </div>
          ))}
        </div>
      )}
      <nav className="itabs main" aria-label="ワークロードの中のメニュー">
        {TABS.map((item) => (
          <Link key={item.key} className="itab" href={hrefOf(item.key)} scroll={false} aria-current={tab === item.key ? "page" : undefined}>
            {item.label}
          </Link>
        ))}
      </nav>
      {tab === "info" && <OverviewTab projectId={projectId} workload={workload} openLogs={() => goTab("log")} />}
      {tab === "spec" && <ConfigTab key={workload.id} projectId={projectId} workload={workload} />}
      {tab === "vol" && <MountsTab projectId={projectId} workload={workload} />}
      {tab === "files" && <FilesTab projectId={projectId} workload={workload} />}
      {tab === "net" && <ServiceTab projectId={projectId} workload={workload} />}
      {tab === "usage" && <UsageTab projectId={projectId} workload={workload} />}
      {tab === "log" && <LogsTab projectId={projectId} workload={workload} />}
      {tab === "scale" && <ScaleTab projectId={projectId} workload={workload} />}
      {tab === "hist" && <HistoryTab projectId={projectId} workload={workload} />}
    </>
  )
}
