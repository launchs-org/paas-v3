"use client"

// 管理者の画面。API ができるまでは「準備中」と書いて、押せなくする

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useEffect } from "react"
import useSWR from "swr"
import { ComingSoon, ErrorLine, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { User } from "@/lib/types"
import { ADMIN_TABS, adminApi } from "./api"

/** 管理者の画面 */
export function AdminPanel() {
  const router = useRouter()
  const search = useSearchParams()
  const { data: user } = useApi<User>("/auth/me", { refreshInterval: 0 })
  const tab = ADMIN_TABS.find((item) => item.key === search.get("tab")) ?? ADMIN_TABS[0]
  const ready = adminApi.available
  const { data, error } = useSWR(ready ? ["admin", tab.key] : null, () => adminApi.list(tab.key), { refreshInterval: 4000 })
  useEffect(() => {
    if (user && user.role !== "admin") router.replace("/")
  }, [user, router])
  if (!user || user.role !== "admin") return <Loading />
  return (
    <>
      <h1>管理</h1>
      {!ready && (
        <ComingSoon title="管理者の画面">
          ユーザー、招待、ログイン履歴、ワークロード、上限、IP のブロック、監査ログを見られるようになります。
        </ComingSoon>
      )}
      <nav className="itabs main" aria-label="管理のメニュー">
        {ADMIN_TABS.map((item) => (
          <Link key={item.key} className="itab" href={"/admin?tab=" + item.key} aria-current={item.key === tab.key ? "page" : undefined}>
            {item.label}
          </Link>
        ))}
      </nav>
      <section className={"card" + (ready ? "" : " soon")}>
        <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
          <h2 style={{ flex: 1 }}>{tab.label}</h2>
          {tab.actions.map((action) => (
            <button key={action} className="btn" disabled={!ready} title={ready ? undefined : "準備中です"}>
              {action}
            </button>
          ))}
        </div>
        {error && <ErrorLine>{errorText(error)}</ErrorLine>}
        <div style={{ overflowX: "auto" }}>
          <table className="wide">
            <thead>
              <tr>
                {tab.columns.map((column) => (
                  <th key={column} scope="col">
                    {column}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {(data ?? []).map((row) => (
                <tr key={row.id}>
                  {row.cells.map((cell, index) => (
                    <td key={index}>{cell}</td>
                  ))}
                </tr>
              ))}
              {(!data || data.length === 0) && (
                <tr>
                  <td colSpan={tab.columns.length} className="sub">
                    {ready ? "まだありません。" : "準備ができると、ここに並びます。"}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </section>
    </>
  )
}
