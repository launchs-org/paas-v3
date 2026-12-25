"use client"

// ログイン後の外枠: 上の帯(ロゴ、場所、表示の切り替え、アカウント)と、メニューのタブ

import Link from "next/link"
import { useParams, usePathname, useRouter } from "next/navigation"
import { useEffect, useRef, useState, useSyncExternalStore, type ReactNode } from "react"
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
    case "account":
      return (
        <svg {...common}>
          <circle cx="12" cy="8" r="4" />
          <path d="M4 21c0-4 4-6 8-6s8 2 8 6" />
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
  { key: "", label: "構成図", icon: "diagram" },
  { key: "/workloads", label: "ワークロード", icon: "apps" },
  { key: "/specs", label: "spec", icon: "spec" },
  { key: "/volumes", label: "ボリューム", icon: "volumes" },
  { key: "/services", label: "サービス", icon: "services" },
  { key: "/routes", label: "ルート", icon: "routes" },
  { key: "/jobs", label: "ジョブ", icon: "jobs" },
  { key: "/logs", label: "ログ", icon: "logs" },
  { key: "/settings", label: "設定", icon: "settings" },
]

/** 押すと下に開くメニュー。外を押すか、中のものを選ぶと閉じる */
function Menu({ label, className, button, children }: { label: string; className: string; button: ReactNode; children: ReactNode }) {
  const [open, setOpen] = useState(false)
  const box = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!open) return
    const outside = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false)
    }
    const escape = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false)
    }
    document.addEventListener("click", outside)
    document.addEventListener("keydown", escape)
    return () => {
      document.removeEventListener("click", outside)
      document.removeEventListener("keydown", escape)
    }
  }, [open])
  return (
    <div className={"dropdown " + className} ref={box}>
      <button className="dropbutton" aria-label={label} aria-expanded={open} onClick={() => setOpen(!open)}>
        {button}
      </button>
      {open && (
        <div className="droplist" onClick={() => setOpen(false)}>
          {children}
        </div>
      )}
    </div>
  )
}

/** 上の帯の、プロジェクトの切り替え */
function ProjectMenu({ projectId, name }: { projectId: string; name: string }) {
  const { data } = useApi<{ items: Project[] }>("/projects", { refreshInterval: 0 })
  return (
    <Menu
      label="プロジェクトを切り替え"
      className="project"
      button={
        <>
          <strong>{name}</strong>
          <span aria-hidden="true">▾</span>
        </>
      }
    >
      {(data?.items ?? []).map((item) => (
        <Link key={item.id} href={"/projects/" + item.id} aria-current={item.id === projectId ? "page" : undefined}>
          {item.name}
        </Link>
      ))}
    </Menu>
  )
}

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
  const isCurrent = (key: string) => (key === "" ? pathname === base : pathname.startsWith(base + key) || (key === "/workloads" && pathname.startsWith(base + "/add")))
  const logout = async () => {
    await api.post("/auth/logout").catch(() => undefined)
    router.replace("/login")
  }
  // プロジェクトの中ではその中の画面を、外では全体の画面をタブに並べる(v2 と同じ)。
  const tabs = projectId
    ? PROJECT_TABS.map((tab) => ({ href: base + tab.key, label: tab.label, icon: tab.icon, current: isCurrent(tab.key) }))
    : [
        { href: "/", label: "プロジェクト", icon: "home", current: pathname === "/" },
        { href: "/account", label: "アカウント", icon: "account", current: pathname === "/account" },
        ...(user.role === "admin" ? [{ href: "/admin", label: "管理", icon: "admin", current: pathname.startsWith("/admin") }] : []),
      ]
  return (
    <>
      <a className="skip" href="#main">
        本文へ移る
      </a>
      <header className="top">
        <div className="bar">
          <Link className="brand" href="/">
            <span className="mark-square" aria-hidden="true" />
            launchs
          </Link>
          <span className="who">{user.user_name}</span>
          {projectId && (
            <>
              <span className="sep" aria-hidden="true">
                /
              </span>
              <ProjectMenu projectId={projectId} name={project?.name ?? ""} />
            </>
          )}
          <span style={{ flex: 1 }} />
          <ThemeButton />
          <Menu
            label={user.user_name + " さんのメニュー"}
            className="user"
            button={
              <span className="avatar" aria-hidden="true">
                {user.user_name.slice(0, 1).toUpperCase()}
              </span>
            }
          >
            <span className="menu-title">{user.user_name}</span>
            <Link href="/">プロジェクト一覧</Link>
            <Link href="/account">アカウント</Link>
            {user.role === "admin" && <Link href="/admin">管理</Link>}
            <button onClick={logout}>ログアウト</button>
          </Menu>
        </div>
        <nav className="tabs" aria-label="メニュー">
          {tabs.map((tab) => (
            <Link key={tab.href} className="tab" href={tab.href} aria-current={tab.current ? "page" : undefined}>
              <TabIcon name={tab.icon} />
              {tab.label}
            </Link>
          ))}
        </nav>
      </header>
      <main id="main">{children}</main>
    </>
  )
}
