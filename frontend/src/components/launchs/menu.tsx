import ButtonBase from '@mui/material/ButtonBase'
import Popover from '@mui/material/Popover'
import { useState, type ReactNode } from 'react'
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
  // 開いているときだけ、場所の基準にする要素を持つ。
  const [anchor, setAnchor] = useState<HTMLElement | null>(null)
  const horizontal = align === 'end' ? 'right' : 'left'
  return (
    <div
      className="relative"
      onClick={(event) => {
        const target = event.target as HTMLElement
        // メニューの中の押下も親へ伝わる(portal のため)。引き金の中だけを見る。
        if (!event.currentTarget.contains(target)) return
        if (target.closest('button,[role="menuitem"]')) setAnchor(event.currentTarget)
      }}
    >
      {trigger}
      <Popover
        open={anchor !== null}
        anchorEl={anchor}
        onClose={() => setAnchor(null)}
        anchorOrigin={{ vertical: 'bottom', horizontal }}
        transformOrigin={{ vertical: 'top', horizontal }}
        slotProps={{ paper: { role: 'menu', className: cn('mt-1.5 min-w-[200px] rounded-lg bg-surface py-1.5', menuClassName) } }}
      >
        {children(() => setAnchor(null))}
      </Popover>
    </div>
  )
}

export function MenuLabel({ children }: { children: ReactNode }) {
  return <div className="px-4 pt-1.5 pb-1 text-[12.5px] font-medium text-faint">{children}</div>
}

export function MenuDivider() {
  return <div className="my-1.5 h-px bg-line" role="separator" />
}

export const menuItemClass =
  'flex w-full items-center gap-3 px-4 py-2 text-left text-[14px] text-foreground transition-colors hover:bg-subtle focus-visible:bg-subtle focus-visible:outline-none disabled:pointer-events-none disabled:opacity-45'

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
    <ButtonBase
      role="menuitem"
      disabled={disabled}
      onClick={onClick}
      className={cn(menuItemClass, danger && 'text-danger hover:bg-danger-soft', className)}
    >
      {children}
    </ButtonBase>
  )
}
