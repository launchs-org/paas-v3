"use client"

// 構成図: 公開 URL → ワークロード → ボリュームのつながりを、1 枚の図で見せる。カードを押すと、右にパネルが開く。

import "@xyflow/react/dist/style.css"
import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { Background, BackgroundVariant, BaseEdge, Controls, EdgeLabelRenderer, getBezierPath, Handle, Position, ReactFlow, type Edge, type EdgeProps, type Node, type NodeProps, type ReactFlowInstance } from "@xyflow/react"
import { LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Route, Service, Volume, Workload } from "@/lib/types"
import { RouteDialog, RouteList, targetsOf } from "@/features/routes/RouteList"
import { Pending } from "@/features/specs/Pending"
import { CreateDialog, VolumeList } from "@/features/volumes/VolumeList"
import { WorkloadDetail } from "@/features/workloads/WorkloadDetail"
import { KindIcon } from "./KindIcon"
import { buildDiagram, type CardData } from "./layout"
import { Panel } from "./Panel"

/** 線の上を点が流れる時間(秒)と、3 つの点のずれ */
const FLOW_SECONDS = 3
const FLOW_OFFSETS = [0, 1, 2]

/** カードの種類ごとの、短い名前(読み上げに使う) */
const KIND_NAMES: Record<CardData["kind"], string> = { internet: "", route: "公開 URL", workload: "ワークロード", volume: "ボリューム" }

/** 状態の印。準備中は回る輪、ほかは点 */
function CardStatus({ status }: { status: { label: string; kind: string } }) {
  return (
    <span className={"badge st-" + status.kind}>
      {status.kind === "progressing" ? <span className="mini ring" aria-hidden="true" /> : <span className="dot-mark" aria-hidden="true" />}
      {status.label}
    </span>
  )
}

/** カード 1 枚: 色つきのアイコン、名前、補足、状態(v2 の構成図と同じ並び) */
function Card({ data }: NodeProps<Node<CardData>>) {
  return (
    <div className={"rf-node " + data.kind + (data.selected ? " selected" : "")} role={data.opens ? "button" : undefined} tabIndex={data.opens ? 0 : -1} aria-label={(KIND_NAMES[data.kind] + " " + data.title).trim()}>
      {data.kind !== "internet" && <Handle type="target" position={Position.Left} isConnectable={false} />}
      <div className="head">
        <KindIcon kind={data.kind} />
        <div className="words">
          <div className="nm" title={data.title}>
            {data.title}
          </div>
          <div className="sub">{data.subtitle}</div>
          {data.extra && (
            <div className="url" title={data.extra}>
              {data.href ? (
                <a href={data.href} target="_blank" rel="noopener noreferrer" className="nodrag nopan" onClick={(event) => event.stopPropagation()}>
                  {data.extra}
                </a>
              ) : (
                data.extra
              )}
            </div>
          )}
        </div>
      </div>
      {data.status && (
        <div className="foot">
          <CardStatus status={data.status} />
        </div>
      )}
      {data.kind !== "volume" && <Handle type="source" position={Position.Right} isConnectable={false} />}
    </div>
  )
}

/** 線。届いている(動いている)つながりには、点を流す。中央に、パスやマウント先を出す */
function FlowEdge({ id, sourceX, sourceY, targetX, targetY, sourcePosition, targetPosition, data }: EdgeProps<Edge<{ label: string; live: boolean }>>) {
  const [path, labelX, labelY] = getBezierPath({ sourceX, sourceY, targetX, targetY, sourcePosition, targetPosition })
  return (
    <>
      <BaseEdge id={id} path={path} />
      {data?.live &&
        FLOW_OFFSETS.map((offset) => (
          <circle key={offset} r="3.5" className="flow-dot" opacity="0">
            <animateMotion dur={FLOW_SECONDS + "s"} begin={offset + "s"} repeatCount="indefinite" path={path} />
            <animate attributeName="opacity" dur={FLOW_SECONDS + "s"} begin={offset + "s"} repeatCount="indefinite" values="0;1;1;0" keyTimes="0;0.15;0.85;1" />
          </circle>
        ))}
      {data?.label && (
        <EdgeLabelRenderer>
          <span className="flow-label" style={{ transform: "translate(-50%, -50%) translate(" + labelX + "px, " + labelY + "px)" }}>
            {data.label}
          </span>
        </EdgeLabelRenderer>
      )}
    </>
  )
}

const nodeTypes = { card: Card }
const edgeTypes = { flow: FlowEdge }

/** 開いているもの(URL の ?open=種類:ID)をパネルに出す */
function Opened({ projectId, open, close }: { projectId: string; open: string; close: () => void }) {
  const [kind, ...rest] = open.split(":")
  const id = rest.join(":")
  const hrefOf = (tab: string) => "/projects/" + projectId + "?open=" + encodeURIComponent(open) + "&tab=" + tab
  if (kind === "workload") {
    return (
      <Panel bare kind="workload" title="ワークロード" onClose={close}>
        <WorkloadDetail key={id} projectId={projectId} workloadId={id} panel={{ hrefOf, close }} />
      </Panel>
    )
  }
  return (
    <Panel kind={kind === "route" ? "route" : "volume"} title={kind === "route" ? "公開 URL" : "ボリューム"} onClose={close}>
      {kind === "route" ? <RouteList key={id} only={id} /> : <VolumeList key={id} only={id} />}
    </Panel>
  )
}

/** 右上の「＋ 追加」。ワークロードは追加の画面へ、ボリュームと公開 URL はその場の窓で作る */
function AddMenu({ projectId, routes, volumes }: { projectId: string; routes: Route[]; volumes: Volume[] }) {
  const [menu, setMenu] = useState(false)
  const [dialog, setDialog] = useState<"" | "volume" | "route">("")
  const { data: services } = useApi<{ items: Service[] }>(dialog === "route" ? "/projects/" + projectId + "/services" : null)
  const pick = (value: "volume" | "route") => {
    setMenu(false)
    setDialog(value)
  }
  return (
    <div className="add">
      <button className="btn primary" aria-expanded={menu} onClick={() => setMenu(!menu)}>
        ＋ 追加
      </button>
      {menu && (
        <div className="addmenu">
          <Link className="additem" href={"/projects/" + projectId + "/add"}>
            <strong>ワークロード</strong>
            <span className="sub">GitHub、テンプレート、イメージから、アプリを作る</span>
          </Link>
          <button className="additem" onClick={() => pick("volume")}>
            <strong>ボリューム</strong>
            <span className="sub">消えないデータの置き場所</span>
          </button>
          <button className="additem" onClick={() => pick("route")}>
            <strong>公開 URL</strong>
            <span className="sub">インターネットに公開する入口</span>
          </button>
        </div>
      )}
      {dialog === "volume" && <CreateDialog projectId={projectId} volumes={volumes} onClose={() => setDialog("")} />}
      {dialog === "route" && services && <RouteDialog projectId={projectId} routes={routes} targets={targetsOf(services.items)} onClose={() => setDialog("")} />}
    </div>
  )
}

/** 図を収めるときの余白と、拡大の上限 */
const FIT = { padding: 0.15, maxZoom: 1 }

/** 構成図の画面 */
export function Diagram() {
  const projectId = useProjectId()
  const router = useRouter()
  const open = useSearchParams().get("open") ?? ""
  const base = "/projects/" + projectId
  const routes = useApi<{ items: Route[] }>(base + "/routes")
  const workloads = useApi<{ items: Workload[] }>(base + "/workloads")
  const volumes = useApi<{ items: Volume[] }>(base + "/volumes")
  const loaded = routes.data && workloads.data && volumes.data
  const failure = routes.error ?? workloads.error ?? volumes.error
  const model = useMemo(() => buildDiagram(routes.data?.items ?? [], workloads.data?.items ?? [], volumes.data?.items ?? []), [routes.data, workloads.data, volumes.data])
  // React Flow の座標の名前は、x と y(1 文字の名前を避ける決まりの、ここだけの例外)
  // eslint-disable-next-line id-length
  const nodes: Node<CardData>[] = model.nodes.map((node) => ({ id: node.id, type: "card", position: { x: node.left, y: node.top }, data: { ...node.data, selected: node.id === open } }))
  const edges: Edge[] = model.edges.map((edge) => ({ id: edge.id, source: edge.source, target: edge.target, type: "flow", className: edge.live ? "live" : "", data: { label: edge.label, live: edge.live } }))
  const show = (id: string) => {
    if (model.nodes.find((node) => node.id === id)?.data.opens) router.push(base + "?open=" + encodeURIComponent(id), { scroll: false })
  }
  const close = useCallback(() => router.push("/projects/" + projectId, { scroll: false }), [router, projectId])
  // パネルの開け閉めで図の幅が変わるので、幅が落ち着いてから、全部が見えるように収め直す。
  const flow = useRef<ReactFlowInstance<Node<CardData>, Edge> | null>(null)
  const count = model.nodes.length
  useEffect(() => {
    const timer = setTimeout(() => flow.current?.fitView({ ...FIT, duration: 200 }), 100)
    return () => clearTimeout(timer)
  }, [open, count])
  return (
    <div className="mapstage">
      <div
        className="diagram"
        onKeyDown={(event) => {
          const id = (event.target as HTMLElement).closest(".react-flow__node")?.getAttribute("data-id")
          if (event.key === "Enter" && id) show(id)
        }}
      >
        <h1 className="mapstage-title">構成図</h1>
        {loaded && <AddMenu projectId={projectId} routes={routes.data?.items ?? []} volumes={volumes.data?.items ?? []} />}
        <div className="mapstage-pending">
          <Pending projectId={projectId} />
        </div>
        {failure && !loaded && <LoadFailed message={errorText(failure)} retry={() => Promise.all([routes.mutate(), workloads.mutate(), volumes.mutate()])} />}
        {!loaded && !failure && <Loading />}
        {loaded && model.nodes.length === 0 && (
          <div className="mapstage-empty">
            <section className="card pad">
              <h2>最初のワークロードを作りましょう</h2>
              <p className="sub">GitHub のリポジトリを選ぶだけで、アプリを起動して、インターネットに公開できます。</p>
              <Link className="btn primary" href={base + "/add"}>
                ＋ ワークロードを追加する
              </Link>
            </section>
          </div>
        )}
        {loaded && model.nodes.length > 0 && (
          <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} edgeTypes={edgeTypes} fitView fitViewOptions={FIT} onInit={(instance) => { flow.current = instance }} minZoom={0.2} maxZoom={1.6} nodesDraggable={false} nodesConnectable={false} nodesFocusable={false} proOptions={{ hideAttribution: true }} onNodeClick={(_event, node) => show(node.id)} onPaneClick={() => open && close()}>
            <Background variant={BackgroundVariant.Dots} gap={22} size={1.4} color="var(--line)" />
            <Controls showInteractive={false} position="bottom-left" />
          </ReactFlow>
        )}
      </div>
      {open && <Opened projectId={projectId} open={open} close={close} />}
    </div>
  )
}
