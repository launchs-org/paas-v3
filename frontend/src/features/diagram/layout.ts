// 構成図のカードと線を、プロジェクトのルート、ワークロード、ボリュームから作る。位置は、列で自動に決める(v2 の構成図と同じ並び)。

import { sizeText, STATUS_VIEW } from "@/lib/format"
import type { Route, Volume, Workload } from "@/lib/types"

/** 列の間隔と、行の間隔(px) */
const COLUMN_STEP = 340
const ROW_STEP = 150

/** カードに出す情報 */
export interface CardData {
  kind: "internet" | "route" | "workload" | "volume"
  title: string
  subtitle: string
  /** 補足の 1 行(公開 URL、内部の名前)。href があれば、押すと開くリンク */
  extra?: string
  href?: string
  /** 状態の印と文(無ければ出さない) */
  status?: { label: string; kind: string }
  /** 押すと、右のパネルが開くか */
  opens?: boolean
  /** いま、パネルで開いているか */
  selected?: boolean
  [key: string]: unknown
}

/** 構成図の中身 */
export interface DiagramModel {
  nodes: { id: string; left: number; top: number; data: CardData }[]
  edges: { id: string; source: string; target: string; label: string; live: boolean }[]
}

const INTERNET = "internet"

/** 構成図を組み立てる。列は左から、インターネット、公開 URL、ワークロード、ボリューム */
export function buildDiagram(routes: Route[], workloads: Workload[], volumes: Volume[]): DiagramModel {
  const model: DiagramModel = { nodes: [], edges: [] }
  const live = new Set(workloads.filter((workload) => workload.ready_count > 0).map((workload) => workload.id))
  const known = new Set(workloads.map((workload) => workload.id))
  if (routes.length > 0) {
    model.nodes.push({ id: INTERNET, left: 0, top: ((routes.length - 1) * ROW_STEP) / 2, data: { kind: "internet", title: "インターネット", subtitle: "外からのアクセス" } })
  }
  routes.forEach((route, row) => {
    const id = "route:" + route.name
    model.nodes.push({ id, left: COLUMN_STEP, top: row * ROW_STEP, data: { kind: "route", title: route.name, subtitle: "パス " + route.paths.length + " 件", extra: route.host, href: route.url, opens: true,
      status: route.paths.length > 0 && route.paths.every((path) => path.status === "ready" && live.has(path.workload_id)) ? STATUS_VIEW.running : STATUS_VIEW.preparing } })
    model.edges.push({ id: INTERNET + ">" + id, source: INTERNET, target: id, label: "", live: route.paths.some((path) => live.has(path.workload_id)) })
    for (const path of route.paths) {
      if (!known.has(path.workload_id)) continue
      model.edges.push({ id: id + ">" + path.id, source: id, target: "workload:" + path.workload_id, label: path.path, live: live.has(path.workload_id) })
    }
  })
  workloads.forEach((workload, row) => {
    const ports = workload.ports.map((port) => ":" + port.port).join(" ")
    model.nodes.push({
      id: "workload:" + workload.id,
      left: COLUMN_STEP * 2,
      top: row * ROW_STEP,
      data: {
        kind: "workload",
        title: workload.name,
        subtitle: [workload.ready_count + " / " + workload.count + " 台", sizeText(workload.cpu, workload.memory_mb), ports].filter(Boolean).join("・"),
        status: STATUS_VIEW[workload.status] ?? STATUS_VIEW.stopped,
        extra: workload.internal_address || workload.image,
        opens: true,
      },
    })
  })
  volumes.forEach((volume, row) => {
    const id = "volume:" + volume.id
    model.nodes.push({ id, left: COLUMN_STEP * 3, top: row * ROW_STEP, data: { kind: "volume", title: volume.name, subtitle: volume.size_mb + " MB・" + (volume.shared ? "共有" : "専用"), opens: true,
      status: volume.status === "ready" ? { label: "利用可能", kind: "running" } : STATUS_VIEW.preparing } })
    for (const mounted of volume.mounted_by) {
      if (!known.has(mounted.workload_id)) continue
      model.edges.push({ id: mounted.workload_id + ">" + id + mounted.path, source: "workload:" + mounted.workload_id, target: id, label: mounted.path, live: live.has(mounted.workload_id) })
    }
  })
  return model
}
