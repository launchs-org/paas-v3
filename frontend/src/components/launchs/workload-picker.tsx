// ワークロードを選ぶ列。ログとメトリクスの画面で使う。

import { cn } from '@/lib/utils'

export function WorkloadPicker({
  workloads,
  value,
  onChange,
  all,
  className,
}: {
  workloads: { id: string; name: string }[]
  value: string
  onChange: (workloadId: string) => void
  /** 「すべて」を出すか */
  all?: boolean
  className?: string
}) {
  return (
    <div role="group" aria-label="表示するワークロード" className={cn('no-scrollbar flex shrink-0 items-center gap-2 overflow-x-auto', className)}>
      <span className="shrink-0 pr-1 text-[0.78125rem] font-semibold text-muted-foreground">ワークロード</span>
      {[...(all ? [{ id: '', name: 'すべて' }] : []), ...workloads].map((workload) => (
        <button
          key={workload.id}
          type="button"
          aria-pressed={value === workload.id}
          onClick={() => onChange(workload.id)}
          className={cn(
            'h-8 shrink-0 rounded-lg border px-3 text-[0.8125rem] whitespace-nowrap transition-colors',
            value === workload.id ? 'border-accent bg-accent-soft font-medium text-accent' : 'border-line bg-surface text-muted-foreground hover:bg-subtle hover:text-foreground',
          )}
        >
          {workload.name}
        </button>
      ))}
    </div>
  )
}
