// ログイン画面の左側。このサービスが何をするかを、通信の流れの図で見せる。

import { Boxes, Globe, HardDrive, Route as RouteIcon } from 'lucide-react'
import { LaunchsMark } from '@/components/launchs/app-shell'
import { FlowPulse } from '@/components/launchs/flow-pulse'
import { AnimatedGridPattern } from '@/components/ui/animated-grid-pattern'

// 図の中の箱。left、top は、幅 520、高さ 250 の図の中の位置。
const NODES = [
  { label: 'インターネット', note: '利用者', left: 0, top: 95, icon: Globe, tone: 'bg-kinet-soft text-kinet' },
  { label: '公開 URL', note: 'ルート', left: 190, top: 95, icon: RouteIcon, tone: 'bg-kroute-soft text-kroute' },
  { label: 'アプリ', note: 'ワークロード', left: 380, top: 25, icon: Boxes, tone: 'bg-kwork-soft text-kwork' },
  { label: 'データ', note: 'ボリューム', left: 380, top: 165, icon: HardDrive, tone: 'bg-kvol-soft text-kvol' },
]

const EDGES = [
  { d: 'M140,125 L190,125', color: 'var(--kind-route)' },
  { d: 'M330,125 C355,125 355,55 380,55', color: 'var(--kind-workload)' },
  { d: 'M450,85 L450,165', color: 'var(--kind-volume)' },
]

export function AuthStage() {
  return (
    <aside className="relative hidden flex-col justify-between overflow-hidden border-r border-line bg-inset p-10 lg:flex">
      <AnimatedGridPattern
        numSquares={28}
        maxOpacity={0.18}
        duration={3}
        className="text-accent [mask-image:radial-gradient(70%_60%_at_40%_45%,#000,transparent)]"
      />
      <p className="relative inline-flex items-center gap-2 text-[0.9375rem] font-semibold">
        <LaunchsMark />
        launchs
      </p>

      <div className="relative mx-auto w-full max-w-[32.5rem]">
        <h2 className="text-[2.25rem] leading-[1.35] font-bold tracking-tight">
          コードを渡すと、
          <br />
          公開 URL になる。
        </h2>
        <p className="mt-3 text-[0.9375rem] text-muted-foreground">ビルドも、公開も、データの保存も、ひとつの画面で。</p>

        <div className="relative mt-10 h-[15.625rem] w-[32.5rem] origin-top-left scale-90 xl:scale-100" aria-hidden>
          <svg width="520" height="250" className="absolute inset-0">
            {EDGES.map((edge, index) => (
              <g key={edge.d}>
                <path d={edge.d} fill="none" stroke="var(--edge)" strokeWidth="1.5" />
                <FlowPulse d={edge.d} color={edge.color} duration={2.2} delay={index * 0.5} />
              </g>
            ))}
          </svg>
          {NODES.map((node) => (
            <div
              key={node.label}
              className="absolute flex h-[3.75rem] w-[8.75rem] items-center gap-2 rounded-[0.875rem] border border-line bg-surface px-2.5 shadow-raise"
              style={{ left: node.left, top: node.top }}
            >
              <span className={`grid size-8 shrink-0 place-items-center rounded-lg ${node.tone}`}>
                <node.icon className="size-4" />
              </span>
              <span className="min-w-0 leading-tight">
                <span className="block text-[0.71875rem] font-semibold whitespace-nowrap">{node.label}</span>
                <span className="block truncate text-[0.65625rem] text-muted-foreground">{node.note}</span>
              </span>
            </div>
          ))}
        </div>
      </div>

      <span className="relative" />
    </aside>
  )
}
