// カードの種類ごとの、色つきのアイコン(v2 の構成図と同じ形と色)

/** アイコンの形(線) */
const PATH = {
  internet: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
  route: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18",
  workload: "M12 3l8 4.5v9L12 21l-8-4.5v-9zM12 12l8-4.5M12 12v9M12 12L4 7.5",
  volume: "M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3zM4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3",
}

/** 角丸の四角に、線の絵を描いたアイコン */
export function KindIcon({ kind, size = 36 }: { kind: keyof typeof PATH; size?: number }) {
  const inner = Math.round(size * 0.58)
  return (
    <span className={"kind-icon k-" + kind} style={{ width: size, height: size }} aria-hidden="true">
      <svg viewBox="0 0 24 24" width={inner} height={inner} fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round">
        <path d={PATH[kind]} />
      </svg>
    </span>
  )
}
