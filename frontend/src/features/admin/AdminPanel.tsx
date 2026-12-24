"use client"

// 管理者の画面。管理者でない人には、タブも出さず、URL を開いても中身を出さない(backend も 403 を返す)

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useCallback, useEffect, useState } from "react"
import useSWR from "swr"
import { Dialog, useDialogs } from "@/components/Dialog"
import { CopyButton, ErrorLine, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { ago } from "@/lib/format"
import { useApi } from "@/lib/hooks"
import type { User } from "@/lib/types"
import { ADMIN_TABS, adminApi, type AdminBlock, type AdminUser, type Page, type QuotaDefaults, type QuotaValues } from "./api"

/** 日時を、画面に出す形にする */
function when(value: string | null): string {
  return value ? new Date(value).toLocaleString("ja-JP") : "-"
}

/** 次のページを「もっと見る」で足していく一覧の読み込み。条件(key)が変わると、最初から読み直す */
function usePaged<Item>(key: string, load: (cursor?: string) => Promise<Page<Item>>) {
  const [items, setItems] = useState<Item[]>([])
  const [next, setNext] = useState<string | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [loaded, setLoaded] = useState(false)
  const [version, setVersion] = useState(0)
  useEffect(() => {
    let alive = true
    load()
      .then((page) => {
        if (!alive) return
        setItems(page.items)
        setNext(page.next_cursor)
        setError(null)
        setLoaded(true)
      })
      .catch((caught) => {
        if (!alive) return
        setError(caught)
        setLoaded(true)
      })
    return () => {
      alive = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, version])
  const more = useCallback(async () => {
    if (!next) return
    try {
      const page = await load(next)
      setItems((current) => [...current, ...page.items])
      setNext(page.next_cursor)
    } catch (caught) {
      setError(caught)
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [next, key])
  return { items, hasMore: next !== null, more, error, loaded, reload: () => setVersion((current) => current + 1) }
}

/** 1 回だけ見せる秘密(一時のパスワード、招待コード)の窓。閉じたあとは、二度と読めない */
function OnceDialog({ title, label, secret, note, onClose }: { title: string; label: string; secret: string; note: string; onClose: () => void }) {
  return (
    <Dialog label={title} onClose={onClose}>
      <h2>{title}</h2>
      <div className="notice" role="alert">
        {note}
      </div>
      <div>
        <div className="lbl">{label}</div>
        <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
          <code data-testid="once-secret" style={{ fontSize: 18, overflowWrap: "anywhere" }}>
            {secret}
          </code>
          <CopyButton text={secret} />
        </div>
      </div>
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn primary" onClick={onClose}>
          控えたので閉じる
        </button>
      </div>
    </Dialog>
  )
}

/** 「もっと見る」と、読み込み中や失敗の表示 */
function PagedFoot({ paged }: { paged: { loaded: boolean; error: unknown; hasMore: boolean; more: () => void } }) {
  return (
    <>
      {!paged.loaded && <Loading />}
      {paged.error !== null && <ErrorLine>{errorText(paged.error)}</ErrorLine>}
      {paged.hasMore && (
        <div style={{ padding: 12 }}>
          <button className="btn" onClick={paged.more}>
            もっと見る
          </button>
        </div>
      )}
    </>
  )
}

const QUOTA_FIELDS: { key: keyof QuotaValues; label: string; unit: string }[] = [
  { key: "projects", label: "プロジェクトの数", unit: "個" },
  { key: "workloads", label: "ワークロードの数", unit: "個" },
  { key: "volumes", label: "ボリュームの数", unit: "個" },
  { key: "volume_total_mb", label: "ボリュームの合計", unit: "MB" },
  { key: "volume_mb", label: "ボリューム 1 つの大きさ", unit: "MB" },
  { key: "cpu_millis", label: "CPU の合計", unit: "ミリコア" },
  { key: "memory_mb", label: "メモリの合計", unit: "MB" },
]

/** 概要 */
function Overview() {
  const { data, error } = useSWR("admin-overview", () => adminApi.overview(), { refreshInterval: 10000 })
  if (error) return <ErrorLine>{errorText(error)}</ErrorLine>
  if (!data) return <Loading />
  const rows: [string, string][] = [
    ["ユーザー", data.users + " 人(使える " + data.active_users + "、BAN " + data.banned_users + "、管理者 " + data.admins + ")"],
    ["プロジェクト", String(data.projects)],
    ["ワークロード", String(data.workloads)],
    ["ボリューム", data.volumes + " 個・合計 " + data.volume_total_mb + " MB"],
    ["この 24 時間のジョブの実行", String(data.job_runs_24h)],
    ["使える招待", String(data.active_invitations)],
    ["ブロック中の IP", String(data.blocked_ips)],
  ]
  return (
    <table className="wide">
      <thead>
        <tr>
          <th scope="col">項目</th>
          <th scope="col">数</th>
        </tr>
      </thead>
      <tbody>
        {rows.map(([key, value]) => (
          <tr key={key}>
            <th scope="row">{key}</th>
            <td>{value}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

/** 1 人の上限を変える窓(空欄は、既定の上限を使う) */
function QuotaDialog({ user, onClose }: { user: AdminUser; onClose: () => void }) {
  const { data, error } = useSWR(["admin-quota", user.id], () => adminApi.quota(user.id), { refreshInterval: 0 })
  const [draft, setDraft] = useState<Record<string, string> | null>(null)
  const [failure, setFailure] = useState("")
  const values = draft ?? (data ? Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, data.overrides[field.key] === null ? "" : String(data.overrides[field.key])])) : {})
  const bad = QUOTA_FIELDS.some((field) => values[field.key] !== "" && values[field.key] !== undefined && !/^[0-9]{1,9}$/.test(values[field.key]))
  return (
    <Dialog label={user.user_name + " の上限"} onClose={onClose}>
      <h2>{user.user_name + " の上限"}</h2>
      <p className="sub">空欄のままなら、既定の上限を使います。</p>
      {!data && !error && <Loading />}
      {error && <ErrorLine>{errorText(error)}</ErrorLine>}
      {data &&
        QUOTA_FIELDS.map((field) => (
          <label key={field.key}>
            {field.label + "(" + field.unit + ")"}
            <input
              className="short"
              inputMode="numeric"
              value={values[field.key] ?? ""}
              placeholder={"既定 " + data.limits[field.key]}
              onChange={(event) => setDraft({ ...values, [field.key]: event.target.value.trim() })}
            />
            <span className="sub">{field.key in data.usage ? "いま使っている量: " + data.usage[field.key as keyof typeof data.usage] : ""}</span>
          </label>
        ))}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={!data || bad}
          onClick={async () => {
            try {
              const body = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, values[field.key] ? Number(values[field.key]) : null])) as unknown as QuotaValues
              await adminApi.setQuota(user.id, body)
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
            }
          }}
        >
          保存する
        </button>
      </div>
    </Dialog>
  )
}

/** ユーザー */
function Users({ self }: { self: User }) {
  const dialogs = useDialogs()
  const [search, setSearch] = useState("")
  const [applied, setApplied] = useState("")
  const paged = usePaged("users:" + applied, (cursor) => adminApi.users(applied, cursor))
  const [secret, setSecret] = useState<{ user: string; password: string } | null>(null)
  const [quotaOf, setQuotaOf] = useState<AdminUser | null>(null)
  const act = async (title: string, work: () => Promise<unknown>) => {
    try {
      await work()
      paged.reload()
    } catch (caught) {
      await dialogs.alert(title, errorText(caught))
    }
  }
  return (
    <>
      <form
        style={{ display: "flex", gap: 8, padding: 12, flexWrap: "wrap" }}
        onSubmit={(event) => {
          event.preventDefault()
          setApplied(search.trim())
        }}
      >
        <label style={{ flex: "1 1 220px" }}>
          <span className="sr-only">ユーザー名で探す</span>
          <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="ユーザー名で探す" aria-label="ユーザー名で探す" />
        </label>
        <button className="btn">探す</button>
      </form>
      {secret && (
        <OnceDialog
          title={secret.user + " の一時のパスワード"}
          label="一時のパスワード"
          secret={secret.password}
          note="このパスワードは、いま見せるだけで、もう一度は見られません。本人に伝えてください。本人は、最初のログインで新しいパスワードを決めます。"
          onClose={() => setSecret(null)}
        />
      )}
      {quotaOf && <QuotaDialog user={quotaOf} onClose={() => setQuotaOf(null)} />}
      <div style={{ overflowX: "auto" }}>
        <table className="wide">
          <thead>
            <tr>
              <th scope="col">ユーザー名</th>
              <th scope="col">役割</th>
              <th scope="col">状態</th>
              <th scope="col">プロジェクト / ワークロード</th>
              <th scope="col">登録した日</th>
              <th scope="col">操作</th>
            </tr>
          </thead>
          <tbody>
            {paged.items.map((user) => {
              const mine = user.id === self.id
              return (
                <tr key={user.id}>
                  <th scope="row">{user.user_name}</th>
                  <td>{user.role === "admin" ? "管理者" : "ふつう"}</td>
                  <td className={user.status === "banned" ? "st-degraded" : ""}>
                    {user.status === "banned" ? "BAN" : "使える"}
                    {user.locked && "・ロック中"}
                    {user.must_change_password && "・パスワードの変更待ち"}
                  </td>
                  <td>{user.projects + " / " + user.workloads}</td>
                  <td>{when(user.created_at)}</td>
                  <td>
                    <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
                      {user.status === "banned" ? (
                        <button className="btn" aria-label={user.user_name + " の BAN を解く"} onClick={() => act("BAN を解けませんでした", () => adminApi.unban(user.id))}>
                          BAN を解く
                        </button>
                      ) : (
                        <button
                          className="btn danger"
                          aria-label={user.user_name + " を BAN する"}
                          disabled={mine}
                          onClick={async () => {
                            const ok = await dialogs.confirm({ title: user.user_name + " を BAN しますか?", body: "ログインできなくなり、いまのログインも切れます。動いているワークロードは、そのままです。", label: "BAN する" })
                            if (ok) await act("BAN できませんでした", () => adminApi.ban(user.id))
                          }}
                        >
                          BAN する
                        </button>
                      )}
                      {user.locked && (
                        <button className="btn" aria-label={user.user_name + " のロックを解く"} onClick={() => act("ロックを解けませんでした", () => adminApi.unlock(user.id))}>
                          ロックを解く
                        </button>
                      )}
                      <button
                        className="btn"
                        aria-label={user.user_name + " に一時のパスワードを出す"}
                        onClick={async () => {
                          const ok = await dialogs.confirm({ title: user.user_name + " に一時のパスワードを出しますか?", body: "いまのパスワードは使えなくなり、いまのログインも切れます。一時のパスワードは、1 回だけ見せます。", label: "出す" })
                          if (!ok) return
                          try {
                            const result = await adminApi.resetPassword(user.id)
                            setSecret({ user: user.user_name, password: result.password })
                            paged.reload()
                          } catch (caught) {
                            await dialogs.alert("出せませんでした", errorText(caught))
                          }
                        }}
                      >
                        パスワードを一時発行
                      </button>
                      <button
                        className="btn"
                        aria-label={user.user_name + (user.role === "admin" ? " の管理者を外す" : " を管理者にする")}
                        disabled={mine}
                        onClick={() => act("役割を変えられませんでした", () => adminApi.setRole(user.id, user.role === "admin" ? "user" : "admin"))}
                      >
                        {user.role === "admin" ? "管理者を外す" : "管理者にする"}
                      </button>
                      <button className="btn" aria-label={user.user_name + " の上限を変える"} onClick={() => setQuotaOf(user)}>
                        上限
                      </button>
                    </div>
                  </td>
                </tr>
              )
            })}
            {paged.loaded && paged.items.length === 0 && (
              <tr>
                <td colSpan={6} className="sub">
                  見つかりませんでした。
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <PagedFoot paged={paged} />
    </>
  )
}

/** 招待 */
function Invitations() {
  const dialogs = useDialogs()
  const paged = usePaged("invitations", (cursor) => adminApi.invitations(cursor))
  const [hours, setHours] = useState("168")
  const [note, setNote] = useState("")
  const [code, setCode] = useState<string | null>(null)
  const [failure, setFailure] = useState("")
  const hoursBad = !/^[0-9]{1,3}$/.test(hours) || Number(hours) < 1 || Number(hours) > 720
  const status = { active: "使えます", used: "使われました", expired: "期限切れ", revoked: "取り消しました" }
  return (
    <>
      {code && (
        <OnceDialog
          title="招待コードを作りました"
          label="招待コード"
          secret={code}
          note="この招待コードは、いま見せるだけで、もう一度は見られません。控えてから、招待する人に伝えてください。"
          onClose={() => setCode(null)}
        />
      )}
      <div style={{ display: "flex", gap: 12, padding: 12, flexWrap: "wrap", alignItems: "flex-end" }}>
        <label>
          使える時間(1 〜 720)
          <input className="short" inputMode="numeric" value={hours} onChange={(event) => setHours(event.target.value.trim())} />
        </label>
        <label style={{ flex: "1 1 220px" }}>
          メモ(誰に渡すか)
          <input value={note} maxLength={200} onChange={(event) => setNote(event.target.value)} />
        </label>
        <button
          className="btn primary"
          disabled={hoursBad}
          onClick={async () => {
            setFailure("")
            try {
              const created = await adminApi.createInvitation(Number(hours), note.trim())
              setCode(created.code)
              setNote("")
              paged.reload()
            } catch (caught) {
              setFailure(errorText(caught))
            }
          }}
        >
          招待コードを作る
        </button>
      </div>
      {hoursBad && <ErrorLine>使える時間は、1 〜 720 の数字で入れてください。</ErrorLine>}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div style={{ overflowX: "auto" }}>
        <table className="wide">
          <thead>
            <tr>
              <th scope="col">メモ</th>
              <th scope="col">状態</th>
              <th scope="col">作った日</th>
              <th scope="col">期限</th>
              <th scope="col">使った人</th>
              <th scope="col">操作</th>
            </tr>
          </thead>
          <tbody>
            {paged.items.map((invitation) => (
              <tr key={invitation.id}>
                <td>{invitation.note || "-"}</td>
                <td>{status[invitation.status]}</td>
                <td>{when(invitation.created_at)}</td>
                <td>{when(invitation.expires_at)}</td>
                <td>{invitation.used_by ?? "-"}</td>
                <td>
                  {invitation.status === "active" && (
                    <button
                      className="btn danger"
                      aria-label={"招待(" + (invitation.note || invitation.id.slice(0, 8)) + ")を取り消す"}
                      onClick={async () => {
                        const ok = await dialogs.confirm({ title: "この招待を取り消しますか?", body: "このコードでは、登録できなくなります。", label: "取り消す" })
                        if (!ok) return
                        try {
                          await adminApi.revokeInvitation(invitation.id)
                          paged.reload()
                        } catch (caught) {
                          await dialogs.alert("取り消せませんでした", errorText(caught))
                        }
                      }}
                    >
                      取り消す
                    </button>
                  )}
                </td>
              </tr>
            ))}
            {paged.loaded && paged.items.length === 0 && (
              <tr>
                <td colSpan={6} className="sub">
                  まだありません。
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <PagedFoot paged={paged} />
    </>
  )
}

/** ログイン履歴 */
function Logins() {
  const [result, setResult] = useState("")
  const [name, setName] = useState("")
  const [applied, setApplied] = useState("")
  const paged = usePaged("logins:" + result + ":" + applied, (cursor) => adminApi.loginEvents(result, applied, cursor))
  return (
    <>
      <form
        style={{ display: "flex", gap: 8, padding: 12, flexWrap: "wrap" }}
        onSubmit={(event) => {
          event.preventDefault()
          setApplied(name.trim())
        }}
      >
        <select aria-label="結果で絞る" value={result} onChange={(event) => setResult(event.target.value)}>
          <option value="">すべての結果</option>
          <option value="success">成功</option>
          <option value="failure">失敗</option>
        </select>
        <input aria-label="ユーザー名で絞る" value={name} onChange={(event) => setName(event.target.value)} placeholder="ユーザー名" />
        <button className="btn">絞る</button>
      </form>
      <div style={{ overflowX: "auto" }}>
        <table className="wide">
          <thead>
            <tr>
              <th scope="col">いつ</th>
              <th scope="col">ユーザー名</th>
              <th scope="col">種類</th>
              <th scope="col">結果</th>
              <th scope="col">IP</th>
            </tr>
          </thead>
          <tbody>
            {paged.items.map((event) => (
              <tr key={event.id}>
                <td>{when(event.occurred_at)}</td>
                <td>{event.user_name}</td>
                <td>{event.kind === "signup" ? "登録" : "ログイン"}</td>
                <td className={event.result === "failure" ? "st-degraded" : "st-running"}>{event.result === "failure" ? "失敗" + (event.reason ? "(" + event.reason + ")" : "") : "成功"}</td>
                <td>{event.ip}</td>
              </tr>
            ))}
            {paged.loaded && paged.items.length === 0 && (
              <tr>
                <td colSpan={5} className="sub">
                  まだありません。
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <PagedFoot paged={paged} />
    </>
  )
}

/** 全ユーザーのワークロード */
function Workloads() {
  const [search, setSearch] = useState("")
  const [applied, setApplied] = useState("")
  const paged = usePaged("workloads:" + applied, (cursor) => adminApi.workloads(applied, cursor))
  return (
    <>
      <form
        style={{ display: "flex", gap: 8, padding: 12, flexWrap: "wrap" }}
        onSubmit={(event) => {
          event.preventDefault()
          setApplied(search.trim())
        }}
      >
        <input aria-label="名前で探す" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="ワークロードの名前" />
        <button className="btn">探す</button>
      </form>
      <div style={{ overflowX: "auto" }}>
        <table className="wide">
          <thead>
            <tr>
              <th scope="col">ユーザー</th>
              <th scope="col">プロジェクト</th>
              <th scope="col">ワークロード</th>
              <th scope="col">CPU / メモリ</th>
              <th scope="col">台数</th>
              <th scope="col">作った日</th>
            </tr>
          </thead>
          <tbody>
            {paged.items.map((workload) => (
              <tr key={workload.id}>
                <td>{workload.user_name}</td>
                <td>{workload.project_name}</td>
                <th scope="row">{workload.name}</th>
                <td>{workload.cpu + " コア・" + workload.memory_mb + " MB"}</td>
                <td>{workload.count}</td>
                <td>{when(workload.created_at)}</td>
              </tr>
            ))}
            {paged.loaded && paged.items.length === 0 && (
              <tr>
                <td colSpan={6} className="sub">
                  まだありません。
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <PagedFoot paged={paged} />
    </>
  )
}

/** 既定の上限 */
function Limits() {
  const dialogs = useDialogs()
  const { data, error, mutate } = useSWR("admin-quota-defaults", () => adminApi.quotaDefaults(), { refreshInterval: 0 })
  const [draft, setDraft] = useState<Record<string, string> | null>(null)
  const [saved, setSaved] = useState(false)
  if (error) return <ErrorLine>{errorText(error)}</ErrorLine>
  if (!data) return <Loading />
  const values = draft ?? Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, String(data[field.key])]))
  const bad = QUOTA_FIELDS.some((field) => !/^[0-9]{1,9}$/.test(values[field.key] ?? ""))
  return (
    <div className="cardbody">
      <p className="sub">ここは、全員に使う既定の上限です。1 人だけ変えるときは、「ユーザー」の「上限」から。</p>
      {QUOTA_FIELDS.map((field) => (
        <label key={field.key}>
          {field.label + "(" + field.unit + ")"}
          <input
            className="short"
            inputMode="numeric"
            value={values[field.key]}
            onChange={(event) => {
              setDraft({ ...values, [field.key]: event.target.value.trim() })
              setSaved(false)
            }}
          />
        </label>
      ))}
      {saved && <p className="ok" role="status">保存しました。</p>}
      <div>
        <button
          className="btn primary"
          disabled={bad}
          onClick={async () => {
            try {
              const body = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, Number(values[field.key])])) as unknown as QuotaDefaults
              await adminApi.setQuotaDefaults(body)
              setDraft(null)
              setSaved(true)
              await mutate()
            } catch (caught) {
              await dialogs.alert("保存できませんでした", errorText(caught))
            }
          }}
        >
          既定の上限を保存する
        </button>
      </div>
    </div>
  )
}

/** セキュリティ(怪しい IP と、ブロック) */
function Security() {
  const dialogs = useDialogs()
  const { data: suspicious, error: suspiciousError } = useSWR("admin-suspicious", () => adminApi.suspiciousIps(), { refreshInterval: 10000 })
  const { data: blocks, error: blocksError, mutate: reloadBlocks } = useSWR("admin-blocks", () => adminApi.blocks(), { refreshInterval: 10000 })
  const [network, setNetwork] = useState("")
  const [reason, setReason] = useState("")
  const [hours, setHours] = useState("")
  const [failure, setFailure] = useState("")
  const block = async (target: string, why: string, until?: number) => {
    setFailure("")
    try {
      await adminApi.block(target, why, until)
      setNetwork("")
      setReason("")
      await reloadBlocks()
    } catch (caught) {
      setFailure(errorText(caught))
    }
  }
  return (
    <>
      <div className="cardbody">
        <h3>ブロックする</h3>
        <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "flex-end" }}>
          <label>
            IP か範囲(203.0.113.5 や 203.0.113.0/24)
            <input value={network} onChange={(event) => setNetwork(event.target.value.trim())} />
          </label>
          <label style={{ flex: "1 1 200px" }}>
            理由
            <input value={reason} onChange={(event) => setReason(event.target.value)} />
          </label>
          <label>
            時間(空なら、解くまで)
            <input className="short" inputMode="numeric" value={hours} onChange={(event) => setHours(event.target.value.trim())} />
          </label>
          <button className="btn danger" disabled={!network || !reason.trim() || (hours !== "" && !/^[0-9]{1,5}$/.test(hours))} onClick={() => block(network, reason.trim(), hours ? Number(hours) : undefined)}>
            ブロックする
          </button>
        </div>
        {failure && <ErrorLine>{failure}</ErrorLine>}
      </div>
      <div className="cardbody">
        <h3>ブロック中</h3>
        {blocksError && <ErrorLine>{errorText(blocksError)}</ErrorLine>}
        {!blocks && !blocksError && <Loading />}
        {blocks && blocks.items.length === 0 && <p className="sub">ブロック中の IP はありません。</p>}
        {blocks && blocks.items.length > 0 && (
          <div style={{ overflowX: "auto" }}>
            <table className="wide">
              <thead>
                <tr>
                  <th scope="col">IP</th>
                  <th scope="col">理由</th>
                  <th scope="col">いつから</th>
                  <th scope="col">いつまで</th>
                  <th scope="col">操作</th>
                </tr>
              </thead>
              <tbody>
                {blocks.items.map((item: AdminBlock) => (
                  <tr key={item.id}>
                    <td>{item.network}</td>
                    <td>{item.reason}</td>
                    <td>{when(item.created_at) + "(" + item.created_by_name + ")"}</td>
                    <td>{item.expires_at ? when(item.expires_at) : "解くまで"}</td>
                    <td>
                      <button
                        className="btn"
                        aria-label={item.network + " のブロックを解く"}
                        onClick={async () => {
                          try {
                            await adminApi.unblock(item.id)
                            await reloadBlocks()
                          } catch (caught) {
                            await dialogs.alert("解けませんでした", errorText(caught))
                          }
                        }}
                      >
                        解く
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
      <div className="cardbody">
        <h3>怪しい IP(この 24 時間に、ログインの失敗が多いもの)</h3>
        {suspiciousError && <ErrorLine>{errorText(suspiciousError)}</ErrorLine>}
        {!suspicious && !suspiciousError && <Loading />}
        {suspicious && suspicious.items.length === 0 && <p className="sub">いまはありません。</p>}
        {suspicious && suspicious.items.length > 0 && (
          <div style={{ overflowX: "auto" }}>
            <table className="wide">
              <thead>
                <tr>
                  <th scope="col">IP</th>
                  <th scope="col">失敗</th>
                  <th scope="col">成功</th>
                  <th scope="col">試したユーザー名の数</th>
                  <th scope="col">最後</th>
                  <th scope="col">操作</th>
                </tr>
              </thead>
              <tbody>
                {suspicious.items.map((item) => (
                  <tr key={item.ip}>
                    <td>{item.ip}</td>
                    <td>{item.failures}</td>
                    <td>{item.successes}</td>
                    <td>{item.user_names}</td>
                    <td>{ago(item.last_seen)}</td>
                    <td>
                      {item.blocked ? (
                        <span className="sub">ブロック中</span>
                      ) : (
                        <button className="btn danger" aria-label={item.ip + " をブロックする"} onClick={() => block(item.ip, "ログインの失敗が多い")}>
                          ブロックする
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </>
  )
}

const ACTIONS: Record<string, string> = {
  user_ban: "BAN した",
  user_unban: "BAN を解いた",
  user_unlock: "ロックを解いた",
  password_reset: "一時のパスワードを出した",
  role_change: "役割を変えた",
  invitation_create: "招待を作った",
  invitation_revoke: "招待を取り消した",
  ip_block: "IP をブロックした",
  ip_unblock: "IP のブロックを解いた",
  quota_defaults_update: "既定の上限を変えた",
  quota_user_update: "ユーザーの上限を変えた",
}

/** 監査ログ */
function Audit() {
  const [action, setAction] = useState("")
  const paged = usePaged("audit:" + action, (cursor) => adminApi.auditLogs(action, cursor))
  return (
    <>
      <div style={{ padding: 12 }}>
        <select aria-label="操作で絞る" value={action} onChange={(event) => setAction(event.target.value)}>
          <option value="">すべての操作</option>
          {Object.entries(ACTIONS).map(([key, label]) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </select>
      </div>
      <div style={{ overflowX: "auto" }}>
        <table className="wide">
          <thead>
            <tr>
              <th scope="col">いつ</th>
              <th scope="col">操作した人</th>
              <th scope="col">操作</th>
              <th scope="col">相手</th>
              <th scope="col">内容</th>
              <th scope="col">IP</th>
            </tr>
          </thead>
          <tbody>
            {paged.items.map((log) => (
              <tr key={log.id}>
                <td>{when(log.time)}</td>
                <td>{log.actor_name}</td>
                <td>{ACTIONS[log.action] ?? log.action}</td>
                <td>{log.target}</td>
                <td style={{ overflowWrap: "anywhere" }}>{log.detail}</td>
                <td>{log.ip}</td>
              </tr>
            ))}
            {paged.loaded && paged.items.length === 0 && (
              <tr>
                <td colSpan={6} className="sub">
                  まだありません。
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <PagedFoot paged={paged} />
    </>
  )
}

/** 管理者の画面 */
export function AdminPanel() {
  const router = useRouter()
  const search = useSearchParams()
  const { data: user } = useApi<User>("/auth/me", { refreshInterval: 0 })
  const tab = ADMIN_TABS.find((item) => item.key === search.get("tab")) ?? ADMIN_TABS[0]
  useEffect(() => {
    if (user && user.role !== "admin") router.replace("/")
  }, [user, router])
  // 管理者でない人には、中身を出さない(一覧へ戻す間も、読み込み中の表示だけ)
  if (!user || user.role !== "admin") return <Loading />
  return (
    <>
      <h1>管理</h1>
      <nav className="itabs main" aria-label="管理のメニュー">
        {ADMIN_TABS.map((item) => (
          <Link key={item.key} className="itab" href={"/admin?tab=" + item.key} aria-current={item.key === tab.key ? "page" : undefined}>
            {item.label}
          </Link>
        ))}
      </nav>
      <section className="card">
        <div className="cardhead">
          <h2>{tab.label}</h2>
        </div>
        {tab.key === "overview" && <Overview />}
        {tab.key === "users" && <Users self={user} />}
        {tab.key === "invitations" && <Invitations />}
        {tab.key === "logins" && <Logins />}
        {tab.key === "workloads" && <Workloads />}
        {tab.key === "limits" && <Limits />}
        {tab.key === "security" && <Security />}
        {tab.key === "audit" && <Audit />}
      </section>
      <p className="sub">アクセスログは、いまは保留です。</p>
    </>
  )
}
