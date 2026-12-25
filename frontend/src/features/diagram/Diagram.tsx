"use client"

// 構成図: 公開 URL → ワークロード → ボリュームのつながりを、1 枚の図で見せる。カードを押すと、その画面を開く。

import "@xyflow/react/dist/style.css"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { useMemo } from "react"
import { Background, BackgroundVariant, BaseEdge, Controls, EdgeLabelRenderer, getBezierPath, Handle, Position, ReactFlow, type Edge, type EdgeProps, type Node, type NodeProps } from "@xyflow/react"
import { LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { Route, Volume, Workload } from "@/lib/types"
import { buildDiagram, type CardData } from "./layout"

/** 線の上を点が流れる時間(秒)と、3 つの点のずれ */
const FLOW_SECONDS = 3
const FLOW_OFFSETS = [0, 1, 2]

/** カードの種類ごとの、短い名前 */
const KIND_NAMES: Record<CardData["kind"], string> = { internet: "", route: "公開 URL", workload: "ワークロード", volume: "ボリューム" }

/** カード 1 枚 */
function Card({ data }: NodeProps<Node<CardData>>) {
  return (
    <div className={"rf-node " + data.kind} role={data.to ? "button" : undefined} tabIndex={data.to ? 0 : -1} aria-label={(KIND_NAMES[data.kind] + " " + data.title).trim()}>
      {data.kind !== "internet" && <Handle type="target" position={Position.Left} isConnectable={false} />}
      {KIND_NAMES[data.kind] && <div className="kind">{KIND_NAMES[data.kind]}</div>}
      <div className="nm" title={data.title}>
        {data.title}
      </div>
      <div className="sub">{data.subtitle}</div>
      {data.status && <span className={"badge st-" + data.status.kind}>{"● " + data.status.label}</span>}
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

/** 構成図の画面 */
export function Diagram() {
  const projectId = useProjectId()
  const router = useRouter()
  const base = "/projects/" + projectId
  const routes = useApi<{ items: Route[] }>(base + "/routes")
  const workloads = useApi<{ items: Workload[] }>(base + "/workloads")
  const volumes = useApi<{ items: Volume[] }>(base + "/volumes")
  const loaded = routes.data && workloads.data && volumes.data
  const failure = routes.error ?? workloads.error ?? volumes.error
  const model = useMemo(() => buildDiagram(routes.data?.items ?? [], workloads.data?.items ?? [], volumes.data?.items ?? []), [routes.data, workloads.data, volumes.data])
  // React Flow の座標の名前は、x と y(1 文字の名前を避ける決まりの、ここだけの例外)
  // eslint-disable-next-line id-length
  const nodes: Node<CardData>[] = model.nodes.map((node) => ({ id: node.id, type: "card", position: { x: node.left, y: node.top }, data: node.data }))
  const edges: Edge[] = model.edges.map((edge) => ({ id: edge.id, source: edge.source, target: edge.target, type: "flow", className: edge.live ? "live" : "", data: { label: edge.label, live: edge.live } }))
  const open = (data: CardData) => {
    if (data.to) router.push(base + data.to)
  }
  return (
    <>
      <div className="titlerow">
        <h1>構成図</h1>
        <span style={{ flex: 1 }} />
        <Link className="btn primary" href={base + "/add"}>
          ＋ ワークロードを追加する
        </Link>
      </div>
      {failure && !loaded && <LoadFailed message={errorText(failure)} retry={() => Promise.all([routes.mutate(), workloads.mutate(), volumes.mutate()])} />}
      {!loaded && !failure && <Loading />}
      {loaded && model.nodes.length === 0 && (
        <section className="card pad">
          <p className="sub">まだ何もありません。ワークロードを追加すると、ここにつながりが出ます。</p>
        </section>
      )}
      {loaded && model.nodes.length > 0 && (
        <div
          className="diagram card"
          onKeyDown={(event) => {
            const id = (event.target as HTMLElement).closest(".react-flow__node")?.getAttribute("data-id")
            const found = model.nodes.find((node) => node.id === id)
            if (event.key === "Enter" && found) open(found.data)
          }}
        >
          <ReactFlow nodes={nodes} edges={edges} nodeTypes={nodeTypes} edgeTypes={edgeTypes} fitView fitViewOptions={{ padding: 0.15, maxZoom: 1 }} minZoom={0.2} maxZoom={1.6} nodesDraggable={false} nodesConnectable={false} nodesFocusable={false} proOptions={{ hideAttribution: true }} onNodeClick={(_event, node) => open(node.data as CardData)}>
            <Background variant={BackgroundVariant.Dots} gap={22} size={1.4} color="var(--line)" />
            <Controls showInteractive={false} position="bottom-left" />
          </ReactFlow>
        </div>
      )}
    </>
  )
}
