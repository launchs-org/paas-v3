"use client"

// ルート(公開 URL ごとに、どのパスをどのワークロードに届けるか)の画面

import { useState } from "react"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { publicUrl, useAppConfig } from "@/components/Providers"
import { CopyButton, ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { hostNameOk, randomHostName } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Route, Service } from "@/lib/types"
import { AccessLogTab } from "./AccessLogs"

/** 届け先にできるサービス(HTTP のもの)の、選ぶ値と文 */
export function targetsOf(services: Service[]): { key: string; text: string; workloadId: string; port: string }[] {
  return services
    .filter((service) => service.protocol === "http")
    .map((service) => ({
      key: service.workload_id + ":" + service.name,
      text: service.workload_name + "(ポート " + service.port + ")",
      workloadId: service.workload_id,
      port: service.name,
    }))
}

/** パスの決まりの文。誤りが無ければ空 */
function pathError(path: string, existing: string[]): string {
  if (!/^[/][A-Za-z0-9._~/-]*$/.test(path)) return "/ で始めて、英数字と - . _ ~ / で入れてください。"
  if (existing.includes(path)) return "同じ URL とパスのルートがもうあります。"
  return ""
}

/** ルートを作る窓か、パスを足す窓 */
export function RouteDialog({ projectId, routes, targets, host, onClose }: { projectId: string; routes: Route[]; targets: ReturnType<typeof targetsOf>; host?: Route; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const config = useAppConfig()
  // 新しい公開 URL の名前は、ランダムに払い出す(自分で書きかえてもよい)。
  const [hostName, setHostName] = useState(() => (host ? "" : randomHostName("app")))
  const [path, setPath] = useState(host ? "" : "/")
  const [target, setTarget] = useState(targets[0]?.key ?? "")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const hostError = host ? "" : !hostNameOk(hostName) ? "小文字の英数字とハイフンで入れてください。" : routes.some((route) => route.name === hostName) ? "この公開 URL はもう使われています。" : ""
  const pathText = pathError(path, host ? host.paths.map((item) => item.path) : [])
  const chosen = targets.find((item) => item.key === target)
  const bad = !!hostError || !!pathText || !chosen || (!host && !hostName)
  const title = host ? "パスを追加する" : "新しいルート"
  return (
    <Dialog label={title} onClose={onClose}>
      <h2>{title}</h2>
      {host ? (
        <p>{host.url.replace(/\/$/, "")} に足します。</p>
      ) : (
        <>
          <div>
            <div className="lbl">公開 URL</div>
            <div className="domain">
              <span>{config.scheme}://</span>
              <input aria-label="公開 URL の名前" value={hostName} onChange={(event) => setHostName(event.target.value.trim().toLowerCase())} placeholder="yui-api" />
              <span>{"-run." + config.appDomain}</span>
            </div>
          </div>
          <button className="link" onClick={() => setHostName(randomHostName("app"))}>
            別のランダムな名前にする
          </button>
          {hostName && hostError && <ErrorLine>{hostError}</ErrorLine>}
        </>
      )}
      <label>
        {host ? "パス" : "最初のパス"}
        <input value={path} onChange={(event) => setPath(event.target.value.trim())} placeholder="/api" />
      </label>
      <p className="sub">{host ? "/api にすると、/api で始まる呼びかけが、この届け先に届きます。" : "ふつうは / のままで大丈夫です。パスはあとから足せます。"}</p>
      {path && pathText && <ErrorLine>{pathText}</ErrorLine>}
      <label>
        届け先のワークロード
        <select style={{ width: "100%", maxWidth: "none" }} value={target} onChange={(event) => setTarget(event.target.value)}>
          {targets.map((item) => (
            <option key={item.key} value={item.key}>
              {item.text}
            </option>
          ))}
        </select>
      </label>
      {targets.length === 0 && <p className="notice">届け先にできるワークロードがありません。HTTP のポートが要ります。サービスのタブで足してください。</p>}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={bad || busy}
          onClick={async () => {
            if (!chosen) return
            setBusy(true)
            try {
              if (host) await api.post("/projects/" + projectId + "/routes/" + host.name + "/paths", { path, workload_id: chosen.workloadId, port: chosen.port })
              else await api.post("/projects/" + projectId + "/routes", { name: hostName, path, workload_id: chosen.workloadId, port: chosen.port })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          {host ? "追加する" : "作る"}
        </button>
      </div>
    </Dialog>
  )
}

/** 公開 URL 1 つ分の枠 */
function HostCard({ projectId, route, targets }: { projectId: string; route: Route; targets: ReturnType<typeof targetsOf> }) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const config = useAppConfig()
  const [tab, setTab] = useState<"paths" | "logs">("paths")
  const [adding, setAdding] = useState(false)
  const url = route.url.replace(/\/$/, "") || publicUrl(config, route.name)

  const failWith = (title: string) => async (caught: unknown) => {
    await dialogs.alert(title, errorText(caught))
  }
  const removeRoute = async () => {
    const ok = await dialogs.confirm({
      title: "ルートを削除しますか?",
      body: url + " と、その中の " + route.paths.length + " 件のパスを消します。この URL は開けなくなります。ワークロードは動いたままです。",
      label: "削除する",
    })
    if (!ok) return
    try {
      await api.del("/projects/" + projectId + "/routes/" + route.name)
      await refresh()
    } catch (caught) {
      await failWith("削除できませんでした")(caught)
    }
  }
  return (
    <section className="card">
      <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center", padding: "14px 16px" }}>
        <a href={url} target="_blank" rel="noopener noreferrer" style={{ fontSize: 18, fontWeight: 700, flex: "1 1 280px", overflowWrap: "anywhere" }}>
          {url}
        </a>
        <CopyButton text={url} ariaLabel={url + " をコピー"} />
        <button className="btn danger" aria-label={url + " を削除"} onClick={removeRoute}>
          ルートを削除する
        </button>
      </div>
      <div className="itabs" role="group" aria-label={url + " の表示"}>
        <button className="itab" aria-pressed={tab === "paths"} onClick={() => setTab("paths")}>
          {"パス(" + route.paths.length + ")"}
        </button>
        <button className="itab" aria-pressed={tab === "logs"} onClick={() => setTab("logs")}>
          アクセスログ
        </button>
      </div>
      {tab === "paths" && (
        <div className="rlist">
          <div className="rhead">
            <span>パス</span>
            <span>届け先のワークロード</span>
            <span />
          </div>
          {route.paths.map((item) => {
            const current = item.workload_id + ":" + item.port
            const known = targets.some((target) => target.key === current)
            return (
              <div className="rrow" key={item.id}>
                <code>{item.path}</code>
                <select
                  style={{ width: "100%", maxWidth: "none" }}
                  aria-label={url + item.path + " の届け先"}
                  value={current}
                  onChange={async (event) => {
                    const next = targets.find((target) => target.key === event.target.value)
                    if (!next || next.key === current) return
                    const ok = await dialogs.confirm({ title: "届け先を変えますか?", body: url + item.path + " への呼びかけが、これからは " + next.text + " に届きます。", label: "変える" })
                    if (!ok) return
                    try {
                      await api.patch("/projects/" + projectId + "/routes/" + route.name + "/paths/" + item.id, { workload_id: next.workloadId, port: next.port })
                      await refresh()
                    } catch (caught) {
                      await failWith("変えられませんでした")(caught)
                    }
                  }}
                >
                  {!known && <option value={current}>{item.workload_name + "(" + item.port + ")"}</option>}
                  {targets.map((target) => (
                    <option key={target.key} value={target.key}>
                      {target.text}
                    </option>
                  ))}
                </select>
                <button
                  className="btn danger"
                  aria-label={url + item.path + " を削除"}
                  onClick={async () => {
                    const ok = await dialogs.confirm({
                      title: "このパスを削除しますか?",
                      body: route.paths.length === 1 ? "最後のパスなので、" + url + " は開けなくなります。" : url + item.path + " への呼びかけは、残りのパスに合うものがあれば、そちらに届きます。",
                      label: "削除する",
                    })
                    if (!ok) return
                    try {
                      await api.del("/projects/" + projectId + "/routes/" + route.name + "/paths/" + item.id)
                      await refresh()
                    } catch (caught) {
                      await failWith("削除できませんでした")(caught)
                    }
                  }}
                >
                  削除
                </button>
              </div>
            )
          })}
          <div style={{ padding: "12px 16px" }}>
            <button className="btn" aria-label={url + " にパスを追加する"} onClick={() => setAdding(true)}>
              ＋ パスを追加する
            </button>
          </div>
        </div>
      )}
      {tab === "logs" && <AccessLogTab projectId={projectId} route={route} />}
      {adding && <RouteDialog projectId={projectId} routes={[route]} targets={targets} host={route} onClose={() => setAdding(false)} />}
    </section>
  )
}

/** ルート一覧の画面。only があれば、その公開 URL だけを出す(構成図のパネル) */
export function RouteList({ only }: { only?: string }) {
  const projectId = useProjectId()
  const { data, error, mutate } = useApi<{ items: Route[] }>("/projects/" + projectId + "/routes")
  const { data: services } = useApi<{ items: Service[] }>("/projects/" + projectId + "/services")
  const [form, setForm] = useState(false)
  const routes = data?.items ?? []
  const shown = only ? routes.filter((route) => route.name === only) : routes
  const targets = targetsOf(services?.items ?? [])
  return (
    <>
      {!only && (
      <>
      <div className="titlerow">
        <h1>ルート</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setForm(true)}>
          ＋ ルートを作る
        </button>
      </div>
      <div>
        <Terms items={[{ term: "route" }, { term: "url" }, { term: "http" }]} />
        <p className="sub">公開 URL ごとに、どのパスをどのワークロードに届けるかを決めます。</p>
      </div>
      </>
      )}
      {form && <RouteDialog projectId={projectId} routes={routes} targets={targets} onClose={() => setForm(false)} />}
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && routes.length === 0 && (
        <section className="card pad">
          <p className="sub">ルートはまだありません。外には何も公開していません。</p>
        </section>
      )}
      {shown.map((route) => (
        <HostCard key={route.name} projectId={projectId} route={route} targets={targets} />
      ))}
    </>
  )
}
