import { Check, ChevronDown, Copy } from 'lucide-react'
import { useEffect, useId, useState, type ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { Dialog } from '@/components/launchs/dialog'
import { FieldError, FieldHint, inputClass, selectClass } from '@/components/launchs/ui'
import { getTerm } from '@/lib/terms'
import { cn } from '@/lib/utils'

/* ----------------------------- 用語のリンク ----------------------------- */

export function TermDialog({
  term,
  open,
  onOpenChange,
}: {
  term: string
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const entry = getTerm(term)
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={`「${entry.name}」とは`}
      width="sm"
      footer={
        <Button variant="primary" size="sm" onClick={() => onOpenChange(false)} data-autofocus>
          わかった
        </Button>
      }
    >
      <div className="space-y-3 text-[13px] leading-relaxed">
        <p className="text-foreground">{entry.description}</p>
        <div className="rounded-xl border border-line bg-inset px-3 py-2.5">
          <p className="text-[11.5px] font-semibold text-muted-foreground">なぜ大事？</p>
          <p className="mt-1 text-muted-foreground">{entry.why}</p>
        </div>
        {entry.example && (
          <div>
            <p className="text-[11.5px] font-semibold text-muted-foreground">たとえば</p>
            <p className="mt-1 text-foreground/85">{entry.example}</p>
          </div>
        )}
      </div>
    </Dialog>
  )
}

export function TermLink({
  term,
  children,
  className,
}: {
  term: string
  children?: ReactNode
  className?: string
}) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className={cn(
          'inline cursor-help rounded-sm font-[inherit] text-[length:inherit] leading-[inherit] text-accent underline decoration-accent/40 decoration-dotted underline-offset-[3px] transition-colors hover:decoration-accent',
          className,
        )}
      >
        {children === undefined ? term : children}
        <span aria-hidden className="ml-px align-super text-[0.72em] font-semibold opacity-75">
          ?
        </span>
        <span className="sr-only">（{term} の説明を開く）</span>
      </button>
      <TermDialog term={term} open={open} onOpenChange={setOpen} />
    </>
  )
}

/* ----------------------------- コピー ----------------------------- */

export function CopyButton({
  value,
  label = false,
  className,
  disabled,
}: {
  value: string
  label?: boolean
  className?: string
  disabled?: boolean
}) {
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (!copied) return
    const timer = window.setTimeout(() => setCopied(false), 2000)
    return () => window.clearTimeout(timer)
  }, [copied])

  async function handleCopy() {
    try {
      await navigator.clipboard.writeText(value)
    } catch {
      /* クリップボードが使えない環境では、見た目だけ切り替える */
    }
    setCopied(true)
  }

  return (
    <button
      type="button"
      disabled={disabled}
      onClick={handleCopy}
      aria-label={copied ? 'コピーしました' : 'コピー'}
      className={cn(
        'inline-flex shrink-0 items-center justify-center gap-1 rounded-md transition-colors disabled:pointer-events-none disabled:opacity-45',
        label ? 'h-6 px-1.5 text-[11.5px] font-medium' : 'size-6',
        copied ? 'text-success' : 'text-faint hover:bg-subtle hover:text-foreground',
        className,
      )}
    >
      {copied ? <Check className="size-3.5" aria-hidden /> : <Copy className="size-3.5" aria-hidden />}
      {label && <span>{copied ? 'コピーしました' : 'コピー'}</span>}
      <span role="status" className="sr-only">
        {copied ? 'コピーしました' : ''}
      </span>
    </button>
  )
}

/* ----------------------------- 切替 ----------------------------- */

export function Segmented<T extends string>({
  options,
  value,
  onChange,
  ariaLabel,
  size = 'sm',
  className,
}: {
  options: { value: T; label: ReactNode; disabled?: boolean; title?: string }[]
  value: T
  onChange: (value: T) => void
  ariaLabel: string
  size?: 'xs' | 'sm'
  className?: string
}) {
  return (
    <div
      role="group"
      aria-label={ariaLabel}
      className={cn('relative inline-flex max-w-full items-center gap-0.5 overflow-x-auto no-scrollbar rounded-lg border border-line bg-subtle/70 p-0.5 [&>*]:shrink-0', className)}
    >
      {options.map((option) => {
        const active = option.value === value
        return (
          <button
            key={option.value}
            type="button"
            aria-pressed={active}
            disabled={option.disabled}
            title={option.title}
            onClick={() => onChange(option.value)}
            className={cn(
              'inline-flex items-center justify-center gap-1 rounded-md font-medium whitespace-nowrap transition-colors disabled:pointer-events-none disabled:opacity-40',
              size === 'xs' ? 'h-6 px-2 text-[11.5px]' : 'h-7 px-2.5 text-[12.5px]',
              active
                ? 'bg-surface text-foreground shadow-card'
                : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {option.label}
          </button>
        )
      })}
    </div>
  )
}

export function Select({
  className,
  children,
  invalid,
  ...props
}: React.SelectHTMLAttributes<HTMLSelectElement> & { invalid?: boolean }) {
  return (
    <span className={cn('relative block', className)}>
      <select
        aria-invalid={invalid || undefined}
        className={cn(selectClass, invalid && 'border-danger focus:border-danger focus:ring-danger/15')}
        {...props}
      >
        {children}
      </select>
      <ChevronDown className="pointer-events-none absolute top-1/2 right-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
    </span>
  )
}

export function Toggle({
  checked,
  onChange,
  label,
  disabled,
}: {
  checked: boolean
  onChange: (checked: boolean) => void
  label: string
  disabled?: boolean
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!checked)}
      className={cn(
        'relative inline-flex h-[18px] w-8 shrink-0 items-center rounded-full transition-colors disabled:opacity-45',
        checked ? 'bg-accent' : 'bg-line-strong',
      )}
    >
      <span
        className={cn(
          'absolute top-[2px] size-[14px] rounded-full bg-white shadow-[0_1px_2px_rgba(0,0,0,0.25)] transition-transform',
          checked ? 'translate-x-[16px]' : 'translate-x-[2px]',
        )}
      />
    </button>
  )
}

/* ----------------------------- 入力のまとまり ----------------------------- */

export function Field({
  label,
  htmlFor,
  term,
  hint,
  error,
  aside,
  children,
  className,
}: {
  label: ReactNode
  htmlFor?: string
  term?: string
  hint?: ReactNode
  error?: ReactNode
  aside?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <div className={className}>
      <div className="mb-1.5 flex items-baseline justify-between gap-2">
        <label htmlFor={htmlFor} className="text-[12.5px] leading-none font-medium text-foreground">
          {label}
          {term && (
            <TermLink term={term} className="ml-1.5 font-normal">
              {''}
            </TermLink>
          )}
        </label>
        {aside}
      </div>
      {children}
      <FieldHint>{hint}</FieldHint>
      <FieldError>{error}</FieldError>
    </div>
  )
}

/* ----------------------------- 大きさ ----------------------------- */

export interface SizeValue {
  cpu: number
  memory_mb: number
}

const SIZE_PRESETS = [
  { cpu: 0.25, memory_mb: 256, desc: '小さなサイト、bot' },
  { cpu: 0.5, memory_mb: 512, desc: 'ふつうの Web アプリ、API' },
  { cpu: 1, memory_mb: 1024, desc: '画像を扱うアプリ、WordPress' },
  { cpu: 1, memory_mb: 2048, desc: 'データベース、Java のアプリ' },
  { cpu: 2, memory_mb: 4096, desc: '計算やメモリを多く使うもの' },
]

export function SizePicker({
  value,
  onChange,
  ariaLabel = '大きさ',
}: {
  value: SizeValue
  onChange: (size: SizeValue) => void
  ariaLabel?: string
}) {
  const matched = SIZE_PRESETS.find((item) => item.cpu === value.cpu && item.memory_mb === value.memory_mb)
  const [customMode, setCustomMode] = useState(false)
  const [cpuText, setCpuText] = useState(String(value.cpu))
  const [memText, setMemText] = useState(String(value.memory_mb))
  const custom = customMode || !matched

  const cpuNum = Number(cpuText)
  const memNum = Number(memText)
  const cpuOk = cpuText.trim() !== '' && Number.isFinite(cpuNum) && cpuNum >= 0.05 && cpuNum <= 4
  const memOk = memText.trim() !== '' && Number.isInteger(memNum) && memNum >= 64 && memNum <= 8192

  function enterCustom() {
    setCustomMode(true)
    setCpuText(String(value.cpu))
    setMemText(String(value.memory_mb))
  }

  function handleCpu(next: string) {
    setCpuText(next)
    const count = Number(next)
    if (next.trim() !== '' && Number.isFinite(count) && count >= 0.05 && count <= 4 && memOk) {
      onChange({ cpu: Math.round(count * 100) / 100, memory_mb: memNum })
    }
  }

  function handleMem(next: string) {
    setMemText(next)
    const count = Number(next)
    if (next.trim() !== '' && Number.isInteger(count) && count >= 64 && count <= 8192 && cpuOk) {
      onChange({ cpu: cpuNum, memory_mb: count })
    }
  }

  return (
    <div>
      <div role="radiogroup" aria-label={ariaLabel} className="grid grid-cols-2 gap-2 lg:grid-cols-3">
        {SIZE_PRESETS.map((preset) => {
          const selected = !custom && matched === preset
          return (
            <button
              key={`${preset.cpu}-${preset.memory_mb}`}
              type="button"
              role="radio"
              aria-checked={selected}
              onClick={() => {
                setCustomMode(false)
                onChange({ cpu: preset.cpu, memory_mb: preset.memory_mb })
              }}
              className={cn(
                'relative rounded-xl border px-3 py-2.5 text-left transition-[border-color,background-color,box-shadow]',
                selected
                  ? 'border-accent bg-accent-soft shadow-[0_0_0_1px_var(--accent)]'
                  : 'border-line bg-surface hover:border-line-strong hover:bg-inset',
              )}
            >
              <span className="flex items-center justify-between gap-2">
                <span className="font-mono text-[12.5px] font-medium tracking-tight text-foreground">
                  {preset.cpu} コア / {preset.memory_mb} MB
                </span>
                {selected && <Check className="size-3.5 shrink-0 text-accent" aria-hidden />}
              </span>
              <span className="mt-1 block text-[11.5px] leading-snug text-muted-foreground">{preset.desc}</span>
            </button>
          )
        })}
        <button
          type="button"
          role="radio"
          aria-checked={custom}
          onClick={enterCustom}
          className={cn(
            'relative rounded-xl border px-3 py-2.5 text-left transition-[border-color,background-color,box-shadow]',
            custom
              ? 'border-accent bg-accent-soft shadow-[0_0_0_1px_var(--accent)]'
              : 'border-line bg-surface hover:border-line-strong hover:bg-inset',
          )}
        >
          <span className="flex items-center justify-between gap-2">
            <span className="text-[12.5px] font-medium text-foreground">数字で決める</span>
            {custom && <Check className="size-3.5 shrink-0 text-accent" aria-hidden />}
          </span>
          <span className="mt-1 block text-[11.5px] leading-snug text-muted-foreground">0.05〜4 コア / 64〜8192 MB</span>
        </button>
      </div>

      {custom && (
        <div className="mt-3 grid grid-cols-2 gap-3 rounded-xl border border-line bg-inset px-3 py-3 sm:max-w-md">
          <div>
            <label htmlFor="size-cpu" className="mb-1 block text-[12px] font-medium text-muted-foreground">
              CPU（コア）
            </label>
            <input
              id="size-cpu"
              type="number"
              inputMode="decimal"
              min={0.05}
              max={4}
              step={0.05}
              value={cpuText}
              onChange={(event) => handleCpu(event.target.value)}
              aria-invalid={!cpuOk || undefined}
              className={cn(inputClass, 'tnum', !cpuOk && 'border-danger')}
            />
            <FieldError>{!cpuOk && '0.05 から 4 の間で入れてください。'}</FieldError>
          </div>
          <div>
            <label htmlFor="size-mem" className="mb-1 block text-[12px] font-medium text-muted-foreground">
              メモリ（MB）
            </label>
            <input
              id="size-mem"
              type="number"
              inputMode="numeric"
              min={64}
              max={8192}
              step={64}
              value={memText}
              onChange={(event) => handleMem(event.target.value)}
              aria-invalid={!memOk || undefined}
              className={cn(inputClass, 'tnum', !memOk && 'border-danger')}
            />
            <FieldError>{!memOk && '64 から 8192 の間で入れてください。'}</FieldError>
          </div>
        </div>
      )}
    </div>
  )
}

/* ----------------------------- 台数 ----------------------------- */

export function ReplicaPicker({
  value,
  onChange,
  min = 1,
  max = 5,
  ariaLabel = '台数',
  disabled,
}: {
  value: number
  onChange: (value: number) => void
  min?: number
  max?: number
  ariaLabel?: string
  disabled?: boolean
}) {
  const nums = Array.from({ length: max - min + 1 }, (_, index) => min + index)
  return (
    <div
      role="radiogroup"
      aria-label={ariaLabel}
      className="inline-flex items-center gap-0.5 rounded-lg border border-line bg-subtle/70 p-0.5"
    >
      {nums.map((count) => {
        const active = count === value
        return (
          <button
            key={count}
            type="button"
            role="radio"
            aria-checked={active}
            aria-label={`${count} 台`}
            disabled={disabled}
            onClick={() => onChange(count)}
            className={cn(
              'h-7 min-w-8 rounded-md px-2 text-[12.5px] font-medium tnum transition-colors disabled:pointer-events-none disabled:opacity-45',
              active ? 'bg-surface text-foreground shadow-card' : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {count}
          </button>
        )
      })}
    </div>
  )
}

/* ----------------------------- 差分の帯 ----------------------------- */

export interface DiffRow {
  kind: 'added' | 'changed' | 'removed'
  text: string
}

const DIFF_SIGN = {
  added: { sign: '+', className: 'text-success' },
  changed: { sign: '~', className: 'text-warning' },
  removed: { sign: '-', className: 'text-danger' },
}

export function DiffBar({
  rows,
  onDiscard,
  onApply,
  applyLabel = '反映する',
  discardLabel = '破棄',
  note,
  applyDisabled,
  className,
}: {
  rows: DiffRow[]
  onDiscard: () => void
  onApply: () => void
  applyLabel?: string
  discardLabel?: string
  note?: ReactNode
  applyDisabled?: boolean
  className?: string
}) {
  if (rows.length === 0) return null
  return (
    <div
      className={cn(
        'sticky top-0 z-20 rounded-xl border border-warning/30 bg-warning-soft/95 px-3 py-2.5 shadow-card backdrop-blur-sm',
        className,
      )}
    >
      <div className="flex flex-wrap items-start gap-x-3 gap-y-2">
        <div className="min-w-0 flex-1 basis-[220px]">
          <p className="flex items-center gap-1.5 text-[12.5px] font-semibold text-foreground">
            <span className="inline-block size-2 shrink-0 rounded-full bg-warning" aria-hidden />
            未反映の変更があります
          </p>
          <ul className="mt-1.5 flex flex-wrap gap-1.5">
            {rows.map((row, index) => {
              const meta = DIFF_SIGN[row.kind]
              return (
                <li
                  key={`${row.text}-${index}`}
                  className="inline-flex max-w-full items-center gap-1 rounded-md border border-warning/20 bg-surface/85 px-1.5 py-0.5 text-[11.5px] leading-snug text-foreground"
                >
                  <span className={cn('font-mono font-semibold', meta.className)} aria-hidden>
                    {meta.sign}
                  </span>
                  <span className="truncate">
                    <span className="sr-only">{row.kind === 'added' ? '追加: ' : row.kind === 'changed' ? '変更: ' : '削除: '}</span>
                    {row.text}
                  </span>
                </li>
              )
            })}
          </ul>
          {note && <p className="mt-1.5 text-[11.5px] text-muted-foreground">{note}</p>}
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          <Button variant="ghost" size="sm" onClick={onDiscard}>
            {discardLabel}
          </Button>
          <Button variant="primary" size="sm" onClick={onApply} disabled={applyDisabled}>
            {applyLabel}
          </Button>
        </div>
      </div>
    </div>
  )
}

/* ----------------------------- 使用量のバー ----------------------------- */

export function UsageBar({
  label,
  value,
  max,
  unit,
  className,
  compact = false,
}: {
  label: ReactNode
  value: number
  max: number
  unit?: string
  className?: string
  compact?: boolean
}) {
  const ratio = max > 0 ? value / max : 1
  const pct = Math.min(100, Math.max(0, Math.round(ratio * 100)))
  const tone = ratio >= 1 ? 'bg-danger' : ratio >= 0.8 ? 'bg-warning' : 'bg-foreground/70'
  return (
    <div className={className}>
      <div className="flex items-baseline justify-between gap-2">
        <span className={cn('text-muted-foreground', compact ? 'text-[11.5px]' : 'text-[12.5px]')}>{label}</span>
        <span className={cn('tnum text-foreground', compact ? 'text-[11.5px]' : 'text-[12.5px] font-medium')}>
          {value.toLocaleString('ja-JP')}
          <span className="text-muted-foreground"> / {max.toLocaleString('ja-JP')}</span>
          {unit && <span className="ml-1 text-muted-foreground">{unit}</span>}
        </span>
      </div>
      <div className={cn('mt-1.5 overflow-hidden rounded-full bg-subtle', compact ? 'h-1' : 'h-1.5')}>
        <div className={cn('h-full rounded-full transition-[width]', tone)} style={{ width: `${pct}%` }} />
      </div>
    </div>
  )
}

/* ----------------------------- 検索の入力 ----------------------------- */

export function SearchInput({
  value,
  onChange,
  placeholder,
  ariaLabel,
  className,
}: {
  value: string
  onChange: (value: string) => void
  placeholder?: string
  ariaLabel: string
  className?: string
}) {
  const id = useId()
  return (
    <input
      id={id}
      type="search"
      aria-label={ariaLabel}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      placeholder={placeholder}
      className={cn(inputClass, 'sm:max-w-xs', className)}
    />
  )
}
