"use client"

// 「直前のどれだけを見るか」を選ぶ部品(使用量とアクセスログで使う)

/** 選べる期間。key は API の range の値 */
export const PERIODS = [
  { key: "1h", label: "1 時間" },
  { key: "6h", label: "6 時間" },
  { key: "24h", label: "24 時間" },
  { key: "7d", label: "7 日" },
]

/** 期間を選ぶボタンの並び */
export function PeriodSelect({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  return (
    <div role="group" aria-label="期間" style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
      {PERIODS.map((period) => (
        <button key={period.key} className="btn chip" aria-pressed={value === period.key} onClick={() => onChange(period.key)}>
          {period.label}
        </button>
      ))}
    </div>
  )
}
