"use client"

// ワークロード 1 つの画面(見本の app): 状態、操作、変更の下書き、7 つのタブ

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useMemo, useState } from "react"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { CopyButton, ErrorLine, LoadFailed, Loading, SizeBox, StatusBadge } from "@/components/ui"
import { ApiError, api, errorText } from "@/lib/api"
import { cpuOk, envToText, memOk, parseEnvLines, portOk, sizeText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Workload, WorkloadValues } from "@/lib/types"
import { WorkloadGithubCard } from "@/features/github/GithubProgress"
import { originText } from "@/lib/format"
import { FileEditor, filesBad, type FileDraft } from "./SpecFields"
import { HistoryTab, LogTab, NetworkTab, VolumeTab } from "./tabs"
import { UsageTab } from "./UsageTab"

/** タブの名前と、URL の tab の値 */
const TABS = [
  { key: "info", label: "概要" },
  { key: "usage", label: "使用量" },
  { key: "spec", label: "スペック" },
  { key: "vol", label: "ボリューム" },
  { key: "net", label: "ネットワーク" },
  { key: "log", label: "ログ" },
  { key: "hist", label: "履歴" },
]

/** まだ反映していない変更(スペックの画面の下書き) */
interface Draft {
  cpu?: string
  memory?: string
  env?: string
  files?: FileDraft[]
  port?: string
}

/** 台数を変える窓(0 で止まる) */
function CountDialog({ projectId, workload, onClose }: { projectId: string; workload: Workload; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const [count, setCount] = useState(workload.count)
  const [failure, setFailure] = useState("")
  return (
    <Dialog label="台数を変える" onClose={onClose}>
      <h2>台数を変える</h2>
      <p>同じワークロードを、いくつ動かすかを決めます。0 にすると止まります。</p>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        {[0, 1, 2, 3, 4, 5].map((value) => (
          <button key={value} className="btn chip" aria-pressed={count === value} onClick={() => setCount(value)}>
            {value + " 台"}
          </button>
        ))}
      </div>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={count === workload.count}
          onClick={async () => {
            try {
              await api.put("/projects/" + projectId + "/workloads/" + workload.id + "/count", { count })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
            }
          }}
        >
          変える
        </button>
      </div>
    </Dialog>
  )
}

/** 概要のタブ */
function InfoTab({ projectId, workload, go }: { projectId: string; workload: Workload; go: (tab: string) => void }) {
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const [counting, setCounting] = useState(false)
  const rows: [string, string, string?][] = [
    ["中身", workload.image],
    ["CPU とメモリ", sizeText(workload.cpu, workload.memory_mb), "spec"],
    ["台数", workload.ready_count + " / " + workload.count + " 台が動いています"],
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
          <p className="sub">{workload.image + "・v" + workload.spec_version + (workload.reflected ? " で動いています" : " を反映しています")}</p>
          <p className="sub">{"中身: " + originText(workload)}</p>
        </div>
      </section>
      {workload.origin.kind === "github" && <WorkloadGithubCard workloadId={workload.id} />}
      <section className="card">
        <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
          <h2 style={{ flex: 1 }}>今の様子</h2>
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
                  <button className="link" style={{ minHeight: 0 }} aria-label="台数を変える" onClick={() => setCounting(true)}>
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
              router.push("/projects/" + projectId)
            } catch (caught) {
              await dialogs.alert(caught instanceof ApiError && caught.status === 409 ? "まだ削除できません" : "削除できませんでした", errorText(caught))
            }
          }}
        >
          ワークロードを削除する
        </button>
      </div>
      {counting && <CountDialog projectId={projectId} workload={workload} onClose={() => setCounting(false)} />}
    </>
  )
}

/** スペックのタブ(変えた分は下書きになり、「反映する」で送る) */
function SpecTab({ workload, values, draft, setDraft }: { workload: Workload; values: WorkloadValues | undefined; draft: Draft; setDraft: (draft: Draft) => void }) {
  const currentEnv = values ? envToText(values.env) : ""
  const currentFiles = values ? values.files.map((file) => ({ path: file.path, content: file.content })) : []
  const cpu = draft.cpu ?? String(workload.cpu)
  const memory = draft.memory ?? String(workload.memory_mb)
  const env = draft.env ?? currentEnv
  const files = draft.files ?? currentFiles
  const onlyPort = workload.ports.length <= 1
  const port = draft.port ?? (workload.ports[0] ? String(workload.ports[0].port) : "")
  const portBad = draft.port !== undefined && draft.port !== "" && !portOk(draft.port)
  return (
    <section className="card">
      <div className="cardhead">
        <h2>{"スペック(今は v" + workload.spec_version + ")"}</h2>
      </div>
      <div className="cardbody">
        <Terms items={[{ term: "spec" }, { term: "scale" }, { term: "env" }, { term: "config" }, { term: "port" }]} />
        <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => setDraft({ ...draft, cpu: nextCpu, memory: nextMemory })} />
        {!values && <p className="sub">環境変数と設定ファイルを読み込んでいます...</p>}
        {values && (
          <>
            <label>
              環境変数
              <textarea rows={3} className="mono" value={env} onChange={(event) => setDraft({ ...draft, env: event.target.value })} placeholder="名前=値 を 1 行ずつ" />
            </label>
            {parseEnvLines(env) === null && <ErrorLine>「名前=値」の形になっていない行があります。</ErrorLine>}
            <FileEditor files={files} onChange={(next) => setDraft({ ...draft, files: next })} />
          </>
        )}
        {onlyPort ? (
          <>
            <label>
              ポート(詳しい設定)
              <input className="short" inputMode="numeric" value={port} onChange={(event) => setDraft({ ...draft, port: event.target.value.trim() })} />
            </label>
            {portBad && <ErrorLine>ポートは 1 〜 65535 の数字で入れてください。</ErrorLine>}
          </>
        ) : (
          <p className="sub">ポートが複数あります。ポートの変更は、ネットワークのタブで行います。</p>
        )}
      </div>
    </section>
  )
}

/** ワークロードの画面全体 */
export function WorkloadDetail({ projectId, workloadId }: { projectId: string; workloadId: string }) {
  const router = useRouter()
  const search = useSearchParams()
  const tab = TABS.some((item) => item.key === search.get("tab")) ? (search.get("tab") as string) : "info"
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const base = "/projects/" + projectId + "/workloads/" + workloadId
  const { data: workload, error, mutate } = useApi<Workload>(base)
  const [draft, setDraft] = useState<Draft>({})
  // スペックの画面を開いていなくても、下書きに環境変数か設定ファイルがあれば、値を読んでおく
  const needsValues = tab === "spec" || draft.env !== undefined || draft.files !== undefined
  const { data: values, mutate: mutateValues } = useApi<WorkloadValues>(needsValues ? base + "/values" : null, { refreshInterval: 0, revalidateOnFocus: false })
  const [applyFailure, setApplyFailure] = useState("")

  // 下書きの内容を、いまの値と比べて、変えた所の一覧にする
  const changes = useMemo(() => {
    if (!workload) return []
    const list: string[] = []
    if ((draft.cpu !== undefined && Number(draft.cpu) !== workload.cpu) || (draft.memory !== undefined && Number(draft.memory) !== workload.memory_mb)) {
      list.push("CPU とメモリ:" + sizeText(workload.cpu, workload.memory_mb) + " → " + sizeText(Number(draft.cpu ?? workload.cpu), Number(draft.memory ?? workload.memory_mb)))
    }
    if (values && draft.env !== undefined && draft.env !== envToText(values.env)) list.push("環境変数を書きかえ")
    if (values && draft.files && JSON.stringify(draft.files) !== JSON.stringify(values.files.map((file) => ({ path: file.path, content: file.content })))) list.push("設定ファイルを書きかえ")
    const currentPort = workload.ports[0] ? String(workload.ports[0].port) : ""
    if (draft.port !== undefined && draft.port !== currentPort) list.push("ポート:" + (currentPort || "なし") + " → " + (draft.port || "なし"))
    return list
  }, [draft, workload, values])

  if (error && !workload) {
    const missing = error instanceof ApiError && error.status === 404
    return missing ? (
      <section className="card pad">
        <h2>見つかりません</h2>
        <p className="sub">このワークロードは、もうありません。</p>
        <div>
          <Link className="btn" href={"/projects/" + projectId}>
            ワークロードの一覧へ
          </Link>
        </div>
      </section>
    ) : (
      <LoadFailed message={errorText(error)} retry={() => mutate()} />
    )
  }
  if (!workload) return <Loading />

  const goTab = (key: string) => router.push("/projects/" + projectId + "/workloads/" + workloadId + "?tab=" + key)
  const running = workload.status !== "stopped" && workload.status !== "deleting"
  const cpuBad = draft.cpu !== undefined && !cpuOk(draft.cpu)
  const memBad = draft.memory !== undefined && !memOk(draft.memory)
  const envBad = draft.env !== undefined && parseEnvLines(draft.env) === null
  const fileBad = !!draft.files && filesBad(draft.files)
  const portBad = draft.port !== undefined && draft.port !== "" && !portOk(draft.port)
  const cannotApply = cpuBad || memBad || envBad || fileBad || portBad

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

  const apply = async () => {
    const ok = await dialogs.confirm({ title: "反映しますか?", body: changes.join(" / ") + "。スペックの新しい版ができて、ワークロードが起動し直します。", label: "反映する" })
    if (!ok) return
    setApplyFailure("")
    const body: Record<string, unknown> = {}
    if (draft.cpu !== undefined) body.cpu = Number(draft.cpu)
    if (draft.memory !== undefined) body.memory_mb = Number(draft.memory)
    if (draft.env !== undefined) body.env = parseEnvLines(draft.env)
    if (draft.files) body.files = draft.files.map((file) => ({ path: file.path, content: file.content }))
    if (draft.port !== undefined) {
      const existing = workload.ports[0]
      body.ports = draft.port === "" ? [] : [{ name: existing?.name ?? "http", port: Number(draft.port), protocol: existing?.protocol ?? "http" }]
    }
    try {
      await api.patch(base, body)
      setDraft({})
      await Promise.all([refresh(), mutateValues()])
    } catch (caught) {
      setApplyFailure(errorText(caught))
    }
  }

  return (
    <>
      <div>
        <Link className="link" href={"/projects/" + projectId}>
          ← ワークロードの一覧
        </Link>
      </div>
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
      {changes.length > 0 && (
        <div className="draft" role="status">
          <div style={{ flex: "1 1 280px" }}>
            <strong>{changes.length} か所の変更があります</strong>
            <br />
            <span className="sub">{changes.join(" / ")}</span>
          </div>
          <button className="btn" onClick={() => setDraft({})}>
            変更をやめる
          </button>
          <button className="btn primary" disabled={cannotApply} onClick={apply}>
            反映する
          </button>
        </div>
      )}
      {applyFailure && <ErrorLine>{applyFailure}</ErrorLine>}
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
          <Link key={item.key} className="itab" href={"/projects/" + projectId + "/workloads/" + workloadId + "?tab=" + item.key} aria-current={tab === item.key ? "page" : undefined}>
            {item.label}
          </Link>
        ))}
      </nav>
      {tab === "info" && <InfoTab projectId={projectId} workload={workload} go={goTab} />}
      {tab === "usage" && <UsageTab projectId={projectId} workload={workload} />}
      {tab === "spec" && <SpecTab workload={workload} values={values} draft={draft} setDraft={setDraft} />}
      {tab === "vol" && <VolumeTab projectId={projectId} workload={workload} />}
      {tab === "net" && <NetworkTab projectId={projectId} workload={workload} />}
      {tab === "log" && <LogTab projectId={projectId} workload={workload} />}
      {tab === "hist" && <HistoryTab projectId={projectId} workload={workload} />}
    </>
  )
}
