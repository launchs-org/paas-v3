import {
  Boxes,
  Cable,
  Check,
  ChevronDown,
  CircleUserRound,
  FolderGit2,
  HardDrive,
  KeyRound,
  Layers,
  LogOut,
  Moon,
  Route as RouteIcon,
  ScrollText,
  Settings,
  ShieldCheck,
  Sun,
  Timer,
  Waypoints,
  Workflow,
} from 'lucide-react'
import { motion } from 'motion/react'
import { useEffect } from 'react'
import { useSWRConfig } from 'swr'
import { api, ApiError } from '@/api/client'
import { useProjects, useUser } from '@/api/session'
import type { User } from '@/api/types'
import { Link, usePathname, useRouter } from '@/lib/router'
import { Dropdown, MenuDivider, MenuLabel, menuItemClass } from '@/components/launchs/menu'
import { useTheme } from '@/components/launchs/theme-provider'
import { StatusGlyph } from '@/components/launchs/ui'
import { cn } from '@/lib/utils'

export function LaunchsMark({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        'grid size-6 shrink-0 place-items-center rounded-[7px] bg-linear-to-br from-kroute via-kwork to-ksvc text-white',
        className,
      )}
      aria-hidden
    >
      <svg viewBox="0 0 24 24" className="size-4" fill="none">
        <path d="M8 17.5 16.2 9.3" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" />
        <path d="M10.4 8.6h6.2v6.2" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
        <circle cx="6.6" cy="18.6" r="1.5" fill="currentColor" />
      </svg>
    </span>
  )
}

interface TabDef {
  key: string
  label: string
  icon: React.ComponentType<{ className?: string }>
  href: string
  match: (pathname: string) => boolean
}

function projectTabs(projectId: string): TabDef[] {
  return [
  {
    key: 'topology',
    label: '構成図',
    icon: Waypoints,
    href: `/projects/${projectId}`,
    match: (item) => item === `/projects/${projectId}`,
  },
  {
    key: 'workloads',
    label: 'ワークロード',
    icon: Boxes,
    href: `/projects/${projectId}/workloads`,
    match: (item) => item.startsWith(`/projects/${projectId}/workloads`) || /^\/projects\/[^/]+\/add/.test(item),
  },
  {
    key: 'specs',
    label: 'spec',
    icon: Layers,
    href: `/projects/${projectId}/specs`,
    match: (item) => item.startsWith(`/projects/${projectId}/specs`),
  },
  {
    key: 'volumes',
    label: 'ボリューム',
    icon: HardDrive,
    href: `/projects/${projectId}/volumes`,
    match: (item) => item.startsWith(`/projects/${projectId}/volumes`),
  },
  {
    key: 'services',
    label: 'サービス',
    icon: Cable,
    href: `/projects/${projectId}/services`,
    match: (item) => item.startsWith(`/projects/${projectId}/services`),
  },
  {
    key: 'routes',
    label: 'ルート',
    icon: RouteIcon,
    href: `/projects/${projectId}/routes`,
    match: (item) => item.startsWith(`/projects/${projectId}/routes`),
  },
  {
    key: 'jobs',
    label: 'ジョブ',
    icon: Timer,
    href: `/projects/${projectId}/jobs`,
    match: (item) => item.startsWith(`/projects/${projectId}/jobs`),
  },
  {
    key: 'pipelines',
    label: 'パイプライン',
    icon: Workflow,
    href: `/projects/${projectId}/pipelines`,
    match: (item) => item.startsWith(`/projects/${projectId}/pipelines`),
  },
  {
    key: 'logs',
    label: 'ログ',
    icon: ScrollText,
    href: `/projects/${projectId}/logs`,
    match: (item) => item.startsWith(`/projects/${projectId}/logs`),
  },
  {
    key: 'settings',
    label: '設定',
    icon: Settings,
    href: `/projects/${projectId}/settings`,
    match: (item) => item.startsWith(`/projects/${projectId}/settings`),
  },
]
}

const globalTabs: TabDef[] = [
  { key: 'projects', label: 'プロジェクト', icon: FolderGit2, href: '/', match: (item) => item === '/' },
  { key: 'account', label: 'アカウント', icon: CircleUserRound, href: '/account', match: (item) => item.startsWith('/account') },
  { key: 'admin', label: '管理', icon: ShieldCheck, href: '/admin', match: (item) => item.startsWith('/admin') },
]

function ThemeToggle() {
  const { theme, toggle } = useTheme()
  const dark = theme === 'dark'
  return (
    <button
      type="button"
      onClick={toggle}
      aria-pressed={dark}
      aria-label={dark ? '明るい配色に切り替える' : '暗い配色に切り替える'}
      title={dark ? '明るい配色に切り替える' : '暗い配色に切り替える'}
      className="grid size-7 place-items-center rounded-lg text-muted-foreground transition-colors hover:bg-subtle hover:text-foreground"
    >
      {dark ? <Sun className="size-4" aria-hidden /> : <Moon className="size-4" aria-hidden />}
    </button>
  )
}

function ProjectSwitcher({ currentId }: { currentId: string }) {
  const { data } = useProjects()
  const projects = data?.items ?? []
  const current = projects.find((project) => project.id === currentId)
  return (
    <Dropdown
      menuClassName="w-[264px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label="プロジェクトを切り替え"
          className="inline-flex h-7 max-w-[184px] items-center gap-1.5 rounded-lg px-1.5 text-[14px] font-medium text-foreground transition-colors hover:bg-subtle sm:max-w-[260px]"
        >
          <span className="truncate">{current?.name ?? 'プロジェクト'}</span>
          {current?.status === 'creating' && <StatusGlyph status="preparing" />}
          <ChevronDown className="size-3.5 shrink-0 text-faint" aria-hidden />
        </button>
      }
    >
      {(close) => (
        <>
          <MenuLabel>プロジェクト</MenuLabel>
          {projects.map((project) => {
            const active = project.id === currentId
            return (
              <Link
                key={project.id}
                href={`/projects/${project.id}`}
                onClick={close}
                aria-current={active ? 'page' : undefined}
                className={cn(menuItemClass, 'justify-between')}
              >
                <span className="flex min-w-0 items-center gap-2">
                  {project.status === 'creating' ? (
                    <StatusGlyph status="preparing" />
                  ) : (
                    <span className="inline-block size-2 shrink-0 rounded-full bg-success" aria-hidden />
                  )}
                  <span className="truncate">{project.name}</span>
                </span>
                {active && <Check className="size-3.5 shrink-0 text-accent" aria-hidden />}
              </Link>
            )
          })}
          <MenuDivider />
          <Link href="/" onClick={close} className={menuItemClass}>
            <FolderGit2 className="size-4 text-muted-foreground" aria-hidden />
            すべてのプロジェクト
          </Link>
        </>
      )}
    </Dropdown>
  )
}

function UserMenu({ user }: { user: User }) {
  const router = useRouter()
  const { mutate } = useSWRConfig()
  const logout = async () => {
    await api.post('/auth/logout').catch(() => undefined)
    // 次の人に前の人の内容が見えないように、読み取った控えを捨てる。
    await mutate(() => true, undefined, { revalidate: false })
    router.replace('/login')
  }
  return (
    <Dropdown
      align="end"
      menuClassName="w-[232px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label={`${user.user_name} さんのメニュー`}
          className="inline-flex h-7 items-center gap-1.5 rounded-lg px-1 pr-1.5 transition-colors hover:bg-subtle"
        >
          <span className="grid size-6 place-items-center rounded-full bg-kwork-soft text-[12px] font-semibold text-kwork">
            {user.user_name.slice(0, 1)}
          </span>
          <ChevronDown className="size-3.5 text-faint" aria-hidden />
        </button>
      }
    >
      {(close) => (
        <>
          <div className="px-2.5 pt-1.5 pb-2">
            <p className="text-[14px] font-medium text-foreground">{user.user_name}</p>
            <p className="text-[12.5px] text-muted-foreground">{user.role === 'admin' ? '管理者' : '利用者'}</p>
          </div>
          <MenuDivider />
          <Link href="/" onClick={close} className={menuItemClass}>
            <FolderGit2 className="size-4 text-muted-foreground" aria-hidden />
            プロジェクト一覧
          </Link>
          <Link href="/account" onClick={close} className={menuItemClass}>
            <CircleUserRound className="size-4 text-muted-foreground" aria-hidden />
            アカウント
          </Link>
          {user.role === 'admin' && (
            <Link href="/admin" onClick={close} className={menuItemClass}>
              <ShieldCheck className="size-4 text-muted-foreground" aria-hidden />
              管理
            </Link>
          )}
          <MenuDivider />
          <button
            type="button"
            onClick={() => {
              close()
              void logout()
            }}
            className={cn(menuItemClass, 'w-full')}
          >
            <LogOut className="size-4 text-muted-foreground" aria-hidden />
            ログアウト
          </button>
        </>
      )}
    </Dropdown>
  )
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() ?? '/'
  const router = useRouter()
  const { data: user, error } = useUser()
  const { data: projects } = useProjects()
  const projectMatch = pathname.match(/^\/projects\/([^/]+)/)
  const insideProject = Boolean(projectMatch)
  const projectId = projectMatch?.[1] ?? projects?.items[0]?.id ?? ''
  const tabs = insideProject ? projectTabs(projectId) : globalTabs.filter((tab) => tab.key !== 'admin' || user?.role === 'admin')

  const unauthorized = error instanceof ApiError && error.status === 401
  const mustChange = Boolean(user?.must_change_password)
  useEffect(() => {
    // 認可ページのコード(?code=)が、ログインの後も残るように、問い合わせの部分も持ち回る。
    if (unauthorized) router.replace('/login?next=' + encodeURIComponent(pathname + window.location.search))
  }, [unauthorized, router, pathname])
  useEffect(() => {
    if (mustChange && pathname !== '/account') router.replace('/account')
  }, [mustChange, pathname, router])

  // ログインを確かめるまで、中身は出さない。
  if (!user) {
    return (
      <p role="status" className="grid min-h-dvh place-items-center px-6 text-center text-[14px] text-muted-foreground">
        {error && !unauthorized ? 'サーバーにつながりません。しばらくしてから、画面を読み直してください。' : '読み込んでいます...'}
      </p>
    )
  }

  return (
    <div className="ls-aurora flex min-h-dvh flex-col">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[90] focus:rounded-lg focus:border focus:border-line focus:bg-surface focus:px-3 focus:py-1.5 focus:text-[14px] focus:shadow-float"
      >
        本文へスキップ
      </a>

      <header className="sticky top-0 z-40 border-b border-line bg-background/60 backdrop-blur-xl">
        <div className="flex h-12 items-center gap-1.5 px-3 lg:px-5">
          <Link
            href="/"
            className="inline-flex shrink-0 items-center gap-2 rounded-lg pr-1.5 text-[14px] font-semibold text-foreground"
          >
            <LaunchsMark />
            launchs
          </Link>
          <span className="mx-0.5 hidden text-faint sm:inline" aria-hidden>
            /
          </span>
          <span className="hidden text-[14px] text-muted-foreground sm:inline">{user.user_name}</span>
          <span className="mx-0.5 hidden text-faint sm:inline" aria-hidden>
            /
          </span>
          {projectId && <ProjectSwitcher currentId={projectId} />}

          <div className="ml-auto flex items-center gap-0.5">
            <Link
              href="/tokens"
              title="API トークン"
              aria-label="API トークン"
              aria-current={pathname.startsWith('/tokens') ? 'page' : undefined}
              className={cn(
                'mr-1 inline-flex h-7 items-center gap-1.5 rounded-lg border border-line px-2 text-[13px] font-medium transition-colors hover:bg-subtle hover:text-foreground',
                pathname.startsWith('/tokens') ? 'bg-surface text-foreground' : 'text-muted-foreground',
              )}
            >
              <KeyRound className="size-4" aria-hidden />
              <span className="hidden sm:inline">API トークン</span>
            </Link>
            <ThemeToggle />
            <UserMenu user={user} />
          </div>
        </div>

        <nav aria-label={insideProject ? 'プロジェクトの画面' : '全体の画面'}>
          <div className="no-scrollbar relative flex items-center gap-0.5 overflow-x-auto px-2 lg:px-4">
            {tabs.map((tab) => {
              const active = tab.match(pathname)
              const Icon = tab.icon
              return (
                <Link
                  key={tab.key}
                  href={tab.href}
                  aria-current={active ? 'page' : undefined}
                  className={cn(
                    'relative isolate my-1.5 inline-flex h-8 shrink-0 items-center gap-1.5 rounded-full px-3 text-[14px] font-medium whitespace-nowrap transition-colors',
                    active ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
                  )}
                >
                  <Icon className={cn('size-4', active ? 'text-foreground' : 'text-faint')} />
                  {tab.label}
                  {/* 選んでいる印は、次のタブへ滑って移る */}
                  {active && (
                    <motion.span
                      layoutId="nav-pill"
                      transition={{ type: 'spring', stiffness: 420, damping: 34 }}
                      className="absolute inset-0 -z-10 rounded-full border border-line bg-surface shadow-raise"
                      aria-hidden
                    />
                  )}
                </Link>
              )
            })}
          </div>
        </nav>
      </header>

      <main id="main" className="min-w-0 flex-1">
        {children}
      </main>
    </div>
  )
}
