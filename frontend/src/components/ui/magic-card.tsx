// 押せるカードの枠。マウスを重ねると、Material の影で浮き上がる。

import Paper from '@mui/material/Paper'
import { cn } from '@/lib/utils'

export function MagicCard({ children, className }: { children?: React.ReactNode; className?: string; gradientFrom?: string; gradientTo?: string; gradientColor?: string; gradientSize?: number; gradientOpacity?: number }) {
  return (
    <Paper variant="outlined" className={cn('relative h-full rounded-[inherit] bg-surface transition-shadow duration-200 hover:shadow-raise', className)}>
      {children}
    </Paper>
  )
}
