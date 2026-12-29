import { X } from 'lucide-react'
import { useCallback, useEffect, useId, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import { Button, type ButtonVariant } from '@/components/ui/button'
import { CopyButton } from '@/components/launchs/controls'
import { cn } from '@/lib/utils'

const WIDTHS = {
  sm: 'sm:max-w-[28.75rem]',
  md: 'sm:max-w-[38.75rem]',
  lg: 'sm:max-w-[55rem]',
  xl: 'sm:max-w-[62.5rem]',
  '2xl': 'sm:max-w-[68.75rem]',
  '3xl': 'sm:max-w-[72.5rem]',
}

export function Dialog({
  open,
  onOpenChange,
  title,
  description,
  children,
  footer,
  width = 'md',
  bodyClassName,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  description?: ReactNode
  children?: ReactNode
  footer?: ReactNode
  width?: keyof typeof WIDTHS
  bodyClassName?: string
}) {
  const titleId = useId()
  const panelRef = useRef<HTMLDivElement>(null)
  // 呼び出し側は onOpenChange を描画のたびに作り直すので、ref に持つ。依存に入れると、
  // 1 文字打つたびに下の effect がやり直されて、フォーカスが最初の欄に戻ってしまう。
  const openChangeRef = useRef(onOpenChange)
  useEffect(() => {
    openChangeRef.current = onOpenChange
  })
  const close = useCallback(() => openChangeRef.current(false), [])

  useEffect(() => {
    if (!open) return
    const previouslyFocused = document.activeElement as HTMLElement | null
    const timer = window.setTimeout(() => {
      const target =
        panelRef.current?.querySelector<HTMLElement>('[data-autofocus]') ??
        panelRef.current?.querySelector<HTMLElement>('input:not([type=hidden]), textarea, select')
      ;(target ?? panelRef.current)?.focus()
    }, 30)

    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        event.preventDefault()
        close()
        return
      }
      if (event.key === 'Tab' && panelRef.current) {
        const nodes = panelRef.current.querySelectorAll<HTMLElement>(
          'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        )
        if (nodes.length === 0) return
        const first = nodes[0]
        const last = nodes[nodes.length - 1]
        if (event.shiftKey && document.activeElement === first) {
          event.preventDefault()
          last.focus()
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault()
          first.focus()
        }
      }
    }

    const overflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    document.addEventListener('keydown', onKeyDown)
    return () => {
      window.clearTimeout(timer)
      document.removeEventListener('keydown', onKeyDown)
      document.body.style.overflow = overflow
      previouslyFocused?.focus?.()
    }
  }, [open, close])

  if (!open || typeof document === 'undefined') return null

  return createPortal(
    <div className="fixed inset-0 z-[80] flex items-end justify-center sm:items-center sm:p-6">
      <div className="absolute inset-0 bg-[rgba(16,17,22,0.44)] backdrop-blur-[2px] ls-fade dark:bg-black/60" onClick={close} aria-hidden />
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        className={cn(
          'relative z-10 flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-t-2xl border border-line bg-surface shadow-float outline-none ls-dialog-in sm:rounded-card',
          WIDTHS[width],
        )}
      >
        <div className="flex items-start gap-3 px-6 pt-6 pb-5 sm:px-8">
          <div className="min-w-0 flex-1">
            <h2 id={titleId} className="text-[1.125rem] leading-snug font-semibold text-balance">
              {title}
            </h2>
            {description && <p className="mt-1 text-[0.84375rem] leading-relaxed text-muted-foreground text-pretty">{description}</p>}
          </div>
          <button
            type="button"
            onClick={close}
            aria-label="閉じる"
            className="-mt-0.5 -mr-1.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint transition-colors hover:bg-subtle hover:text-foreground"
          >
            <X className="size-4" aria-hidden />
          </button>
        </div>
        {children && <div className={cn('scroll-thin min-h-0 flex-1 overflow-y-auto px-6 pb-7 sm:px-8', bodyClassName)}>{children}</div>}
        {footer && (
          <div className="flex flex-wrap items-center justify-end gap-3 border-t border-line bg-inset px-6 py-4 sm:px-8">{footer}</div>
        )}
      </div>
    </div>,
    document.body,
  )
}

export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  children,
  confirmLabel,
  cancelLabel = 'キャンセル',
  tone = 'danger',
  onConfirm,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  children?: ReactNode
  confirmLabel: ReactNode
  cancelLabel?: string
  tone?: 'danger' | 'primary'
  onConfirm: () => void
}) {
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      width="sm"
      footer={
        <>
          <Button variant="outline" size="md" onClick={() => onOpenChange(false)} data-autofocus>
            {cancelLabel}
          </Button>
          <Button
            variant={tone === 'danger' ? 'danger' : 'primary'}
            size="md"
            onClick={() => {
              onConfirm()
              onOpenChange(false)
            }}
          >
            {confirmLabel}
          </Button>
        </>
      }
    >
      {children && <div className="text-[0.875rem] leading-relaxed text-muted-foreground">{children}</div>}
    </Dialog>
  )
}

export function NoticeDialog({
  open,
  onOpenChange,
  title,
  children,
  closeLabel = '閉じる',
  width = 'md',
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  children?: ReactNode
  closeLabel?: string
  width?: keyof typeof WIDTHS
}) {
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      width={width}
      footer={
        <Button variant="primary" size="md" onClick={() => onOpenChange(false)} data-autofocus>
          {closeLabel}
        </Button>
      }
    >
      {children && <div className="text-[0.875rem] leading-relaxed text-muted-foreground">{children}</div>}
    </Dialog>
  )
}

/** 1 回だけ見せる秘密の値を表示する窓 */
export function SecretDialog({
  open,
  onOpenChange,
  title,
  note,
  value,
  confirmLabel = '控えたので閉じる',
  footerExtra,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: ReactNode
  note?: ReactNode
  value: string
  confirmLabel?: string
  footerExtra?: ReactNode
}) {
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      width="md"
      footer={
        <>
          {footerExtra}
          <Button variant="primary" size="md" onClick={() => onOpenChange(false)}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        {note && <div className="text-[0.84375rem] leading-relaxed text-muted-foreground">{note}</div>}
        <SecretValue value={value} />
      </div>
    </Dialog>
  )
}

export function SecretValue({ value }: { value: string }) {
  return (
    <div className="flex items-center gap-2 rounded-xl border border-warning/30 bg-warning-soft/60 px-3 py-2.5">
      <code className="min-w-0 flex-1 font-mono text-[0.875rem] break-all text-foreground select-all">{value}</code>
      <CopyButton value={value} label />
    </div>
  )
}

export function DangerButton({
  children,
  onClick,
  size = 'md',
  variant = 'danger-outline',
}: {
  children: ReactNode
  onClick: () => void
  size?: 'sm' | 'md'
  variant?: ButtonVariant
}) {
  return (
    <Button variant={variant} size={size} onClick={onClick}>
      {children}
    </Button>
  )
}
