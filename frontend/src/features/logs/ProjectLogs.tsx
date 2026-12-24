"use client"

// プロジェクト全体のログ(見本の log)。ワークロードで絞れる

import { useState } from "react"
import { Terms } from "@/components/Dialog"
import { useProjectId, useWorkloads } from "@/lib/project"
import { LogView } from "@/features/workloads/tabs"

/** ログの画面 */
export function ProjectLogs() {
  const projectId = useProjectId()
  const { data } = useWorkloads()
  const [picked, setPicked] = useState("")
  const workloads = data?.items ?? []
  const names = Object.fromEntries(workloads.map((workload) => [workload.id, workload.name]))
  const path = "/projects/" + projectId + "/logs" + (picked ? "?workload_id=" + picked : "")
  return (
    <>
      <h1>ログ</h1>
      <Terms items={[{ term: "log" }]} />
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        <button className="btn chip" aria-pressed={picked === ""} onClick={() => setPicked("")}>
          {(picked === "" ? "✓ " : "") + "すべて"}
        </button>
        {workloads.map((workload) => (
          <button key={workload.id} className="btn chip" aria-pressed={picked === workload.id} onClick={() => setPicked(workload.id)}>
            {(picked === workload.id ? "✓ " : "") + workload.name}
          </button>
        ))}
      </div>
      <LogView key={path} path={path} names={names} />
    </>
  )
}
