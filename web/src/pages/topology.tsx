// プロジェクトを開いたときの画面(構成図)

import { Topology } from '@/components/launchs/topology'
import { CURRENT_PROJECT_ID, jobs, projects, routes, services, volumes, workloads } from '@/lib/mock'
import { useParams, useSearchParams } from '@/lib/router'
import { NotFound } from './not-found'

export default function ProjectTopologyPage() {
  const { id } = useParams<{ id: string }>()
  const state = useSearchParams().get('state')
  const project = projects.find((item) => item.id === id)
  if (!project) return <NotFound />
  const own = project.id === CURRENT_PROJECT_ID
  return (
    <Topology
      key={project.id}
      projectId={project.id}
      workloads={own ? workloads : []}
      routes={own ? routes : []}
      volumes={own ? volumes : []}
      services={own ? services : []}
      jobs={own ? jobs : []}
      initialPhase={state === 'loading' ? 'loading' : state === 'error' ? 'error' : 'ready'}
    />
  )
}
