import MuiDialog from '@mui/material/Dialog'
import IconButton from '@mui/material/IconButton'
import { X } from 'lucide-react'
import { useId, useRef, type ReactNode } from 'react'
import { Button, type ButtonVariant } from '@/components/ui/button'
import { CopyButton } from '@/components/launchs/controls'
import { cn } from '@/lib/utils'

const WIDTHS = {
  sm: 'max-w-[460px]',
  md: 'max-w-[620px]',
  lg: 'max-w-[880px]',
  xl: 'max-w-[1000px]',
  '2xl': 'max-w-[1100px]',
  '3xl': 'max-w-[1160px]',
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

  // 開ききってから、指定の場所か最初の欄にフォーカスを移す。閉じ込めと Esc は MUI がする。
  const focusFirst = () => {
    const target =
      panelRef.current?.querySelector<HTMLElement>('[data-autofocus]') ??
      panelRef.current?.querySelector<HTMLElement>('input:not([type=hidden]), textarea, select')
    target?.focus()
  }

  return (
    <MuiDialog
      open={open}
      onClose={() => onOpenChange(false)}
      maxWidth={false}
      aria-labelledby={titleId}
      slotProps={{
        paper: { ref: panelRef, className: cn('m-3 flex max-h-[92dvh] w-full flex-col overflow-hidden rounded-2xl bg-surface sm:m-6', WIDTHS[width]) },
        transition: { onEntered: focusFirst },
      }}
    >
      <div className="flex items-start gap-3 px-6 pt-6 pb-5 sm:px-8">
        <div className="min-w-0 flex-1">
          <h2 id={titleId} className="text-[20px] leading-snug font-medium text-balance">
            {title}
          </h2>
          {description && <p className="mt-1.5 text-[13.5px] leading-relaxed text-muted-foreground text-pretty">{description}</p>}
        </div>
        <IconButton size="small" onClick={() => onOpenChange(false)} aria-label="閉じる" className="-mt-1 -mr-2">
          <X className="size-4.5" aria-hidden />
        </IconButton>
      </div>
      {children && <div className={cn('scroll-thin min-h-0 flex-1 overflow-y-auto px-6 pb-7 sm:px-8', bodyClassName)}>{children}</div>}
      {footer && <div className="flex flex-wrap items-center justify-end gap-2 px-6 py-4 sm:px-8">{footer}</div>}
    </MuiDialog>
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
          <Button variant="ghost" size="md" onClick={() => onOpenChange(false)} data-autofocus>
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
      {children && <div className="text-[14px] leading-relaxed text-muted-foreground">{children}</div>}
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
      {children && <div className="text-[14px] leading-relaxed text-muted-foreground">{children}</div>}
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
        {note && <div className="text-[13.5px] leading-relaxed text-muted-foreground">{note}</div>}
        <SecretValue value={value} />
      </div>
    </Dialog>
  )
}

export function SecretValue({ value }: { value: string }) {
  return (
    <div className="flex items-center gap-2 rounded-xl border border-warning/30 bg-warning-soft/60 px-3 py-2.5">
      <code className="min-w-0 flex-1 font-mono text-[14px] break-all text-foreground select-all">{value}</code>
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
