// ウィザードの下書き。入力が止まるたびに backend に保存するので、画面を閉じても続きから始められる。

import { useEffect, useRef } from "react"
import { api } from "@/api/client"

/** 下書きの一覧の 1 件 */
export interface DraftSummary {
  id: string
  title: string
  updated_at: string
}

/** 入力が止まってから保存するまで(ミリ秒) */
const SAVE_DELAY_MS = 800

/** 下書きの自動保存と読み戻し。active が false の間は保存しない */
export function useDraft<T extends object>({ projectId, draftId, active, title, state, restore }: {
  projectId: string
  draftId: string
  active: boolean
  title: string
  state: T
  restore: (saved: T) => void
}) {
  const base = "/projects/" + projectId + "/drafts"
  const id = useRef(draftId)
  const loading = useRef(draftId !== "")
  const saved = useRef("")
  // 保存は順番に行う(最初の保存が終わる前に次が走って、下書きが 2 つできないように)。
  const queue = useRef(Promise.resolve())
  const restoreRef = useRef(restore)
  useEffect(() => {
    restoreRef.current = restore
  })

  useEffect(() => {
    if (!draftId) return
    api
      .get<{ state: T }>(base + "/" + draftId)
      .then((draft) => restoreRef.current(draft.state))
      .catch(() => {
        // 消されていたら、最初から始める(次の保存で新しい下書きになる)
        id.current = ""
      })
      .finally(() => {
        loading.current = false
      })
  }, [base, draftId])

  const text = JSON.stringify(state)
  useEffect(() => {
    if (!active || loading.current || text === saved.current) return
    const timer = setTimeout(() => {
      queue.current = queue.current.then(async () => {
        const body = { title, state: JSON.parse(text) as T }
        try {
          if (id.current) await api.put(base + "/" + id.current, body)
          else id.current = (await api.post<DraftSummary>(base, body)).id
          saved.current = text
        } catch {
          // 保存できなくても、入力は続けられる(次の変更で、もう一度保存する)
        }
      })
    }, SAVE_DELAY_MS)
    return () => clearTimeout(timer)
  }, [active, base, text, title])

  /** 作り終えた(または消す)ときに、下書きを消す */
  return async () => {
    loading.current = true
    await queue.current
    if (id.current) await api.del(base + "/" + id.current).catch(() => {})
  }
}
