import {
  Activity,
  Check,
  ChevronDown,
  Boxes,
  Cable,
  CircleUserRound,
  FolderGit2,
  HardDrive,
  HelpCircle,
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
import { useEffect, useState } from 'react'
import { useSWRConfig } from 'swr'
import { api, ApiError } from '@/api/client'
import { useProjects, useUser } from '@/api/session'
import type { User } from '@/api/types'
import { Link, usePathname, useRouter } from '@/lib/router'
import { Dropdown, MenuDivider, MenuLabel, menuItemClass } from '@/components/launchs/menu'
import { useTheme } from '@/components/launchs/theme-provider'
import { Onboarding, ONBOARDING_KEY } from '@/components/launchs/onboarding'
import { StatusGlyph } from '@/components/launchs/ui'
import { cn } from '@/lib/utils'

export function LaunchsMark({ className }: { className?: string }) {
  return (
    <span
      className={cn(
        'grid size-6 shrink-0 place-items-center rounded-[0.4375rem] bg-linear-to-br from-kroute via-kwork to-ksvc text-white',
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

interface NavDef {
  key: string
  label: string
  icon: React.ComponentType<{ className?: string }>
  href: string
  match: (pathname: string) => boolean
}

interface NavGroup {
  label: string
  items: NavDef[]
}

function projectNav(projectId: string): NavGroup[] {
  const base = `/projects/${projectId}`
  const page = (key: string, label: string, icon: NavDef['icon']): NavDef => ({
    key,
    label,
    icon,
    href: `${base}/${key}`,
    match: (pathname) => pathname.startsWith(`${base}/${key}`),
  })
  const workloads = page('workloads', 'ワークロード', Boxes)
  return [
    { label: '', items: [{ key: 'topology', label: '構成図', icon: Waypoints, href: base, match: (pathname) => pathname === base }] },
    // 追加の画面(/add)は、ワークロードを作る途中。
    { label: '動かす', items: [{ ...workloads, match: (pathname) => workloads.match(pathname) || pathname.startsWith(`${base}/add`) }, page('jobs', 'ジョブ', Timer)] },
    { label: 'つなぐ', items: [page('routes', 'ルート', RouteIcon), page('services', 'サービス', Cable)] },
    { label: 'ためる', items: [page('volumes', 'ボリューム', HardDrive)] },
    { label: '作る', items: [page('specs', 'spec', Layers), page('pipelines', 'パイプライン', Workflow)] },
    { label: '調べる', items: [page('logs', 'ログ', ScrollText), page('metrics', 'メトリクス', Activity), page('settings', '設定', Settings)] },
  ]
}

const globalNav: NavDef[] = [
  { key: 'projects', label: 'プロジェクト', icon: FolderGit2, href: '/', match: (pathname) => pathname === '/' },
  { key: 'account', label: 'アカウント', icon: CircleUserRound, href: '/account', match: (pathname) => pathname.startsWith('/account') },
  { key: 'admin', label: '管理', icon: ShieldCheck, href: '/admin', match: (pathname) => pathname.startsWith('/admin') },
]

// どの画面からでも開けるように、常にサイドバーの下に出す。
const tokensNav: NavDef = { key: 'tokens', label: 'API トークン', icon: KeyRound, href: '/tokens', match: (pathname) => pathname.startsWith('/tokens') }

/** サイドバーの 1 項目。狭い画面では、下の帯に横へ並ぶ */
function NavItem({ item, pathname }: { item: NavDef; pathname: string }) {
  const active = item.match(pathname)
  const Icon = item.icon
  return (
    <Link
      href={item.href}
      aria-current={active ? 'page' : undefined}
      className={cn(
        'relative isolate flex shrink-0 flex-col items-center gap-0.5 rounded-lg px-2.5 py-1.5 text-[0.65625rem] leading-tight font-medium whitespace-nowrap transition-colors md:w-full md:flex-row md:gap-2.5 md:py-1.5 md:text-[0.84375rem] md:leading-6',
        active ? 'text-foreground' : 'text-muted-foreground hover:bg-subtle hover:text-foreground',
      )}
    >
      <Icon className={cn('size-4', active ? 'text-accent' : 'text-faint')} />
      {item.label}
      {/* 選んでいる印は、次の項目へ滑って移る */}
      {active && (
        <motion.span
          layoutId="nav-pill"
          transition={{ type: 'spring', stiffness: 420, damping: 34 }}
          className="absolute inset-0 -z-10 rounded-lg border border-line bg-surface shadow-raise"
          aria-hidden
        />
      )}
    </Link>
  )
}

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
      menuClassName="w-[16.5rem]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label="プロジェクトを切り替え"
          className="inline-flex h-7 max-w-[11.5rem] items-center gap-1.5 rounded-lg px-1.5 text-[0.875rem] font-medium text-foreground transition-colors hover:bg-subtle sm:max-w-[16.25rem]"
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

function UserMenu({ user, onGuide }: { user: User; onGuide: () => void }) {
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
      menuClassName="w-[14.5rem]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label={`${user.user_name} さんのメニュー`}
          className="inline-flex h-7 items-center gap-1.5 rounded-lg px-1 pr-1.5 transition-colors hover:bg-subtle"
        >
          <span className="grid size-6 place-items-center rounded-full bg-kwork-soft text-[0.75rem] font-semibold text-kwork">
            {user.user_name.slice(0, 1)}
          </span>
          <ChevronDown className="size-3.5 text-faint" aria-hidden />
        </button>
      }
    >
      {(close) => (
        <>
          <div className="px-2.5 pt-1.5 pb-2">
            <p className="text-[0.875rem] font-medium text-foreground">{user.user_name}</p>
            <p className="text-[0.78125rem] text-muted-foreground">{user.role === 'admin' ? '管理者' : '利用者'}</p>
          </div>
          <MenuDivider />
          <Link href="/" onClick={close} className={menuItemClass}>
            <FolderGit2 className="size-4 text-muted-foreground" aria-hidden />
            プロジェクト一覧
          </Link>
          <button
            type="button"
            onClick={() => {
              close()
              onGuide()
            }}
            className={cn(menuItemClass, 'w-full')}
          >
            <HelpCircle className="size-4 text-muted-foreground" aria-hidden />
            使い方
          </button>
          <Link href="/tokens" onClick={close} className={menuItemClass}>
            <KeyRound className="size-4 text-muted-foreground" aria-hidden />
            API トークン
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
  // 初めての人には、案内を一度だけ自動で開く。
  const [guide, setGuide] = useState(() => localStorage.getItem(ONBOARDING_KEY) === null)
  const projectMatch = pathname.match(/^\/projects\/([^/]+)/)
  const insideProject = Boolean(projectMatch)
  const projectId = projectMatch?.[1] ?? projects?.items[0]?.id ?? ''
  const groups: NavGroup[] = insideProject
    ? projectNav(projectId)
    : [{ label: '', items: globalNav.filter((item) => item.key !== 'admin' || user?.role === 'admin') }]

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
      <p role="status" className="grid min-h-dvh place-items-center px-6 text-center text-[0.875rem] text-muted-foreground">
        {error && !unauthorized ? 'サーバーにつながりません。しばらくしてから、画面を読み直してください。' : '読み込んでいます...'}
      </p>
    )
  }

  return (
    <div className="ls-aurora flex min-h-dvh flex-col md:pl-[13rem]">
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[90] focus:rounded-lg focus:border focus:border-line focus:bg-surface focus:px-3 focus:py-1.5 focus:text-[0.875rem] focus:shadow-float"
      >
        本文へスキップ
      </a>

      {/* 左のサイドバー(狭い画面では下の帯) */}
      <nav
        aria-label={insideProject ? 'プロジェクトの画面' : '全体の画面'}
        className="no-scrollbar fixed inset-x-0 bottom-0 z-40 flex h-14 items-center gap-1 overflow-x-auto border-t border-line bg-background/90 px-2 backdrop-blur-xl md:inset-y-0 md:right-auto md:h-auto md:w-[13rem] md:flex-col md:items-stretch md:gap-0.5 md:overflow-x-hidden md:overflow-y-auto md:border-t-0 md:border-r md:px-3 md:py-3"
      >
        <Link href="/" title="プロジェクトの一覧へ" className="mb-2 hidden items-center gap-2 px-2 text-[0.9375rem] font-semibold md:flex">
          <LaunchsMark />
          launchs
        </Link>
        {groups.map((group) => (
          <div key={group.label || 'top'} className="contents md:block">
            {group.label && <p className="hidden px-2.5 pt-3 pb-0.5 text-[0.71875rem] font-semibold text-faint md:block">{group.label}</p>}
            {group.items.map((item) => (
              <NavItem key={item.key} item={item} pathname={pathname} />
            ))}
          </div>
        ))}
        <span className="hidden flex-1 md:block" />
        <NavItem item={tokensNav} pathname={pathname} />
      </nav>

      <header className="sticky top-0 z-30 flex h-12 shrink-0 items-center gap-1.5 border-b border-line bg-background/60 px-3 backdrop-blur-xl lg:px-4">
        <Link href="/" className="inline-flex shrink-0 items-center gap-2 rounded-lg pr-1.5 text-[0.875rem] font-semibold text-foreground md:hidden">
          <LaunchsMark />
          launchs
        </Link>
        {projectId && (
          <>
            <span className="mx-0.5 text-faint md:hidden" aria-hidden>
              /
            </span>
            <ProjectSwitcher currentId={projectId} />
          </>
        )}
        <div className="ml-auto flex items-center gap-0.5">
          <ThemeToggle />
          <UserMenu user={user} onGuide={() => setGuide(true)} />
        </div>
      </header>

      {/* パスワードの変更と、CLI の許可の途中には、案内を重ねない */}
      <Onboarding open={guide && !mustChange && pathname !== '/cli-login'} onOpenChange={setGuide} />

      <main id="main" className="min-w-0 flex-1 pb-14 md:pb-0">
        {children}
      </main>
    </div>
  )
}
