import {
  Activity,
  Check,
  ChevronDown,
  ChevronLeft,
  Menu as MenuIcon,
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
import Collapse from '@mui/material/Collapse'
import Drawer from '@mui/material/Drawer'
import IconButton from '@mui/material/IconButton'
import List from '@mui/material/List'
import ListItemButton from '@mui/material/ListItemButton'
import ListItemIcon from '@mui/material/ListItemIcon'
import ListItemText from '@mui/material/ListItemText'
import Tooltip from '@mui/material/Tooltip'
import useMediaQuery from '@mui/material/useMediaQuery'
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
        'grid size-6 shrink-0 place-items-center rounded-[5px] bg-linear-to-br from-kroute via-kwork to-ksvc text-white',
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

// サイドバーは本文と同じ明るさにして、選んでいる所だけを青で示す。色は globals.css の変数なので、暗い配色にも合う。
const DRAWER_WIDTH = 256
const RAIL_WIDTH = 68
const MINI_KEY = 'launchs-nav-mini'
const CLOSED_KEY = 'launchs-nav-closed'

function readClosed(): string[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(CLOSED_KEY) ?? '[]')
    return Array.isArray(value) ? value.filter((item): item is string => typeof item === 'string') : []
  } catch {
    return []
  }
}

/** サイドバーの 1 項目。細くしたときは、名前を吹き出しで出す */
function NavItem({ item, pathname, mini, onPick }: { item: NavDef; pathname: string; mini: boolean; onPick: () => void }) {
  const active = item.match(pathname)
  const Icon = item.icon
  return (
    <Tooltip title={mini ? item.label : ''} placement="right">
      <ListItemButton
        component={Link}
        href={item.href}
        onClick={onPick}
        selected={active}
        aria-current={active ? 'page' : undefined}
        sx={{
          position: 'relative',
          minHeight: 40,
          mr: mini ? 1 : 1.5,
          ml: mini ? 1 : 0,
          pl: mini ? 0 : 3,
          pr: mini ? 0 : 2,
          justifyContent: mini ? 'center' : 'flex-start',
          borderRadius: mini ? '8px' : '0 999px 999px 0',
          color: 'var(--muted-foreground)',
          '&:hover': { backgroundColor: 'var(--surface-subtle)', color: 'var(--foreground)' },
          '&.Mui-selected, &.Mui-selected:hover': { backgroundColor: 'var(--accent-soft)', color: 'var(--accent)' },
        }}
      >
        <ListItemIcon sx={{ minWidth: mini ? 0 : 36, color: 'inherit', justifyContent: 'center' }}>
          <Icon className="size-[18px]" />
        </ListItemIcon>
        {!mini && <ListItemText primary={item.label} slotProps={{ primary: { sx: { fontSize: 14, fontWeight: active ? 500 : 400, whiteSpace: 'nowrap' } } }} />}
      </ListItemButton>
    </Tooltip>
  )
}

/** サイドバーの中身。まとまりは見出しを押して畳める */
function NavList({ groups, pathname, mini, onPick, onToggleMini }: { groups: NavGroup[]; pathname: string; mini: boolean; onPick: () => void; onToggleMini?: () => void }) {
  const [closed, setClosed] = useState(readClosed)
  const toggle = (label: string) => {
    const next = closed.includes(label) ? closed.filter((item) => item !== label) : [...closed, label]
    localStorage.setItem(CLOSED_KEY, JSON.stringify(next))
    setClosed(next)
  }
  return (
    <div className="flex h-full flex-col text-foreground">
      <Link href="/" title="プロジェクトの一覧へ" className={cn('flex h-16 shrink-0 items-center gap-3 text-[18px] font-medium', mini ? 'justify-center' : 'px-6')}>
        <LaunchsMark className="size-7" />
        {!mini && 'launchs'}
      </Link>
      <div className="no-scrollbar min-h-0 flex-1 overflow-x-hidden overflow-y-auto">
        {groups.map((group) => {
          // 細いときは見出しが無いので、全部を出す。
          const open = mini || !group.label || !closed.includes(group.label)
          return (
            <List key={group.label || 'top'} dense disablePadding sx={{ py: 0.5, borderTop: group.label ? '1px solid var(--border)' : 0 }}>
              {group.label && !mini && (
                <ListItemButton onClick={() => toggle(group.label)} aria-expanded={open} sx={{ pl: 3, py: 0.5, color: 'var(--faint-foreground)' }}>
                  <ListItemText primary={group.label} slotProps={{ primary: { sx: { fontSize: 12, fontWeight: 500 } } }} />
                  <ChevronDown className={cn('size-4 transition-transform duration-200', !open && '-rotate-90')} aria-hidden />
                </ListItemButton>
              )}
              <Collapse in={open}>
                {group.items.map((item) => (
                  <NavItem key={item.key} item={item} pathname={pathname} mini={mini} onPick={onPick} />
                ))}
              </Collapse>
            </List>
          )
        })}
      </div>
      <div className="shrink-0 border-t border-line py-1.5">
        <List dense disablePadding>
          <NavItem item={tokensNav} pathname={pathname} mini={mini} onPick={onPick} />
        </List>
        {onToggleMini && (
          <div className={cn('flex', mini ? 'justify-center' : 'justify-end pr-3')}>
            <IconButton onClick={onToggleMini} aria-label={mini ? 'メニューを広げる' : 'メニューを細くする'} sx={{ color: 'var(--muted-foreground)' }}>
              <ChevronLeft className={cn('size-5 transition-transform duration-200', mini && 'rotate-180')} aria-hidden />
            </IconButton>
          </div>
        )}
      </div>
    </div>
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
      menuClassName="w-[264px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label="プロジェクトを切り替え"
          className="inline-flex h-10 max-w-[184px] items-center gap-1.5 rounded-lg px-3 text-[15px] font-medium text-foreground transition-colors hover:bg-subtle sm:max-w-[260px]"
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
      menuClassName="w-[232px]"
      trigger={
        <button
          type="button"
          aria-haspopup="menu"
          aria-label={`${user.user_name} さんのメニュー`}
          className="inline-flex h-10 items-center gap-1.5 rounded-full px-1.5 transition-colors hover:bg-subtle"
        >
          <span className="grid size-8 place-items-center rounded-full bg-accent text-[14px] font-medium text-[var(--primary-foreground)]">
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
  const wide = useMediaQuery('(min-width: 768px)', { noSsr: true })
  const [mini, setMini] = useState(() => localStorage.getItem(MINI_KEY) === '1')
  const [drawer, setDrawer] = useState(false)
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
      <p role="status" className="grid min-h-dvh place-items-center px-6 text-center text-[14px] text-muted-foreground">
        {error && !unauthorized ? 'サーバーにつながりません。しばらくしてから、画面を読み直してください。' : '読み込んでいます...'}
      </p>
    )
  }

  const railWidth = mini ? RAIL_WIDTH : DRAWER_WIDTH
  const toggleMini = () => {
    localStorage.setItem(MINI_KEY, mini ? '0' : '1')
    setMini(!mini)
  }
  const paper = { backgroundColor: 'var(--surface)', borderRight: '1px solid var(--border)', overflowX: 'hidden' }
  const navLabel = insideProject ? 'プロジェクトの画面' : '全体の画面'

  return (
    <div className="flex min-h-dvh flex-col transition-[padding] duration-200" style={{ paddingLeft: wide ? railWidth : 0 }}>
      <a
        href="#main"
        className="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[1400] focus:rounded-lg focus:border focus:border-line focus:bg-surface focus:px-3 focus:py-1.5 focus:text-[14px] focus:shadow-float"
      >
        本文へスキップ
      </a>

      <nav aria-label={navLabel}>
        {wide ? (
          <Drawer variant="permanent" sx={{ '& .MuiDrawer-paper': { ...paper, width: railWidth, zIndex: 40, transition: 'width 200ms' } }}>
            <NavList groups={groups} pathname={pathname} mini={mini} onPick={() => undefined} onToggleMini={toggleMini} />
          </Drawer>
        ) : (
          <Drawer open={drawer} onClose={() => setDrawer(false)} sx={{ '& .MuiDrawer-paper': { ...paper, width: DRAWER_WIDTH } }}>
            <NavList groups={groups} pathname={pathname} mini={false} onPick={() => setDrawer(false)} />
          </Drawer>
        )}
      </nav>

      <header className="sticky top-0 z-30 flex h-16 shrink-0 items-center gap-2 border-b border-line bg-surface px-3 md:px-6">
        {!wide && (
          <IconButton onClick={() => setDrawer(true)} aria-label="メニューを開く">
            <MenuIcon className="size-5" aria-hidden />
          </IconButton>
        )}
        {projectId ? (
          <ProjectSwitcher currentId={projectId} />
        ) : (
          <span className="text-[16px] font-medium">launchs</span>
        )}
        <div className="ml-auto flex items-center gap-1">
          <ThemeToggle />
          <UserMenu user={user} onGuide={() => setGuide(true)} />
        </div>
      </header>

      {/* パスワードの変更と、CLI の許可の途中には、案内を重ねない */}
      <Onboarding open={guide && !mustChange && pathname !== '/cli-login'} onOpenChange={setGuide} />

      <main id="main" className="min-w-0 flex-1">
        {/* 画面を移ると、中身が下から浮かび上がる。位置がずれないよう、終わったら変形を残さない */}
        <div key={pathname} className="ls-page">
          {children}
        </div>
      </main>
    </div>
  )
}
