// 案内で使う、左から右への小さな図。

import { ArrowRight } from 'lucide-react'
import { Fragment } from 'react'
import { cn } from '@/lib/utils'

export interface FlowNode {
  icon: React.ComponentType<{ className?: string }>
  tone: string
  title: string
  note: string
}

export function IntroFlow({ nodes, className }: { nodes: FlowNode[]; className?: string }) {
  return (
    <div className={cn('flex flex-col items-stretch gap-2 sm:flex-row sm:items-center', className)}>
      {nodes.map((node, index) => (
        <Fragment key={node.title}>
          {index > 0 && <ArrowRight className="size-4 shrink-0 rotate-90 self-center text-faint sm:rotate-0" aria-hidden />}
          <div className="flex min-w-0 flex-1 flex-col items-center gap-1.5 rounded-xl border border-line bg-surface px-2 py-3 text-center">
            <span className={cn('grid size-9 place-items-center rounded-lg', node.tone)}>
              <node.icon className="size-4.5" aria-hidden />
            </span>
            <span className="text-[0.8125rem] leading-tight font-semibold text-foreground">{node.title}</span>
            <span className="text-[0.71875rem] leading-snug text-muted-foreground">{node.note}</span>
          </div>
        </Fragment>
      ))}
    </div>
  )
}
