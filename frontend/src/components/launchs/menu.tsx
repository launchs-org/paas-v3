import { useEffect, useRef, useState, type ReactNode } from 'react'
import { cn } from '@/lib/utils'

/** 押すと開く小さなメニュー。外側を押すか Esc で閉じる。 */
export function Dropdown({
  trigger,
  align = 'start',
  menuClassName,
  children,
}: {
  trigger: ReactNode
  align?: 'start' | 'end'
  menuClassName?: string
  children: (close: () => void) => ReactNode
}) {
  const [open, setOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: PointerEvent) {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false)
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [open])

  return (
    <div
      ref={rootRef}
      className="relative"
      onClick={(event) => {
        const target = event.target as HTMLElement
        if (target.closest('button,[role="menuitem"]')) {
          setOpen((value) => !value)
        }
      }}
    >
      {trigger}
      {open && (
        <div
          role="menu"
          className={cn(
            'absolute top-full z-50 mt-1.5 w-max min-w-[12.5rem] rounded-xl border border-line bg-surface p-1 shadow-float ls-rise',
            align === 'end' ? 'right-0' : 'left-0',
            menuClassName,
          )}
        >
          {children(() => setOpen(false))}
        </div>
      )}
    </div>
  )
}

export function MenuLabel({ children }: { children: ReactNode }) {
  return <div className="px-2.5 pt-1.5 pb-1 text-[0.78125rem] font-medium text-faint">{children}</div>
}

export function MenuDivider() {
  return <div className="-mx-1 my-1 h-px bg-line" role="separator" />
}

export const menuItemClass =
  'flex w-full items-center gap-2 rounded-lg px-2.5 py-[0.4375rem] text-left text-[0.875rem] text-foreground transition-colors hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none disabled:pointer-events-none disabled:opacity-45'

export function MenuItem({
  children,
  onClick,
  disabled,
  danger,
  className,
}: {
  children: ReactNode
  onClick?: () => void
  disabled?: boolean
  danger?: boolean
  className?: string
}) {
  return (
    <button
      type="button"
      role="menuitem"
      disabled={disabled}
      onClick={onClick}
      className={cn(menuItemClass, danger && 'text-danger hover:bg-danger-soft', className)}
    >
      {children}
    </button>
  )
}
