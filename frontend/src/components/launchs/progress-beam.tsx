// 準備中や実行中のものの枠を回る光。置く側は、位置の基準(relative か absolute)と角の丸みを持つこと。

import { BorderBeam } from '@/components/ui/border-beam'

export function ProgressBeam() {
  return <BorderBeam size={70} duration={3.5} borderWidth={2} colorFrom="var(--accent)" colorTo="var(--kind-service)" />
}
