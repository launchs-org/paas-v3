import { ArrowLeft, CircleAlert, Info, LoaderCircle, RotateCw, Square, TriangleAlert } from 'lucide-react'
import { Link } from '@/lib/router'
import type { ReactNode } from 'react'
import { PageGuide, type GuideKey } from '@/components/launchs/page-guide'
import { BlurFade } from '@/components/ui/blur-fade'
import { cn } from '@/lib/utils'
import type { WorkloadStatus } from '@/api/types'

/* ----------------------------- 状態の印 ----------------------------- */

const STATUS_META: Record<
  WorkloadStatus,
  { label: string; color: string; soft: string }
> = {
  running: { label: '稼働中', color: 'text-success', soft: 'bg-success-soft' },
  preparing: { label: '準備中', color: 'text-accent', soft: 'bg-accent-soft' },
  problem: { label: '問題あり', color: 'text-warning', soft: 'bg-warning-soft' },
  stopped: { label: '停止中', color: 'text-muted-foreground', soft: 'bg-subtle' },
  deleting: { label: '削除中', color: 'text-muted-foreground', soft: 'bg-subtle' },
}

export function StatusGlyph({ status, className }: { status: WorkloadStatus; className?: string }) {
  if (status === 'running') {
    return (
      <span className={cn('relative inline-flex size-2.5 shrink-0', className)} aria-hidden>
        <span className="absolute inset-0 rounded-full bg-success/35 ls-ripple" />
        <span className="relative m-auto size-2 rounded-full bg-success" />
      </span>
    )
  }
  if (status === 'preparing' || status === 'deleting') {
    return <LoaderCircle className={cn('size-3.5 shrink-0 ls-spin', status === 'preparing' ? 'text-accent' : 'text-faint', className)} aria-hidden />
  }
  if (status === 'problem') {
    return <TriangleAlert className={cn('size-3.5 shrink-0 text-warning', className)} aria-hidden />
  }
  return <Square className={cn('size-2.5 shrink-0 fill-current text-faint', className)} aria-hidden />
}

export function StatusMark({
  status,
  label,
  variant = 'plain',
  className,
}: {
  status: WorkloadStatus
  label?: string
  variant?: 'plain' | 'pill'
  className?: string
}) {
  const meta = STATUS_META[status]
  const text = label ?? meta.label
  if (variant === 'pill') {
    return (
      <span
        className={cn(
          'inline-flex h-5 items-center gap-1.5 rounded-full px-2 text-[0.78125rem] leading-none font-medium whitespace-nowrap',
          meta.soft,
          meta.color,
          className,
        )}
      >
        <StatusGlyph status={status} />
        {text}
      </span>
    )
  }
  return (
    <span className={cn('inline-flex items-center gap-1.5 text-[0.8125rem] leading-none font-medium whitespace-nowrap', meta.color, className)}>
      <StatusGlyph status={status} />
      {text}
    </span>
  )
}

/** 状態の印（ワークロード以外の状態にも使う） */
export function ToneDot({ tone, className }: { tone: 'success' | 'accent' | 'warning' | 'danger' | 'muted' | 'violet' | 'yellow'; className?: string }) {
  const map = {
    success: 'bg-success',
    accent: 'bg-accent',
    warning: 'bg-warning',
    danger: 'bg-danger',
    muted: 'bg-faint',
    violet: 'bg-kwork',
    yellow: 'bg-kvol',
  }
  return <span className={cn('inline-block size-2 shrink-0 rounded-full', map[tone], className)} aria-hidden />
}

/* ----------------------------- 読み込み ----------------------------- */

export function Spinner({ className }: { className?: string }) {
  return <LoaderCircle className={cn('size-4 ls-spin text-accent', className)} aria-hidden />
}

export function LoadingBlock({ label = '読み込んでいます...', className }: { label?: string; className?: string }) {
  return (
    <div role="status" className={cn('flex items-center justify-center gap-2.5 rounded-card border border-dashed border-line bg-inset px-4 py-10 text-[0.875rem] text-muted-foreground', className)}>
      <Spinner />
      {label}
    </div>
  )
}

export function ErrorBlock({
  reason = '通信が途中で切れました。時間をおいて、もう一度お試しください。',
  onRetry,
  className,
}: {
  reason?: string
  onRetry?: () => void
  className?: string
}) {
  return (
    <div role="alert" className={cn('flex flex-col items-center gap-2 rounded-card border border-danger-border bg-danger-soft/60 px-4 py-8 text-center', className)}>
      <p className="text-[0.84375rem] font-semibold text-foreground">読み込めませんでした。</p>
      <p className="max-w-sm text-[0.84375rem] leading-relaxed text-muted-foreground text-pretty">{reason}</p>
      {onRetry && (
        <button
          type="button"
          onClick={onRetry}
          className="mt-1 inline-flex h-7 items-center gap-1.5 rounded-lg border border-line bg-surface px-2.5 text-[0.84375rem] font-medium hover:bg-subtle"
        >
          <RotateCw className="size-3.5" aria-hidden />
          再読み込み
        </button>
      )}
    </div>
  )
}

/* ----------------------------- 入力の誤り ----------------------------- */

export function FieldError({ children, className }: { children?: ReactNode; className?: string }) {
  if (!children) return null
  return (
    <p role="alert" className={cn('mt-1.5 flex items-start gap-1.5 text-[0.8125rem] leading-snug text-danger', className)}>
      <CircleAlert className="mt-px size-3.5 shrink-0" aria-hidden />
      <span>{children}</span>
    </p>
  )
}

export function FieldHint({ children, className }: { children?: ReactNode; className?: string }) {
  if (!children) return null
  return <p className={cn('mt-1.5 text-[0.8125rem] leading-snug text-muted-foreground', className)}>{children}</p>
}

/* ----------------------------- 帯・箱 ----------------------------- */

export function Callout({
  tone = 'neutral',
  title,
  children,
  className,
}: {
  tone?: 'neutral' | 'info' | 'warn' | 'danger' | 'success'
  title?: ReactNode
  children?: ReactNode
  className?: string
}) {
  const map = {
    neutral: 'border-line bg-inset text-muted-foreground',
    info: 'border-accent-border bg-accent-soft/70 text-foreground',
    warn: 'border-warning/25 bg-warning-soft/80 text-foreground',
    danger: 'border-danger-border bg-danger-soft/70 text-foreground',
    success: 'border-success/25 bg-success-soft/80 text-foreground',
  }
  const iconMap = {
    neutral: Info,
    info: Info,
    warn: TriangleAlert,
    danger: CircleAlert,
    success: Info,
  }
  const iconColor = {
    neutral: 'text-faint',
    info: 'text-accent',
    warn: 'text-warning',
    danger: 'text-danger',
    success: 'text-success',
  }
  const Icon = iconMap[tone]
  return (
    <div className={cn('flex gap-2.5 rounded-xl border px-3 py-2.5 text-[0.84375rem] leading-relaxed', map[tone], className)}>
      <Icon className={cn('mt-0.5 size-4 shrink-0', iconColor[tone])} aria-hidden />
      <div className="min-w-0 flex-1">
        {title && <p className="font-semibold text-foreground">{title}</p>}
        {children && <div className={cn(title && 'mt-0.5', 'text-muted-foreground')}>{children}</div>}
      </div>
    </div>
  )
}

export function Card({ className, children, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div className={cn('rounded-card border border-line bg-surface shadow-card', className)} {...props}>
      {children}
    </div>
  )
}

export function CardHeader({
  title,
  description,
  icon,
  actions,
  className,
}: {
  title: ReactNode
  description?: ReactNode
  icon?: ReactNode
  actions?: ReactNode
  className?: string
}) {
  return (
    <div className={cn('flex flex-wrap items-start justify-between gap-3 px-4 pt-3.5 pb-3 sm:px-5', className)}>
      <div className="flex min-w-0 items-start gap-2.5">
        {icon && <span className="mt-0.5 text-muted-foreground">{icon}</span>}
        <div className="min-w-0">
          <h2 className="text-[0.875rem] font-semibold">{title}</h2>
          {description && <p className="mt-0.5 text-[0.84375rem] leading-relaxed text-muted-foreground text-pretty">{description}</p>}
        </div>
      </div>
      {actions && <div className="flex flex-wrap items-center gap-1.5">{actions}</div>}
    </div>
  )
}

export function SectionTitle({ children, className, aside }: { children: ReactNode; className?: string; aside?: ReactNode }) {
  return (
    <div className={cn('flex items-center justify-between gap-3', className)}>
      <h3 className="text-[0.78125rem] font-semibold text-muted-foreground">{children}</h3>
      {aside}
    </div>
  )
}

export function EmptyState({
  title,
  description,
  action,
  icon,
  className,
}: {
  title: ReactNode
  description?: ReactNode
  action?: ReactNode
  icon?: ReactNode
  className?: string
}) {
  return (
    <div className={cn('relative isolate flex flex-col items-center gap-2 overflow-hidden rounded-card border border-dashed border-line-strong/80 bg-inset px-6 py-10 text-center', className)}>
      <div className="dot-grid absolute inset-0 -z-10 [mask-image:radial-gradient(60%_70%_at_50%_40%,#000,transparent)]" aria-hidden />
      {icon && <div className="mb-1 grid size-10 place-items-center rounded-xl border border-line bg-surface text-muted-foreground shadow-card">{icon}</div>}
      <p className="text-[0.875rem] font-semibold text-foreground text-balance">{title}</p>
      {description && <p className="max-w-md text-[0.84375rem] leading-relaxed text-muted-foreground text-pretty">{description}</p>}
      {action && <div className="mt-2">{action}</div>}
    </div>
  )
}

/* ----------------------------- ページの見出し ----------------------------- */

export function PageHeader({
  title,
  description,
  actions,
  terms,
  back,
  eyebrow,
  guide,
}: {
  title: ReactNode
  description?: ReactNode
  actions?: ReactNode
  terms?: ReactNode
  back?: { href: string; label: string }
  eyebrow?: ReactNode
  guide?: GuideKey
}) {
  return (
    <div className="mb-7">
      {back && (
        <Link href={back.href} className="mb-3 inline-flex items-center gap-1 text-[0.84375rem] font-medium text-muted-foreground hover:text-foreground">
          <ArrowLeft className="size-3.5" aria-hidden />
          {back.label}
        </Link>
      )}
      {eyebrow && <div className="mb-1.5">{eyebrow}</div>}
      <div className="flex flex-wrap items-start justify-between gap-x-4 gap-y-3">
        {/* 動きは見出しだけに付ける(外側に付けると、中の固定表示の位置がずれる) */}
        <BlurFade className="min-w-0 flex-1 basis-[17.5rem]">
          <h1 className="text-[1.75rem] leading-tight font-bold tracking-tight text-balance">{title}</h1>
          {description && <p className="mt-1.5 max-w-2xl text-[0.875rem] leading-relaxed text-muted-foreground text-pretty">{description}</p>}
        </BlurFade>
        {/* 作るボタンは、どの画面でも右上の同じ位置 */}
        <div className="flex shrink-0 flex-wrap items-center gap-2">
          {terms}
          {actions}
        </div>
      </div>
      {guide && (
        <div className="flex flex-col">
          <PageGuide page={guide} />
        </div>
      )}
    </div>
  )
}

/* ----------------------------- 表 ----------------------------- */

export function TableWrap({ children, className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return (
    <div className={cn('relative overflow-x-auto scroll-thin rounded-card border border-line bg-surface shadow-card', className)} {...props}>
      {children}
    </div>
  )
}

export function Th({ children, className, ...props }: React.ThHTMLAttributes<HTMLTableCellElement>) {
  return (
    <th
      scope="col"
      className={cn('px-3 py-2 text-left text-[0.78125rem] font-medium whitespace-nowrap text-muted-foreground', className)}
      {...props}
    >
      {children}
    </th>
  )
}

export function Td({ children, className, ...props }: React.TdHTMLAttributes<HTMLTableCellElement>) {
  return (
    <td className={cn('px-3 py-2.5 align-middle text-[0.875rem]', className)} {...props}>
      {children}
    </td>
  )
}

/* ----------------------------- 小さな部品 ----------------------------- */

export function Mono({ children, className }: { children: ReactNode; className?: string }) {
  return <span className={cn('font-mono text-[0.8125rem]', className)}>{children}</span>
}

export function Dot({ className }: { className?: string }) {
  return <span className={cn('text-faint', className)} aria-hidden>·</span>
}

export function Kbd({ children }: { children: ReactNode }) {
  return (
    <kbd className="inline-flex h-5 min-w-5 items-center justify-center rounded border border-line bg-surface px-1 font-mono text-[0.71875rem] text-muted-foreground shadow-[0_1px_0_var(--border)]">
      {children}
    </kbd>
  )
}

export function CountBadge({ children, tone = 'neutral' }: { children: ReactNode; tone?: 'neutral' | 'accent' | 'warn' | 'danger' }) {
  const map = {
    neutral: 'bg-subtle text-muted-foreground',
    accent: 'bg-accent-soft text-accent',
    warn: 'bg-warning-soft text-warning',
    danger: 'bg-danger-soft text-danger',
  }
  return (
    <span className={cn('inline-flex h-5 min-w-5 items-center justify-center rounded-full px-1.5 text-[0.75rem] leading-none font-medium tnum', map[tone])}>
      {children}
    </span>
  )
}

/** ラベルの付いた入力欄の外枠。見た目と読み上げ名をそろえる。 */
export const inputClass =
  'h-[2.125rem] w-full rounded-lg border border-line bg-surface px-2.5 text-[0.875rem] text-foreground placeholder:text-faint shadow-[inset_0_1px_2px_rgba(28,29,36,0.04)] transition-colors hover:border-line-strong focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/15 disabled:bg-subtle disabled:text-muted-foreground'

export const textareaClass =
  'w-full rounded-lg border border-line bg-surface px-2.5 py-2 font-mono text-[0.8125rem] leading-relaxed text-foreground placeholder:text-faint shadow-[inset_0_1px_2px_rgba(28,29,36,0.04)] transition-colors hover:border-line-strong focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/15'

export const selectClass =
  'h-[2.125rem] w-full appearance-none rounded-lg border border-line bg-surface pr-8 pl-2.5 text-[0.875rem] text-foreground transition-colors hover:border-line-strong focus:border-accent focus:outline-none focus:ring-2 focus:ring-accent/15'
