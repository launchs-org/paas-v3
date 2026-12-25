"use client"

// GitHub から追加したあとの画面: ビルド中の手順(見本の preparing)、失敗の理由とやり直し(見本の fail)、完了と URL(見本の done)

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState } from "react"
import useSWR from "swr"
import { Terms, useDialogs } from "@/components/Dialog"
import { CopyButton, ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Service, Workload } from "@/lib/types"
import { Stepper } from "@/features/workloads/Stepper"
import { githubApi, type GithubBuildStep, type GithubLink } from "./api"

/** 流れの段の短い名前(質問の段のあとに、準備中と完了が続く) */
const SHORT = ["リポジトリ", "フォルダ", "組み立て方", ".env", "設定ファイル", "外への公開", "内部の通信", "データ", "起動", "確認", "準備中", "追加完了"]

/** ビルドの手順。名前は workflow(backend の workflow_template.yml)のもの。GitHub は、始まってから手順を返すので、先に全部を並べておく */
const BUILD_STEPS = [
  { name: "Set up job", label: "ビルドする場所を用意する" },
  { name: "checkout", label: "コードを取り出す" },
  { name: "login", label: "イメージの置き場所にログインする" },
  { name: "build", label: "イメージを組み立てる" },
  { name: "push", label: "イメージを置く" },
  { name: "notify", label: "終わったことを知らせる" },
]

/** 手順の名前を、画面の文にする(知らない名前は、そのまま出す) */
function stepLabel(name: string): string {
  return BUILD_STEPS.find((step) => step.name === name)?.label ?? name
}

/** 並べる手順。まだ GitHub が返していないものは「待っています」にする。後片付けは、増えて見えるだけなので出さない */
function allSteps(steps: GithubBuildStep[], built: boolean): GithubBuildStep[] {
  const known = BUILD_STEPS.map(({ name }) => {
    const found = steps.find((step) => step.name === name)
    return found ?? { name, status: built ? "completed" : "queued", conclusion: built ? "success" : "" }
  })
  const others = steps.filter((step) => !BUILD_STEPS.some((item) => item.name === step.name) && !step.name.startsWith("Post ") && step.name !== "Complete job")
  return [...known, ...others]
}

/** ビルドの手順 1 つの状態の文 */
function buildStepState(step: GithubBuildStep): { text: string; kind: "done" | "now" | "wait" | "bad" } {
  if (step.status === "completed") {
    if (step.conclusion === "success" || step.conclusion === "skipped") return { text: "終わりました", kind: "done" }
    return { text: "失敗しました", kind: "bad" }
  }
  if (step.status === "in_progress") return { text: "実行中", kind: "now" }
  return { text: "待っています", kind: "wait" }
}

/** 手順の先頭の印 */
function Mark({ kind }: { kind: "done" | "now" | "wait" | "bad" }) {
  if (kind === "done")
    return (
      <span className="mark ok" aria-hidden="true">
        ✓
      </span>
    )
  if (kind === "now") return <span className="mark mini" aria-hidden="true" />
  if (kind === "bad")
    return (
      <span className="mark" style={{ color: "var(--bad)" }} aria-hidden="true">
        ▲
      </span>
    )
  return <span className="mark todo" aria-hidden="true" />
}

/** 結び付けのつづきの画面(ビルド中、失敗、完了) */
export function GithubProgress({ linkId }: { linkId: string }) {
  const router = useRouter()
  const projectId = useProjectId()
  const base = "/projects/" + projectId
  const refresh = useRefresh(projectId)
  const { data: link, error, mutate } = useSWR(["github-link", projectId, linkId], () => githubApi.get(projectId, linkId), {
    refreshInterval: (latest) => (latest?.status === "live" ? 0 : 2000),
  })
  const { data: workload } = useApi<Workload>(link?.workload_id ? base + "/workloads/" + link.workload_id : null)
  const { data: services } = useApi<{ items: Service[] }>(link?.status === "live" ? base + "/services" : null, { refreshInterval: 0 })
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)

  if (error && !link) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  if (!link) return <Loading />

  const stepper = (current: number) => <Stepper title="ワークロードを追加する" steps={SHORT.map((title, index) => ({ title, answer: index === 0 ? link.repository : "" }))} current={current} />
  const act = async (work: () => Promise<unknown>) => {
    setBusy(true)
    setFailure("")
    try {
      await work()
      await mutate()
      await refresh()
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setBusy(false)
  }

  if (link.status === "failed") {
    return (
      <>
        {stepper(11)}
        <section className="card pad question">
          <div className="fail" role="alert">
            <strong>{link.failed_stage === "deploy" ? "何が起きたか:ビルドは終わりましたが、起動の準備で止まりました。" : "何が起きたか:ビルドに失敗しました。"}</strong>
            {link.failed_step && <p>失敗した手順:{stepLabel(link.failed_step)}</p>}
            <p>{link.message || "理由は分かりません。"}</p>
            <p>次にすること:{link.failed_stage === "deploy" ? "内容を確かめて、「もう一度やる」を押してください。" : "GitHub のビルドの記録で理由を見て、コードを直して push するか、「もう一度やる」を押してください。"}</p>
          </div>
          {link.build_steps.length > 0 && (
            <ol className="timeline" style={{ listStyle: "none", margin: 0, padding: 0, display: "flex", flexDirection: "column", gap: 6 }} aria-label="ビルドの手順">
              {link.build_steps.map((step) => {
                const state = buildStepState(step)
                return (
                  <li key={step.name} className="group" style={{ display: "flex", gap: 12, alignItems: "center", border: 0, padding: "2px 0" }}>
                    <Mark kind={state.kind} />
                    <span style={{ flex: 1 }}>{stepLabel(step.name)}</span>
                    <span className="sub">{state.text}</span>
                  </li>
                )
              })}
            </ol>
          )}
          {failure && <ErrorLine>{failure}</ErrorLine>}
          <div className="actions">
            <button className="btn primary" disabled={busy} onClick={() => act(() => githubApi.retry(projectId, link.id))}>
              もう一度やる
            </button>
            {link.build_url && (
              <a className="btn" href={link.build_url} target="_blank" rel="noopener noreferrer">
                GitHub のビルドの記録を開く
              </a>
            )}
            <Link className="btn" href={base + "/add"}>
              追加の最初に戻る
            </Link>
          </div>
        </section>
      </>
    )
  }

  // 作り終えても(live)、コンテナが受け付けられるようになるまでは、URL を開いてもつながらない。動き始めるまで、完了と言わない。
  const withoutWorkload = link.status === "live" && !link.workload_id
  const started = withoutWorkload || (link.status === "live" && !!workload && (workload.ready_count > 0 || workload.status === "stopped"))
  if (!started) {
    const building = link.status === "building"
    const steps = allSteps(link.build_steps, !building)
    const waiting = building && link.build_steps.length === 0
    const total = steps.length + 1
    const done = steps.filter((step) => buildStepState(step).kind === "done").length
    const problems = link.status === "live" ? (workload?.problems ?? []) : []
    return (
      <>
        {stepper(11)}
        <section className="card pad question prov">
          <header className="provhead">
            <div>
              <h2 className="qtitle">{building ? "ビルドしています" : "起動しています"}</h2>
              <p className="sub">{link.workload_name + "・GitHub " + link.repository + "(" + link.branch + ")"}</p>
              <Terms items={[{ term: "container" }, { term: "prov" }]} />
            </div>
            <div className="count" role="status" aria-label={done + " / " + total}>
              <strong>
                {done}
                <small> / {total}</small>
              </strong>
            </div>
          </header>
          <div className="timeline">
            <div className="group">
              <h3>ビルド</h3>
              <ol>
                {steps.map((step, index) => {
                  const state = waiting && index === 0 ? { text: "GitHub が始めるのを待っています", kind: "now" as const } : buildStepState(step)
                  return (
                    <li key={step.name} className={state.kind}>
                      <Mark kind={state.kind} />
                      <span className="t">{stepLabel(step.name)}</span>
                      <span className="sub">{state.text}</span>
                    </li>
                  )
                })}
              </ol>
            </div>
            <div className="group">
              <h3>起動</h3>
              <ol>
                <li className={building ? "wait" : "now"}>
                  <Mark kind={building ? "wait" : "now"} />
                  <span className="t">{link.workload_name + " を起動する"}</span>
                  <span className="sub">{building ? "待っています" : "受け付けられるようになるのを待っています"}</span>
                </li>
              </ol>
            </div>
          </div>
          {problems.map((problem) => (
            <div className="fail" role="alert" key={problem.code}>
              <strong>{problem.title}</strong>
              {problem.next_steps.map((next) => (
                <p key={next}>{next}</p>
              ))}
            </div>
          ))}
          {problems.length > 0 && (
            <div className="actions">
              <Link className="btn primary" href={base + "/workloads/" + link.workload_id + "?tab=log"}>
                ログを見る
              </Link>
              <Link className="btn" href={base + "/workloads/" + link.workload_id + "?tab=net"}>
                ポートを確かめる
              </Link>
            </div>
          )}
          {link.build_url && (
            <p className="sub foot">
              <a href={link.build_url} target="_blank" rel="noopener noreferrer">
                GitHub のビルドの記録を開く
              </a>
              。この画面を閉じても、準備は続きます。
            </p>
          )}
          {!link.build_url && <p className="sub foot">この画面を閉じても、準備は続きます。</p>}
        </section>
      </>
    )
  }

  // 起動しないことを選んだもの(spec と、ジョブ)
  if (withoutWorkload) {
    return (
      <>
        {stepper(12)}
        <section className="card pad question">
          <div>
            <h2 className="qtitle">spec ができました</h2>
            <p className="sub">{link.workload_name + "・GitHub " + link.repository}</p>
          </div>
          <p>push するたびに、spec が新しい版になります。起動は spec の画面から、ジョブはジョブの画面から行います。</p>
          <div className="actions">
            <Link className="btn primary" href={base + "/specs"}>
              spec を開く
            </Link>
            <Link className="btn" href={base + "/jobs"}>
              ジョブを開く
            </Link>
          </div>
        </section>
      </>
    )
  }

  // 完了
  const url = workload?.urls[0] ?? ""
  const addresses = (services?.items ?? []).filter((service) => service.workload_id === link.workload_id)
  const projectUrl = typeof window === "undefined" ? "" : window.location.origin + base
  return (
    <>
      {stepper(12)}
      <section className="card pad question">
        <div>
          <h2 className="qtitle">追加が終わりました</h2>
          <p className="sub">{link.workload_name + "・GitHub " + link.repository}</p>
        </div>
        <Terms items={[{ term: "url" }, { term: "dns", label: "内部の名前とは" }]} />
        {url ? (
          <div>
            <div className="lbl">公開 URL</div>
            <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
              <a href={url} target="_blank" rel="noopener noreferrer" style={{ fontSize: 22, overflowWrap: "anywhere" }}>
                {url}
              </a>
              <CopyButton text={url} />
            </div>
          </div>
        ) : (
          <div className="notice">外には公開していません。</div>
        )}
        {addresses.length > 0 && (
          <div>
            <div className="lbl">内部の接続先</div>
            <dl className="addr">
              {addresses.map((service) => (
                <div key={service.name}>
                  <dt>{service.workload_name}</dt>
                  <dd>
                    <code>{service.address}</code>({service.protocol.toUpperCase()})
                  </dd>
                </div>
              ))}
            </dl>
          </div>
        )}
        <div>
          <div className="lbl">プロジェクトの詳細 URL(自分用。ログインが必要です)</div>
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
            <span style={{ overflowWrap: "anywhere" }}>{projectUrl}</span>
            <CopyButton text={projectUrl} />
          </div>
        </div>
        <GithubLinkSettings link={link} onChange={() => mutate()} onUnlinked={() => router.push(base)} />
        <div className="actions">
          <Link className="btn primary" href={link.workload_id ? base + "/workloads/" + link.workload_id : base}>
            ワークロードを開く
          </Link>
          <Link className="btn" href={base + "/workloads"}>
            ワークロードの一覧を見る
          </Link>
        </div>
      </section>
    </>
  )
}

/** 自動更新の切り替えと、結び付けの解除(完了の画面と、ワークロードの画面で使う) */
export function GithubLinkSettings({ link, onChange, onUnlinked }: { link: GithubLink; onChange: () => void; onUnlinked: () => void }) {
  const projectId = useProjectId()
  const dialogs = useDialogs()
  const refresh = useRefresh(projectId)
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  return (
    <div className="panel" aria-label="GitHub との結び付け" role="group">
      <div>
        <strong>GitHub と結び付いています</strong>
        <p className="sub">
          {link.repository + "(ブランチ " + link.branch + ")に push すると、" + (link.auto_update ? "自動で新しい版に入れ替わります。" : "いまは自動では入れ替えません。")}
        </p>
        {link.commit && <p className="sub">{"反映した commit: " + link.commit.slice(0, 7)}</p>}
      </div>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions">
        <button
          className="btn"
          aria-pressed={link.auto_update}
          disabled={busy}
          onClick={async () => {
            setBusy(true)
            setFailure("")
            try {
              await githubApi.setAutoUpdate(projectId, link.id, !link.auto_update)
              onChange()
            } catch (caught) {
              setFailure(errorText(caught))
            }
            setBusy(false)
          }}
        >
          {link.auto_update ? "自動更新を止める" : "自動更新を始める"}
        </button>
        <button
          className="btn danger"
          disabled={busy}
          onClick={async () => {
            const ok = await dialogs.confirm({
              title: "GitHub との結び付けを解除しますか?",
              body: "ワークロードは、そのまま動き続けます。push しても、入れ替わらなくなります。リポジトリに追加した自動更新用のファイルは、残ります。",
              label: "解除する",
            })
            if (!ok) return
            try {
              await githubApi.unlink(projectId, link.id)
              await refresh()
              onUnlinked()
            } catch (caught) {
              setFailure(errorText(caught))
            }
          }}
        >
          結び付けを解除する
        </button>
      </div>
    </div>
  )
}

/** ワークロードの画面に出す、GitHub との結び付け(GitHub から作ったワークロードだけ) */
export function WorkloadGithubCard({ workloadId }: { workloadId: string }) {
  const projectId = useProjectId()
  const { data: links, mutate } = useSWR(["github-links", projectId], () => githubApi.list(projectId), { refreshInterval: 10000 })
  const link = links?.find((item) => item.workload_id === workloadId)
  if (!link) return null
  return (
    <section className="card">
      <div className="cardhead">
        <h2>GitHub</h2>
      </div>
      <div className="cardbody">
        <GithubLinkSettings link={link} onChange={() => mutate()} onUnlinked={() => mutate()} />
      </div>
    </section>
  )
}
