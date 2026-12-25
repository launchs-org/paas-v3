"use client"

// ログのタブ(v2 と同じ): コンテナを選ぶ印と、端末のような黒いログ

import { useState } from "react"
import { useApi } from "@/lib/hooks"
import { LogView, type TabProps } from "@/features/workloads/tabs"

/** ログのタブ */
export function LogsTab({ projectId, workload }: TabProps) {
  const base = "/projects/" + projectId + "/workloads/" + workload.id
  const { data } = useApi<{ items: { id: string }[] }>(base + "/instances")
  const [picked, setPicked] = useState("")
  const items = data?.items ?? []
  return (
    <>
      <div className="chips" role="group" aria-label="コンテナ">
        <button className="btn chip" aria-pressed={picked === ""} onClick={() => setPicked("")}>
          すべて
        </button>
        {items.map((item) => (
          <button key={item.id} className="btn chip" aria-pressed={picked === item.id} onClick={() => setPicked(item.id)}>
            {item.id.slice(-5)}
          </button>
        ))}
      </div>
      <LogView key={picked} path={base + "/logs" + (picked ? "?instance=" + encodeURIComponent(picked) : "")} />
    </>
  )
}
