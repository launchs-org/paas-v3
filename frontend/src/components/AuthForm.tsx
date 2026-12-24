"use client"

// ログインと登録の画面(見本に無いので、同じ部品で作る)

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useState, type FormEvent } from "react"
import { ApiError, api, errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { User } from "@/lib/types"
import { ErrorLine } from "./ui"

/** 戻り先は、この画面の中の道だけにする(別のサイトへ飛ばされないように) */
function safeNext(value: string | null): string {
  return value && value.startsWith("/") && !value.startsWith("//") ? value : "/"
}

/** ログインか登録のフォーム */
export function AuthForm({ mode }: { mode: "login" | "signup" }) {
  const router = useRouter()
  const search = useSearchParams()
  const { data: config } = useApi<{ signup_mode: "open" | "invite" }>("/auth/config", { refreshInterval: 0 })
  const [userName, setUserName] = useState("")
  const [password, setPassword] = useState("")
  const [invitation, setInvitation] = useState("")
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)
  const needsInvitation = mode === "signup" && config?.signup_mode === "invite"
  const isSignup = mode === "signup"

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setError("")
    try {
      const body = isSignup
        ? { user_name: userName, password, ...(needsInvitation ? { invitation_code: invitation } : {}) }
        : { user_name: userName, password }
      const user = await api.post<User>(isSignup ? "/auth/signup" : "/auth/login", body)
      router.replace(user.must_change_password ? "/account" : safeNext(search.get("next")))
    } catch (failure) {
      setError(failure instanceof ApiError && failure.status === 401 ? "ユーザー名かパスワードが違います。" : errorText(failure))
      setBusy(false)
    }
  }

  return (
    <>
      <header className="top">
        <div className="bar">
          <span className="brand">launchs</span>
        </div>
      </header>
      <main>
        <div className="auth">
          <h1>{isSignup ? "登録する" : "ログイン"}</h1>
          <form className="card pad" style={{ marginTop: 16 }} onSubmit={submit}>
            <label>
              ユーザー名
              <input value={userName} onChange={(event) => setUserName(event.target.value.trim())} autoComplete="username" required />
            </label>
            {isSignup && <p className="sub">3〜32 文字の英数字と - _ が使えます。</p>}
            <label>
              パスワード
              <input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete={isSignup ? "new-password" : "current-password"}
                required
              />
            </label>
            {isSignup && <p className="sub">12 文字以上で入れてください。</p>}
            {needsInvitation && (
              <label>
                招待コード
                <input value={invitation} onChange={(event) => setInvitation(event.target.value.trim())} autoComplete="off" required />
              </label>
            )}
            {error && <ErrorLine>{error}</ErrorLine>}
            <div className="actions">
              <button className="btn primary" type="submit" disabled={busy || !userName || !password}>
                {isSignup ? "登録する" : "ログインする"}
              </button>
            </div>
            <p className="sub">
              {isSignup ? (
                <>
                  登録済みの方は <Link href="/login">ログイン</Link>
                </>
              ) : (
                config?.signup_mode !== "invite" ? (
                  <>
                    はじめての方は <Link href="/signup">登録</Link>
                  </>
                ) : (
                  <>
                    招待コードをお持ちの方は <Link href="/signup">登録</Link>
                  </>
                )
              )}
            </p>
          </form>
        </div>
      </main>
    </>
  )
}
