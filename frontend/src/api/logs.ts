// ログの読み出し。直近 24 時間を、新しい方から 500 行まで持つ。

import useSWR from 'swr'
import { api } from './client'
/** 追っている間にログを読み直す間隔(ミリ秒) */
const LOG_POLL_MS = 1500
import type { LogEntry, LogPage } from './types'

async function fetchRecent(path: string): Promise<LogEntry[]> {
  const since = new Date(Date.now() - 24 * 3600 * 1000).toISOString()
  let cursor: string | null = null
  let all: LogEntry[] = []
  for (let page = 0; page < 8; page++) {
    const query = new URLSearchParams({ limit: '500', since })
    if (cursor) query.set('cursor', cursor)
    const result: LogPage = await api.get<LogPage>(path + (path.includes('?') ? '&' : '?') + query.toString())
    all = all.concat(result.items)
    cursor = result.next_cursor
    if (!cursor) break
  }
  return all.slice(-500)
}

/** path(ログの API)を読む。live が false の間は、読み直さない */
export function useRecentLogs(path: string | null, live: boolean) {
  return useSWR(path ? '/api/v1' + path + '#recent' : null, () => fetchRecent(path as string), {
    refreshInterval: live ? LOG_POLL_MS : 0,
    // 既定の 2 秒のままだと、短い間隔の読み直しが捨てられる。
    dedupingInterval: LOG_POLL_MS / 2,
    shouldRetryOnError: false,
  })
}

/** 保存されている直近 7 日のログを、古い順に読む(10 万行まで) */
export async function fetchAll(path: string): Promise<LogEntry[]> {
  const since = new Date(Date.now() - 7 * 24 * 3600 * 1000).toISOString()
  let cursor: string | null = null
  let all: LogEntry[] = []
  for (let page = 0; page < 10; page++) {
    const query = new URLSearchParams({ limit: '10000', since })
    if (cursor) query.set('cursor', cursor)
    const result: LogPage = await api.get<LogPage>(path + (path.includes('?') ? '&' : '?') + query.toString())
    all = all.concat(result.items)
    cursor = result.next_cursor
    if (!cursor) break
  }
  return all
}
