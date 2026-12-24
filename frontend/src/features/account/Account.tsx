"use client"

// アカウントの画面: 上限と使用量、パスワードの変更、ログインの履歴(見本に無いので、同じ部品で作る)

import { useRouter } from "next/navigation"
import { useState, type FormEvent } from "react"
import { ErrorLine, LoadFailed, Loading, Meter } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { LoginEvent, Quota, User } from "@/lib/types"

/** 上限と使用量の 1 行分 */
function QuotaRow({ label, used, limit, unit }: { label: string; used: number; limit: number; unit: string }) {
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
      <div style={{ display: "flex", justifyContent: "space-between", gap: 12, flexWrap: "wrap" }}>
        <strong>{label}</strong>
        <span>{used + " / " + limit + " " + unit}</span>
      </div>
      <Meter used={used} limit={limit} />
    </div>
  )
}

/** パスワードを変える欄 */
function PasswordForm() {
  const [current, setCurrent] = useState("")
  const [next, setNext] = useState("")
  const [failure, setFailure] = useState("")
  const [done, setDone] = useState(false)
  const [busy, setBusy] = useState(false)
  const { mutate } = useApi<User>("/auth/me", { refreshInterval: 0 })
  const router = useRouter()
  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    setFailure("")
    try {
      await api.post("/auth/password", { current_password: current, new_password: next })
      setDone(true)
      setCurrent("")
      setNext("")
      const me = await mutate()
      if (me && !me.must_change_password) router.refresh()
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setBusy(false)
  }
  return (
    <form className="cardbody" onSubmit={submit}>
      <label>
        今のパスワード
        <input type="password" autoComplete="current-password" value={current} onChange={(event) => setCurrent(event.target.value)} />
      </label>
      <label>
        新しいパスワード(12 文字以上)
        <input type="password" autoComplete="new-password" value={next} onChange={(event) => setNext(event.target.value)} />
      </label>
      {failure && <ErrorLine>{failure}</ErrorLine>}
      {done && (
        <p className="ok" role="status">
          ✓ パスワードを変えました。ほかの場所のログインは切れました。
        </p>
      )}
      <div>
        <button className="btn primary" type="submit" disabled={busy || !current || next.length < 12}>
          パスワードを変える
        </button>
      </div>
    </form>
  )
}

/** アカウントの画面 */
export function Account() {
  const { data: user } = useApi<User>("/auth/me", { refreshInterval: 0 })
  // 一時のパスワードでログインした直後は、backend がパスワードの変更以外を断る(403)ので、上限や履歴は読まない
  const locked = !user || user.must_change_password
  const { data: quota, error, mutate } = useApi<Quota>(locked ? null : "/quota")
  const { data: history } = useApi<{ items: LoginEvent[] }>(locked ? null : "/auth/login-history", { refreshInterval: 0 })
  if (error && !quota) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  return (
    <>
      <h1>アカウント</h1>
      {user?.must_change_password && (
        <div className="fail" role="alert">
          <strong>パスワードを変えてください。</strong>
          <p>一時のパスワードでログインしています。新しいパスワードを決めるまで、ほかの画面は使えません。</p>
        </div>
      )}
      {!user?.must_change_password && (
      <section className="card">
        <div className="cardhead">
          <h2>{(user?.user_name ?? "") + " さんの上限と使用量"}</h2>
        </div>
        <div className="cardbody">
          {!quota && <Loading />}
          {quota && (
            <>
              <QuotaRow label="プロジェクト" used={quota.usage.projects} limit={quota.limits.projects} unit="個" />
              <QuotaRow label="ワークロード" used={quota.usage.workloads} limit={quota.limits.workloads} unit="個" />
              <QuotaRow label="ボリューム" used={quota.usage.volumes} limit={quota.limits.volumes} unit="個" />
              <QuotaRow label="ボリュームの合計" used={quota.usage.volume_total_mb} limit={quota.limits.volume_total_mb} unit="MB" />
              <QuotaRow label="CPU の合計" used={quota.usage.cpu_millis / 1000} limit={quota.limits.cpu_millis / 1000} unit="コア" />
              <QuotaRow label="メモリの合計" used={quota.usage.memory_mb} limit={quota.limits.memory_mb} unit="MB" />
              <p className="sub">{"ボリューム 1 つは、" + quota.limits.volume_mb + " MB までです。台数が 2 台以上のときは、1 台分 × 台数で数えます。"}</p>
            </>
          )}
        </div>
      </section>
      )}
      <section className="card">
        <div className="cardhead">
          <h2>パスワード</h2>
        </div>
        <PasswordForm />
      </section>
      {!user?.must_change_password && (
      <section className="card">
        <div className="cardhead">
          <h2>ログインの履歴</h2>
        </div>
        <div style={{ overflowX: "auto" }}>
          <table className="wide">
            <thead>
              <tr>
                <th scope="col">いつ</th>
                <th scope="col">できごと</th>
                <th scope="col">結果</th>
                <th scope="col">場所(IP)</th>
              </tr>
            </thead>
            <tbody>
              {(history?.items ?? []).map((event) => (
                <tr key={event.occurred_at + event.kind}>
                  <td>{new Date(event.occurred_at).toLocaleString("ja-JP")}</td>
                  <td>{event.kind === "signup" ? "登録" : "ログイン"}</td>
                  <td className={event.result === "success" ? "st-running" : "st-degraded"}>{event.result === "success" ? "✓ 成功" : "▲ 失敗"}</td>
                  <td>{event.ip}</td>
                </tr>
              ))}
              {history && history.items.length === 0 && (
                <tr>
                  <td colSpan={4} className="sub">
                    まだ記録はありません。
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>
      )}
    </>
  )
}
