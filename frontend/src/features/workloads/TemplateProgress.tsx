"use client"

// テンプレートの適用の進み具合(見本の preparing)と、終わった画面(見本の done)

import Link from "next/link"
import { useState } from "react"
import { Terms } from "@/components/Dialog"
import { publicUrl, useAppConfig } from "@/components/Providers"
import { CopyButton, LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { ApplyStep, Service, TemplateApply, TemplateApplyValues, TemplateDetail, Workload } from "@/lib/types"
import { Stepper, TEMPLATE_STEPS } from "./Stepper"

/** 手順の見出しと、1 行の文 */
const GROUPS: { kind: ApplyStep["kind"]; name: string; text: (step: ApplyStep) => string }[] = [
  { kind: "volume", name: "準備", text: (step) => "ボリューム " + step.name + " を作る" },
  { kind: "workload", name: "起動", text: (step) => step.name + " を起動する" },
  { kind: "route", name: "ネットワーク", text: (step) => "公開 URL をつなぐ(" + step.name + ")" },
]

/** 手順の状態の文 */
function stepState(step: ApplyStep): string {
  switch (step.status) {
    case "done":
      return "終わりました"
    case "running":
      return "実行中"
    case "failed":
      return "失敗しました"
    default:
      return "待っています"
  }
}

/** 適用の進み具合と、終わった画面 */
export function TemplateProgress({ templateId, applyId }: { templateId: string; applyId: string }) {
  const projectId = useProjectId()
  const base = "/projects/" + projectId
  const config = useAppConfig()
  const { data: apply, error, mutate } = useApi<TemplateApply>(base + "/template-applies/" + applyId, { refreshInterval: 2000 })
  const { data: template } = useApi<TemplateDetail>("/templates/" + templateId, { refreshInterval: 0 })
  // 適用の記録は「作り終えた」時点で成功になるが、コンテナが受け付けられるようになるまでは、URL を開いてもつながらない。
  // 作ったワークロードが全部動き始めるまで、完了と言わない。
  const created = apply?.status === "succeeded"
  const { data: workloads } = useApi<{ items: Workload[] }>(created ? base + "/workloads" : null, { refreshInterval: 2000 })
  const starting = (apply?.steps ?? [])
    .filter((step) => step.kind === "workload" && step.resource_id)
    .map((step) => workloads?.items.find((workload) => workload.id === step.resource_id))
    .filter((workload) => !workload || (workload.ready_count === 0 && workload.status !== "stopped"))
  const finished = created && !!workloads && starting.length === 0
  const waitingIds = new Set(starting.map((workload) => workload?.id))
  const problems = starting.flatMap((workload) => (workload?.problems ?? []).map((problem) => ({ workload, problem })))
  const { data: values } = useApi<TemplateApplyValues>(finished ? base + "/template-applies/" + applyId + "/values" : null, { refreshInterval: 0 })
  const { data: services } = useApi<{ items: Service[] }>(finished ? base + "/services" : null, { refreshInterval: 0 })
  const [showPassword, setShowPassword] = useState(false)

  if (error && !apply) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  if (!apply) return <Loading />

  const stepsView = (
    <Stepper
      title="ワークロードを追加する"
      steps={TEMPLATE_STEPS.map((title, index) => ({ title, answer: index === 0 ? (template?.name ?? "") : "" }))}
      current={finished ? 5 : 3}
    />
  )

  if (apply.status === "failed") {
    return (
      <>
        {stepsView}
        <section className="card pad question">
          <div className="fail" role="alert">
            <strong>何が起きたか:途中で止まりました。</strong>
            <p>{apply.error || "理由は分かりません。"}</p>
            <p>次にすること:できたものは残っています。ワークロードの一覧で確かめて、足りないものは手で足してください。</p>
          </div>
          <div className="actions">
            <Link className="btn primary" href={base + "/workloads"}>
              ワークロードの一覧を見る
            </Link>
            <Link className="btn" href={base + "/add"}>
              追加の最初に戻る
            </Link>
          </div>
        </section>
      </>
    )
  }

  if (!finished) {
    return (
      <>
        {stepsView}
        <section className="card pad question prov">
          <header className="provhead">
            <div>
              <h2 className="qtitle">プロビジョニングしています</h2>
              <p className="sub">{(template?.name ?? apply.template_id) + "・テンプレート"}</p>
              <Terms items={[{ term: "container" }, { term: "prov" }]} />
            </div>
            <div className="count" role="status" aria-label={Math.max(0, apply.done - (created ? starting.length : 0)) + " / " + apply.total}>
              <strong>
                {Math.max(0, apply.done - (created ? starting.length : 0))}
                <small> / {apply.total}</small>
              </strong>
            </div>
          </header>
          <div className="timeline">
            {GROUPS.map((group) => {
              const steps = apply.steps.filter((step) => step.kind === group.kind)
              if (steps.length === 0) return null
              return (
                <div className="group" key={group.kind}>
                  <h3>{group.name}</h3>
                  <ol>
                    {steps.map((original) => {
                      // 作り終えても、まだ受け付けられないワークロードは、起動中として出す。
                      const starts = created && original.kind === "workload" && (!workloads || waitingIds.has(original.resource_id))
                      const step = starts ? { ...original, status: "running" as const } : original
                      return (
                      <li key={step.kind + step.name} className={step.status === "done" ? "done" : step.status === "running" ? "now" : "wait"}>
                        {step.status === "done" && (
                          <span className="mark ok" aria-hidden="true">
                            ✓
                          </span>
                        )}
                        {step.status === "running" && <span className="mark mini" aria-hidden="true" />}
                        {(step.status === "pending" || step.status === "failed") && <span className="mark todo" aria-hidden="true" />}
                        <span className="t">{group.text(step)}</span>
                        <span className="sub">{starts ? "受け付けられるようになるのを待っています" : stepState(step)}</span>
                      </li>
                      )
                    })}
                  </ol>
                </div>
              )
            })}
          </div>
          {problems.map(({ workload, problem }) => (
            <div className="fail" role="alert" key={workload?.id + problem.code}>
              <strong>{workload?.name + ": " + problem.title}</strong>
              {problem.next_steps.map((next) => (
                <p key={next}>{next}</p>
              ))}
              <Link className="btn" href={base + "/workloads/" + workload?.id + "?tab=log"}>
                ログを見る
              </Link>
            </div>
          ))}
          <p className="sub foot">この画面を閉じても準備は続きます。</p>
        </section>
      </>
    )
  }

  // 終わった画面
  const url = template?.needs_name ? publicUrl(config, apply.name) : ""
  const workloadIds = apply.steps.filter((step) => step.kind === "workload" && step.resource_id).map((step) => step.resource_id)
  const addresses = (services?.items ?? []).filter((service) => workloadIds.includes(service.workload_id))
  const passwords = (template?.variables ?? []).filter((variable) => variable.type === "password" && values?.values[variable.name])
  const projectUrl = typeof window === "undefined" ? "" : window.location.origin + base
  return (
    <>
      {stepsView}
      <section className="card pad question">
        <div>
          <h2 className="qtitle">追加が終わりました</h2>
          <p className="sub">{template?.name ?? apply.template_id}</p>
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
                <div key={service.workload_id + service.name}>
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
        {passwords.length > 0 && (
          <div>
            <div className="lbl">自動で作ったパスワード</div>
            {passwords.map((variable) => (
              <div className="actions" style={{ alignItems: "center" }} key={variable.name}>
                <span className="sub">{variable.label}</span>
                <code style={{ fontSize: 16 }}>{showPassword ? values?.values[variable.name] : "••••••••••••"}</code>
              </div>
            ))}
            <div style={{ marginTop: 8 }}>
              <button className="btn" onClick={() => setShowPassword(!showPassword)}>
                {showPassword ? "隠す" : "見る"}
              </button>
            </div>
          </div>
        )}
        {values?.notes && (
          <div className="notice" style={{ whiteSpace: "pre-wrap" }}>
            {values.notes}
          </div>
        )}
        <div className="actions">
          <Link className="btn primary" href={base + "/workloads"}>
            ワークロードの一覧を見る
          </Link>
        </div>
      </section>
    </>
  )
}
