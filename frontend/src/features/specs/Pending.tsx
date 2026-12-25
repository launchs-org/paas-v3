"use client"

// spec の一覧の「作成中」: ウィザードの下書きと、ビルドを待っている(または失敗した)もの

import Link from "next/link"
import useSWR from "swr"
import { useDialogs } from "@/components/Dialog"
import { api, errorText } from "@/lib/api"
import { ago } from "@/lib/format"
import { useApi } from "@/lib/hooks"
import { githubApi } from "@/features/github/api"
import type { DraftSummary } from "./drafts"

/** 作成中のものの枠。何も無ければ出さない */
export function Pending({ projectId }: { projectId: string }) {
  const base = "/projects/" + projectId
  const dialogs = useDialogs()
  const { data: drafts, mutate } = useApi<{ items: DraftSummary[] }>(base + "/drafts")
  const { data: links } = useSWR(["github-links", projectId], () => githubApi.list(projectId), { refreshInterval: 4000 })
  const building = (links ?? []).filter((link) => link.status !== "live")
  if ((drafts?.items.length ?? 0) === 0 && building.length === 0) return null
  const remove = async (draft: DraftSummary) => {
    const ok = await dialogs.confirm({ title: "下書きを消しますか?", body: draft.title + " の入力した内容を消します。", label: "消す" })
    if (!ok) return
    try {
      await api.del(base + "/drafts/" + draft.id)
      await mutate()
    } catch (caught) {
      await dialogs.alert("消せませんでした", errorText(caught))
    }
  }
  return (
    <section className="card">
      <div className="cardhead">
        <h2>作成中</h2>
      </div>
      <div className="cardbody">
        {building.map((link) => (
          <div className="vrow" key={link.id}>
            <strong style={{ flex: "1 1 160px" }}>{link.workload_name}</strong>
            <span className={link.status === "failed" ? "err" : "sub"}>{link.status === "failed" ? "失敗しました" : "ビルド中"}</span>
            <Link className="btn" href={base + "/add/code/" + link.id}>
              状況を見る
            </Link>
          </div>
        ))}
        {(drafts?.items ?? []).map((draft) => (
          <div className="vrow" key={draft.id}>
            <strong style={{ flex: "1 1 160px" }}>{draft.title}</strong>
            <span className="sub">{"入力の途中・" + ago(draft.updated_at)}</span>
            <Link className="btn" href={base + "/add/code?draft=" + draft.id}>
              続きから
            </Link>
            <button className="btn danger" aria-label={draft.title + " の下書きを消す"} onClick={() => remove(draft)}>
              消す
            </button>
          </div>
        ))}
      </div>
    </section>
  )
}

/** spec の枠に出す、GitHub との結び付けと、解除のボタン */
export function RepoLink({ projectId, specId }: { projectId: string; specId: string }) {
  const dialogs = useDialogs()
  const { data: links, mutate } = useSWR(["github-links", projectId], () => githubApi.list(projectId), { refreshInterval: 4000 })
  const link = links?.find((item) => item.spec_id === specId)
  if (!link) return null
  const unlink = async () => {
    const ok = await dialogs.confirm({ title: "GitHub との結び付けを解除しますか?", body: "push しても、新しい版にならなくなります。spec とワークロードは残ります。", label: "解除する" })
    if (!ok) return
    try {
      await githubApi.unlink(projectId, link.id)
      await mutate()
    } catch (caught) {
      await dialogs.alert("解除できませんでした", errorText(caught))
    }
  }
  return (
    <p className="sub">
      {"GitHub " + link.repository + "(ブランチ " + link.branch + ")に push すると、新しい版になります。 "}
      <button className="link" onClick={unlink}>
        結び付けを解除する
      </button>
    </p>
  )
}
