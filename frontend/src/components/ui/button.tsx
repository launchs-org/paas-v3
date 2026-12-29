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

const VARIANTS: Record<ButtonVariant, string> = {
  primary:
    'ls-sheen bg-primary text-primary-foreground shadow-[inset_0_1px_0_rgba(255,255,255,0.14)] hover:bg-primary/88 active:bg-primary/80',
  outline:
    'border border-line bg-surface text-foreground hover:border-line-strong hover:bg-subtle active:bg-line',
  ghost: 'text-muted-foreground hover:bg-subtle hover:text-foreground active:bg-line',
  soft: 'bg-subtle text-foreground hover:bg-line active:bg-line-strong/60',
  danger: 'bg-danger text-white hover:bg-danger/90 active:bg-danger/80',
  'danger-outline': 'border border-danger-border bg-surface text-danger hover:bg-danger-soft',
  link: 'h-auto px-0 text-accent underline-offset-4 hover:underline',
}

const SIZES: Record<ButtonSize, string> = {
  xs: 'h-7 gap-1 rounded-md px-2.5 text-[13px]',
  sm: 'h-8.5 gap-1.5 rounded-lg px-3 text-[14px]',
  md: 'h-9.5 gap-1.5 rounded-lg px-4 text-[14.5px]',
  lg: 'h-10 gap-2 rounded-lg px-4 text-[15px]',
  icon: 'size-9.5 rounded-lg',
  'icon-sm': 'size-8.5 rounded-lg',
  'icon-xs': 'size-7 rounded-md',
}

export function buttonClass(variant: ButtonVariant = 'outline', size: ButtonSize = 'md', className?: string) {
  return cn(
    'inline-flex shrink-0 items-center justify-center font-medium whitespace-nowrap transition-[background-color,border-color,color,box-shadow,transform] duration-150 select-none',
    'disabled:pointer-events-none disabled:opacity-45',
    '[&_svg]:pointer-events-none [&_svg]:shrink-0',
    variant !== 'link' && 'active:translate-y-px disabled:active:translate-y-0',
    VARIANTS[variant],
    SIZES[size],
    className,
  )
}

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  size?: ButtonSize
}

export function Button({ variant = 'outline', size = 'md', className, type = 'button', ...props }: ButtonProps) {
  return <button type={type} className={buttonClass(variant, size, className)} {...props} />
}
