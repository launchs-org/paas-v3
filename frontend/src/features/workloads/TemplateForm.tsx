"use client"

// テンプレートを確かめて追加する画面(見本の template)

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useMemo, useState } from "react"
import { useAppConfig, publicUrl } from "@/components/Providers"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { cpuOk, hostNameOk, memOk, parseEnvLines, randomHostName, randomSuffix, sizeText } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Route, TemplateApply, TemplateDetail, TemplateOverrides, TemplateVariable, User } from "@/lib/types"
import { FileEditor, filesBad, readDropped, type FileDraft } from "./SpecFields"
import { Stepper, TEMPLATE_STEPS } from "./Stepper"

/** 「詳しい設定」の、ワークロード 1 つ分の下書き(環境変数は、足すか上書きするものだけを書く) */
interface WorkloadDraft {
  cpu: string
  memory: string
  env: string
  files: FileDraft[]
}

/** ボリュームの容量が、1024 の倍数で 1024 〜 5120 か */
function volumeSizeOk(value: string): boolean {
  return /^[0-9]{3,4}$/.test(value) && Number(value) % 1024 === 0 && Number(value) >= 1024 && Number(value) <= 5120
}

/** 文の終わりの「。」を取る(つなげたときに「。。」にならないように) */
function withoutStop(text: string): string {
  return text.replace(/[。.]+\s*$/, "")
}

/** 入力の誤りを文にする。誤りが無ければ空 */
function variableError(variable: TemplateVariable, value: string, own: boolean): string {
  if (variable.type === "integer") {
    const min = variable.min ?? 0
    const max = variable.max ?? 99999
    return /^[0-9]{1,6}$/.test(value) && Number(value) >= min && Number(value) <= max ? "" : min + " 〜 " + max + " の数字で入れてください。"
  }
  if (variable.type === "string") {
    if (variable.pattern && !new RegExp(variable.pattern).test(value)) return "使えない文字か、形が合いません。"
    if (variable.min_length && value.length < variable.min_length) return variable.min_length + " 文字以上で入れてください。"
    if (variable.max_length && value.length > variable.max_length) return variable.max_length + " 文字以内で入れてください。"
    return value.trim() ? "" : "入れてください。"
  }
  if (variable.type === "password") {
    if (!own) return ""
    return value.length >= 12 ? "" : "12 文字以上で入れてください。"
  }
  return ""
}

/** 変数 1 つ分の入力 */
function VariableField({
  variable,
  value,
  own,
  onValue,
  onOwn,
}: {
  variable: TemplateVariable
  value: string
  own: boolean
  onValue: (value: string) => void
  onOwn: (own: boolean) => void
}) {
  const error = variableError(variable, value, own)
  const choices = variable.type === "boolean" ? [{ value: "true", label: "はい" }, { value: "false", label: "いいえ" }] : (variable.options ?? [])
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
      {(variable.type === "integer" || variable.type === "string") && (
        <label>
          {variable.label}
          <input
            inputMode={variable.type === "integer" ? "numeric" : "text"}
            value={value}
            onChange={(event) => onValue(event.target.value)}
            style={{ maxWidth: variable.type === "integer" ? 160 : "none" }}
          />
        </label>
      )}
      {(variable.type === "choice" || variable.type === "boolean") && (
        <div>
          <div className="lbl">{variable.label}</div>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
            {choices.map((choice) => (
              <button key={choice.value} className="btn chip" aria-pressed={value === choice.value} onClick={() => onValue(choice.value)}>
                {choice.label}
              </button>
            ))}
          </div>
        </div>
      )}
      {variable.type === "password" && (
        <div>
          <div className="lbl">{variable.label}</div>
          {variable.generate && (
            <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
              <button className="btn chip" aria-pressed={!own} onClick={() => onOwn(false)}>
                自動で作る
              </button>
              <button className="btn chip" aria-pressed={own} onClick={() => onOwn(true)}>
                自分で決める
              </button>
            </div>
          )}
          {own && (
            <input
              type="password"
              autoComplete="new-password"
              aria-label={variable.label}
              value={value}
              onChange={(event) => onValue(event.target.value)}
              placeholder="12 文字以上"
              style={{ marginTop: 8 }}
            />
          )}
        </div>
      )}
      {error && <p className="err">{error}</p>}
    </div>
  )
}

/** テンプレートの確認と追加 */
export function TemplateForm({ templateId }: { templateId: string }) {
  const router = useRouter()
  const projectId = useProjectId()
  const refresh = useRefresh(projectId)
  const config = useAppConfig()
  const { data: template, error, mutate } = useApi<TemplateDetail>("/templates/" + templateId, { refreshInterval: 0 })
  const { data: user } = useApi<User>("/auth/me", { refreshInterval: 0 })
  const { data: routes } = useApi<{ items: Route[] }>("/projects/" + projectId + "/routes")
  const [values, setValues] = useState<Record<string, string>>({})
  const [own, setOwn] = useState<Record<string, boolean>>({})
  const [nameInput, setNameInput] = useState<string | null>(null)
  const [suffix, setSuffix] = useState(randomSuffix)
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const [moreOpen, setMoreOpen] = useState(false)
  const [drafts, setDrafts] = useState<Record<string, Partial<WorkloadDraft>>>({})
  const [volumeSizes, setVolumeSizes] = useState<Record<string, string>>({})

  const valueOf = (variable: TemplateVariable) => values[variable.name] ?? variable.default ?? ""
  const draftOf = (name: string): WorkloadDraft => {
    const workload = template?.workloads.find((item) => item.name === name)
    return { cpu: String(workload?.cpu ?? 0.25), memory: String(workload?.memory_mb ?? 256), env: "", files: [], ...drafts[name] }
  }
  const putDraft = (name: string, patch: Partial<WorkloadDraft>) => setDrafts({ ...drafts, [name]: { ...drafts[name], ...patch } })
  const sizeOf = (name: string) => volumeSizes[name] ?? String(template?.volumes.find((item) => item.name === name)?.size_mb ?? 1024)
  const urlName = nameInput ?? randomHostName(user ? user.user_name.replace(/[^A-Za-z0-9-]/g, "") + "-" + templateId : templateId, suffix)
  const nameError = useMemo(() => {
    if (!template?.needs_name) return ""
    if (!hostNameOk(urlName)) return "小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)"
    if (routes?.items.some((route) => route.name === urlName)) return "この名前はすでに使われています"
    return ""
  }, [template, urlName, routes])

  if (error && !template) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  if (!template) return <Loading />

  const base = "/projects/" + projectId
  const detailBad =
    template.workloads.some((workload) => {
      const draft = draftOf(workload.name)
      return !cpuOk(draft.cpu) || !memOk(draft.memory) || parseEnvLines(draft.env) === null || filesBad(draft.files)
    }) || template.volumes.some((volume) => !volumeSizeOk(sizeOf(volume.name)))
  const invalid =
    !!nameError || detailBad || template.variables.some((variable) => !!variableError(variable, valueOf(variable), !!own[variable.name]))

  /** 既定から変えたところだけを、overrides にする */
  const overridesOf = (): TemplateOverrides => {
    const overrides: TemplateOverrides = { workloads: {}, volumes: {} }
    for (const workload of template.workloads) {
      const draft = draftOf(workload.name)
      const change: TemplateOverrides["workloads"][string] = {}
      if (Number(draft.cpu) !== workload.cpu) change.cpu = Number(draft.cpu)
      if (Number(draft.memory) !== workload.memory_mb) change.memory_mb = Number(draft.memory)
      const env = parseEnvLines(draft.env) ?? []
      if (env.length > 0) change.env = env
      const files = draft.files.filter((file) => file.path)
      if (files.length > 0) change.files = files
      if (Object.keys(change).length > 0) overrides.workloads[workload.name] = change
    }
    for (const volume of template.volumes) {
      if (Number(sizeOf(volume.name)) !== volume.size_mb) overrides.volumes[volume.name] = { size_mb: Number(sizeOf(volume.name)) }
    }
    return overrides
  }

  const submit = async () => {
    setBusy(true)
    setFailure("")
    const send: Record<string, string> = {}
    for (const variable of template.variables) {
      if (variable.type === "password" && !own[variable.name]) continue
      send[variable.name] = valueOf(variable)
    }
    try {
      const apply = await api.post<TemplateApply>(base + "/template-applies", {
        template_id: template.id,
        ...(template.needs_name ? { name: urlName } : {}),
        values: send,
        overrides: overridesOf(),
      })
      await refresh()
      router.push(base + "/add/template/" + template.id + "/" + apply.id)
    } catch (caught) {
      setFailure(errorText(caught))
      setBusy(false)
    }
  }

  const parts: [string, string][] = template.workloads.map((workload) => ["ワークロード", workload.name + " … " + sizeText(Number(draftOf(workload.name).cpu) || workload.cpu, Number(draftOf(workload.name).memory) || workload.memory_mb)])
  if (template.volumes.length > 0) parts.push(["ボリューム", template.volumes.map((volume) => volume.name + "(" + sizeOf(volume.name) + " MB)").join("、")])
  const services = template.workloads.flatMap((workload) => workload.ports.map((port) => workload.name + ":" + port.port))
  if (services.length > 0) parts.push(["サービス", services.join("、")])
  if (template.needs_name) parts.push(["ルート", publicUrl(config, urlName)])
  const envCount = template.workloads.reduce((total, workload) => total + (parseEnvLines(draftOf(workload.name).env)?.length ?? 0), 0)
  const fileCount = template.workloads.reduce((total, workload) => total + draftOf(workload.name).files.length, 0)
  const moreText = (template.workloads[0] ? sizeText(Number(draftOf(template.workloads[0].name).cpu) || 0, Number(draftOf(template.workloads[0].name).memory) || 0) + "、" : "") + "環境変数 " + envCount + " 件、追加の設定ファイル " + fileCount + " 件"
  return (
    <>
      <Stepper
        title="ワークロードを追加する"
        steps={TEMPLATE_STEPS.map((title, index) => ({ title, answer: index === 0 ? template.name : "", go: index === 0 ? () => router.push(base + "/add") : undefined }))}
        current={2}
      />
      <div className="wizard">
        <section className="card pad question">
          <h2 className="qtitle">{template.name} を追加します</h2>
          <p className="sub">{withoutStop(template.description)}。このまま追加できます。</p>
          {template.needs_name ? (
            <div>
              <div className="lbl">公開 URL</div>
              <div className="domain">
                <span>{config.scheme}://</span>
                <input aria-label="公開 URL の名前" value={urlName} onChange={(event) => setNameInput(event.target.value.trim().toLowerCase())} />
                <span>{"-run." + config.appDomain}</span>
              </div>
              <button className="link" onClick={() => { setSuffix(randomSuffix()); setNameInput(null) }}>
                別のランダムな名前にする
              </button>
              {nameError && <p className="err">{nameError}</p>}
            </div>
          ) : (
            <p className="notice">外には公開しません。同じプロジェクトのアプリから、サービスの接続先でつなげます。</p>
          )}
          {template.variables.map((variable) => (
            <VariableField
              key={variable.name}
              variable={variable}
              value={valueOf(variable)}
              own={!!own[variable.name]}
              onValue={(value) => setValues({ ...values, [variable.name]: value })}
              onOwn={(next) => setOwn({ ...own, [variable.name]: next })}
            />
          ))}
          <div className="panel">
            <div className="titlerow">
              <div style={{ flex: "1 1 240px" }}>
                <strong>詳しい設定</strong>
                <p className="sub">{moreText}</p>
              </div>
              <button className="btn" aria-expanded={moreOpen} onClick={() => setMoreOpen(!moreOpen)}>
                {moreOpen ? "閉じる" : "変える"}
              </button>
            </div>
            {moreOpen && (
              <>
                {template.workloads.map((workload) => {
                  const draft = draftOf(workload.name)
                  const envBad = parseEnvLines(draft.env) === null
                  return (
                    <div key={workload.name} style={{ display: "flex", flexDirection: "column", gap: 12 }} role="group" aria-label={workload.name + " の詳しい設定"}>
                      {template.workloads.length > 1 && <strong>{workload.name}</strong>}
                      <SizeBox cpu={draft.cpu} memory={draft.memory} onChange={(cpu, memory) => putDraft(workload.name, { cpu, memory })} />
                      <label>
                        環境変数
                        <textarea
                          rows={4}
                          className="mono"
                          value={draft.env}
                          onChange={(event) => putDraft(workload.name, { env: event.target.value })}
                          onDrop={(event) => readDropped(event, (text) => putDraft(workload.name, { env: (draft.env ? draft.env + "\n" : "") + text.trim() }))}
                          onDragOver={(event) => event.preventDefault()}
                          placeholder="名前=値 を 1 行ずつ。.env をドロップしても読み込みます"
                        />
                      </label>
                      {envBad && <p className="err">「名前=値」の形になっていない行があります。</p>}
                      <p className="sub">
                        パスワードやデータベースの接続先は自動で入るので、ここに書かなくて大丈夫です。
                        {workload.env_names.length > 0 && " 自動で入る環境変数: " + workload.env_names.join("、")}
                      </p>
                      <FileEditor files={draft.files} onChange={(files) => putDraft(workload.name, { files })} />
                    </div>
                  )
                })}
                {template.volumes.length > 0 && (
                  <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                    <div className="lbl" style={{ margin: 0 }}>
                      ボリュームの大きさ
                    </div>
                    {template.volumes.map((volume) => (
                      <div key={volume.name}>
                        <label>
                          {volume.name}(MB)
                          <input className="short" inputMode="numeric" value={sizeOf(volume.name)} onChange={(event) => setVolumeSizes({ ...volumeSizes, [volume.name]: event.target.value.trim() })} />
                        </label>
                        {!volumeSizeOk(sizeOf(volume.name)) && <p className="err">1024 の倍数で、1024 〜 5120 の数字で入れてください。</p>}
                      </div>
                    ))}
                  </div>
                )}
              </>
            )}
          </div>
          <div>
            <div className="lbl">作るもの</div>
            <table>
              <tbody>
                {parts.map(([key, value]) => (
                  <tr key={key}>
                    <th scope="row">{key}</th>
                    <td style={{ overflowWrap: "anywhere" }}>{value}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {failure && <ErrorLine>{failure}</ErrorLine>}
          <div className="actions">
            <Link className="btn" href={base + "/add"}>
              戻る
            </Link>
            <span style={{ flex: 1 }} />
            <button className="btn primary" disabled={invalid || busy} onClick={submit}>
              この内容で追加する
            </button>
          </div>
        </section>
      </div>
    </>
  )
}
