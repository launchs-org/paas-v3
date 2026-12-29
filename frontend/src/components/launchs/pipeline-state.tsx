import { Ban, Check, Circle, LoaderCircle, MinusCircle, TriangleAlert } from 'lucide-react'
import type { PipelineRunState, PipelineStepState } from '@/api/pipelines'
import { cn } from '@/lib/utils'

const STATES: Record<PipelineRunState | PipelineStepState, { label: string; color: string; icon: typeof Check; spin?: boolean }> = {
  queued: { label: '順番待ち', color: 'text-muted-foreground', icon: Circle },
  pending: { label: '順番待ち', color: 'text-muted-foreground', icon: Circle },
  starting: { label: '起動中', color: 'text-accent', icon: LoaderCircle, spin: true },
  running: { label: '実行中', color: 'text-accent', icon: LoaderCircle, spin: true },
  succeeded: { label: '成功', color: 'text-success', icon: Check },
  failed: { label: '失敗', color: 'text-danger', icon: TriangleAlert },
  skipped: { label: '実行しなかった', color: 'text-faint', icon: MinusCircle },
  cancelled: { label: '中止', color: 'text-muted-foreground', icon: Ban },
}

/** 実行と step の状態の印 */
export function PipelineStateMark({ state, className }: { state: PipelineRunState | PipelineStepState; className?: string }) {
  const meta = STATES[state]
  const Icon = meta.icon
  return (
    <span className={cn('inline-flex items-center gap-1.5 text-[0.84375rem] font-medium whitespace-nowrap', meta.color, className)}>
      <Icon className={cn('size-3.5 shrink-0', meta.spin && 'ls-spin')} aria-hidden />
      {meta.label}
    </span>
  )
}
