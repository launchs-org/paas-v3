import { Suspense } from "react"
import { AdminPanel } from "@/features/admin/AdminPanel"

/** 管理者の画面 */
export default function AdminPage() {
  return (
    <Suspense>
      <AdminPanel />
    </Suspense>
  )
}
