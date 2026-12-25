"use client"

// パネルで使う小さな部品(v2 と同じ形): 差分と「未反映の変更」の帯、行を足し引きする表

/** 変更があるときの帯。差分を出して、破棄か反映を選ぶ */
export function ApplyBar({ diff, busy, disabled, onDiscard, onApply }: { diff: string[]; busy?: boolean; disabled?: boolean; onDiscard: () => void; onApply: () => void }) {
  if (diff.length === 0) return null
  return (
    <div className="applybar" role="status">
      <span className="pdot" aria-hidden="true" />
      <div className="grow">
        <strong>未反映の変更があります</strong>
        {diff.map((line) => (
          <div className="diffline" key={line}>
            {line}
          </div>
        ))}
      </div>
      <button className="btn" onClick={onDiscard}>
        破棄
      </button>
      <button className="btn primary" disabled={busy || disabled} onClick={onApply}>
        反映する
      </button>
    </div>
  )
}

/** 名前ごとの差分(+ 追加、~ 変更、- 削除)。値は出さない */
export function diffByKey(before: Map<string, string>, after: Map<string, string>, what: string): string[] {
  const lines: string[] = []
  after.forEach((value, key) => {
    if (!before.has(key)) lines.push("+ " + what + " " + key)
    else if (before.get(key) !== value) lines.push("~ " + what + " " + key)
  })
  before.forEach((_, key) => {
    if (!after.has(key)) lines.push("- " + what + " " + key)
  })
  return lines
}

/** 行を外す × ボタン */
export function RemoveButton({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <button className="btn ghost ico" aria-label={label} onClick={onClick}>
      ×
    </button>
  )
}
