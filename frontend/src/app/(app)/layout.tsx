import type { ReactNode } from "react"
import { Shell } from "@/components/Shell"

/** ログインが要る画面の外枠 */
export default function AppLayout({ children }: { children: ReactNode }) {
  return <Shell>{children}</Shell>
}
