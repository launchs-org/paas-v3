import type { Metadata } from "next"
import type { ReactNode } from "react"
import "./globals.css"
import { Providers } from "@/components/Providers"

export const metadata: Metadata = {
  title: "launchs",
  description: "コンテナを、かんたんに公開できます。",
}

/** 表示の明るさを、描く前に決める(最初に一瞬だけ明るくなるのを防ぐ) */
const THEME_SCRIPT =
  "try{var t=localStorage.getItem('launchs-theme');if(!t)t=matchMedia('(prefers-color-scheme: dark)').matches?'dark':'light';document.documentElement.dataset.theme=t}catch(error){document.documentElement.dataset.theme='light'}"

/** すべての画面の外枠 */
export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="ja" suppressHydrationWarning>
      <head>
        {/* eslint-disable-next-line no-restricted-syntax -- 固定の文字列で、利用者の入れた文字ではない */}
        <script dangerouslySetInnerHTML={{ __html: THEME_SCRIPT }} />
      </head>
      <body>
        <div className="k" lang="ja">
          <Providers>{children}</Providers>
        </div>
      </body>
    </html>
  )
}
