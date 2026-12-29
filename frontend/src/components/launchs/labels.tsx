// ワークロードのラベル。システムのラベル(灰色)は外せず、利用者のラベル(青)は付け外しできる。
import { X } from 'lucide-react'
import { useState } from 'react'
import type { Label } from '@/api/types'
import { inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

function Chip({ label, onRemove }: { label: Label; onRemove?: () => void }) {
  return (
    <span
      className={cn(
        'inline-flex h-6 items-center gap-1 rounded-full px-2.5 text-[0.75rem] font-medium whitespace-nowrap',
        label.system ? 'bg-subtle text-muted-foreground' : 'bg-accent-soft text-accent',
      )}
    >
      {label.name}
      {onRemove && (
        <button type="button" onClick={onRemove} aria-label={`ラベル ${label.name} を外す`} className="-mr-1 grid size-4 place-items-center rounded-full hover:bg-surface">
          <X className="size-3" aria-hidden />
        </button>
      )}
    </span>
  )
}

/** ラベルを並べる(表示だけ) */
export function LabelList({ labels }: { labels: Label[] }) {
  return (
    <span className="flex flex-wrap gap-1.5">
      {labels.map((label) => (
        <Chip key={`${label.system}-${label.name}`} label={label} />
      ))}
    </span>
  )
}

/** ラベルを並べて、利用者のラベルを足したり外したりする */
export function LabelEditor({ labels, onChange }: { labels: Label[]; onChange: (names: string[]) => void }) {
  const [text, setText] = useState('')
  const own = labels.filter((label) => !label.system).map((label) => label.name)
  return (
    <div className="space-y-2.5">
      <div className="flex flex-wrap gap-1.5">
        {labels.map((label) => (
          <Chip key={`${label.system}-${label.name}`} label={label} onRemove={label.system ? undefined : () => onChange(own.filter((name) => name !== label.name))} />
        ))}
      </div>
      <form
        className="flex gap-2"
        onSubmit={(event) => {
          event.preventDefault()
          const name = text.trim()
          if (!name) return
          onChange([...own, name])
          setText('')
        }}
      >
        <input
          value={text}
          onChange={(event) => setText(event.target.value)}
          maxLength={30}
          aria-label="足すラベル"
          placeholder="例: 本番"
          className={cn(inputClass, 'h-8 w-[12.5rem]')}
        />
        <Button type="submit" variant="outline" size="sm" disabled={!text.trim() || own.length >= 10}>
          ラベルを足す
        </Button>
      </form>
    </div>
  )
}
