import { api } from '@/api/client'

export type TokenScope = 'read' | 'write'

/** API トークン 1 つ。値(token)は、発行の応答にだけ入る */
export interface ApiToken {
  id: string
  name: string
  prefix: string
  scope: TokenScope
  project_ids: string[]
  expires_at: string | null
  last_used_at: string | null
  created_at: string
  token?: string
}

/** 権限の指定。expires_in_days の 0 は無期限 */
export interface TokenGrant {
  scope: TokenScope
  project_ids: string[]
  expires_in_days: number
}

/** 許可を待っている CLI */
export interface CliAuthorization {
  user_code: string
  client_name: string
  ip: string
  expires_at: string
}

export const tokensApi = {
  issue: (name: string, grant: TokenGrant) => api.post<ApiToken>('/api-tokens', { name, ...grant }),
  revoke: (id: string) => api.del(`/api-tokens/${id}`),
  approve: (code: string, grant: TokenGrant) => api.post<void>(`/cli/authorizations/${encodeURIComponent(code)}/approve`, grant),
  deny: (code: string) => api.post<void>(`/cli/authorizations/${encodeURIComponent(code)}/deny`),
}
