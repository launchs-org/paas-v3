"use client"

// 1 台の大きさ(CPU とメモリ)を、タイルから選ぶ部品。数字で決めることもできる

import { useState } from "react"
import { ErrorLine } from "@/components/ui"
import { cpuOk, memOk } from "@/lib/format"

/** タイルに並べる大きさ。use は、選ぶときの目安 */
export const SIZES = [
  { cpu: "0.25", memory: "256", use: "小さなサイト、bot" },
  { cpu: "0.5", memory: "512", use: "ふつうの Web アプリ、API" },
  { cpu: "1", memory: "1024", use: "画像を扱うアプリ、WordPress" },
  { cpu: "1", memory: "2048", use: "データベース、Java のアプリ" },
  { cpu: "2", memory: "4096", use: "計算やメモリを多く使うもの" },
]

/** 大きさを選ぶ部品。CPU とメモリは、入力の途中も持てるように文字で受け渡す */
export function SizeBox({ cpu, memory, onChange }: { cpu: string; memory: string; onChange: (cpu: string, memory: string) => void }) {
  const [custom, setCustom] = useState(false)
  const known = SIZES.some((size) => size.cpu === cpu && size.memory === memory)
  const editing = custom || !known
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
      <div className="lbl" style={{ margin: 0 }}>
        1 台の CPU とメモリ
      </div>
      <div className="sizes" role="group" aria-label="1 台の CPU とメモリ">
        {SIZES.map((size) => (
          <button key={size.cpu + size.memory} className="size" aria-pressed={!editing && size.cpu === cpu && size.memory === memory} onClick={() => { setCustom(false); onChange(size.cpu, size.memory) }}>
            <strong>{size.cpu + " コア"}</strong>
            <strong>{size.memory + " MB"}</strong>
            <span className="sub">{size.use}</span>
          </button>
        ))}
        <button className="size" aria-pressed={editing} onClick={() => setCustom(true)}>
          <strong>数字で決める</strong>
          <span className="sub">CPU 0.05 〜 4 コア、メモリ 64 〜 8192 MB</span>
        </button>
      </div>
      {editing && (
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
      )}
      {!cpuOk(cpu) && <ErrorLine>CPU は 0.05 〜 4 の数字で入れてください。</ErrorLine>}
      {!memOk(memory) && <ErrorLine>メモリは 64 〜 8192 の数字で入れてください。</ErrorLine>}
    </div>
  )
}
