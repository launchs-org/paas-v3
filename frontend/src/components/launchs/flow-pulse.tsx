// 線の上を流れる光。「通信が流れている」「処理が進んでいる」ことを表す所だけで使う。

import { usePrefersReducedMotion } from '@/lib/use-reduced-motion'

export function FlowPulse({ d, color, duration = 2.4, delay = 0 }: { d: string; color: string; duration?: number; delay?: number }) {
  const reduceMotion = usePrefersReducedMotion()
  // 動きを減らす設定の人には、線だけを見せる。
  if (reduceMotion) return null
  return (
    <g style={{ filter: `drop-shadow(0 0 4px ${color})` }}>
      {/* pathLength を 100 にそろえて、線の長さに関係なく同じ長さの光にする */}
      <path d={d} fill="none" stroke={color} strokeWidth={3} strokeLinecap="round" pathLength={100} strokeDasharray="14 186">
        <animate attributeName="stroke-dashoffset" from="200" to="0" dur={`${duration}s`} begin={`-${delay}s`} repeatCount="indefinite" />
      </path>
    </g>
  )
}
