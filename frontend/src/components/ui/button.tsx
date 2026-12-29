// ボタン。見た目と押したときの波紋は Material UI の Button を使う。

import MuiButton, { type ButtonProps as MuiButtonProps } from '@mui/material/Button'
import type { ButtonHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

export type ButtonVariant =
  | 'primary'
  | 'outline'
  | 'ghost'
  | 'soft'
  | 'danger'
  | 'danger-outline'
  | 'link'

export type ButtonSize = 'xs' | 'sm' | 'md' | 'lg' | 'icon' | 'icon-sm' | 'icon-xs'

const MUI: Record<ButtonVariant, Pick<MuiButtonProps, 'variant' | 'color'>> = {
  primary: { variant: 'contained', color: 'primary' },
  outline: { variant: 'outlined', color: 'primary' },
  ghost: { variant: 'text', color: 'inherit' },
  soft: { variant: 'text', color: 'primary' },
  danger: { variant: 'contained', color: 'error' },
  'danger-outline': { variant: 'outlined', color: 'error' },
  link: { variant: 'text', color: 'primary' },
}

const SIZES: Record<ButtonSize, string> = {
  xs: 'h-7 gap-1 px-2.5 text-[13px]',
  sm: 'h-8.5 gap-1.5 px-3 text-[14px]',
  md: 'h-9.5 gap-1.5 px-4 text-[14.5px]',
  lg: 'h-11 gap-2 px-5 text-[15px]',
  icon: 'size-9.5 p-0',
  'icon-sm': 'size-8.5 p-0',
  'icon-xs': 'size-7 p-0',
}

// Link を同じ見た目にするための class。ボタンそのものには Button を使う。
const LINK_VARIANTS: Record<ButtonVariant, string> = {
  primary: 'bg-accent text-[var(--primary-foreground)] hover:brightness-110',
  outline: 'border border-line bg-surface text-accent hover:bg-accent-soft',
  ghost: 'text-muted-foreground hover:bg-subtle hover:text-foreground',
  soft: 'bg-accent-soft text-accent',
  danger: 'bg-danger text-white',
  'danger-outline': 'border border-danger-border text-danger hover:bg-danger-soft',
  link: 'h-auto px-0 text-accent underline-offset-4 hover:underline',
}

export function buttonClass(variant: ButtonVariant = 'outline', size: ButtonSize = 'md', className?: string) {
  return cn(
    'inline-flex shrink-0 items-center justify-center rounded-[3px] font-medium whitespace-nowrap transition-all select-none',
    'disabled:pointer-events-none disabled:opacity-45 [&_svg]:pointer-events-none [&_svg]:shrink-0',
    LINK_VARIANTS[variant],
    SIZES[size],
    className,
  )
}

export interface ButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'color'> {
  variant?: ButtonVariant
  size?: ButtonSize
}

export function Button({ variant = 'outline', size = 'md', className, type = 'button', ...props }: ButtonProps) {
  return (
    <MuiButton
      type={type}
      {...MUI[variant]}
      className={cn('shrink-0 whitespace-nowrap [&_svg]:shrink-0', SIZES[size], variant === 'link' && 'h-auto px-0', className)}
      {...props}
    />
  )
}
