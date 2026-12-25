"use client"

// spec をワークロードとして起動する窓: 名前、大きさ、台数、公開 URL、ボリューム

import { useRouter } from "next/navigation"
import { useState } from "react"
import { Dialog } from "@/components/Dialog"
import { useAppConfig } from "@/components/Providers"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { cpuOk, hostNameOk, memOk, randomHostName, workloadNameOk } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Volume, Workload } from "@/lib/types"
import type { SpecTemplate } from "./api"

/** 起動の窓 */
export function LaunchDialog({ projectId, spec, onClose }: { projectId: string; spec: SpecTemplate; onClose: () => void }) {
  const router = useRouter()
  const config = useAppConfig()
  const refresh = useRefresh(projectId)
  const base = "/projects/" + projectId
  const { data: volumes } = useApi<{ items: Volume[] }>(spec.data_paths.length > 0 ? base + "/volumes" : null)
  const [name, setName] = useState(spec.workloads.length === 0 ? spec.name : spec.name + "-" + (spec.workloads.length + 1))
  const [cpu, setCpu] = useState("0.25")
  const [memory, setMemory] = useState("256")
  const [count, setCount] = useState(1)
  const [host, setHost] = useState("")
  const [chosen, setChosen] = useState<Record<string, string>>({})
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const web = spec.ports.find((port) => port.protocol === "http")
  const single = spec.data_paths.length > 0
  const bad = !workloadNameOk(name) || !cpuOk(cpu) || !memOk(memory) || (host !== "" && !hostNameOk(host)) || spec.data_paths.some((path) => !chosen[path])

  const launch = async () => {
    setBusy(true)
    setFailure("")
    try {
      const created = await api.post<Workload>(base + "/specs/" + spec.id + "/launch", { name, cpu: Number(cpu), memory_mb: Number(memory), count: single ? 1 : count, volumes: chosen })
      if (host && web) {
        await api.post(base + "/routes", { name: host, path: "/", workload_id: created.id, port: web.name })
      }
      await refresh()
      router.push(base + "/workloads/" + created.id)
    } catch (caught) {
      await refresh()
      setFailure(errorText(caught))
      setBusy(false)
    }
  }
  return (
    <Dialog label="起動する" onClose={onClose}>
      <h2>{spec.name + " を起動する"}</h2>
      <label>
        ワークロードの名前
        <input value={name} onChange={(event) => setName(event.target.value.trim().toLowerCase())} />
      </label>
      {!workloadNameOk(name) && <ErrorLine>小文字の英字で始めて、英数字とハイフンで入れてください。</ErrorLine>}
      <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => { setCpu(nextCpu); setMemory(nextMemory) }} />
      <div>
        <div className="lbl">台数</div>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }} role="group" aria-label="台数">
          {[1, 2, 3, 4, 5].map((value) => (
            <button key={value} className="btn chip" aria-pressed={(single ? 1 : count) === value} disabled={single && value > 1} onClick={() => setCount(value)}>
              {value + " 台"}
            </button>
          ))}
        </div>
      </div>
      {spec.data_paths.map((path) => (
        <label key={path}>
          {path + " に使うボリューム"}
          <select value={chosen[path] ?? ""} onChange={(event) => setChosen({ ...chosen, [path]: event.target.value })}>
            <option value="">選んでください</option>
            {(volumes?.items ?? []).map((volume) => (
              <option key={volume.id} value={volume.name}>
                {volume.name}
              </option>
            ))}
          </select>
        </label>
      ))}
      {single && volumes && volumes.items.length === 0 && <p className="notice">先に、ボリュームのタブでボリュームを作ってください。</p>}
      {web && (
        <button className="link" onClick={() => setHost(randomHostName(name))}>
          ランダムな公開 URL を入れる
        </button>
      )}
      {web && (
        <label>
          公開 URL(空なら公開しない)
          <span className="domain">
            <span>{config.scheme}://</span>
            <input aria-label="公開 URL の名前" value={host} onChange={(event) => setHost(event.target.value.trim().toLowerCase())} />
            <span>{"-run." + config.appDomain}</span>
          </span>
        </label>
      )}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button className="btn primary" disabled={bad || busy} onClick={launch}>
          起動する
        </button>
      </div>
    </Dialog>
  )
}
