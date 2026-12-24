"use client"

// プロジェクトの一覧と、新しいプロジェクトを作る欄

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useEffect, useState } from "react"
import { Terms } from "@/components/Dialog"
import { ErrorLine, LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Project, Workload } from "@/lib/types"
import { takeReturn } from "@/features/github/api"

/** 一覧の 1 行。ワークロードを読んで、名前と数とようすを出す */
function ProjectRow({ project }: { project: Project }) {
  const { data } = useApi<{ items: Workload[] }>(project.status === "active" ? "/projects/" + project.id + "/workloads" : null)
  const workloads = data?.items ?? []
  const bad = workloads.some((workload) => workload.status === "problem")
  const preparing = workloads.some((workload) => workload.status === "preparing")
  let note = "すべて動いています"
  let cls = ""
  if (project.status === "creating") note = "準備しています"
  else if (project.status === "deleting") note = "削除しています"
  else if (!data) note = "読み込んでいます"
  else if (bad) {
    note = "▲ 問題があります"
    cls = "st-degraded"
  } else if (preparing) note = "準備中のものがあります"
  else if (workloads.length === 0) note = "まだ何もありません"
  return (
    <tr>
      <th scope="row">
        <Link className="link" href={"/projects/" + project.id}>
          {project.name}
        </Link>
      </th>
      <td style={{ overflowWrap: "anywhere" }}>{workloads.map((workload) => workload.name).join("、") || "なし"}</td>
      <td>{workloads.length}</td>
      <td className={cls}>{note}</td>
    </tr>
  )
}

/** プロジェクト一覧の画面 */
export function ProjectList() {
  const router = useRouter()
  const returned = useSearchParams().get("github")
  const refresh = useRefresh()
  const { data, error, mutate } = useApi<{ items: Project[] }>("/projects")
  const [adding, setAdding] = useState(false)
  const [name, setName] = useState("")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)

  // GitHub の許可から戻ってきたら、さっきの画面(プロジェクトの、リポジトリを選ぶ所)へ戻す
  useEffect(() => {
    if (!returned) return
    const path = takeReturn()
    if (path) router.replace(path + "?github=" + encodeURIComponent(returned))
  }, [returned, router])

  const create = async () => {
    setBusy(true)
    setFailure("")
    try {
      const project = await api.post<Project>("/projects", { name: name.trim() })
      await refresh()
      router.push("/projects/" + project.id)
    } catch (caught) {
      setFailure(errorText(caught))
      setBusy(false)
    }
  }

  return (
    <>
      <div className="titlerow">
        <h1>プロジェクト一覧</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setAdding(true)}>
          ＋ プロジェクトを作る
        </button>
      </div>
      <div>
        <Terms items={[{ term: "project" }]} />
        <p className="sub">プロジェクトは、一緒に使うワークロード(動かすもの)のまとまりです。</p>
      </div>
      {returned && (
        <div className={returned === "connected" ? "notice" : "fail"} role="status">
          {returned === "connected"
            ? "GitHub につながりました。プロジェクトを開いて、「ワークロードを追加する」から、リポジトリを選べます。"
            : returned === "denied"
              ? "GitHub で許可されませんでした。もう一度つなぐときは、GitHub の画面で「許可」を押してください。"
              : "GitHub につなげませんでした。もう一度試してください。"}
        </div>
      )}
      {adding && (
        <section className="card pad">
          <label>
            プロジェクトの名前
            <input value={name} onChange={(event) => setName(event.target.value)} placeholder="サークルの出欠アプリ" autoFocus />
          </label>
          {failure && <ErrorLine>{failure}</ErrorLine>}
          <div className="actions">
            <button
              className="btn"
              onClick={() => {
                setAdding(false)
                setFailure("")
              }}
            >
              やめる
            </button>
            <button className="btn primary" disabled={!name.trim() || busy} onClick={create}>
              作る
            </button>
          </div>
        </section>
      )}
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && (
        <section className="card">
          <div style={{ overflowX: "auto" }}>
            <table>
              <thead>
                <tr>
                  <th scope="col">プロジェクト</th>
                  <th scope="col">ワークロード</th>
                  <th scope="col">数</th>
                  <th scope="col">ようす</th>
                </tr>
              </thead>
              <tbody>
                {data.items.map((project) => (
                  <ProjectRow key={project.id} project={project} />
                ))}
                {data.items.length === 0 && (
                  <tr>
                    <td colSpan={4} className="sub">
                      まだプロジェクトがありません。「プロジェクトを作る」から始めます。
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </>
  )
}
