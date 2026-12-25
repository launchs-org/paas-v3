"use client"

// スケーリングのタブ: 台数を変える、今動いているコンテナ、台数や状態の移り変わり

import { useState } from "react"
import { useDialogs } from "@/components/Dialog"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { ago, cpuOk, memOk, sizeText, STATUS_VIEW } from "@/lib/format"
import { useApi, useRefresh } from "@/lib/hooks"
import type { TabProps } from "./tabs"

/** 動いているコンテナ 1 つ */
interface Instance {
  id: string
  spec_version: number
  state: "starting" | "running" | "failed" | "terminated"
  restarts: number
  started_at: string | null
}

/** 状態の移り変わりと、終わったコンテナ */
interface History {
  events: { time: string; status: string; ready_count: number; count: number | null; spec_version: number }[]
  exits: { instance: string; finished_at: string; exit_code: number | null; reason: string }[]
}

/** コンテナの状態の文 */
const INSTANCE_STATES: Record<Instance["state"], string> = { starting: "起動中", running: "稼働中", failed: "失敗しました", terminated: "終わりました" }

/** 基盤の状態の名前を、画面の文にする */
function statusLabel(status: string): string {
  if (status === "progressing") return STATUS_VIEW.preparing.label
  if (status === "degraded" || status === "failed") return STATUS_VIEW.problem.label
  return STATUS_VIEW[status]?.label ?? status
}

/** 台数を選んで変える枠 */
function CountCard({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const [picked, setPicked] = useState<number | null>(null)
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const count = picked ?? workload.count
  // 専有のボリュームは 1 台しか使えないので、つないでいるときは増やせないことがある(断る判断は基盤がする)。
  return (
    <section className="card">
      <div className="cardhead">
        <h2>台数</h2>
      </div>
      <div className="cardbody">
        <p className="sub">{"稼働中: " + workload.ready_count + " / " + workload.count + " 台。0 台にすると止まります。"}</p>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }} role="group" aria-label="台数">
          {[0, 1, 2, 3, 4, 5].map((value) => (
            <button key={value} className="btn chip" aria-pressed={count === value} onClick={() => setPicked(value)}>
              {value + " 台"}
            </button>
          ))}
        </div>
        {workload.mounts.length > 0 && <p className="sub">ボリュームをつないでいるときは、2 台以上にできないことがあります。</p>}
        {failure && <ErrorLine>{failure}</ErrorLine>}
        <div>
          <button
            className="btn primary"
            disabled={busy || count === workload.count}
            onClick={async () => {
              setBusy(true)
              setFailure("")
              try {
                await api.put("/projects/" + projectId + "/workloads/" + workload.id + "/count", { count })
                await refresh()
                setPicked(null)
              } catch (caught) {
                setFailure(errorText(caught))
              }
              setBusy(false)
            }}
          >
            台数を変える
          </button>
        </div>
      </div>
    </section>
  )
}

/** 1 台の大きさを変える枠 */
function SizeCard({ projectId, workload }: TabProps) {
  const refresh = useRefresh(projectId)
  const dialogs = useDialogs()
  const [picked, setPicked] = useState<{ cpu: string; memory: string } | null>(null)
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const cpu = picked?.cpu ?? String(workload.cpu)
  const memory = picked?.memory ?? String(workload.memory_mb)
  const changed = Number(cpu) !== workload.cpu || Number(memory) !== workload.memory_mb
  const save = async () => {
    const ok = await dialogs.confirm({ title: "大きさを変えますか?", body: sizeText(workload.cpu, workload.memory_mb) + " → " + sizeText(Number(cpu), Number(memory)) + "。ワークロードは起動し直します。", label: "変える" })
    if (!ok) return
    setBusy(true)
    setFailure("")
    try {
      await api.patch("/projects/" + projectId + "/workloads/" + workload.id, { cpu: Number(cpu), memory_mb: Number(memory) })
      await refresh()
      setPicked(null)
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setBusy(false)
  }
  return (
    <section className="card">
      <div className="cardhead">
        <h2>大きさ</h2>
      </div>
      <div className="cardbody">
        <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => setPicked({ cpu: nextCpu, memory: nextMemory })} />
        {failure && <ErrorLine>{failure}</ErrorLine>}
        <div>
          <button className="btn primary" disabled={busy || !changed || !cpuOk(cpu) || !memOk(memory)} onClick={save}>
            大きさを変える
          </button>
        </div>
      </div>
    </section>
  )
}

/** スケーリングのタブ */
export function ScaleTab({ projectId, workload }: TabProps) {
  const path = "/projects/" + projectId + "/workloads/" + workload.id
  const { data: instances } = useApi<{ items: Instance[] }>(path + "/instances")
  const { data: history } = useApi<History>(path + "/history")
  return (
    <>
      <CountCard projectId={projectId} workload={workload} />
      <SizeCard projectId={projectId} workload={workload} />
      <section className="card">
        <div className="cardhead">
          <h2>コンテナ</h2>
        </div>
        <div className="cardbody">
          {!instances && <Loading />}
          {instances && instances.items.length === 0 && <p className="sub">動いているコンテナはありません。</p>}
          {instances && instances.items.length > 0 && (
            <div className="scrollx">
              <table>
                <thead>
                  <tr>
                    <th scope="col">名前</th>
                    <th scope="col">状態</th>
                    <th scope="col">版</th>
                    <th scope="col">起動し直した回数</th>
                    <th scope="col">始まった時刻</th>
                  </tr>
                </thead>
                <tbody>
                  {instances.items.map((instance) => (
                    <tr key={instance.id}>
                      <td>
                        <code>{instance.id}</code>
                      </td>
                      <td>{INSTANCE_STATES[instance.state] ?? instance.state}</td>
                      <td>{"v" + instance.spec_version}</td>
                      <td>{instance.restarts + " 回"}</td>
                      <td>{instance.started_at ? ago(instance.started_at) : ""}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </section>
      <section className="card">
        <div className="cardhead">
          <h2>いつ落ちて、いつ直ったか</h2>
        </div>
        <div className="cardbody">
          {!history && <Loading />}
          {history && history.events.length === 0 && history.exits.length === 0 && <p className="sub">まだ記録はありません。</p>}
          <ul className="events">
            {history?.events.map((event, index) => (
              <li key={"event" + index}>
                <span className="when">{ago(event.time)}</span>
                <strong>{statusLabel(event.status)}</strong>
                <span className="sub">{event.ready_count + " / " + (event.count ?? 0) + " 台・v" + event.spec_version}</span>
              </li>
            ))}
          </ul>
          {history && history.exits.length > 0 && (
            <>
              <div className="lbl">終わったコンテナ</div>
              <ul className="events">
                {history.exits.map((exit, index) => (
                  <li key={"exit" + index}>
                    <span className="when">{ago(exit.finished_at)}</span>
                    <code>{exit.instance}</code>
                    <span className="sub">{exit.reason + (exit.exit_code === null ? "" : "(終了コード " + exit.exit_code + ")")}</span>
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>
      </section>
    </>
  )
}
