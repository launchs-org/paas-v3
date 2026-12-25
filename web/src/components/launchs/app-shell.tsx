import {
  Boxes,
  Cable,
  Check,
  ChevronDown,
  CircleUserRound,
  FolderGit2,
  HardDrive,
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
} from 'lucide-react'
import { Link } from '@/lib/router'
import { usePathname } from '@/lib/router'
import { Dropdown, MenuDivider, MenuLabel, menuItemClass } from '@/components/launchs/menu'
import { useTheme } from '@/components/launchs/theme-provider'
import { StatusGlyph } from '@/components/launchs/ui'
import { CURRENT_PROJECT_ID, currentUser, getProject, projects } from '@/lib/mock'
import { cn } from '@/lib/utils'

export function LaunchsMark({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        'grid size-6 shrink-0 place-items-center rounded-[7px] bg-foreground text-background',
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

const projectTabs: TabDef[] = [
  {
    key: 'topology',
    label: '構成図',
    icon: Waypoints,
    href: `/projects/${CURRENT_PROJECT_ID}`,
    match: (p) => p === `/projects/${CURRENT_PROJECT_ID}`,
  },
  {
    key: 'workloads',
    label: 'ワークロード',
    icon: Boxes,
    href: `/projects/${CURRENT_PROJECT_ID}/workloads`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/workloads`) || /^\/projects\/[^/]+\/add/.test(p),
  },
  {
    key: 'specs',
    label: 'spec',
    icon: Layers,
    href: `/projects/${CURRENT_PROJECT_ID}/specs`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/specs`),
  },
  {
    key: 'volumes',
    label: 'ボリューム',
    icon: HardDrive,
    href: `/projects/${CURRENT_PROJECT_ID}/volumes`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/volumes`),
  },
  {
    key: 'services',
    label: 'サービス',
    icon: Cable,
    href: `/projects/${CURRENT_PROJECT_ID}/services`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/services`),
  },
  {
    key: 'routes',
    label: 'ルート',
    icon: RouteIcon,
    href: `/projects/${CURRENT_PROJECT_ID}/routes`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/routes`),
  },
  {
    key: 'jobs',
    label: 'ジョブ',
    icon: Timer,
    href: `/projects/${CURRENT_PROJECT_ID}/jobs`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/jobs`),
  },
  {
    key: 'logs',
    label: 'ログ',
    icon: ScrollText,
    href: `/projects/${CURRENT_PROJECT_ID}/logs`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/logs`),
  },
  {
    key: 'settings',
    label: '設定',
    icon: Settings,
    href: `/projects/${CURRENT_PROJECT_ID}/settings`,
    match: (p) => p.startsWith(`/projects/${CURRENT_PROJECT_ID}/settings`),
  },
]

const globalTabs: TabDef[] = [
  { key: 'projects', label: 'プロジェクト', icon: FolderGit2, href: '/', match: (p) => p === '/' },
  { key: 'account', label: 'アカウント', icon: CircleUserRound, href: '/account', match: (p) => p.startsWith('/account') },
  { key: 'admin', label: '管理', icon: ShieldCheck, href: '/admin', match: (p) => p.startsWith('/admin') },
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
  const current = getProject(currentId)
  return (
    <Dropdown
      menuClassName="w-[264px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          className="inline-flex h-7 max-w-[184px] items-center gap-1.5 rounded-lg px-1.5 text-[13px] font-medium text-foreground transition-colors hover:bg-subtle sm:max-w-[260px]"
        >
          <span className="truncate">{current.name}</span>
          {current.status === 'creating' && <StatusGlyph status="preparing" />}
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

function UserMenu() {
  return (
    <Dropdown
      align="end"
      menuClassName="w-[232px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label={`${currentUser.user_name} のメニュー`}
          className="inline-flex h-7 items-center gap-1.5 rounded-lg px-1 pr-1.5 transition-colors hover:bg-subtle"
        >
          <span className="grid size-6 place-items-center rounded-full bg-kwork-soft text-[11px] font-semibold text-kwork">
            {currentUser.user_name.slice(0, 1)}
          </span>
          <ChevronDown className="size-3.5 text-faint" aria-hidden />
        </button>
      }
    >
      {(close) => (
        <>
          <div className="px-2.5 pt-1.5 pb-2">
            <p className="text-[13px] font-medium text-foreground">{currentUser.user_name}</p>
            <p className="text-[11.5px] text-muted-foreground">{currentUser.role === 'admin' ? '管理者' : '利用者'}</p>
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
          {currentUser.role === 'admin' && (
            <Link href="/admin" onClick={close} className={menuItemClass}>
              <ShieldCheck className="size-4 text-muted-foreground" aria-hidden />
              管理
            </Link>
          )}
          <MenuDivider />
          <Link href="/login" onClick={close} className={menuItemClass}>
            <LogOut className="size-4 text-muted-foreground" aria-hidden />
            ログアウト
          </Link>
        </>
      )}
    </Dropdown>
  )
}

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() ?? '/'
  const projectMatch = pathname.match(/^\/projects\/([^/]+)/)
  const projectId = projectMatch?.[1] ?? CURRENT_PROJECT_ID
  const insideProject = Boolean(projectMatch)
  const tabs = insideProject ? projectTabs : globalTabs

  return (
    <div className="flex min-h-dvh flex-col">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[90] focus:rounded-lg focus:border focus:border-line focus:bg-surface focus:px-3 focus:py-1.5 focus:text-[13px] focus:shadow-float"
      >
        本文へスキップ
      </a>

      <header className="sticky top-0 z-40 border-b border-line bg-background/88 backdrop-blur-md">
        <div className="flex h-12 items-center gap-1.5 px-3 lg:px-5">
          <Link
            href="/"
            className="inline-flex shrink-0 items-center gap-2 rounded-lg pr-1.5 text-[14px] font-semibold tracking-tight text-foreground"
          >
            <LaunchsMark />
            launchs
          </Link>
          <span className="mx-0.5 hidden text-faint sm:inline" aria-hidden>
            /
          </span>
          <span className="hidden text-[13px] text-muted-foreground sm:inline">{currentUser.user_name}</span>
          <span className="mx-0.5 hidden text-faint sm:inline" aria-hidden>
            /
          </span>
          <ProjectSwitcher currentId={insideProject ? projectId : CURRENT_PROJECT_ID} />

          <div className="ml-auto flex items-center gap-0.5">
            <ThemeToggle />
            <UserMenu />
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
                    'relative inline-flex h-10 shrink-0 items-center gap-1.5 px-2.5 text-[13px] font-medium whitespace-nowrap transition-colors',
                    active ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
                  )}
                >
                  <Icon className={cn('size-4', active ? 'text-foreground' : 'text-faint')} />
                  {tab.label}
                  {active && <span className="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground" aria-hidden />}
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
