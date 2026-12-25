import {
  Boxes,
  Cable,
  Database,
  ExternalLink,
  Globe,
  HardDrive,
  LoaderCircle,
  Maximize2,
  Minus,
  Plus,
  Route as RouteIcon,
  Server,
  Square,
  Timer,
  TriangleAlert,
} from 'lucide-react'
import { Link } from '@/lib/router'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Dropdown } from '@/components/launchs/menu'
import { RoutePanel } from '@/components/launchs/route-panel'
import { ServicePanel } from '@/components/launchs/service-panel'
import { NewRouteDialog, NewVolumeDialog } from '@/components/launchs/topology-dialogs'
import { VolumePanel } from '@/components/launchs/volume-panel'
import { WorkloadPanel } from '@/components/launchs/workload-panel'
import { ErrorBlock, LoadingBlock } from '@/components/launchs/ui'
import { buttonClass } from '@/components/ui/button'
import {
  buildGraph,
  edgeGeometry,
  egressGeometry,
  nodeKey,
  type EdgeKind,
  type GraphEdge,
  type JobNode,
  type Rect,
  type RouteNode,
  type ServiceNode,
  type VolumeNode,
  type WorkloadNode,
} from '@/lib/graph-layout'
import type { JobDef, Route, Service, Volume, WorkloadDetail, WorkloadStatus } from '@/lib/types'
import { cn, formatCpu } from '@/lib/utils'

/* ----------------------------- 定数 ----------------------------- */

const STATUS_LABEL: Record<WorkloadStatus, string> = {
  running: '稼働中',
  preparing: '準備中',
  problem: '問題あり',
  stopped: '停止中',
  deleting: '削除中',
}

const EDGE_COLOR: Record<EdgeKind, string> = {
  internet: 'var(--kind-internet)',
  route: 'var(--kind-route)',
  mount: 'var(--kind-volume)',
  service: 'var(--kind-service)',
  egress: 'var(--kind-route)',
}

function usePrefersReducedMotion() {
  const [reduced, setReduced] = useState(false)

  useEffect(() => {
    const query = window.matchMedia('(prefers-reduced-motion: reduce)')
    const update = () => setReduced(query.matches)
    update()
    query.addEventListener('change', update)
    return () => query.removeEventListener('change', update)
  }, [])

  return reduced
}

const PANEL_MIN = 420
const PANEL_MAX = 1100
const PANEL_DEFAULT = 780
const PANEL_STORE_KEY = 'launchs.panel-width'

function readPanelWidth() {
  try {
    const value = Number(window.localStorage.getItem(PANEL_STORE_KEY))
    if (value >= PANEL_MIN && value <= PANEL_MAX) return value
  } catch {
    /* 保存できない環境では既定の幅を使う */
  }
  return PANEL_DEFAULT
}

function storePanelWidth(width: number) {
  try {
    window.localStorage.setItem(PANEL_STORE_KEY, String(width))
  } catch {
    /* 保存できない環境では、この画面を開いている間だけ覚える */
  }
}

const CARD_BASE =
  'absolute rounded-[14px] border bg-surface text-left shadow-card transition-[border-color,box-shadow,opacity,transform] duration-150 hover:-translate-y-px hover:shadow-raise'

function cardTone(selected: boolean, dimmed: boolean) {
  return cn(selected ? 'z-10 border-accent shadow-[0_0_0_3px_var(--accent-soft)]' : 'border-line', dimmed && 'opacity-45')
}

/* ----------------------------- 状態の印 ----------------------------- */

function GraphStatus({ status, label }: { status: WorkloadStatus; label?: string }) {
  const text = label ?? STATUS_LABEL[status]
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 text-[11px] leading-none font-medium whitespace-nowrap',
        status === 'running'
          ? 'text-success'
          : status === 'preparing'
            ? 'text-accent'
            : status === 'problem'
              ? 'text-warning'
              : 'text-muted-foreground',
      )}
    >
      {status === 'running' && <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />}
      {(status === 'preparing' || status === 'deleting') && <LoaderCircle className="size-3 ls-spin" aria-hidden />}
      {status === 'problem' && <TriangleAlert className="size-3" aria-hidden />}
      {status === 'stopped' && <Square className="size-2.5 fill-current" aria-hidden />}
      {text}
    </span>
  )
}

/* ----------------------------- カード ----------------------------- */

function WorkloadIcon({ workload }: { workload: WorkloadDetail }) {
  const Icon = workload.database ? Database : workload.ports.length === 0 ? Timer : workload.name.includes('api') ? Server : Boxes
  return <Icon className="size-3.5" aria-hidden />
}

function WorkloadCard({
  node,
  selected,
  dimmed,
  onSelect,
}: {
  node: WorkloadNode
  selected: boolean
  dimmed: boolean
  onSelect: () => void
}) {
  const { workload, rect } = node
  const meta = `${workload.ready_count} / ${workload.count} 台・${formatCpu(workload.cpu)} コア・${workload.memory_mb} MB${
    workload.ports[0] ? `・:${workload.ports[0].port}` : ''
  }`
  const third = workload.internal_address || workload.image
  return (
    <button
      type="button"
      data-graph-node
      aria-pressed={selected}
      aria-label={`${workload.name}（${STATUS_LABEL[workload.status]}）`}
      onClick={onSelect}
      className={cn(CARD_BASE, 'flex flex-col px-3 py-2.5', cardTone(selected, dimmed))}
      style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
    >
      <span className="flex items-start gap-2">
        <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kwork-soft text-kwork">
          <WorkloadIcon workload={workload} />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate font-mono text-[12px] font-semibold tracking-tight text-foreground">
            {workload.name}
          </span>
          <span className="mt-0.5 block truncate text-[10.5px] text-muted-foreground tnum" title={meta}>
            {meta}
          </span>
        </span>
      </span>
      <span className="mt-1.5 block truncate font-mono text-[10px] text-faint" title={third}>
        {third}
      </span>
      <span className="mt-auto flex items-center">
        <GraphStatus status={workload.status} />
      </span>
    </button>
  )
}

function RouteCard({
  node,
  selected,
  dimmed,
  onSelect,
}: {
  node: RouteNode
  selected: boolean
  dimmed: boolean
  onSelect: () => void
}) {
  const { route, rect, status } = node
  const label = status === 'running' ? '稼働中' : '準備中'
  const links = [
    { key: 'primary', url: route.url, host: route.host },
    ...(route.alias && route.alias_url ? [{ key: 'alias', url: route.alias_url, host: route.alias }] : []),
  ]
  return (
    <div
      className={cn(CARD_BASE, 'group flex flex-col px-3 py-2.5', cardTone(selected, dimmed))}
      style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
    >
      <button
        type="button"
        data-graph-node
        onClick={onSelect}
        aria-pressed={selected}
        aria-label={`${route.alias ?? route.host}（公開 URL・${label}）`}
        className="absolute inset-0 rounded-[14px]"
      />
      <span className="pointer-events-none flex items-start gap-2">
        <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kroute-soft text-kroute">
          <RouteIcon className="size-3.5" aria-hidden />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate font-mono text-[12px] font-semibold tracking-tight text-foreground">
            {route.alias ? route.alias.split('.')[0] : route.name}
          </span>
          <span className="mt-0.5 block text-[10.5px] text-muted-foreground">パス {route.paths.length} 件</span>
        </span>
      </span>
      <span className="relative z-10 mt-1 block max-w-full space-y-0.5">
        {links.map((link) => (
          <a
            key={link.key}
            href={link.url}
            target="_blank"
            rel="noreferrer"
            title={link.key === 'primary' ? '自動で割り当てられた URL' : '追加で設定した -run の URL'}
            className="flex max-w-full items-center gap-1 font-mono text-[10.5px] text-accent underline-offset-2 hover:underline"
          >
            <span className="truncate">{link.host}</span>
            <ExternalLink className="size-2.5 shrink-0" aria-hidden />
          </a>
        ))}
      </span>
      <span className="pointer-events-none mt-auto flex items-center">
        <GraphStatus status={status === 'running' ? 'running' : 'preparing'} label={label} />
      </span>
    </div>
  )
}

function ServiceCard({
  node,
  selected,
  dimmed,
  onSelect,
}: {
  node: ServiceNode
  selected: boolean
  dimmed: boolean
  onSelect: () => void
}) {
  const { service, rect } = node
  return (
    <button
      type="button"
      data-graph-node
      aria-pressed={selected}
      aria-label={`${service.name}（サービス・${service.protocol} ${service.port}）`}
      onClick={onSelect}
      className={cn(CARD_BASE, 'flex flex-col px-3 py-2.5', cardTone(selected, dimmed))}
      style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
    >
      <span className="flex items-start gap-2">
        <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-ksvc-soft text-ksvc">
          <Cable className="size-3.5" aria-hidden />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate font-mono text-[12px] font-semibold tracking-tight text-foreground">
            {service.name}
          </span>
          <span className="mt-0.5 block truncate font-mono text-[10px] text-faint" title={service.address}>
            {service.address}
          </span>
        </span>
      </span>
      <span className="mt-auto flex items-center justify-between gap-2">
        <span className="inline-flex items-center gap-1 text-[10.5px] font-medium text-ksvc tnum">
          <span className="rounded border border-ksvc/30 bg-ksvc-soft px-1 py-px font-mono text-[9.5px] leading-none uppercase">
            {service.protocol}
          </span>
          :{service.port}
        </span>
        <span className="truncate text-[10px] text-muted-foreground tnum">
          {service.used_by_workloads.length > 0 ? `呼び出し ${service.used_by_workloads.length} 件` : '呼び出しなし'}
        </span>
      </span>
    </button>
  )
}

function VolumeCard({
  node,
  selected,
  dimmed,
  onSelect,
}: {
  node: VolumeNode
  selected: boolean
  dimmed: boolean
  onSelect: () => void
}) {
  const { volume, rect, status } = node
  const label = status === 'ready' ? '利用可能' : '準備中'
  return (
    <button
      type="button"
      data-graph-node
      aria-pressed={selected}
      aria-label={`${volume.name}（${volume.size_mb} MB・${volume.shared ? '共有' : '専用'}・${label}）`}
      onClick={onSelect}
      className={cn(CARD_BASE, 'flex flex-col px-3 py-2.5', cardTone(selected, dimmed))}
      style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
    >
      <span className="flex items-start gap-2">
        <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kvol-soft text-kvol">
          <HardDrive className="size-3.5" aria-hidden />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate font-mono text-[12px] font-semibold tracking-tight text-foreground">
            {volume.name}
          </span>
          <span className="mt-0.5 block text-[10.5px] text-muted-foreground tnum">
            {volume.size_mb.toLocaleString('ja-JP')} MB・{volume.shared ? '共有' : '専用'}
          </span>
        </span>
      </span>
      <span className="mt-auto flex items-center">
        <GraphStatus status={status === 'ready' ? 'running' : 'preparing'} label={label} />
      </span>
    </button>
  )
}

/* ----------------------------- ジョブ ----------------------------- */

function JobRunMark({ job }: { job: JobDef }) {
  const state = job.last_run?.state
  if (!job.spec_exists) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-warning">
        <TriangleAlert className="size-3" aria-hidden />
        動かせない
      </span>
    )
  }
  if (!job.enabled) {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-muted-foreground">
        <Square className="size-2.5 fill-current" aria-hidden />
        休み中
      </span>
    )
  }
  if (state === 'running' || state === 'starting' || state === 'queued') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-accent">
        <LoaderCircle className="size-3 ls-spin" aria-hidden />
        実行中
      </span>
    )
  }
  if (state === 'failed') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-danger">
        <TriangleAlert className="size-3" aria-hidden />
        前回 失敗
      </span>
    )
  }
  if (state === 'succeeded') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-success">
        <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
        前回 成功
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[11px] leading-none font-medium text-muted-foreground">
      <Square className="size-2.5 fill-current" aria-hidden />
      {state ? '前回は停止' : 'まだ動いていない'}
    </span>
  )
}

function JobCard({ node, projectId }: { node: JobNode; projectId: string }) {
  const { job, rect } = node
  return (
    <Link
      href={`/projects/${projectId}/jobs`}
      aria-label={`${job.name}（ジョブ・${job.schedule.text}）`}
      className={cn(CARD_BASE, 'flex flex-col px-3 py-2.5')}
      style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
    >
      <span className="flex items-start gap-2">
        <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-subtle text-muted-foreground">
          <Timer className="size-3.5" aria-hidden />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block truncate font-mono text-[12px] font-semibold tracking-tight text-foreground">
            {job.name}
          </span>
          <span className="mt-0.5 block truncate text-[10.5px] text-muted-foreground">{job.schedule.text}</span>
        </span>
      </span>
      <span className="mt-auto flex items-center justify-between gap-2">
        <JobRunMark job={job} />
        <span className="truncate font-mono text-[10px] text-faint" title={`spec: ${job.spec_name}`}>
          {job.spec_name}
        </span>
      </span>
    </Link>
  )
}

function InternetCard({
  rect,
  direction,
  dimmed,
}: {
  rect: Rect
  direction: 'in' | 'out'
  dimmed?: boolean
}) {
  const outbound = direction === 'out'
  return (
    <div
    className={cn(
      'absolute flex items-center gap-2.5 rounded-[14px] border border-dashed bg-surface/70 px-3 transition-opacity',
      outbound ? 'border-kroute/50' : 'border-line-strong',
      dimmed && 'opacity-45',
    )}
    style={{ left: rect.x, top: rect.y, width: rect.w, height: rect.h }}
  >
    <span
      className={cn(
        'grid size-7 shrink-0 place-items-center rounded-full',
        outbound ? 'bg-kroute-soft text-kroute' : 'bg-kinet-soft text-kinet',
      )}
    >
        <Globe className="size-3.5" aria-hidden />
      </span>
      <span className="min-w-0">
        <span className="block truncate text-[12px] font-semibold text-foreground">インターネット</span>
        <span className="block truncate text-[10.5px] text-muted-foreground">
          {outbound ? '外へのアクセス（出口）' : '外からのアクセス（入口）'}
        </span>
      </span>
    </div>
  )
}

/* ----------------------------- 空の状態 ----------------------------- */

function EmptyCard({ projectId }: { projectId: string }) {
  return (
    <div className="max-w-sm rounded-2xl border border-line bg-surface p-5 text-center shadow-card">
      <h2 className="text-[15px] font-semibold tracking-tight text-foreground text-balance">
        最初のワークロードを作りましょう
      </h2>
      <p className="mt-1.5 text-[12.5px] leading-relaxed text-muted-foreground text-pretty">
        GitHub のリポジトリを選ぶだけで、アプリを起動して、インターネットに公開できます。
      </p>
      <Link href={`/projects/${projectId}/add`} className={cn(buttonClass('primary', 'md'), 'mt-3.5')}>
        <Plus className="size-4" aria-hidden />
        ワークロードを追加する
      </Link>
    </div>
  )
}

/* ----------------------------- 本体 ----------------------------- */

type Selection =
  | { kind: 'workload'; id: string }
  | { kind: 'volume'; id: string }
  | { kind: 'route'; name: string }
  | { kind: 'service'; name: string }
  | null

type Phase = 'loading' | 'error' | 'ready'

export function Topology({
  projectId,
  workloads,
  routes: initialRoutes,
  volumes: initialVolumes,
  services: initialServices = [],
  jobs = [],
  initialPhase = 'ready',
}: {
  projectId: string
  workloads: WorkloadDetail[]
  routes: Route[]
  volumes: Volume[]
  services?: Service[]
  jobs?: JobDef[]
  initialPhase?: Phase
}) {
  const [phase, setPhase] = useState<Phase>(initialPhase)
  const [routes, setRoutes] = useState<Route[]>(initialRoutes)
  const [volumes, setVolumes] = useState<Volume[]>(initialVolumes)
  const [services] = useState<Service[]>(initialServices)
  const [selected, setSelected] = useState<Selection>(null)
  const [panelW, setPanelW] = useState(PANEL_DEFAULT)
  const [view, setView] = useState({ x: 0, y: 0, k: 0.85 })
  const [volumeOpen, setVolumeOpen] = useState(false)
  const [routeOpen, setRouteOpen] = useState(false)

  const frameRef = useRef<HTMLDivElement>(null)
  const dragRef = useRef<{ px: number; py: number; x: number; y: number; moved: boolean } | null>(null)
  const resizeRef = useRef<{ startX: number; startW: number } | null>(null)
  const pointersRef = useRef(new Map<number, { x: number; y: number }>())
  const pinchRef = useRef<{ lastDist: number } | null>(null)
  const touchedRef = useRef(false)

  useEffect(() => {
    setPanelW(readPanelWidth())
  }, [])

  useEffect(() => {
    if (phase !== 'loading') return
    const timer = window.setTimeout(() => setPhase('ready'), 1100)
    return () => window.clearTimeout(timer)
  }, [phase])

  const layout = useMemo(
    () => buildGraph(workloads, routes, volumes, services, jobs),
    [workloads, routes, volumes, services, jobs],
  )

  const selectedKey =
    selected === null
      ? null
      : selected.kind === 'workload'
        ? nodeKey.workload(selected.id)
        : selected.kind === 'volume'
          ? nodeKey.volume(selected.id)
          : selected.kind === 'service'
            ? nodeKey.service(selected.name)
            : nodeKey.route(selected.name)
  const panelOpen = selectedKey !== null

  const neighbors = useMemo(() => {
    const set = new Set<string>()
    if (!selectedKey) return set
    set.add(selectedKey)
    layout.edges.forEach((edge) => {
      if (edge.from === selectedKey) set.add(edge.to)
      if (edge.to === selectedKey) set.add(edge.from)
    })
    return set
  }, [layout.edges, selectedKey])

  /* -------------------------- 画面に収める -------------------------- */

  const fit = useCallback(() => {
    const el = frameRef.current
    if (!el) return
    const width = el.clientWidth
    const height = el.clientHeight
    if (!width || !height || layout.width === 0 || layout.height === 0) return
    const wide = window.matchMedia('(min-width: 768px)').matches
    const leftInset = 28
    const rightInset = panelOpen && wide ? panelW + 16 : 28
    const topInset = 60
    const bottomInset = 52
    const availW = Math.max(140, width - leftInset - rightInset)
    const availH = Math.max(140, height - topInset - bottomInset)
    const k = Math.max(0.45, Math.min(availW / layout.width, availH / layout.height, 1.05))
    setView({
      k,
      x: leftInset + Math.max(0, (availW - layout.width * k) / 2),
      y: topInset + Math.max(0, (availH - layout.height * k) / 2),
    })
  }, [layout.width, layout.height, panelOpen, panelW])

  useEffect(() => {
    touchedRef.current = false
    fit()
  }, [fit])

  useEffect(() => {
    const el = frameRef.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => {
      if (!touchedRef.current) fit()
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [fit])

  const zoomAt = useCallback((clientX: number, clientY: number, factor: number) => {
    const el = frameRef.current
    if (!el) return
    const rect = el.getBoundingClientRect()
    const px = clientX - rect.left
    const py = clientY - rect.top
    touchedRef.current = true
    setView((v) => {
      const k = Math.min(1.9, Math.max(0.2, v.k * factor))
      const ratio = k / v.k
      return { k, x: px - (px - v.x) * ratio, y: py - (py - v.y) * ratio }
    })
  }, [])

  useEffect(() => {
    const el = frameRef.current
    if (!el) return
    function onWheel(event: WheelEvent) {
      if (!el) return
      event.preventDefault()
      zoomAt(event.clientX, event.clientY, event.deltaY < 0 ? 1.12 : 1 / 1.12)
    }
    el.addEventListener('wheel', onWheel, { passive: false })
    return () => el.removeEventListener('wheel', onWheel)
  }, [zoomAt])

  useEffect(() => {
    if (!panelOpen) return
    function onKey(event: KeyboardEvent) {
      if (event.key === 'Escape') setSelected(null)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [panelOpen])

  const zoomByCenter = (factor: number) => {
    const el = frameRef.current
    if (!el) return
    const rect = el.getBoundingClientRect()
    zoomAt(rect.left + rect.width / 2, rect.top + rect.height / 2, factor)
  }

  /* -------------------------- ドラッグ・ピンチ -------------------------- */

  function isInteractive(target: EventTarget | null) {
    return Boolean((target as HTMLElement | null)?.closest('button, a, input, select, textarea, label, [data-panel], [role="separator"]'))
  }

  function handlePointerDown(event: React.PointerEvent<HTMLDivElement>) {
    if (isInteractive(event.target)) return
    if (event.button !== 0 && event.pointerType === 'mouse') return
    pointersRef.current.set(event.pointerId, { x: event.clientX, y: event.clientY })
    event.currentTarget.setPointerCapture(event.pointerId)

    if (pointersRef.current.size === 2) {
      const [a, b] = Array.from(pointersRef.current.values())
      pinchRef.current = { lastDist: Math.hypot(a.x - b.x, a.y - b.y) }
      dragRef.current = null
      return
    }
    dragRef.current = { px: event.clientX, py: event.clientY, x: view.x, y: view.y, moved: false }
  }

  function handlePointerMove(event: React.PointerEvent<HTMLDivElement>) {
    if (pointersRef.current.has(event.pointerId)) {
      pointersRef.current.set(event.pointerId, { x: event.clientX, y: event.clientY })
    }
    if (pointersRef.current.size === 2 && pinchRef.current) {
      const [a, b] = Array.from(pointersRef.current.values())
      const dist = Math.hypot(a.x - b.x, a.y - b.y)
      if (pinchRef.current.lastDist > 0 && dist > 0) {
        zoomAt((a.x + b.x) / 2, (a.y + b.y) / 2, dist / pinchRef.current.lastDist)
      }
      pinchRef.current.lastDist = dist
      return
    }
    const drag = dragRef.current
    if (!drag) return
    const dx = event.clientX - drag.px
    const dy = event.clientY - drag.py
    if (!drag.moved && Math.abs(dx) + Math.abs(dy) > 4) drag.moved = true
    if (drag.moved) {
      touchedRef.current = true
      setView((v) => ({ ...v, x: drag.x + dx, y: drag.y + dy }))
    }
  }

  function handlePointerUp(event: React.PointerEvent<HTMLDivElement>) {
    pointersRef.current.delete(event.pointerId)
    if (pointersRef.current.size < 2) pinchRef.current = null
    const drag = dragRef.current
    dragRef.current = null
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId)
    }
    if (drag && !drag.moved && !isInteractive(event.target)) {
      setSelected(null)
    }
  }

  /* -------------------------- パネルの幅 -------------------------- */

  function handleResizeDown(event: React.PointerEvent<HTMLDivElement>) {
    resizeRef.current = { startX: event.clientX, startW: panelW }
    event.currentTarget.setPointerCapture(event.pointerId)
  }

  function handleResizeMove(event: React.PointerEvent<HTMLDivElement>) {
    const resize = resizeRef.current
    if (!resize) return
    const frameWidth = frameRef.current?.clientWidth ?? PANEL_MAX + 120
    const maxWidth = Math.min(PANEL_MAX, Math.max(PANEL_MIN, frameWidth - 64))
    const next = Math.round(Math.min(maxWidth, Math.max(PANEL_MIN, resize.startW + (resize.startX - event.clientX))))
    setPanelW(next)
    storePanelWidth(next)
  }

  function handleResizeUp(event: React.PointerEvent<HTMLDivElement>) {
    resizeRef.current = null
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId)
    }
  }

  function resizeByKeyboard(delta: number) {
    const frameWidth = frameRef.current?.clientWidth ?? PANEL_MAX + 120
    const maxWidth = Math.min(PANEL_MAX, Math.max(PANEL_MIN, frameWidth - 64))
    const next = Math.round(Math.min(maxWidth, Math.max(PANEL_MIN, panelW + delta)))
    setPanelW(next)
    storePanelWidth(next)
  }

  /* -------------------------- 追加・更新・削除 -------------------------- */

  function createVolume(input: { name: string; size_mb: number; shared: boolean }) {
    const id = `vol-${Date.now()}`
    const volume: Volume = {
      id,
      name: input.name,
      size_mb: input.size_mb,
      shared: input.shared,
      status: 'creating',
      reason: '',
      mounted_by: [],
      created_at: 'たった今',
    }
    setVolumes((list) => [...list, volume])
    setVolumeOpen(false)
    window.setTimeout(() => {
      setVolumes((list) => list.map((item) => (item.id === id ? { ...item, status: 'ready' } : item)))
    }, 1400)
  }

  function createRoute(route: Route) {
    setRoutes((list) => [...list, route])
    setRouteOpen(false)
    window.setTimeout(() => {
      setRoutes((list) =>
        list.map((item) =>
          item.name === route.name
            ? { ...item, paths: item.paths.map((path) => (path.status === 'creating' ? { ...path, status: 'ready' as const } : path)) }
            : item,
        ),
      )
    }, 1500)
  }

  const selectedWorkload = selected?.kind === 'workload' ? workloads.find((w) => w.id === selected.id) : undefined
  const selectedVolume = selected?.kind === 'volume' ? volumes.find((v) => v.id === selected.id) : undefined
  const selectedRoute = selected?.kind === 'route' ? routes.find((r) => r.name === selected.name) : undefined
  const selectedService = selected?.kind === 'service' ? services.find((s) => s.name === selected.name) : undefined

  const panelLabel = selectedWorkload
    ? `${selectedWorkload.name} の中身`
    : selectedRoute
      ? `${selectedRoute.alias ?? selectedRoute.host} のルールとアクセスログ`
      : selectedVolume
        ? `${selectedVolume.name} の容量とマウント先`
        : selectedService
          ? `${selectedService.name} の接続先`
          : ''

  /* -------------------------- 表示 -------------------------- */

  const empty = workloads.length === 0
  const showGraph = phase === 'ready' && !empty
  const reduceMotion = usePrefersReducedMotion()

  function edgeGeometryFor(edge: GraphEdge) {
    const from = layout.rects[edge.from]
    const to = layout.rects[edge.to]
    if (!from || !to) return null
    return edge.kind === 'egress' ? egressGeometry(from, to) : edgeGeometry(from, to)
  }

  const graphLayers = showGraph && (
    <>
      <svg
        width={layout.width}
        height={layout.height}
        className="pointer-events-none absolute inset-0 overflow-visible"
        aria-hidden
      >
        {layout.edges.map((edge, edgeIndex) => {
          const geometry = edgeGeometryFor(edge)
          if (!geometry) return null
          const lit = !selectedKey || selectedKey === edge.from || selectedKey === edge.to
          const color = EDGE_COLOR[edge.kind]
          const active = Boolean(selectedKey) && lit
          const pathId = `edge-${edge.id}`
          const duration = Math.min(5, Math.max(1.7, geometry.len / 105))
          const marks = Math.max(1, Math.min(3, Math.round(geometry.len / 170)))
          return (
            <g key={edge.id} opacity={lit ? 1 : 0.16}>
              <path
                id={pathId}
                d={geometry.d}
                fill="none"
                stroke={color}
                strokeWidth={active ? 2 : 1.5}
                strokeLinecap="round"
                strokeLinejoin="round"
                opacity={selectedKey ? 1 : 0.72}
              />
              <path
                d="M0,0 L-8,-4 L-8,4 Z"
                transform={`translate(${geometry.end.x} ${geometry.end.y}) rotate(${geometry.end.angle})`}
                fill={color}
              />
              {edge.flow &&
                !reduceMotion &&
                Array.from({ length: marks }, (_, mark) => (
                  <path key={mark} d="M-4.6,-3.1 L3.4,0 L-4.6,3.1 Z" fill={color}>
                    <animateMotion
                      dur={`${duration}s`}
                      begin={`-${(mark / marks) * duration + (edgeIndex % 5) * 0.17}s`}
                      repeatCount="indefinite"
                      rotate="auto"
                    >
                      <mpath href={`#${pathId}`} />
                    </animateMotion>
                  </path>
                ))}
            </g>
          )
        })}
      </svg>

      {layout.edges.map((edge) => {
        if (!edge.label) return null
        const geometry = edgeGeometryFor(edge)
        if (!geometry) return null
        const lit = !selectedKey || selectedKey === edge.from || selectedKey === edge.to
        return (
          <span
            key={`label-${edge.id}`}
            title={edge.label}
            className={cn(
              'pointer-events-none absolute max-w-[116px] -translate-x-1/2 -translate-y-1/2 truncate rounded-md border bg-background px-1.5 py-px font-mono text-[10px] leading-[1.6] whitespace-nowrap',
              lit && selectedKey ? 'text-foreground' : 'text-muted-foreground',
            )}
            style={{
              left: geometry.lx,
              top: geometry.ly,
              borderColor: lit && selectedKey ? EDGE_COLOR[edge.kind] : 'var(--border)',
              opacity: lit ? 1 : 0.3,
            }}
          >
            {edge.label}
          </span>
        )
      })}

      {layout.internet && (
        <InternetCard
          rect={layout.internet}
          direction="in"
          dimmed={Boolean(selectedKey) && !neighbors.has('internet')}
        />
      )}

      {layout.egress && (
        <InternetCard
          rect={layout.egress}
          direction="out"
          dimmed={Boolean(selectedKey) && !neighbors.has('egress')}
        />
      )}

      {layout.routes.map((node) => (
        <RouteCard
          key={node.route.name}
          node={node}
          selected={selectedKey === nodeKey.route(node.route.name)}
          dimmed={Boolean(selectedKey) && !neighbors.has(nodeKey.route(node.route.name))}
          onSelect={() => setSelected({ kind: 'route', name: node.route.name })}
        />
      ))}

      {layout.workloads.map((node) => (
        <WorkloadCard
          key={node.workload.id}
          node={node}
          selected={selectedKey === nodeKey.workload(node.workload.id)}
          dimmed={Boolean(selectedKey) && !neighbors.has(nodeKey.workload(node.workload.id))}
          onSelect={() => setSelected({ kind: 'workload', id: node.workload.id })}
        />
      ))}

      {layout.services.map((node) => (
        <ServiceCard
          key={node.service.name}
          node={node}
          selected={selectedKey === nodeKey.service(node.service.name)}
          dimmed={Boolean(selectedKey) && !neighbors.has(nodeKey.service(node.service.name))}
          onSelect={() => setSelected({ kind: 'service', name: node.service.name })}
        />
      ))}

      {layout.volumes.map((node) => (
        <VolumeCard
          key={node.volume.id}
          node={node}
          selected={selectedKey === nodeKey.volume(node.volume.id)}
          dimmed={Boolean(selectedKey) && !neighbors.has(nodeKey.volume(node.volume.id))}
          onSelect={() => setSelected({ kind: 'volume', id: node.volume.id })}
        />
      ))}

      {layout.jobsArea && (
        <div
          data-jobs-area
          aria-hidden
          className="pointer-events-none absolute flex items-center gap-2 pr-4 pl-4"
          style={{
            left: layout.jobsArea.x,
            top: layout.jobsArea.y + 8,
            width: layout.jobsArea.w,
          }}
        >
          <span className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">ジョブ</span>
          <span className="text-[10.5px] text-faint">決まった時刻に動く仕事・上の構成とはつながりません</span>
          <span className="h-px flex-1 bg-line-strong" />
        </div>
      )}

      {layout.jobs.map((node) => (
        <JobCard key={node.job.id} node={node} projectId={projectId} />
      ))}
    </>
  )

  return (
    <div className="flex h-[calc(100dvh-88px)] min-h-[560px] flex-col gap-2 p-2 sm:p-3">
      {/* 題と追加 */}
      <div className="flex shrink-0 items-center justify-between gap-2 px-1">
        <h1 className="text-[15px] font-semibold tracking-tight text-foreground">構成図</h1>
        <Dropdown
          align="end"
          menuClassName="w-[304px] p-1.5"
          trigger={
            <button
              type="button"
              aria-haspopup="menu"
              className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-primary px-3 text-[12.5px] font-medium text-primary-foreground shadow-card transition-opacity hover:opacity-90"
            >
              <Plus className="size-4" aria-hidden />
              追加
            </button>
          }
        >
          {(close) => (
            <div className="space-y-0.5">
              <Link
                href={`/projects/${projectId}/add`}
                role="menuitem"
                onClick={close}
                className="flex items-start gap-2.5 rounded-lg px-2 py-2 transition-colors hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none"
              >
                <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kwork-soft text-kwork">
                  <Boxes className="size-3.5" aria-hidden />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block text-[13px] font-medium text-foreground">ワークロード</span>
                  <span className="mt-0.5 block text-[11.5px] leading-snug text-muted-foreground">
                    GitHub、テンプレート、イメージから、アプリを作る
                  </span>
                </span>
              </Link>
              <button
                type="button"
                role="menuitem"
                className="flex w-full items-start gap-2.5 rounded-lg px-2 py-2 text-left transition-colors hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none"
                onClick={() => setVolumeOpen(true)}
              >
                <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kvol-soft text-kvol">
                  <HardDrive className="size-3.5" aria-hidden />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block text-[13px] font-medium text-foreground">ボリューム</span>
                  <span className="mt-0.5 block text-[11.5px] leading-snug text-muted-foreground">消えないデータの置き場所</span>
                </span>
              </button>
              <button
                type="button"
                role="menuitem"
                className="flex w-full items-start gap-2.5 rounded-lg px-2 py-2 text-left transition-colors hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none"
                onClick={() => setRouteOpen(true)}
              >
                <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-kroute-soft text-kroute">
                  <RouteIcon className="size-3.5" aria-hidden />
                </span>
                <span className="min-w-0 flex-1">
                  <span className="block text-[13px] font-medium text-foreground">公開 URL</span>
                  <span className="mt-0.5 block text-[11.5px] leading-snug text-muted-foreground">
                    インターネットに公開する入口
                  </span>
                </span>
              </button>
            </div>
          )}
        </Dropdown>
      </div>

      <div className="relative min-h-0 flex-1">
          {/* キャンバス(広い画面) */}
          <div
            ref={frameRef}
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerCancel={handlePointerUp}
            role="application"
            aria-label="構成図。ドラッグで動かし、ホイールかピンチで拡大縮小できます。"
            className="dot-grid absolute inset-0 hidden touch-none overflow-hidden rounded-[14px] border border-line bg-background select-none md:block"
            style={{
              backgroundPosition: `${view.x}px ${view.y}px`,
              cursor: dragRef.current?.moved ? 'grabbing' : 'grab',
            }}
          >
            {phase === 'loading' && (
              <div className="pointer-events-none absolute inset-0 z-10 grid place-items-center px-4">
                <LoadingBlock label="読み込んでいます..." className="w-[300px] bg-surface" />
              </div>
            )}

            {phase === 'error' && (
              <div className="pointer-events-auto absolute inset-0 z-10 grid place-items-center px-4">
                <ErrorBlock
                  className="w-[360px]"
                  reason="サーバーから返事がありませんでした。時間をおいて、もう一度お試しください。"
                  onRetry={() => setPhase('loading')}
                />
              </div>
            )}

            {phase === 'ready' && empty && (
              <div className="absolute inset-0 z-10 grid place-items-center px-4">
                <EmptyCard projectId={projectId} />
              </div>
            )}

            {showGraph && (
              <div
                className="absolute top-0 left-0 origin-top-left"
                style={{
                  width: layout.width,
                  height: layout.height,
                  transform: `translate(${view.x}px, ${view.y}px) scale(${view.k})`,
                }}
              >
                {graphLayers}
              </div>
            )}

            {/* 拡大・縮小・全体を表示 */}
            <div className="absolute bottom-3 left-3 z-20 flex items-center gap-0.5 rounded-xl border border-line bg-surface/92 p-1 shadow-card backdrop-blur">
              <button
                type="button"
                onClick={() => zoomByCenter(1 / 1.18)}
                aria-label="縮小する"
                className="grid size-7 place-items-center rounded-lg text-muted-foreground transition-colors hover:bg-subtle hover:text-foreground"
              >
                <Minus className="size-3.5" aria-hidden />
              </button>
              <span className="w-11 text-center text-[11.5px] text-muted-foreground tnum" aria-live="polite">
                {Math.round(view.k * 100)}%
              </span>
              <button
                type="button"
                onClick={() => zoomByCenter(1.18)}
                aria-label="拡大する"
                className="grid size-7 place-items-center rounded-lg text-muted-foreground transition-colors hover:bg-subtle hover:text-foreground"
              >
                <Plus className="size-3.5" aria-hidden />
              </button>
              <span className="mx-0.5 h-4 w-px bg-line" aria-hidden />
              <button
                type="button"
                onClick={() => {
                  touchedRef.current = false
                  fit()
                }}
                className="inline-flex h-7 items-center gap-1.5 rounded-lg px-2 text-[11.5px] font-medium text-muted-foreground transition-colors hover:bg-subtle hover:text-foreground"
              >
                <Maximize2 className="size-3.5" aria-hidden />
                全体を表示
              </button>
            </div>

            {!panelOpen && (
              <p className="pointer-events-none absolute bottom-4 left-1/2 hidden -translate-x-1/2 rounded-full border border-line bg-surface/86 px-3 py-1 text-[11px] text-faint backdrop-blur lg:block">
                ドラッグで動かす ・ ホイールで拡大 ・ カードを押すと中身が見られます
              </p>
            )}
          </div>

          {/* 一覧(狭い画面) */}
          <div className="absolute inset-0 scroll-thin space-y-2.5 overflow-y-auto pb-4 md:hidden">
            {phase === 'loading' && <LoadingBlock label="読み込んでいます..." />}
            {phase === 'error' && (
              <ErrorBlock
                reason="サーバーから返事がありませんでした。時間をおいて、もう一度お試しください。"
                onRetry={() => setPhase('loading')}
              />
            )}
            {phase === 'ready' && empty && (
              <div className="grid place-items-center py-6">
                <EmptyCard projectId={projectId} />
              </div>
            )}
            {showGraph && (
              <>
                {routes.length > 0 && (
                  <MobileGroup title="公開 URL">
                    {layout.internet && (
                      <li className="flex items-center gap-2.5 rounded-[14px] border border-dashed border-line-strong bg-surface/70 px-3 py-2.5">
                        <span className="grid size-8 shrink-0 place-items-center rounded-full bg-kinet-soft text-kinet">
                          <Globe className="size-4" aria-hidden />
                        </span>
                        <span>
                          <span className="block text-[13px] font-semibold text-foreground">インターネット</span>
                          <span className="block text-[11.5px] text-muted-foreground">外からのアクセス（入口）</span>
                        </span>
                      </li>
                    )}
                    {routes.map((route) => {
                      const node = layout.routes.find((item) => item.route.name === route.name)
                      if (!node) return null
                      const label = node.status === 'running' ? '稼働中' : '準備中'
                      return (
                        <li key={route.name} className="rounded-[14px] border border-line bg-surface shadow-card">
                          <button
                            type="button"
                            aria-label={`${route.alias ?? route.host}（公開 URL・${label}）`}
                            onClick={() => setSelected({ kind: 'route', name: route.name })}
                            className="flex w-full items-start gap-2.5 px-3 py-2.5 text-left"
                          >
                            <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-kroute-soft text-kroute">
                              <RouteIcon className="size-4" aria-hidden />
                            </span>
                            <span className="min-w-0 flex-1">
                              <span className="block truncate font-mono text-[13px] font-semibold text-foreground">
                                {route.alias ? route.alias.split('.')[0] : route.name}
                              </span>
                              <span className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11.5px] text-muted-foreground">
                                <span>パス {route.paths.length} 件</span>
                                <GraphStatus status={node.status === 'running' ? 'running' : 'preparing'} label={label} />
                              </span>
                            </span>
                          </button>
                          <div className="space-y-1 border-t border-line px-3 py-2">
                            <a
                              href={route.url}
                              target="_blank"
                              rel="noreferrer"
                              className="flex max-w-full items-center gap-1 font-mono text-[11.5px] text-accent hover:underline"
                            >
                              <span className="truncate">{route.host}</span>
                              <ExternalLink className="size-3 shrink-0" aria-hidden />
                            </a>
                            {route.alias && route.alias_url && (
                              <a
                                href={route.alias_url}
                                target="_blank"
                                rel="noreferrer"
                                className="flex max-w-full items-center gap-1 font-mono text-[11.5px] text-accent hover:underline"
                              >
                                <span className="truncate">{route.alias}</span>
                                <ExternalLink className="size-3 shrink-0" aria-hidden />
                              </a>
                            )}
                            <ul className="mt-1.5 space-y-1">
                              {route.paths.map((path) => (
                                <li key={path.id} className="flex items-center gap-1.5 font-mono text-[11px] text-muted-foreground">
                                  <span className="text-foreground">{path.path}</span>
                                  <span aria-hidden>→</span>
                                  <span className="truncate text-kwork">{path.workload_name}</span>
                                </li>
                              ))}
                            </ul>
                          </div>
                        </li>
                      )
                    })}
                  </MobileGroup>
                )}

                {services.length > 0 && (
                  <MobileGroup title="サービス">
                    {services.map((service) => (
                      <li key={service.name} className="rounded-[14px] border border-line bg-surface shadow-card">
                        <button
                          type="button"
                          aria-label={`${service.name}（サービス・${service.protocol} ${service.port}）`}
                          onClick={() => setSelected({ kind: 'service', name: service.name })}
                          className="flex w-full items-start gap-2.5 px-3 py-2.5 text-left"
                        >
                          <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-ksvc-soft text-ksvc">
                            <Cable className="size-4" aria-hidden />
                          </span>
                          <span className="min-w-0 flex-1">
                            <span className="block truncate font-mono text-[13px] font-semibold text-foreground">
                              {service.name}
                            </span>
                            <span className="mt-0.5 block truncate font-mono text-[11px] text-muted-foreground">
                              {service.address}
                            </span>
                            <span className="mt-0.5 block text-[11.5px] text-muted-foreground tnum">
                              {service.protocol} :{service.port}・呼び出し {service.used_by_workloads.length} 件
                            </span>
                          </span>
                        </button>
                        <ul className="space-y-0.5 border-t border-line px-3 py-2 text-[11px]">
                          <li className="flex items-center gap-1.5 font-mono text-muted-foreground">
                            <span className="text-ksvc">{service.name}</span>
                            <span aria-hidden>→</span>
                            <span className="text-kwork">{service.workload_name}</span>
                          </li>
                          {service.used_by_workloads.map((use) => (
                            <li key={use.workload_id} className="flex items-center gap-1.5 font-mono text-muted-foreground">
                              <span className="text-ksvc">{service.name}</span>
                              <span aria-hidden>→</span>
                              <span className="text-kwork">{use.workload_name}</span>
                            </li>
                          ))}
                        </ul>
                      </li>
                    ))}
                  </MobileGroup>
                )}

                <MobileGroup title="ワークロード">
                  {workloads.map((workload) => {
                    const index = layout.workloads.findIndex((item) => item.workload.id === workload.id)
                    if (index < 0) return null
                    const meta = `${workload.ready_count} / ${workload.count} 台・${formatCpu(workload.cpu)} コア・${workload.memory_mb} MB${
                      workload.ports[0] ? `・:${workload.ports[0].port}` : ''
                    }`
                    const mounts = volumes.flatMap((volume) =>
                      volume.mounted_by.filter((mount) => mount.workload_id === workload.id).map((mount) => `${volume.name} → ${mount.path}`),
                    )
                    return (
                      <li key={workload.id} className="rounded-[14px] border border-line bg-surface shadow-card">
                        <button
                          type="button"
                          aria-label={`${workload.name}（${STATUS_LABEL[workload.status]}）`}
                          onClick={() => setSelected({ kind: 'workload', id: workload.id })}
                          className="flex w-full items-start gap-2.5 px-3 py-2.5 text-left"
                        >
                          <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-kwork-soft text-kwork">
                            <WorkloadIcon workload={workload} />
                          </span>
                          <span className="min-w-0 flex-1">
                            <span className="block truncate font-mono text-[13px] font-semibold text-foreground">{workload.name}</span>
                            <span className="mt-0.5 block text-[11.5px] text-muted-foreground tnum">{meta}</span>
                            <span className="mt-1 flex items-center">
                              <GraphStatus status={workload.status} />
                            </span>
                          </span>
                        </button>
                        {(workload.internal_address || mounts.length > 0) && (
                          <div className="space-y-1 border-t border-line px-3 py-2 text-[11px]">
                            <p className="truncate font-mono text-faint">{workload.internal_address || workload.image}</p>
                            {mounts.length > 0 && (
                              <ul className="space-y-0.5">
                                {mounts.map((text) => (
                                  <li key={text} className="flex items-center gap-1.5 font-mono text-muted-foreground">
                                    <span className="text-kvol">{text.split(' → ')[0]}</span>
                                    <span aria-hidden>→</span>
                                    <span className="truncate">{text.split(' → ')[1]}</span>
                                  </li>
                                ))}
                              </ul>
                            )}
                          </div>
                        )}
                      </li>
                    )
                  })}
        {layout.egress && (
          <li className="flex items-center gap-2.5 rounded-[14px] border border-dashed border-kroute/50 bg-surface/70 px-3 py-2.5">
            <span className="grid size-8 shrink-0 place-items-center rounded-full bg-kroute-soft text-kroute">
              <Globe className="size-4" aria-hidden />
                      </span>
                      <span>
                        <span className="block text-[13px] font-semibold text-foreground">インターネット</span>
                        <span className="block text-[11.5px] text-muted-foreground">外へのアクセス（出口）・すべてのワークロードから</span>
                      </span>
                    </li>
                  )}
                </MobileGroup>

                {volumes.length > 0 && (
                  <MobileGroup title="ボリューム">
                    {volumes.map((volume) => {
                      const node = layout.volumes.find((item) => item.volume.id === volume.id)
                      if (!node) return null
                      const label = node.status === 'ready' ? '利用可能' : '準備中'
                      return (
                        <li key={volume.id} className="rounded-[14px] border border-line bg-surface shadow-card">
                          <button
                            type="button"
                            aria-label={`${volume.name}（${volume.size_mb} MB・${volume.shared ? '共有' : '専用'}・${label}）`}
                            onClick={() => setSelected({ kind: 'volume', id: volume.id })}
                            className="flex w-full items-start gap-2.5 px-3 py-2.5 text-left"
                          >
                            <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-kvol-soft text-kvol">
                              <HardDrive className="size-4" aria-hidden />
                            </span>
                            <span className="min-w-0 flex-1">
                              <span className="block truncate font-mono text-[13px] font-semibold text-foreground">{volume.name}</span>
                              <span className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11.5px] text-muted-foreground tnum">
                                <span>
                                  {volume.size_mb.toLocaleString('ja-JP')} MB・{volume.shared ? '共有' : '専用'}
                                </span>
                                <GraphStatus status={node.status === 'ready' ? 'running' : 'preparing'} label={label} />
                              </span>
                            </span>
                          </button>
                          {volume.mounted_by.length > 0 && (
                            <ul className="space-y-0.5 border-t border-line px-3 py-2 text-[11px]">
                              {volume.mounted_by.map((mount) => (
                                <li key={mount.workload_id} className="flex items-center gap-1.5 font-mono text-muted-foreground">
                                  <span className="text-kwork">{mount.workload_name}</span>
                                  <span aria-hidden>→</span>
                                  <span className="truncate">{mount.path}</span>
                                </li>
                              ))}
                            </ul>
                          )}
                        </li>
                      )
                    })}
                  </MobileGroup>
                )}

                {jobs.length > 0 && (
                  <MobileGroup title="ジョブ">
                    {jobs.map((job) => (
                      <li key={job.id} className="rounded-[14px] border border-line bg-surface shadow-card">
                        <Link
                          href={`/projects/${projectId}/jobs`}
                          className="flex w-full items-start gap-2.5 px-3 py-2.5 text-left"
                        >
                          <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-subtle text-muted-foreground">
                            <Timer className="size-4" aria-hidden />
                          </span>
                          <span className="min-w-0 flex-1">
                            <span className="block truncate font-mono text-[13px] font-semibold text-foreground">
                              {job.name}
                            </span>
                            <span className="mt-0.5 block text-[11.5px] text-muted-foreground">{job.schedule.text}</span>
                            <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
                              <JobRunMark job={job} />
                              <span className="truncate font-mono text-[11px] text-faint">{job.spec_name}</span>
                            </span>
                          </span>
                        </Link>
                      </li>
                    ))}
                  </MobileGroup>
                )}
              </>
            )}
          </div>

          {/* 右のパネル(広い画面では図に重ねる。狭い画面では全面) */}
          {panelOpen && (
            <aside
              data-panel
              aria-label={panelLabel}
              style={{ '--panel-w': `${panelW}px` } as React.CSSProperties}
              className="ls-panel-in fixed inset-0 z-[70] flex flex-col overflow-hidden bg-surface md:absolute md:inset-0 md:z-30 md:left-auto md:w-[var(--panel-w)] md:rounded-[14px] md:border md:border-line md:shadow-float"
            >
              <div
                role="separator"
                aria-orientation="vertical"
                aria-label="パネルの幅を変える"
                aria-valuemin={PANEL_MIN}
                aria-valuemax={PANEL_MAX}
                aria-valuenow={Math.round(panelW)}
                tabIndex={0}
                onPointerDown={handleResizeDown}
                onPointerMove={handleResizeMove}
                onPointerUp={handleResizeUp}
                onPointerCancel={handleResizeUp}
                onKeyDown={(event) => {
                  if (event.key === 'ArrowLeft') {
                    event.preventDefault()
                    resizeByKeyboard(24)
                  } else if (event.key === 'ArrowRight') {
                    event.preventDefault()
                    resizeByKeyboard(-24)
                  } else if (event.key === 'Home') {
                    event.preventDefault()
                    setPanelW(PANEL_DEFAULT)
                    storePanelWidth(PANEL_DEFAULT)
                  }
                }}
                className="absolute inset-y-0 left-0 z-20 hidden w-2 -translate-x-1/2 cursor-col-resize touch-none md:block"
              >
                <span className="absolute inset-y-4 left-1/2 w-1 -translate-x-1/2 rounded-full bg-line-strong/0 transition-colors hover:bg-line-strong focus-visible:bg-line-strong" />
              </div>

              {selectedWorkload && (
                <WorkloadPanel
                  key={selectedWorkload.id}
                  workload={selectedWorkload}
                  projectId={projectId}
                  variant="sheet"
                  onClose={() => setSelected(null)}
                />
              )}

              {selectedRoute && (
                <RoutePanel
                  key={selectedRoute.name}
                  route={selectedRoute}
                  workloads={workloads}
                  onClose={() => setSelected(null)}
                  onDelete={() => {
                    setRoutes((list) => list.filter((item) => item.name !== selectedRoute.name))
                    setSelected(null)
                  }}
                  onUpdate={(next) => setRoutes((list) => list.map((item) => (item.name === next.name ? next : item)))}
                />
              )}

              {selectedVolume && (
                <VolumePanel
                  key={selectedVolume.id}
                  volume={selectedVolume}
                  projectId={projectId}
                  workloads={workloads}
                  onClose={() => setSelected(null)}
                  onDelete={() => {
                    setVolumes((list) => list.filter((item) => item.id !== selectedVolume.id))
                    setSelected(null)
                  }}
                  onUpdate={(next) => setVolumes((list) => list.map((item) => (item.id === next.id ? next : item)))}
                />
              )}

              {selectedService && (
                <ServicePanel
                  key={selectedService.name}
                  service={selectedService}
                  projectId={projectId}
                  onClose={() => setSelected(null)}
                />
              )}
            </aside>
          )}
        </div>

      {/* 追加の窓 */}
      <NewVolumeDialog
        open={volumeOpen}
        onOpenChange={setVolumeOpen}
        existingNames={volumes.map((volume) => volume.name)}
        onCreate={createVolume}
      />
      <NewRouteDialog
        open={routeOpen}
        onOpenChange={setRouteOpen}
        existingHosts={routes.flatMap((route) => [route.host, ...(route.alias ? [route.alias] : [])])}
        workloads={workloads}
        onCreate={createRoute}
      />
    </div>
  )
}

/* ----------------------------- 狭い画面のまとまり ----------------------------- */

function MobileGroup({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section>
      <h2 className="mb-1.5 px-1 text-[11.5px] font-semibold tracking-wide text-muted-foreground">{title}</h2>
      <ul className="space-y-2">{children}</ul>
    </section>
  )
}
