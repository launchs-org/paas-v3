// ボリュームの操作

import { api } from './client'
import type { Volume } from './types'

export function volumeApi(projectId: string) {
  const base = `/projects/${projectId}`
  const mount = (workloadId: string, name: string) => `${base}/workloads/${workloadId}/mounts/${encodeURIComponent(name)}`
  return {
    create: (body: { name: string; size_mb: number; shared: boolean }) => api.post<Volume>(base + '/volumes', body),
    grow: (volumeId: string, sizeMb: number) => api.patch(`${base}/volumes/${volumeId}`, { size_mb: sizeMb }),
    remove: (volumeId: string) => api.del(`${base}/volumes/${volumeId}`),
    attach: (workloadId: string, name: string, path: string) => api.put(mount(workloadId, name), { path }),
    detach: (workloadId: string, name: string) => api.del(mount(workloadId, name)),
  }
}
