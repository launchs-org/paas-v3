import { Suspense } from "react"
import { AuthForm } from "@/components/AuthForm"

/** 登録の画面 */
export default function SignupPage() {
  return (
    <Suspense>
      <AuthForm mode="signup" />
    </Suspense>
  )
}
