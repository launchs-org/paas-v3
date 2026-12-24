"use client"

// テンプレートを確かめて追加する画面(見本の template)

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useMemo, useState } from "react"
import { useAppConfig, publicUrl } from "@/components/Providers"
import { ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { hostNameOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Route, TemplateApply, TemplateDetail, TemplateVariable, User } from "@/lib/types"
import { Stepper, TEMPLATE_STEPS } from "./Stepper"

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
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)

  const valueOf = (variable: TemplateVariable) => values[variable.name] ?? variable.default ?? ""
  const urlName = nameInput ?? (user ? user.user_name.toLowerCase().replace(/[^a-z0-9-]/g, "") + "-" + templateId : templateId)
  const nameError = useMemo(() => {
    if (!template?.needs_name) return ""
    if (!hostNameOk(urlName)) return "小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)"
    if (routes?.items.some((route) => route.name === urlName)) return "この名前はすでに使われています"
    return ""
  }, [template, urlName, routes])

  if (error && !template) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  if (!template) return <Loading />

  const base = "/projects/" + projectId
  const invalid =
    !!nameError || template.variables.some((variable) => !!variableError(variable, valueOf(variable), !!own[variable.name]))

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
      })
      await refresh()
      router.push(base + "/add/template/" + template.id + "/" + apply.id)
    } catch (caught) {
      setFailure(errorText(caught))
      setBusy(false)
    }
  }

  const parts: [string, string][] = [
    ["ワークロード", template.summary.workloads + " つ"],
    ["ボリューム", template.summary.volumes + " つ"],
  ]
  if (template.needs_name) parts.push(["ルート", publicUrl(config, urlName)])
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
          <p className="sub">{template.description.replace(/。$/, "")}。このまま追加できます。</p>
          {template.needs_name ? (
            <div>
              <div className="lbl">公開 URL</div>
              <div className="domain">
                <span>{config.scheme}://</span>
                <input aria-label="公開 URL の名前" value={urlName} onChange={(event) => setNameInput(event.target.value.trim().toLowerCase())} />
                <span>{"-run." + config.appDomain}</span>
              </div>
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
