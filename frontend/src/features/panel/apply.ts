// パネルで直した内容の反映。spec があるワークロードは spec を直す(同じ spec を使うものにも反映される)。

import { useDialogs } from "@/components/Dialog"
import { api, errorText } from "@/lib/api"
import { useApi, useRefresh } from "@/lib/hooks"
import type { Workload } from "@/lib/types"
import type { SpecTemplate } from "@/features/specs/api"

/** このワークロードが使っている spec(無ければ undefined) */
export function useSpecOf(projectId: string, workloadId: string): SpecTemplate | undefined {
  const { data } = useApi<{ items: SpecTemplate[] }>("/projects/" + projectId + "/specs")
  return data?.items.find((spec) => spec.workloads.some((used) => used.id === workloadId))
}

/** 変えた内容を、差分を見せて確かめてから反映する。反映できたら true */
export function useApply(projectId: string, workload: Workload) {
  const dialogs = useDialogs()
  const refresh = useRefresh(projectId)
  const spec = useSpecOf(projectId, workload.id)
  return async (change: Record<string, unknown>, diff: string[]) => {
    const base = "/projects/" + projectId
    // 自動の入れ替えを止めているもの(古い版に戻した)は、このワークロードだけを直す。
    const follows = spec?.workloads.find((used) => used.id === workload.id)?.follow
    const others = follows ? (spec?.workloads ?? []).filter((used) => used.follow && used.id !== workload.id) : []
    const shared = others.length > 0 ? " 同じ spec を使っている " + others.map((used) => used.name).join("、") + " も変わります。" : ""
    const ok = await dialogs.confirm({ title: "反映しますか?", body: diff.join(" / ") + "。起動し直します。" + shared, label: "反映する" })
    if (!ok) return false
    try {
      if (spec && follows) {
        const result = await api.patch<{ failed: string[] }>(base + "/specs/" + spec.id, change)
        if (result.failed.length > 0) await dialogs.alert("反映できないものがありました", result.failed.join("、"))
      } else {
        await api.patch(base + "/workloads/" + workload.id, change)
      }
      await refresh()
      return true
    } catch (caught) {
      await dialogs.alert("反映できませんでした", errorText(caught))
      return false
    }
  }
}
