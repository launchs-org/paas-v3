"use client"

// イメージの名前からワークロードを作る画面(詳しい人向け。見本に無いので、同じ部品で作る)

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState } from "react"
import { Terms } from "@/components/Dialog"
import { publicUrl, useAppConfig } from "@/components/Providers"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine } from "@/components/ui"
import { ApiError, api, errorText } from "@/lib/api"
import { cpuOk, hostNameOk, memOk, parseEnvLines, portOk, workloadNameOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import { useProjectId, useWorkloads } from "@/lib/project"
import type { Route, Workload } from "@/lib/types"

/** イメージを入れて動かす */
export function ImageForm() {
  const router = useRouter()
  const projectId = useProjectId()
  const base = "/projects/" + projectId
  const refresh = useRefresh(projectId)
  const config = useAppConfig()
  const { data: workloads } = useWorkloads()
  const { data: routes } = useApi<{ items: Route[] }>(base + "/routes")
  const [name, setName] = useState("")
  const [image, setImage] = useState("")
  const [port, setPort] = useState("")
  const [publish, setPublish] = useState(true)
  const [host, setHost] = useState<string | null>(null)
  const [cpu, setCpu] = useState("0.25")
  const [memory, setMemory] = useState("256")
  const [env, setEnv] = useState("")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)

  const hostName = host ?? name
  const envParsed = parseEnvLines(env)
  const usesPort = port.trim() !== ""
  const nameError = !name ? "" : !workloadNameOk(name) ? "小文字の英字で始めて、英数字とハイフンで入れてください" : workloads?.items.some((item) => item.name === name) ? "この名前はもう使われています" : ""
  const hostError = !publish || !usesPort ? "" : !hostNameOk(hostName) ? "小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)" : routes?.items.some((item) => item.name === hostName) ? "この名前はすでに使われています" : ""
  const invalid =
    !name || !!nameError || !image.trim() || (usesPort && !portOk(port)) || !!hostError || (publish && usesPort && !hostName) || !cpuOk(cpu) || !memOk(memory) || envParsed === null

  const submit = async () => {
    setBusy(true)
    setFailure("")
    let created: Workload | null = null
    try {
      created = await api.post<Workload>(base + "/workloads", {
        name,
        image: image.trim(),
        cpu: Number(cpu),
        memory_mb: Number(memory),
        env: envParsed ?? [],
        ports: usesPort ? [{ name: "http", port: Number(port), protocol: "http" }] : [],
      })
      if (publish && usesPort) {
        await api.post(base + "/routes", { name: hostName, path: "/", workload_id: created.id, port: "http" })
      }
      await refresh()
      router.push(base + "/workloads/" + created.id)
    } catch (caught) {
      await refresh()
      if (created && caught instanceof ApiError) {
        setFailure("ワークロードは作れましたが、公開 URL は作れませんでした。ルートのタブで作り直してください。" + errorText(caught))
      } else setFailure(errorText(caught))
      setBusy(false)
    }
  }

  return (
    <>
      <div>
        <Link className="link" href={base + "/add"}>
          ← 追加の最初に戻る
        </Link>
      </div>
      <h1>イメージから追加する</h1>
      <section className="card pad question">
        <Terms items={[{ term: "container" }, { term: "port" }, { term: "url" }]} />
        <label>
          ワークロードの名前
          <input value={name} onChange={(event) => setName(event.target.value.trim().toLowerCase())} placeholder="my-app" />
        </label>
        {nameError && <ErrorLine>{nameError}</ErrorLine>}
        <label>
          イメージの名前
          <input value={image} onChange={(event) => setImage(event.target.value.trim())} placeholder="nginx:1.27" />
        </label>
        <p className="sub">公開されているイメージだけ使えます。タグ(:1.27 など)を付けると、版が決まります。</p>
        <label>
          待ち受けるポート(HTTP)
          <input className="short" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value.trim())} placeholder="8000" />
        </label>
        {usesPort && !portOk(port) && <ErrorLine>1 〜 65535 の数字を入れてください。</ErrorLine>}
        <p className="sub">空のままなら、ポートを持たない(通信を受けない)ワークロードになります。</p>
        {usesPort && (
          <div className="panel">
            <label style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
              <input type="checkbox" checked={publish} onChange={(event) => setPublish(event.target.checked)} />
              外に公開する
            </label>
            {publish && (
              <>
                <div className="lbl">公開 URL</div>
                <div className="domain">
                  <span>{config.scheme}://</span>
                  <input aria-label="公開 URL の名前" value={hostName} onChange={(event) => setHost(event.target.value.trim().toLowerCase())} />
                  <span>{"-run." + config.appDomain}</span>
                </div>
                {hostError && <ErrorLine>{hostError}</ErrorLine>}
                {hostName && !hostError && <p className="sub">{publicUrl(config, hostName)}</p>}
              </>
            )}
          </div>
        )}
        <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => { setCpu(nextCpu); setMemory(nextMemory) }} />
        <label>
          環境変数
          <textarea className="mono" rows={4} value={env} onChange={(event) => setEnv(event.target.value)} placeholder="名前=値 を 1 行ずつ" />
        </label>
        {envParsed === null && <ErrorLine>「名前=値」の形になっていない行があります。</ErrorLine>}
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
    </>
  )
}
