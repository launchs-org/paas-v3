"use client"

// ログイン後の外枠: 上の帯(ロゴ、場所、表示の切り替え、アカウント)と、メニューのタブ

import Link from "next/link"
import { useParams, usePathname, useRouter } from "next/navigation"
import { useEffect, useSyncExternalStore, type ReactNode } from "react"
import { ApiError, api } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import type { Project, User } from "@/lib/types"
import { Loading } from "./ui"

/** 表示の明るさが変わったことを知らせる名前 */
const THEME_EVENT = "launchs-theme"

/** 今の表示の明るさを読む(サーバーでは明るい表示) */
function useTheme(): "light" | "dark" {
  return useSyncExternalStore(
    (notify) => {
      window.addEventListener(THEME_EVENT, notify)
      return () => window.removeEventListener(THEME_EVENT, notify)
    },
    () => (document.documentElement.dataset.theme === "dark" ? "dark" : "light"),
    () => "light",
  )
}

/** 明るい表示と暗い表示を切り替えるボタン */
function ThemeButton() {
  const theme = useTheme()
  return (
    <button
      className="btn"
      onClick={() => {
        const next = theme === "dark" ? "light" : "dark"
        document.documentElement.dataset.theme = next
        try {
          localStorage.setItem("launchs-theme", next)
        } catch {
          // 保存できなくても、今の画面は切り替わる
        }
        window.dispatchEvent(new Event(THEME_EVENT))
      }}
    >
      {theme === "dark" ? "明るい表示" : "暗い表示"}
    </button>
  )
}

/** メニューの 1 つ分のアイコン */
function TabIcon({ name }: { name: string }) {
  const common = { "aria-hidden": true, width: 20, height: 20, viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 2, strokeLinecap: "round", strokeLinejoin: "round" } as const
  switch (name) {
    case "home":
      return (
        <svg {...common}>
          <path d="M3 11 12 4l9 7v9h-6v-6H9v6H3Z" />
        </svg>
      )
    case "spec":
      return (
        <svg {...common}>
          <path d="M6 3h9l4 4v14H6ZM14 3v5h5M9 13h7M9 17h7" />
        </svg>
      )
    case "diagram":
      return (
        <svg {...common}>
          <rect x="3" y="9" width="6" height="6" />
          <rect x="15" y="3" width="6" height="6" />
          <rect x="15" y="15" width="6" height="6" />
          <path d="M9 12h3V6h3M12 12v6h3" />
        </svg>
      )
    case "apps":
      return (
        <svg {...common}>
          <rect x="4" y="4" width="7" height="7" />
          <rect x="13" y="4" width="7" height="7" />
          <rect x="4" y="13" width="7" height="7" />
          <rect x="13" y="13" width="7" height="7" />
        </svg>
      )
    case "volumes":
      return (
        <svg {...common}>
          <ellipse cx="12" cy="6" rx="8" ry="3" />
          <path d="M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3" />
        </svg>
      )
    case "services":
      return (
        <svg {...common}>
          <circle cx="6" cy="12" r="3" />
          <circle cx="18" cy="6" r="3" />
          <circle cx="18" cy="18" r="3" />
          <path d="m8.7 10.7 6.6-3.4M8.7 13.3l6.6 3.4" />
        </svg>
      )
    case "routes":
      return (
        <svg {...common}>
          <circle cx="12" cy="12" r="9" />
          <path d="M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18" />
        </svg>
      )
    case "jobs":
      return (
        <svg {...common}>
          <path d="M7 4v16l13-8Z" />
        </svg>
      )
    case "logs":
      return (
        <svg {...common}>
          <path d="M5 6h14M5 12h14M5 18h9" />
        </svg>
      )
    case "admin":
      return (
        <svg {...common}>
          <path d="M12 3 4 6v6c0 4.5 3.4 8 8 9 4.6-1 8-4.5 8-9V6Z" />
        </svg>
      )
    default:
      return (
        <svg {...common}>
          <path d="M4 8h16M4 16h16" />
          <circle cx="9" cy="8" r="2.5" fill="var(--card)" />
          <circle cx="15" cy="16" r="2.5" fill="var(--card)" />
        </svg>
      )
  }
}

/** プロジェクトの中のメニュー */
const PROJECT_TABS = [
  { key: "", label: "ワークロード", icon: "apps" },
  { key: "/specs", label: "spec", icon: "spec" },
  { key: "/diagram", label: "構成図", icon: "diagram" },
  { key: "/volumes", label: "ボリューム", icon: "volumes" },
  { key: "/services", label: "サービス", icon: "services" },
  { key: "/routes", label: "ルート", icon: "routes" },
  { key: "/jobs", label: "ジョブ", icon: "jobs" },
  { key: "/logs", label: "ログ", icon: "logs" },
  { key: "/settings", label: "設定", icon: "settings" },
]

/** ログインを確かめて、外枠で包む。ログインしていなければログインの画面へ移す */
export function Shell({ children }: { children: ReactNode }) {
  const router = useRouter()
  const pathname = usePathname()
  const params = useParams<{ projectId?: string }>()
  const projectId = params.projectId
  const { data: user, error } = useApi<User>("/auth/me", { refreshInterval: 60000 })
  const { data: project } = useApi<Project>(projectId ? "/projects/" + projectId : null, { refreshInterval: 10000 })

  const unauthorized = error instanceof ApiError && error.status === 401
  const mustChange = !!user?.must_change_password
  useEffect(() => {
    if (unauthorized) router.replace("/login?next=" + encodeURIComponent(pathname))
  }, [unauthorized, router, pathname])
  useEffect(() => {
    if (mustChange && pathname !== "/account") router.replace("/account")
  }, [mustChange, pathname, router])

  if (!user) {
    return (
      <main>
        <Loading text={error && !unauthorized ? "サーバーにつながりません。しばらくしてから、画面を読み直してください。" : "読み込んでいます..."} />
      </main>
    )
  }

  const base = projectId ? "/projects/" + projectId : ""
  const isCurrent = (key: string) => (key === "" ? pathname === base || pathname.startsWith(base + "/workloads") || pathname.startsWith(base + "/add") : pathname.startsWith(base + key))
  return (
    <>
      <a className="skip" href="#main">
        本文へ移る
      </a>
      <header className="top">
        <div className="bar">
          <Link className="brand" href="/">
            launchs
          </Link>
          <span className={projectId ? "crumb in-project" : "crumb"}>
            <span className="who">{user.user_name}</span>
            {projectId && (
              <>
                {" "}
                <span className="sep">/</span> <strong>{project?.name ?? ""}</strong>
              </>
            )}
          </span>
          <span style={{ flex: 1 }} />
          <ThemeButton />
          <Link className="user" href="/account" aria-label={user.user_name + " さんのアカウント"}>
            <span className="avatar" role="img" aria-label={user.user_name + " さん"}>
              {user.user_name.slice(0, 1)}
            </span>
          </Link>
          <button
            className="btn"
            onClick={async () => {
              await api.post("/auth/logout").catch(() => undefined)
              router.replace("/login")
            }}
          >
            ログアウト
          </button>
        </div>
        <nav className="tabs" aria-label="メニュー">
          <Link className="tab" href="/" aria-current={pathname === "/" ? "page" : undefined}>
            <TabIcon name="home" />
            プロジェクト一覧
          </Link>
          {projectId &&
            PROJECT_TABS.map((tab) => (
              <Link key={tab.key} className="tab" href={base + tab.key} aria-current={isCurrent(tab.key) ? "page" : undefined}>
                <TabIcon name={tab.icon} />
                {tab.label}
              </Link>
            ))}
          {user.role === "admin" && (
            <Link className="tab" href="/admin" aria-current={pathname.startsWith("/admin") ? "page" : undefined}>
              <TabIcon name="admin" />
              管理
            </Link>
          )}
        </nav>
      </header>
      <main id="main">{children}</main>
    </>
  )
}
