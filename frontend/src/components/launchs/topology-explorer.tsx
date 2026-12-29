// 構成図の左に重ねる「一覧」。名前から探して、右のパネルで中身を開く。

import { ArrowUpRight, Boxes, Cable, HardDrive, PanelLeftClose, PanelLeftOpen, Route as RouteIcon, Search, Timer } from 'lucide-react'
import { useState } from 'react'
import type { JobDef } from '@/api/jobs'
import type { Route, Service, Volume, Workload } from '@/api/types'
import { ToneDot } from '@/components/launchs/ui'
import { nodeKey } from '@/lib/graph-layout'
import { Link } from '@/lib/router'
import { cn } from '@/lib/utils'

export const EXPLORER_W = 216

export type ExplorerSelection =
  | { kind: 'workload'; id: string }
  | { kind: 'volume'; id: string }
  | { kind: 'route'; name: string }
  | { kind: 'service'; key: string }

interface Item {
  key: string
  name: string
  tone?: 'success' | 'warning' | 'muted'
  // 右のパネルで開くもの。無いもの(ジョブ)は、一覧の画面へ移る。
  select?: ExplorerSelection
}

export function TopologyExplorer({
  projectId,
  open,
  onOpenChange,
  selectedKey,
  onSelect,
  workloads,
  routes,
  services,
  volumes,
  jobs,
}: {
  projectId: string
  open: boolean
  onOpenChange: (open: boolean) => void
  selectedKey: string | null
  onSelect: (selection: ExplorerSelection) => void
  workloads: Workload[]
  routes: Route[]
  services: Service[]
  volumes: Volume[]
  jobs: JobDef[]
}) {
  const [query, setQuery] = useState('')
  const base = `/projects/${projectId}`

  if (!open) {
    return (
      <button
        type="button"
        onClick={() => onOpenChange(true)}
        className="absolute top-3 left-3 z-20 hidden h-9 items-center gap-1.5 rounded-xl border border-line bg-surface/92 px-3 text-[12.5px] font-medium shadow-raise backdrop-blur hover:bg-subtle md:inline-flex"
      >
        <PanelLeftOpen className="size-4" aria-hidden />
        一覧
      </button>
    )
  }

  const keyword = query.trim().toLowerCase()
  const groups: { key: string; label: string; href: string; icon: typeof Boxes; tone: string; items: Item[] }[] = [
    {
      key: 'workloads',
      label: 'ワークロード',
      href: `${base}/workloads`,
      icon: Boxes,
      tone: 'text-kwork',
      items: workloads.map((workload) => ({
        key: nodeKey.workload(workload.id),
        name: workload.name,
        tone: workload.status === 'running' ? 'success' : workload.status === 'problem' ? 'warning' : 'muted',
        select: { kind: 'workload', id: workload.id },
      })),
    },
    {
      key: 'routes',
      label: '公開 URL',
      href: `${base}/routes`,
      icon: RouteIcon,
      tone: 'text-kroute',
      items: routes.map((route) => ({ key: nodeKey.route(route.name), name: route.alias || route.host, select: { kind: 'route', name: route.name } })),
    },
    {
      key: 'services',
      label: 'サービス',
      href: `${base}/services`,
      icon: Cable,
      tone: 'text-ksvc',
      items: services.map((service) => ({ key: nodeKey.service(service), name: service.name, select: { kind: 'service', key: nodeKey.service(service) } })),
    },
    {
      key: 'volumes',
      label: 'ボリューム',
      href: `${base}/volumes`,
      icon: HardDrive,
      tone: 'text-kvol',
      items: volumes.map((volume) => ({ key: nodeKey.volume(volume.id), name: volume.name, select: { kind: 'volume', id: volume.id } })),
    },
    {
      key: 'jobs',
      label: 'ジョブ',
      href: `${base}/jobs`,
      icon: Timer,
      tone: 'text-muted-foreground',
      items: jobs.map((job) => ({ key: job.id, name: job.name })),
    },
  ]

  return (
    <aside
      aria-label="一覧"
      className="ls-fade absolute top-3 left-3 max-h-[calc(100%-76px)] z-20 hidden flex-col overflow-hidden rounded-2xl border border-line bg-surface/92 shadow-float backdrop-blur-xl md:flex"
      style={{ width: EXPLORER_W }}
    >
      <div className="flex items-center gap-1.5 border-b border-line p-2">
        <div className="relative min-w-0 flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="名前で探す"
            aria-label="一覧を名前で探す"
            className="h-8 w-full rounded-lg bg-subtle pr-2 pl-7 text-[13px] placeholder:text-faint"
          />
        </div>
        <button type="button" onClick={() => onOpenChange(false)} aria-label="一覧を閉じる" title="一覧を閉じる" className="grid size-8 shrink-0 place-items-center rounded-lg text-muted-foreground hover:bg-subtle">
          <PanelLeftClose className="size-4" aria-hidden />
        </button>
      </div>

      <div className="scroll-thin min-h-0 flex-1 overflow-y-auto p-2">
        {groups.map((group) => {
          const items = group.items.filter((item) => !keyword || item.name.toLowerCase().includes(keyword))
          return (
            <section key={group.key} className="mb-2.5">
              <Link href={group.href} title={`${group.label}の一覧の画面を開く`} className="group flex items-center gap-1.5 rounded-md px-1.5 py-1 text-[12px] font-semibold text-muted-foreground hover:text-foreground">
                <group.icon className={cn('size-3.5', group.tone)} aria-hidden />
                {group.label}
                <span className="font-normal text-faint tnum">{group.items.length}</span>
                <ArrowUpRight className="ml-auto size-3.5 opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100" aria-hidden />
              </Link>
              <ul>
                {items.map((item) => {
                  const body = (
                    <>
                      {item.tone ? <ToneDot tone={item.tone} /> : <span className="size-2 shrink-0" aria-hidden />}
                      <span className="truncate">{item.name}</span>
                    </>
                  )
                  const style = cn(
                    'flex w-full items-center gap-2 rounded-lg px-2 py-1 text-left font-mono text-[12.5px] transition-colors hover:bg-subtle',
                    selectedKey === item.key && 'bg-accent-soft text-accent',
                  )
                  const select = item.select
                  return (
                    <li key={item.key}>
                      {select ? (
                        <button type="button" title={item.name} onClick={() => onSelect(select)} className={style}>
                          {body}
                        </button>
                      ) : (
                        <Link href={group.href} title={item.name} className={style}>
                          {body}
                        </Link>
                      )}
                    </li>
                  )
                })}
              </ul>
            </section>
          )
        })}
      </div>
    </aside>
  )
}
