// 公開 URL の操作

import { api } from './client'
import type { Route } from './types'

/** 届け先(port はポートの名前) */
export interface RouteTarget {
  workload_id: string
  port: string
}

/** 公開 URL を作る本文。名前は backend が決める。alias は、足す名前(空なら足さない) */
export interface NewRoute extends RouteTarget {
  path: string
  alias: string
}

export function routeApi(projectId: string) {
  const base = `/projects/${projectId}/routes`
  const one = (name: string) => `${base}/${encodeURIComponent(name)}`
  return {
    create: (body: NewRoute) => api.post<Route>(base, body),
    remove: (name: string) => api.del(one(name)),
    addPath: (name: string, body: RouteTarget & { path: string }) => api.post<Route>(one(name) + '/paths', body),
    retarget: (name: string, pathId: string, body: RouteTarget) => api.patch(`${one(name)}/paths/${pathId}`, body),
    removePath: (name: string, pathId: string) => api.del(`${one(name)}/paths/${pathId}`),
    setAlias: (name: string, alias: string) => api.put<Route>(one(name) + '/alias', { alias }),
    removeAlias: (name: string) => api.del(one(name) + '/alias'),
  }
}

/** 利用者が足す名前(backend と同じ決まり) */
export const ALIAS_PATTERN = /^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$/
