// 右の詳細パネルで共通に使う、タブと見出し。カードで囲まず、見出しと余白だけで区切る。
import Tab from '@mui/material/Tab'
import Tabs from '@mui/material/Tabs'
import { cn } from '@/lib/utils'

export function PanelTabs<Key extends string>({ tabs, value, onChange, className }: {
  tabs: { key: Key; label: string }[]
  value: Key
  onChange: (key: Key) => void
  className?: string
}) {
  return (
    <Tabs value={value} onChange={(_event, next: Key) => onChange(next)} variant="scrollable" scrollButtons={false} className={cn('min-h-11', className)}>
      {tabs.map((item) => (
        <Tab key={item.key} value={item.key} label={item.label} className="min-h-11 min-w-0 px-3 text-[14px]" />
      ))}
    </Tabs>
  )
}

export function Section({ title, action, children }: { title: string; action?: React.ReactNode; children: React.ReactNode }) {
  return (
    <section>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <h3 className="text-[13.5px] font-semibold text-muted-foreground">{title}</h3>
        {action}
      </div>
      {children}
    </section>
  )
}
