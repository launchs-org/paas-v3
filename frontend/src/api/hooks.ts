// 読み出しの部品。数秒ごとに読み直し、画面が裏にある間は読まない。

import useSWR, { useSWRConfig, type SWRConfiguration } from 'swr'
import { api } from './client'

/** 読み直す間隔(ミリ秒) */
export const POLL_MS = 4000

/** API を読む。path が null なら読まない */
export function useApi<T>(path: string | null, options: SWRConfiguration<T> = {}) {
  return useSWR<T>(path ? '/api/v1' + path : null, () => api.get<T>(path as string), {
    refreshInterval: POLL_MS,
    revalidateOnFocus: true,
    shouldRetryOnError: false,
    keepPreviousData: false,
    ...options,
  })
}

/** 変えたあとに、そのプロジェクトの読み取りと、全体の一覧を読み直す関数を返す */
export function useRefresh(projectId?: string) {
  const { mutate } = useSWRConfig()
  return () => {
    const prefix = projectId ? '/api/v1/projects/' + projectId : '/api/v1/'
    return mutate((key) => typeof key === 'string' && (key.startsWith(prefix) || key === '/api/v1/quota' || key === '/api/v1/projects'))
  }
}
