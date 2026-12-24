"use client"

// 状態を数秒ごとに読み直す読み取り。画面が裏にある間は読まない(SWR の既定: refreshWhenHidden=false)。

import useSWR, { useSWRConfig, type SWRConfiguration } from "swr"
import { api } from "./api"

/** 読み直す間隔(ミリ秒) */
export const POLL_MS = 4000

/** API を読む。path が null なら読まない。数秒ごとに読み直す */
export function useApi<T>(path: string | null, options: SWRConfiguration<T> = {}) {
  return useSWR<T>(path ? "/api/v1" + path : null, () => api.get<T>(path as string), {
    refreshInterval: POLL_MS,
    revalidateOnFocus: true,
    shouldRetryOnError: false,
    ...options,
  })
}

/** 変えたあとに、そのプロジェクトの読み取りをすべて読み直す関数を返す */
export function useRefresh(projectId?: string) {
  const { mutate } = useSWRConfig()
  return () => {
    const prefix = projectId ? "/api/v1/projects/" + projectId : "/api/v1/"
    return mutate((key) => typeof key === "string" && (key.startsWith(prefix) || key === "/api/v1/quota" || key === "/api/v1/projects"))
  }
}
