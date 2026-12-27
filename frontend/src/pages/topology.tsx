// プロジェクトを開いたときの画面(構成図)

import { useApi } from '@/api/hooks'
import type { JobDef } from '@/api/jobs'
import type { Route, Service, Volume, Workload } from '@/api/types'
import { useRunningPipelines } from '@/components/launchs/running-pipelines'
import { Topology } from '@/components/launchs/topology'
import { useParams } from '@/lib/router'

export default function ProjectTopologyPage() {
  const id = useParams<{ id: string }>().id as string
  const base = `/projects/${id}`
  const workloads = useApi<{ items: Workload[] }>(base + '/workloads')
  const routes = useApi<{ items: Route[] }>(base + '/routes')
  const volumes = useApi<{ items: Volume[] }>(base + '/volumes')
  const services = useApi<{ items: Service[] }>(base + '/services')
  const jobs = useApi<{ items: JobDef[] }>(base + '/jobs')
  const pipelines = useRunningPipelines(id)
  const all = [workloads, routes, volumes, services, jobs]
  const phase = all.every((item) => item.data) ? 'ready' : all.some((item) => item.error) ? 'error' : 'loading'
  return (
    <Topology
      key={id}
      projectId={id}
      workloads={workloads.data?.items ?? []}
      routes={routes.data?.items ?? []}
      volumes={volumes.data?.items ?? []}
      services={services.data?.items ?? []}
      jobs={jobs.data?.items ?? []}
      pipelines={pipelines}
      phase={phase}
      onRetry={() => all.forEach((item) => void item.mutate())}
    />
  )
}
