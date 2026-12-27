import type { JobDef } from '@/api/jobs'
import type { RunningPipeline } from '@/components/launchs/running-pipelines'
import type { Route, Service, Volume, Workload } from '@/api/types'

/**
 * 構成図の並べ方。
 * 列は インターネット → 公開 URL → サービス → ワークロード → ボリューム の 5 つ。
 * つながっている相手の位置の平均(重心)の順に並べ替えることで、線の交差を減らす。
 * ボリュームを使うジョブは、ワークロードの列に置いてボリュームと線でつなぐ。
 * ほかのジョブと実行中のパイプライン(step を左から右へ並べる)は、列の下のエリアへ置く。
 */

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

export type EdgeKind = 'internet' | 'route' | 'mount' | 'service' | 'egress' | 'step'

export interface GraphEdge {
  id: string
  from: string
  to: string
  kind: EdgeKind
  label: string
  flow: boolean
}

export interface RouteNode {
  route: Route
  rect: Rect
  status: 'running' | 'preparing' | 'deleting'
  targetsRunning: boolean
}

export interface WorkloadNode {
  workload: Workload
  rect: Rect
}

export interface ServiceNode {
  service: Service
  rect: Rect
}

export interface VolumeNode {
  volume: Volume
  rect: Rect
  status: 'ready' | 'preparing' | 'deleting'
}

export interface JobNode {
  job: JobDef
  rect: Rect
}

export interface PipelineNode {
  pipeline: RunningPipeline
  stepIndex: number
  rect: Rect
}

/** パイプライン 1 本の囲み。名前は、幅の狭い step のカードではなく、ここに出す */
export interface PipelineGroup {
  pipeline: RunningPipeline
  rect: Rect
}

export interface GraphLayout {
  internet: Rect | null
  egress: Rect | null
  routes: RouteNode[]
  services: ServiceNode[]
  workloads: WorkloadNode[]
  volumes: VolumeNode[]
  jobs: JobNode[]
  pipelines: PipelineNode[]
  pipelineGroups: PipelineGroup[]
  jobsArea: Rect | null
  edges: GraphEdge[]
  rects: Record<string, Rect>
  width: number
  height: number
}

const SIZES = {
  internet: { w: 208, h: 64 },
  route: { w: 244, h: 112 },
  service: { w: 216, h: 76 },
  workload: { w: 264, h: 116 },
  volume: { w: 208, h: 88 },
  job: { w: 244, h: 96 },
  egress: { w: 208, h: 64 },
}

/* パイプラインの囲みの、内側の余白と、名前を置く高さ */
const GROUP_PAD = 14
const GROUP_HEADER = 36

const COL_GAP = 80
const VOLUME_COL_GAP = 152
const ROW_GAP_ROUTE = 28
const ROW_GAP_SERVICE = 22
const ROW_GAP_WORKLOAD = 28
const ROW_GAP_VOLUME = 24

const EGRESS_GAP = 40

const JOBS_GAP = 48
const JOBS_PAD = 16
const JOBS_HEADER = 42
const JOB_GAP_X = 16
const JOB_GAP_Y = 14
/* step の間は、矢印が見える幅を空ける */
const STEP_GAP = 44

export const nodeKey = {
  route: (name: string) => `route:${name}`,
  workload: (id: string) => `wl:${id}`,
  // サービスの名前はワークロードの中でだけ重ならない(どれも http になりがち)ので、持ち主と組にする。
  service: (service: Pick<Service, 'workload_id' | 'name'>) => `svc:${service.workload_id}/${service.name}`,
  volume: (id: string) => `vol:${id}`,
  job: (id: string) => `job:${id}`,
  step: (runId: string, index: number) => `step:${runId}:${index}`,
}

function average(values: number[]): number {
  return values.reduce((sum, value) => sum + value, 0) / values.length
}

/** 値が無いものは最後に回す安定ソート */
function sortByBarycenter<T>(items: T[], weight: (item: T, index: number) => number): T[] {
  return items
    .map((item, index) => ({ item, index, weight: weight(item, index) }))
    .sort((first, second) => {
      const aw = Number.isFinite(first.weight) ? first.weight : Number.MAX_SAFE_INTEGER
      const bw = Number.isFinite(second.weight) ? second.weight : Number.MAX_SAFE_INTEGER
      if (aw !== bw) return aw - bw
      return first.index - second.index
    })
    .map((entry) => entry.item)
}

/** 各列を縦に並べ、列全体を中央ぞろえにする */
function stack<T>(items: T[], height: number, gap: number) {
  const total = items.length * height + Math.max(0, items.length - 1) * gap
  let posY = -total / 2
  return items.map((item) => {
    const rect = { y: posY, h: height }
    posY += height + gap
    return { item, rect }
  })
}

export function buildGraph(
  workloads: Workload[],
  routes: Route[],
  volumes: Volume[],
  services: Service[] = [],
  jobs: JobDef[] = [],
  pipelines: RunningPipeline[] = [],
): GraphLayout {
  const workloadById = new Map(workloads.map((workload) => [workload.id, workload]))
  const serviceByWorkloadId = new Map<string, Service[]>()
  const ownedServices = services.filter((service) => workloadById.has(service.workload_id))
  ownedServices.forEach((service) => {
    const list = serviceByWorkloadId.get(service.workload_id) ?? []
    list.push(service)
    serviceByWorkloadId.set(service.workload_id, list)
  })

  /* ルートのパス 1 本が、どのサービスの入口にあたるかを返す */
  const serviceForPath = (route: Route, path: Route['paths'][number]): Service | undefined => {
    const routed = ownedServices.find((service) =>
      service.used_by_routes.some(
        (use) => (use.host === route.host || (route.alias !== '' && use.host === route.alias)) && use.path === path.path,
      ),
    )
    if (routed) return routed
    return serviceByWorkloadId.get(path.workload_id)?.[0]
  }

  const routeServiceCache = new Map<string, Service[]>()
  const servicesForRoute = (route: Route): Service[] => {
    const cached = routeServiceCache.get(route.name)
    if (cached) return cached
    const matched: Service[] = []
    route.paths.forEach((path) => {
      const service = serviceForPath(route, path)
      if (service && !matched.includes(service)) matched.push(service)
    })
    routeServiceCache.set(route.name, matched)
    return matched
  }

  /* サービス → ルート → ワークロードの重心を見ながら 2 回並べ替える */
  let workloadOrder = [...workloads]
  let serviceOrder = sortByBarycenter(ownedServices, (service) => {
    const index = workloadOrder.findIndex((workload) => workload.id === service.workload_id)
    return index >= 0 ? index : Number.POSITIVE_INFINITY
  })
  let routeOrder = [...routes]

  for (let pass = 0; pass < 2; pass += 1) {
    const serviceIndex = new Map(serviceOrder.map((service, index) => [nodeKey.service(service), index]))
    routeOrder = sortByBarycenter(routeOrder, (route) => {
      const indexes = servicesForRoute(route)
        .map((service) => serviceIndex.get(nodeKey.service(service)))
        .filter((value): value is number => typeof value === 'number')
      return indexes.length ? average(indexes) : Number.POSITIVE_INFINITY
    })

    const routeIndex = new Map(routeOrder.map((route, index) => [route.name, index]))
    serviceOrder = sortByBarycenter(serviceOrder, (service) => {
      const indexes = routeOrder
        .filter((route) => servicesForRoute(route).includes(service))
        .map((route) => routeIndex.get(route.name)!)
      return indexes.length ? average(indexes) : Number.POSITIVE_INFINITY
    })

    const nextServiceIndex = new Map(serviceOrder.map((service, index) => [nodeKey.service(service), index]))
    workloadOrder = sortByBarycenter(workloadOrder, (workload) => {
      const indexes = serviceOrder
        .filter((service) => service.workload_id === workload.id)
        .map((service) => nextServiceIndex.get(nodeKey.service(service))!)
      return indexes.length ? average(indexes) : Number.POSITIVE_INFINITY
    })
  }

  const finalWorkloadIndex = new Map(workloadOrder.map((workload, index) => [workload.id, index]))
  const volumeOrder = sortByBarycenter(volumes, (volume) => {
    const indexes = volume.mounted_by
      .map((mount) => finalWorkloadIndex.get(mount.workload_id))
      .filter((value): value is number => typeof value === 'number')
    return indexes.length ? average(indexes) : Number.POSITIVE_INFINITY
  })

  const workloadColumn = stack(workloadOrder, SIZES.workload.h, ROW_GAP_WORKLOAD)

  const internetX = 0
  const routeX = internetX + SIZES.internet.w + COL_GAP
  const serviceX = routeX + SIZES.route.w + COL_GAP
  const workloadX = serviceX + SIZES.service.w + COL_GAP
  // ボリュームとの間は、線に乗せるマウント先(最大 116px)がカードに隠れない幅にする。
  const volumeX = workloadX + SIZES.workload.w + VOLUME_COL_GAP

  const workloadNodes: WorkloadNode[] = workloadColumn.map(({ item: workload, rect }) => ({
    workload,
    rect: { x: workloadX, y: rect.y, w: SIZES.workload.w, h: rect.h },
  }))
  const workloadCenter = new Map(workloadNodes.map((node) => [node.workload.id, node.rect.y + node.rect.h / 2]))

  /* ボリュームを使うジョブ(ボリュームは名前で指定されている)は、ワークロードの下に置く */
  const volumeByName = new Map(volumes.map((volume) => [volume.name, volume]))
  const usesVolume = (job: JobDef) => Object.values(job.volumes).some((name) => volumeByName.has(name))
  let jobTop = workloadNodes.length > 0 ? Math.max(...workloadNodes.map((node) => node.rect.y + node.rect.h)) + ROW_GAP_WORKLOAD : 0
  const attachedJobs: JobNode[] = jobs.filter(usesVolume).map((job) => {
    const rect = { x: workloadX, y: jobTop, w: SIZES.workload.w, h: SIZES.job.h }
    jobTop += SIZES.job.h + ROW_GAP_WORKLOAD
    return { job, rect }
  })
  const jobCenter = (volumeName: string): number | undefined => {
    const node = attachedJobs.find((item) => Object.values(item.job.volumes).includes(volumeName))
    return node ? node.rect.y + node.rect.h / 2 : undefined
  }

  /* ルートは、つながっているワークロードの真ん中の高さに置く。重なるときは下へずらす */
  const routeTargets = routeOrder
    .map((route) => {
      const centers = Array.from(
        new Set(
          route.paths
            .map((path) => workloadCenter.get(path.workload_id))
            .filter((value): value is number => typeof value === 'number'),
        ),
      )
      return { route, center: centers.length ? average(centers) : 0 }
    })
    .sort((first, second) => first.center - second.center)

  const routeNodes: RouteNode[] = []
  let routeBottom = Number.NEGATIVE_INFINITY
  routeTargets.forEach(({ route, center }) => {
    const centered = center - SIZES.route.h / 2
    const posY = routeNodes.length > 0 ? Math.max(centered, routeBottom + ROW_GAP_ROUTE) : centered
    routeBottom = posY + SIZES.route.h
    const targetIds = route.paths.map((item) => item.workload_id).filter((id) => workloadById.has(id))
    const targetsRunning = targetIds.some((id) => workloadById.get(id)?.status === 'running')
    const preparing = route.paths.some((path) => path.status === 'creating')
    routeNodes.push({
      route,
      rect: { x: routeX, y: posY, w: SIZES.route.w, h: SIZES.route.h },
      status: route.paths.some((path) => path.status === 'deleting') ? 'deleting' : preparing ? 'preparing' : 'running',
      targetsRunning,
    })
  })
  const routeCenter = new Map(routeNodes.map((node) => [node.route.name, node.rect.y + node.rect.h / 2]))

  /* サービスは持ち主のワークロードの真横に置く。重なるときは下へずらす */
  const serviceTargets = serviceOrder
    .map((service) => {
      const ownerCenter = workloadCenter.get(service.workload_id)
      if (ownerCenter !== undefined) return { service, center: ownerCenter }
      const centers: number[] = []
      routeNodes.forEach((node) => {
        if (servicesForRoute(node.route).includes(service)) centers.push(routeCenter.get(node.route.name)!)
      })
      return { service, center: centers.length ? average(centers) : 0 }
    })
    .sort((first, second) => first.center - second.center)

  const serviceNodes: ServiceNode[] = []
  let serviceBottom = Number.NEGATIVE_INFINITY
  serviceTargets.forEach(({ service, center }) => {
    const centered = center - SIZES.service.h / 2
    const posY = serviceNodes.length > 0 ? Math.max(centered, serviceBottom + ROW_GAP_SERVICE) : centered
    serviceBottom = posY + SIZES.service.h
    serviceNodes.push({
      service,
      rect: { x: serviceX, y: posY, w: SIZES.service.w, h: SIZES.service.h },
    })
  })

  /* ボリュームは、最初に使っているワークロードの真横に置く。重なるときは下へずらす */
  const volumeTargets = volumeOrder
    .map((volume) => {
      const rows = volume.mounted_by
        .map((mount) => finalWorkloadIndex.get(mount.workload_id))
        .filter((value): value is number => typeof value === 'number')
      const firstWorkload = rows.length > 0 ? workloadOrder[Math.min(...rows)] : null
      const center = firstWorkload ? workloadCenter.get(firstWorkload.id) : jobCenter(volume.name)
      return { volume, center: center ?? Number.POSITIVE_INFINITY }
    })
    .sort((first, second) => first.center - second.center)

  const volumeNodes: VolumeNode[] = []
  let volumeBottom = Number.NEGATIVE_INFINITY
  volumeTargets.forEach(({ volume, center }) => {
    // どこにもつながっていないボリュームは、前のボリュームの下に置く(最初の 1 つは、ワークロードの下)。
    const loose = Number.isFinite(volumeBottom)
      ? volumeBottom + ROW_GAP_VOLUME
      : Math.max(0, ...workloadNodes.map((node) => node.rect.y + node.rect.h + ROW_GAP_VOLUME))
    const centered = Number.isFinite(center) ? center - SIZES.volume.h / 2 : loose
    const posY = volumeNodes.length > 0 ? Math.max(centered, volumeBottom + ROW_GAP_VOLUME) : centered
    volumeBottom = posY + SIZES.volume.h
    volumeNodes.push({
      volume,
      rect: { x: volumeX, y: posY, w: SIZES.volume.w, h: SIZES.volume.h },
      status: volume.status === 'ready' ? 'ready' : volume.status === 'deleting' ? 'deleting' : 'preparing',
    })
  })

  let internet: Rect | null = null
  if (routes.length > 0) {
    const centers = routeNodes.map((node) => node.rect.y + node.rect.h / 2)
    const center = centers.length ? average(centers) : 0
    const posYItem = center - SIZES.internet.h / 2
    internet = { x: internetX, y: posYItem, w: SIZES.internet.w, h: SIZES.internet.h }
  }

  /*
   * 外へ出ていく通信の出口は、入口のインターネットと同じ列に置く。線は右辺からまっすぐ入るので、
   * 線が横切るルートとサービスの列より下にする(ワークロードとボリュームの高さは見ない)。
   */
  let egress: Rect | null = null
  if (workloadNodes.length > 0) {
    const blockers = [...routeNodes.map((node) => node.rect), ...serviceNodes.map((node) => node.rect), ...(internet ? [internet] : [])]
    const posYEgress = blockers.length
      ? Math.max(...blockers.map((rect) => rect.y + rect.h)) + EGRESS_GAP
      : workloadNodes[0].rect.y + (workloadNodes[0].rect.h - SIZES.egress.h) / 2
    egress = { x: internetX, y: posYEgress, w: SIZES.egress.w, h: SIZES.egress.h }
  }

  const edges: GraphEdge[] = []
  routeNodes.forEach((node) => {
    const { route } = node
    if (internet) {
      edges.push({
        id: `internet-${route.name}`,
        from: 'internet',
        to: nodeKey.route(route.name),
        kind: 'internet',
        label: '',
        flow: node.targetsRunning,
      })
    }
    route.paths.forEach((path, index) => {
      const target = workloadById.get(path.workload_id)
      if (!target) return
      const service = serviceForPath(route, path)
      edges.push({
        id: `route-${route.name}-${path.id ?? index}`,
        from: nodeKey.route(route.name),
        to: service ? nodeKey.service(service) : nodeKey.workload(path.workload_id),
        kind: 'route',
        label: path.path,
        flow: target.status === 'running',
      })
    })
  })

  /* サービス → ワークロード(持ち主と、名前で呼んでいる側の両方) */
  serviceNodes.forEach((node) => {
    const { service } = node
    const owner = workloadById.get(service.workload_id)
    if (!owner) return
    edges.push({
      id: `service-${service.workload_id}-${service.name}-owner`,
      from: nodeKey.service(service),
      to: nodeKey.workload(owner.id),
      kind: 'service',
      label: `:${service.port}`,
      flow: owner.status === 'running',
    })
  })

  volumeNodes.forEach((node) => {
    node.volume.mounted_by.forEach((mount) => {
      if (!workloadById.has(mount.workload_id)) return
      const source = workloadById.get(mount.workload_id)!
      edges.push({
        id: `mount-${node.volume.id}-${mount.workload_id}`,
        from: nodeKey.workload(mount.workload_id),
        to: nodeKey.volume(node.volume.id),
        kind: 'mount',
        label: mount.path,
        flow: source.status === 'running',
      })
    })
  })

  /* すべてのワークロードから、外へ出ていく通信の出口へ線を引く */
  if (egress) {
    workloadNodes.forEach((node) => {
      edges.push({
        id: `egress-${node.workload.id}`,
        from: nodeKey.workload(node.workload.id),
        to: 'egress',
        kind: 'egress',
        label: '',
        flow: node.workload.status === 'running',
      })
    })
  }

  attachedJobs.forEach((node) => {
    Object.entries(node.job.volumes).forEach(([path, name]) => {
      const volume = volumeByName.get(name)
      if (!volume) return
      edges.push({
        id: `mount-${node.job.id}-${volume.id}-${path}`,
        from: nodeKey.job(node.job.id),
        to: nodeKey.volume(volume.id),
        kind: 'mount',
        label: path,
        flow: node.job.last_run?.state === 'running',
      })
    })
  })

  const rects: Record<string, Rect> = {}
  attachedJobs.forEach((node) => (rects[nodeKey.job(node.job.id)] = node.rect))
  if (internet) rects.internet = internet
  if (egress) rects.egress = egress
  routeNodes.forEach((node) => (rects[nodeKey.route(node.route.name)] = node.rect))
  serviceNodes.forEach((node) => (rects[nodeKey.service(node.service)] = node.rect))
  workloadNodes.forEach((node) => (rects[nodeKey.workload(node.workload.id)] = node.rect))
  volumeNodes.forEach((node) => (rects[nodeKey.volume(node.volume.id)] = node.rect))

  /* 列の下に、実行中のパイプラインと、残りのジョブのエリアを作る(上に部品が無くても出す) */
  const mainRects = Object.values(rects)
  let jobsArea: Rect | null = null
  const looseJobs = jobs.filter((job) => !usesVolume(job))
  const jobNodes: JobNode[] = [...attachedJobs]
  const pipelineNodes: PipelineNode[] = []
  const pipelineGroups: PipelineGroup[] = []
  if (pipelines.length + looseJobs.length > 0) {
    const mainWidth = Math.max(0, ...mainRects.map((rect) => rect.x + rect.w))
    const mainBottom = mainRects.length > 0 ? Math.max(...mainRects.map((rect) => rect.y + rect.h)) : -JOBS_GAP
    const rowWidth = (count: number, gap: number) => SIZES.job.w * count + gap * Math.max(0, count - 1) + JOBS_PAD * 2
    const areaWidth = Math.max(
      mainWidth,
      rowWidth(Math.min(looseJobs.length, 3), JOB_GAP_X),
      ...pipelines.map((item) => rowWidth(item.run.steps.length, STEP_GAP) + GROUP_PAD * 2),
    )
    const areaY = mainBottom + JOBS_GAP
    let rowY = areaY + JOBS_HEADER
    // パイプラインは 1 本を 1 つの囲みにして、step を実行の順に左から右へ並べる。
    pipelines.forEach((pipeline) => {
      const count = Math.max(1, pipeline.run.steps.length)
      pipelineGroups.push({
        pipeline,
        rect: {
          x: JOBS_PAD,
          y: rowY,
          w: SIZES.job.w * count + STEP_GAP * (count - 1) + GROUP_PAD * 2,
          h: GROUP_HEADER + SIZES.job.h + GROUP_PAD,
        },
      })
      pipeline.run.steps.forEach((step, stepIndex) => {
        const rect = { x: JOBS_PAD + GROUP_PAD + stepIndex * (SIZES.job.w + STEP_GAP), y: rowY + GROUP_HEADER, w: SIZES.job.w, h: SIZES.job.h }
        pipelineNodes.push({ pipeline, stepIndex, rect })
        rects[nodeKey.step(pipeline.run.id, stepIndex)] = rect
        if (stepIndex > 0) {
          edges.push({
            id: `step-${pipeline.run.id}-${stepIndex}`,
            from: nodeKey.step(pipeline.run.id, stepIndex - 1),
            to: nodeKey.step(pipeline.run.id, stepIndex),
            kind: 'step',
            label: '',
            flow: step.state === 'running',
          })
        }
      })
      rowY += GROUP_HEADER + SIZES.job.h + GROUP_PAD + JOB_GAP_Y
    })
    const perRow = Math.max(1, Math.floor((areaWidth - JOBS_PAD * 2 + JOB_GAP_X) / (SIZES.job.w + JOB_GAP_X)))
    looseJobs.forEach((job, index) => {
      const rect = {
        x: JOBS_PAD + (index % perRow) * (SIZES.job.w + JOB_GAP_X),
        y: rowY + Math.floor(index / perRow) * (SIZES.job.h + JOB_GAP_Y),
        w: SIZES.job.w,
        h: SIZES.job.h,
      }
      jobNodes.push({ job, rect })
    })
    const bottom = Math.max(...[...pipelineGroups, ...jobNodes.slice(attachedJobs.length)].map((node) => node.rect.y + node.rect.h))
    jobsArea = { x: 0, y: areaY, w: areaWidth, h: bottom - areaY + JOBS_PAD }
  }

  /* 全体を左上 (0,0) に寄せる */
  const all = [...mainRects, ...(jobsArea ? [jobsArea] : []), ...jobNodes.slice(attachedJobs.length).map((node) => node.rect), ...pipelineNodes.map((node) => node.rect), ...pipelineGroups.map((group) => group.rect)]
  if (all.length === 0) {
    return {
      internet: null,
      egress: null,
      routes: [],
      services: [],
      workloads: [],
      volumes: [],
      jobs: [],
      pipelines: [],
      pipelineGroups: [],
      jobsArea: null,
      edges: [],
      rects,
      width: 0,
      height: 0,
    }
  }
  const minX = Math.min(...all.map((rect) => rect.x))
  const minY = Math.min(...all.map((rect) => rect.y))
  if (minX !== 0 || minY !== 0) {
    for (const rect of all) {
      rect.x -= minX
      rect.y -= minY
    }
  }
  const width = Math.max(...all.map((rect) => rect.x + rect.w))
  const height = Math.max(...all.map((rect) => rect.y + rect.h))

  return {
    internet,
    egress,
    routes: routeNodes,
    services: serviceNodes,
    workloads: workloadNodes,
    volumes: volumeNodes,
    jobs: jobNodes,
    pipelines: pipelineNodes,
    pipelineGroups,
    jobsArea,
    edges,
    rects,
    width,
    height,
  }
}

/** 右端の真ん中から左端の真ん中へ、配管図のように直角に曲がる線を引く */
export function edgeGeometry(first: Rect, second: Rect) {
  const x1 = first.x + first.w
  const y1 = first.y + first.h / 2
  const x2 = second.x
  const y2 = second.y + second.h / 2
  const mx = (x1 + x2) / 2
  return {
    d: `M${x1},${y1} H${mx} V${y2} H${x2}`,
    lx: mx,
    ly: (y1 + y2) / 2,
    len: Math.abs(mx - x1) + Math.abs(y2 - y1) + Math.abs(x2 - mx),
    end: { x: x2, y: y2, angle: 0 },
  }
}

/**
 * ワークロードの左下から、出口のカードの右辺の真ん中へ。
 * サービスとの間の縦の束に集めてから左へ流す。束ねた区間は重なるので 1 本に見える。
 * ワークロードの右側はボリュームに空けておく。
 */
export function egressGeometry(first: Rect, second: Rect) {
  const x1 = first.x
  const y1 = first.y + first.h * 0.78
  const laneX = x1 - 16
  const x2 = second.x + second.w
  const y2 = second.y + second.h / 2
  return {
    d: `M${x1},${y1} H${laneX} V${y2} H${x2}`,
    lx: (laneX + x2) / 2,
    ly: y2,
    len: x1 - laneX + Math.abs(y2 - y1) + (laneX - x2),
    end: { x: x2, y: y2, angle: 180 },
  }
}
