"use client"

// 画面の上に出す、確かめや入力のための窓(見本の .scrim と .dialog)

import { createContext, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from "react"
import { TERMS, type TermKey } from "@/lib/terms"

/** 窓の枠。Esc で閉じ、開いている間は中の最初の入力に移る。閉じたら、押した場所に戻る */
export function Dialog({ label, onClose, children }: { label: string; onClose: () => void; children: ReactNode }) {
  const boxRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const before = document.activeElement as HTMLElement | null
    const first = boxRef.current?.querySelector<HTMLElement>("input,select,textarea,button:not([data-skip])")
    first?.focus()
    return () => before?.focus?.()
  }, [])
  return (
    <div
      className="scrim"
      onKeyDown={(event) => {
        if (event.key === "Escape") onClose()
      }}
    >
      <div className="dialog" role="dialog" aria-modal="true" aria-label={label} ref={boxRef}>
        {children}
      </div>
    </div>
  )
}

/** 確かめの窓の中身 */
interface AskOptions {
  title: string
  body: string
  label: string
}

/** 窓を出す関数 */
interface DialogApi {
  /** 「やめる」と「実行する」を出して、押された方を返す */
  confirm: (options: AskOptions) => Promise<boolean>
  /** 失敗などを知らせる */
  alert: (title: string, body: string) => Promise<void>
}

const DialogContext = createContext<DialogApi | null>(null)

/** 確かめの窓と知らせの窓を、どの画面からでも出せるようにする */
export function DialogProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<{ kind: "confirm" | "alert"; options: AskOptions; resolve: (value: boolean) => void } | null>(null)
  const confirm = useCallback(
    (options: AskOptions) => new Promise<boolean>((resolve) => setState({ kind: "confirm", options, resolve })),
    [],
  )
  const alert = useCallback(
    (title: string, body: string) =>
      new Promise<void>((resolve) => setState({ kind: "alert", options: { title, body, label: "閉じる" }, resolve: () => resolve() })),
    [],
  )
  const close = (value: boolean) => {
    state?.resolve(value)
    setState(null)
  }
  return (
    <DialogContext.Provider value={{ confirm, alert }}>
      {children}
      {state && (
        <Dialog label={state.options.title} onClose={() => close(false)}>
          <h2>{state.options.title}</h2>
          <p>{state.options.body}</p>
          <div className="actions" style={{ justifyContent: "flex-end" }}>
            {state.kind === "confirm" && (
              <button className="btn" onClick={() => close(false)}>
                やめる
              </button>
            )}
            <button className="btn primary" onClick={() => close(true)}>
              {state.options.label}
            </button>
          </div>
        </Dialog>
      )}
    </DialogContext.Provider>
  )
}

/** 確かめの窓を使う */
export function useDialogs(): DialogApi {
  const value = useContext(DialogContext)
  if (!value) throw new Error("DialogProvider の中で使ってください")
  return value
}

/** 「?」の用語の窓 */
export function TermDialog({ term, onClose }: { term: TermKey; onClose: () => void }) {
  const text = TERMS[term]
  return (
    <Dialog label={text.title + "とは"} onClose={onClose}>
      <h2>{text.title}とは</h2>
      <p>{text.body}</p>
      <div className="why">
        <h3>なんで必要なの?</h3>
        <p>{text.why}</p>
      </div>
      <div className="why">
        <h3>たとえば</h3>
        <p>{text.example}</p>
      </div>
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn primary" onClick={onClose}>
          閉じる
        </button>
      </div>
    </Dialog>
  )
}

/** 用語の「?」ボタンの並び。押すと説明の窓が開く */
export function Terms({ items }: { items: { term: TermKey; label?: string }[] }) {
  const [open, setOpen] = useState<TermKey | null>(null)
  return (
    <div className="terms">
      {items.map((item) => (
        <button key={item.term} className="qm" aria-haspopup="dialog" onClick={() => setOpen(item.term)}>
          <span aria-hidden="true">?</span>
          {item.label ?? TERMS[item.term].title + "とは"}
        </button>
      ))}
      {open && <TermDialog term={open} onClose={() => setOpen(null)} />}
    </div>
  )
}
