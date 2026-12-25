"use client"

// ワークロード 1 つの画面(見本の app): 状態、操作、変更の下書き、8 つのタブ

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useDialogs } from "@/components/Dialog"
import { CopyButton, LoadFailed, Loading, StatusBadge } from "@/components/ui"
import { ApiError, api, errorText } from "@/lib/api"
import { sizeText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Workload } from "@/lib/types"
import { WorkloadGithubCard } from "@/features/github/GithubProgress"
import { originText } from "@/lib/format"
import { SpecTab } from "./SpecTab"
import { HistoryTab, LogTab, NetworkTab, VolumeTab } from "./tabs"
import { ScaleTab } from "./ScaleTab"
import { UsageTab } from "./UsageTab"

/** タブの名前と、URL の tab の値 */
const TABS = [
  { key: "info", label: "概要" },
  { key: "usage", label: "使用量" },
  { key: "scale", label: "スケーリング" },
  { key: "spec", label: "スペック" },
  { key: "vol", label: "ボリューム" },
  { key: "net", label: "ネットワーク" },
  { key: "log", label: "ログ" },
  { key: "hist", label: "更新履歴" },
]

/** 概要のタブ */
function InfoTab({ projectId, workload, go }: { projectId: string; workload: Workload; go: (tab: string) => void }) {
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const rows: [string, string, string?][] = [
    ["中身", workload.image],
    ["CPU とメモリ", sizeText(workload.cpu, workload.memory_mb), "scale"],
    ["台数", workload.ready_count + " / " + workload.count + " 台が稼働中"],
    ["スペックの版", "v" + workload.spec_version + (workload.reflected ? "" : "(反映中)"), "hist"],
    ["ボリューム", workload.mounts.length ? workload.mounts.map((mount) => mount.volume).join("、") : "なし", "vol"],
    ["サービス", workload.ports.length ? workload.ports.map((port) => "ポート " + port.port).join("、") : "なし", "net"],
  ]
  return (
    <>
      <section className="card">
        <div className="cardhead">
          <h2>公開 URL</h2>
        </div>
        <div className="cardbody">
          {workload.urls.length > 0 ? (
            workload.urls.map((url) => (
              <div key={url} style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
                <a href={url} target="_blank" rel="noopener noreferrer" style={{ fontSize: 20, overflowWrap: "anywhere" }}>
                  {url}
                </a>
                <CopyButton text={url} />
              </div>
            ))
          ) : (
            <p>外には公開していません。</p>
          )}
          {workload.urls.length > 0 && workload.ready_count === 0 && <p className="notice">{workload.status === "stopped" ? "止まっているので、今は開けません。" : "まだ動き始めていないので、今は開けません。動き始めると開けます。"}</p>}
          <p className="sub">{workload.image + "・v" + workload.spec_version + (workload.reflected ? " が稼働中" : " を反映しています")}</p>
          <p className="sub">{"中身: " + originText(workload)}</p>
        </div>
      </section>
      {workload.origin.kind === "github" && <WorkloadGithubCard workloadId={workload.id} />}
      <section className="card">
        <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
          <h2 style={{ flex: 1 }}>状態</h2>
        </div>
        <div className="cardbody">
          <dl className="addr" style={{ margin: -16 }}>
            {rows.map(([key, value, target]) => (
              <div key={key}>
                <dt style={{ width: 120 }}>{key}</dt>
                <dd style={{ flex: 1 }}>{value}</dd>
                {target && (
                  <button className="link" style={{ minHeight: 0 }} aria-label={key + "を見る"} onClick={() => go(target)}>
                    見る
                  </button>
                )}
                {key === "台数" && (
                  <button className="link" style={{ minHeight: 0 }} aria-label="台数を変える" onClick={() => go("scale")}>
                    変える
                  </button>
                )}
              </div>
            ))}
            {workload.internal_address && (
              <div>
                <dt style={{ width: 120 }}>内部の名前</dt>
                <dd style={{ flex: 1, overflowWrap: "anywhere" }}>
                  <code>{workload.internal_address}</code>
                </dd>
              </div>
            )}
          </dl>
        </div>
      </section>
      <div>
        <button
          className="btn danger"
          onClick={async () => {
            const ok = await dialogs.confirm({
              title: "ワークロードを削除しますか?",
              body: "消えるもの:" + workload.name + "、そのサービス、スペックの履歴。残るもの:ボリュームのデータ。公開 URL がこのワークロードを向いていると、削除できません。",
              label: "削除する",
            })
            if (!ok) return
            try {
              await api.del("/projects/" + projectId + "/workloads/" + workload.id)
              await refresh()
              router.push("/projects/" + projectId + "/workloads")
            } catch (caught) {
              await dialogs.alert(caught instanceof ApiError && caught.status === 409 ? "まだ削除できません" : "削除できませんでした", errorText(caught))
            }
          }}
        >
          ワークロードを削除する
        </button>
      </div>
    </>
  )
}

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

  return (
    <>
      {!panel && (
        <div>
          <Link className="link" href={"/projects/" + projectId + "/workloads"}>
            ← ワークロードの一覧
          </Link>
        </div>
      )}
      <div className="titlerow">
        <h1>{workload.name}</h1>
        <StatusBadge status={workload.status} />
        <span style={{ flex: 1 }} />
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
          <button
            className="btn"
            onClick={async () => {
              try {
                await api.post(base + "/start")
                await refresh()
              } catch (caught) {
                await dialogs.alert("うまくいきませんでした", errorText(caught))
              }
            }}
          >
            もう一度始める
          </button>
        )}
      </div>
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
      {tab === "info" && <InfoTab projectId={projectId} workload={workload} go={goTab} />}
      {tab === "usage" && <UsageTab projectId={projectId} workload={workload} />}
      {tab === "scale" && <ScaleTab projectId={projectId} workload={workload} />}
      {tab === "spec" && <SpecTab projectId={projectId} workload={workload} />}
      {tab === "vol" && <VolumeTab projectId={projectId} workload={workload} />}
      {tab === "net" && <NetworkTab projectId={projectId} workload={workload} />}
      {tab === "log" && <LogTab projectId={projectId} workload={workload} />}
      {tab === "hist" && <HistoryTab projectId={projectId} workload={workload} />}
    </>
  )
}
