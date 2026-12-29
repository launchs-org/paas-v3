// Cloudflare Turnstile(人が操作しているかの確認)の widget。通ると token を親に渡す。

import { useEffect, useRef, useState } from 'react'

const SCRIPT = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'

interface TurnstileApi {
  render: (element: HTMLElement, options: Record<string, unknown>) => string
  remove: (widgetId: string) => void
}

declare global {
  interface Window {
    turnstile?: TurnstileApi
  }
}

/** script は 1 回だけ読み込む。失敗したときは消して、次に開いたときに読み直せるようにする */
let loading: Promise<TurnstileApi> | null = null
function load(): Promise<TurnstileApi> {
  loading ??= new Promise<TurnstileApi>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = SCRIPT
    script.async = true
    const fail = () => {
      loading = null
      script.remove()
      reject(new Error('turnstile を読み込めません'))
    }
    script.onload = () => (window.turnstile ? resolve(window.turnstile) : fail())
    script.onerror = fail
    document.head.appendChild(script)
  })
  return loading
}

export function Turnstile({ siteKey, attempt, onToken }: { siteKey: string; attempt: number; onToken: (token: string) => void }) {
  const container = useRef<HTMLDivElement>(null)
  const [failed, setFailed] = useState(false)

  // attempt が進んだら作り直す(token は 1 回しか使えないため)。
  useEffect(() => {
    let widgetId = ''
    let gone = false
    load()
      .then((turnstile) => {
        if (gone || !container.current) return
        setFailed(false)
        widgetId = turnstile.render(container.current, {
          sitekey: siteKey,
          size: 'flexible',
          theme: document.documentElement.classList.contains('dark') ? 'dark' : 'light',
          callback: onToken,
          'expired-callback': () => onToken(''),
          'error-callback': () => onToken(''),
        })
      })
      .catch(() => setFailed(true))
    return () => {
      gone = true
      if (widgetId) window.turnstile?.remove(widgetId)
    }
  }, [siteKey, attempt, onToken])

  return (
    <div>
      <div ref={container} className="min-h-[65px]" />
      {failed && <p className="text-[13px] text-danger">確認の部品を読み込めません。広告ブロックを切るか、ページを読み直してください。</p>}
    </div>
  )
}
