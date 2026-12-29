// ワークロードの名前。押すと開けると分かるように、ボタンの形にする。

import { ArrowUpRight, Boxes } from 'lucide-react'
import { Link } from '@/lib/router'
import { cn } from '@/lib/utils'

export function WorkloadLink({ projectId, workloadId, name, note, className }: { projectId: string; workloadId: string; name: string; note?: string; className?: string }) {
  return (
    <Link
      href={`/projects/${projectId}/workloads/${workloadId}`}
      title={`${name} を開く`}
      className={cn(
        'inline-flex max-w-full items-center gap-2 rounded-lg border border-accent-border bg-accent-soft/60 px-3 py-1.5 font-mono text-[0.8125rem] font-medium text-accent transition-colors hover:bg-accent-soft hover:underline',
        className,
      )}
    >
      <Boxes className="size-3.5 shrink-0" aria-hidden />
      <span className="truncate">{name}</span>
      {note && <span className="shrink-0 font-sans text-[0.71875rem] text-muted-foreground">{note}</span>}
      <ArrowUpRight className="size-3.5 shrink-0" aria-hidden />
    </Link>
  )
}
