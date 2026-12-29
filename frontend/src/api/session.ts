// ログインしている人と、画面の設定

import { useApi } from './hooks'
import type { Project, Quota, User } from './types'

/** ログインしている人 */
export function useUser() {
  return useApi<User>('/auth/me', { refreshInterval: 60000 })
}

/** 公開 URL の組み立てと、登録のしかた */
export function useAuthConfig() {
  return useApi<{ signup_mode: 'open' | 'invite'; app_domain: string; url_scheme: string; turnstile_site_key: string }>('/auth/config', { refreshInterval: 0, revalidateOnFocus: false })
}

/** 自分のプロジェクトの一覧 */
export function useProjects() {
  return useApi<{ items: Project[] }>('/projects', { refreshInterval: 10000 })
}

/** 自分の上限と使っている量 */
export function useQuota() {
  return useApi<Quota>('/quota', { refreshInterval: 10000 })
}

/** 公開 URL の host の後ろ(例: -run.example.com) */
export function useHostSuffix() {
  const { data } = useAuthConfig()
  return '-run.' + (data?.app_domain ?? '')
}
