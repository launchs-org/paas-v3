"use client"

// 画面で何度も使う小さな部品

import { useEffect, useState, type ReactNode } from "react"
import { cpuOk, memOk, STATUS_VIEW } from "@/lib/format"

/** 状態の印と文(見本の .badge) */
export function StatusBadge({ status }: { status: string }) {
  const view = STATUS_VIEW[status] ?? STATUS_VIEW.stopped
  return (
    <span className={"badge st-" + view.kind}>
      {view.kind === "running" && (
        <svg aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="currentColor">
          <circle cx="7" cy="7" r="6" />
        </svg>
      )}
      {view.kind === "progressing" && (
        <svg aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="currentColor">
          <circle cx="7" cy="7" r="5" fill="none" stroke="currentColor" strokeWidth="2" strokeDasharray="4 3" />
        </svg>
      )}
      {view.kind === "degraded" && (
        <svg aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="currentColor">
          <path d="M7 .5 13.8 13H.2Z" />
        </svg>
      )}
      {view.kind === "stopped" && (
        <svg aria-hidden="true" width="13" height="13" viewBox="0 0 14 14" fill="currentColor">
          <rect x="1.5" y="1.5" width="11" height="11" />
        </svg>
      )}
      <span>{view.label}</span>
    </span>
  )
}

/** 文字をクリップボードに入れるボタン。押すと「コピーしました」に変わる */
export function CopyButton({ text, label = "コピー", ariaLabel }: { text: string; label?: string; ariaLabel?: string }) {
  const [done, setDone] = useState(false)
  useEffect(() => {
    if (!done) return
    const timer = setTimeout(() => setDone(false), 2000)
    return () => clearTimeout(timer)
  }, [done])
  return (
    <button
      className="btn"
      aria-label={ariaLabel}
      onClick={() => {
        navigator.clipboard?.writeText(text).catch(() => undefined)
        setDone(true)
      }}
    >
      {done ? "コピーしました" : label}
    </button>
  )
}

/** エラーの一行 */
export function ErrorLine({ children }: { children: ReactNode }) {
  return (
    <p className="err" role="alert">
      {children}
    </p>
  )
}

/** 読み込み中の表示 */
export function Loading({ text = "読み込んでいます..." }: { text?: string }) {
  return (
    <section className="card pad question loading" role="status">
      <span aria-hidden="true" className="spin" />
      <p className="sub">{text}</p>
    </section>
  )
}

/** 読み込みに失敗したときの表示。「もう一度読む」を付ける */
export function LoadFailed({ message, retry }: { message: string; retry: () => void }) {
  return (
    <div className="fail" role="alert">
      <strong>読み込めませんでした。</strong>
      <p>{message}</p>
      <div>
        <button className="btn" onClick={retry}>
          もう一度読む
        </button>
      </div>
    </div>
  )
}

/** 「準備中」の知らせ。まだ使えない機能に付ける */
export function ComingSoon({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="notice" role="status">
      <strong>{title}は準備中です。</strong>
      {children && <p className="sub">{children}</p>}
    </div>
  )
}

/** 選んで押す小さなボタンの並び(見本の .btn.chip) */
export function Chips<T extends string>({
  options,
  value,
  onPick,
  disabled,
}: {
  options: { value: T; label: string }[]
  value: T
  onPick: (value: T) => void
  disabled?: boolean
}) {
  return (
    <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
      {options.map((option) => (
        <button key={option.value} className="btn chip" disabled={disabled} aria-pressed={option.value === value} onClick={() => onPick(option.value)}>
          {option.label}
        </button>
      ))}
    </div>
  )
}

/** CPU とメモリの入力と、よく使う組み合わせ */
export function SizeBox({ cpu, memory, onChange }: { cpu: string; memory: string; onChange: (cpu: string, memory: string) => void }) {
  const presets: [string, string][] = [
    ["0.25", "256"],
    ["0.5", "512"],
    ["1", "1024"],
    ["2", "2048"],
  ]
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
      <div className="lbl" style={{ margin: 0 }}>
        CPU とメモリ
      </div>
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap" }}>
        <label>
          CPU(コア)
          <input className="short" inputMode="decimal" value={cpu} onChange={(event) => onChange(event.target.value.replace(/\s/g, ""), memory)} />
        </label>
        <label>
          メモリ(MB)
          <input className="short" inputMode="numeric" value={memory} onChange={(event) => onChange(cpu, event.target.value.replace(/\s/g, ""))} />
        </label>
      </div>
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
        {presets.map(([presetCpu, presetMemory]) => (
          <button
            key={presetCpu}
            className="btn chip"
            aria-pressed={cpu === presetCpu && memory === presetMemory}
            onClick={() => onChange(presetCpu, presetMemory)}
          >
            {presetCpu + " コア・" + presetMemory + " MB"}
          </button>
        ))}
      </div>
      {!cpuOk(cpu) && (
        <p className="err" role="alert">
          CPU は 0.05 〜 4 の数字で入れてください。
        </p>
      )}
      {!memOk(memory) && (
        <p className="err" role="alert">
          メモリは 64 〜 8192 の数字で入れてください。
        </p>
      )}
    </div>
  )
}

/** 使用量の棒 */
export function Meter({ used, limit }: { used: number; limit: number }) {
  const ratio = limit > 0 ? Math.min(100, Math.round((used / limit) * 100)) : 0
  return (
    <div className={"meter" + (used >= limit ? " full" : "")} role="progressbar" aria-valuemin={0} aria-valuemax={limit} aria-valuenow={used}>
      <span style={{ width: ratio + "%" }} />
    </div>
  )
}
