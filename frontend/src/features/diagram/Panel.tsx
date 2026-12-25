"use client"

// 構成図の右のパネル: 押したカードの中身。幅は、左の端を引いて変えられる

import { useEffect, useState, type PointerEvent, type ReactNode } from "react"

/** パネルの幅(px)の範囲と初期値、覚えておく名前 */
const MIN_WIDTH = 420
const MAX_WIDTH = 1100
const FIRST_WIDTH = 560
const WIDTH_KEY = "launchs-panel-width"

/** 覚えている幅を読む(サーバーと、覚えていないときは初期値) */
function savedWidth(): number {
  if (typeof window === "undefined") return FIRST_WIDTH
  const saved = Number(localStorage.getItem(WIDTH_KEY))
  return saved >= MIN_WIDTH && saved <= MAX_WIDTH ? saved : FIRST_WIDTH
}

/** 右のパネル。Esc か「閉じる」で閉じる */
export function Panel({ title, onClose, children }: { title: string; onClose: () => void; children: ReactNode }) {
  const [width, setWidth] = useState(savedWidth)
  useEffect(() => {
    const close = (event: globalThis.KeyboardEvent) => {
      // 窓(確認など)が開いているときの Esc は、窓の側のもの
      if (event.key === "Escape" && !document.querySelector(".scrim")) onClose()
    }
    window.addEventListener("keydown", close)
    return () => window.removeEventListener("keydown", close)
  }, [onClose])
  const drag = (event: PointerEvent<HTMLDivElement>) => {
    const right = event.currentTarget.parentElement?.getBoundingClientRect().right ?? window.innerWidth
    const move = (next: globalThis.PointerEvent) => {
      const size = Math.min(MAX_WIDTH, Math.max(MIN_WIDTH, right - next.clientX))
      setWidth(size)
      localStorage.setItem(WIDTH_KEY, String(Math.round(size)))
    }
    const stop = () => {
      window.removeEventListener("pointermove", move)
      window.removeEventListener("pointerup", stop)
    }
    window.addEventListener("pointermove", move)
    window.addEventListener("pointerup", stop)
  }
  return (
    <aside className="side" aria-label={title} style={{ width: "min(" + width + "px, 100%)" }}>
      <div className="side-handle" aria-hidden="true" onPointerDown={drag} />
      <div className="side-head">
        <strong>{title}</strong>
        <button className="btn" onClick={onClose}>
          閉じる
        </button>
      </div>
      <div className="side-body">{children}</div>
    </aside>
  )
}
