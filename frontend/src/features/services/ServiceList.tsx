"use client"

// サービス(同じプロジェクトの中から、ワークロードを呼ぶための窓口)の一覧と、作る窓

import Link from "next/link"
import { useState } from "react"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { Chips, CopyButton, ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { portOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId, useWorkloads } from "@/lib/project"
import type { Service, Workload } from "@/lib/types"

/** サービスを作る窓。ワークロードが決まっていれば、選ばせない */
export function ServiceDialog({ projectId, workloads, fixed, services, onClose }: { projectId: string; workloads: Workload[]; fixed?: Workload; services: Service[]; onClose: () => void }) {
  const refresh = useRefresh(projectId)
  const [workloadId, setWorkloadId] = useState(fixed?.id ?? workloads[0]?.id ?? "")
  const [port, setPort] = useState("")
  const [protocol, setProtocol] = useState<"http" | "tcp" | "udp">("http")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const portError = !portOk(port) ? "1 〜 65535 の数字で入れてください。" : services.some((service) => service.workload_id === workloadId && service.port === Number(port)) ? "このポートのサービスがもうあります。" : ""
  return (
    <Dialog label="新しいサービス" onClose={onClose}>
      <h2>新しいサービス</h2>
      {!fixed && (
        <div>
          <div className="lbl">どのワークロードを呼べるようにしますか?</div>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
            {workloads.map((item) => (
              <button key={item.id} className="btn chip" aria-pressed={item.id === workloadId} onClick={() => setWorkloadId(item.id)}>
                {item.name}
              </button>
            ))}
          </div>
        </div>
      )}
      {fixed && <p>{fixed.name + " を呼べるようにします。"}</p>}
      <label>
        ポート(アプリが待っている番号)
        <input className="short" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value.trim())} placeholder="8000" />
      </label>
      {port && portError && <ErrorLine>{portError}</ErrorLine>}
      <div>
        <div className="lbl">通信の種類</div>
        <Chips
          value={protocol}
          onPick={setProtocol}
          options={[
            { value: "http", label: "HTTP" },
            { value: "tcp", label: "TCP" },
            { value: "udp", label: "UDP" },
          ]}
        />
        <p className="sub">ブラウザや Web API なら HTTP です。公開 URL をつなげるのは HTTP だけです。</p>
      </div>
      <p className="sub">作るとスペックの新しい版ができて、ワークロードが起動し直します。</p>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={!workloadId || !!portError || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await api.post("/projects/" + projectId + "/services", { workload_id: workloadId, name: protocol + "-" + port, port: Number(port), protocol })
              await refresh()
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
              setBusy(false)
            }
          }}
        >
          作る
        </button>
      </div>
    </Dialog>
  )
}

/** サービス一覧の画面 */
export function ServiceList() {
  const projectId = useProjectId()
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const { data, error, mutate } = useApi<{ items: Service[] }>("/projects/" + projectId + "/services")
  const { data: workloads } = useWorkloads()
  const [form, setForm] = useState(false)
  const items = data?.items ?? []

  const remove = async (service: Service) => {
    const label = service.workload_name + ":" + service.port
    if (service.used_by_routes.length > 0) {
      await dialogs.alert(
        "まだ削除できません",
        service.used_by_routes.map((use) => use.host + use.path).join("、") + " がこのサービスを使っています。先にルートのタブで、そのパスを削除するか、届け先を変えてください。",
      )
      return
    }
    const ok = await dialogs.confirm({ title: label + " を削除しますか?", body: "ほかのワークロードから呼べなくなります。スペックの新しい版ができて、起動し直します。", label: "削除する" })
    if (!ok) return
    try {
      await api.del("/projects/" + projectId + "/services/" + service.workload_id + "/" + encodeURIComponent(service.name))
      await refresh()
    } catch (caught) {
      await dialogs.alert("削除できませんでした", errorText(caught))
    }
  }

  return (
    <>
      <div className="titlerow">
        <h1>サービス</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setForm(true)} disabled={(workloads?.items.length ?? 0) === 0}>
          ＋ サービスを作る
        </button>
      </div>
      <div>
        <Terms items={[{ term: "service" }, { term: "dns", label: "内部の名前とは" }, { term: "port" }]} />
        <p className="sub">同じプロジェクトの中から、ワークロードを呼ぶための窓口です。インターネットからは開けません。</p>
      </div>
      {form && <ServiceDialog projectId={projectId} workloads={workloads?.items ?? []} services={items} onClose={() => setForm(false)} />}
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && items.length === 0 && (
        <section className="card pad">
          <p className="sub">サービスはまだありません。</p>
        </section>
      )}
      {items.length > 0 && (
        <section className="card">
          <div style={{ overflowX: "auto" }}>
            <table className="wide">
              <thead>
                <tr>
                  <th scope="col">ワークロード</th>
                  <th scope="col">内部の接続先</th>
                  <th scope="col">種類</th>
                  <th scope="col">公開 URL</th>
                  <th scope="col">操作</th>
                </tr>
              </thead>
              <tbody>
                {items.map((service) => (
                  <tr key={service.workload_id + service.name}>
                    <th scope="row">
                      <Link className="link" href={"/projects/" + projectId + "/workloads/" + service.workload_id + "?tab=net"}>
                        {service.workload_name}
                      </Link>
                    </th>
                    <td style={{ overflowWrap: "anywhere" }}>
                      <code>{service.address}</code>
                    </td>
                    <td>{service.protocol.toUpperCase()}</td>
                    <td style={{ overflowWrap: "anywhere" }}>{service.used_by_routes.map((use) => use.host + use.path).join("、") || "なし"}</td>
                    <td>
                      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                        <CopyButton text={service.address} ariaLabel={service.workload_name + ":" + service.port + " の接続先をコピー"} />
                        <button className="btn danger" aria-label={service.workload_name + ":" + service.port + " を削除"} onClick={() => remove(service)}>
                          削除
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </>
  )
}
