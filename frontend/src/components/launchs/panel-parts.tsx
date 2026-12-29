// 右の詳細パネルで共通に使う、タブと見出し。カードで囲まず、見出しと余白だけで区切る。
import { cn } from '@/lib/utils'

export function PanelTabs<Key extends string>({ tabs, value, onChange, className }: {
  tabs: { key: Key; label: string }[]
  value: Key
  onChange: (key: Key) => void
  className?: string
}) {
  return (
    <div className={cn('no-scrollbar flex gap-5 overflow-x-auto', className)}>
      {tabs.map((item) => (
        <button
          key={item.key}
          type="button"
          onClick={() => onChange(item.key)}
          aria-current={value === item.key ? 'page' : undefined}
          className={cn(
            'relative h-9 shrink-0 text-[0.84375rem] font-medium whitespace-nowrap transition-colors',
            value === item.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
          )}
        >
          {item.label}
          {value === item.key && <span className="absolute inset-x-0 -bottom-px h-[2px] rounded-full bg-foreground" aria-hidden />}
        </button>
      ))}
    </div>
  )
}

export function Section({ title, action, children }: { title: string; action?: React.ReactNode; children: React.ReactNode }) {
  return (
    <section>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-[0.84375rem] font-semibold text-muted-foreground">{title}</h3>
        {action}
      </div>
      {children}
    </section>
  )
}
