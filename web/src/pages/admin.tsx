import { Check, MoreHorizontal, Plus, TriangleAlert } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Field, Select, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog, SecretDialog } from '@/components/launchs/dialog'
import { Dropdown, MenuDivider, MenuItem, MenuLabel } from '@/components/launchs/menu'
import {
  Callout,
  Card,
  CardHeader,
  EmptyState,
  Mono,
  PageHeader,
  TableWrap,
  Td,
  Th,
  inputClass,
} from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import {
  adminAudit,
  adminBlocks,
  adminInvitations,
  adminLoginEvents,
  adminOverview,
  adminUsers,
  adminWorkloads,
  currentUser,
  quotaDefaults,
  suspiciousIps,
} from '@/lib/mock'
import type { AdminAuditLog, AdminBlock, AdminInvitation, AdminUser } from '@/lib/types'
import { cn, formatCpu } from '@/lib/utils'

type AdminTab = 'overview' | 'users' | 'invites' | 'logins' | 'workloads' | 'limits' | 'security' | 'audit'

const TABS: { key: AdminTab; label: string }[] = [
  { key: 'overview', label: '概要' },
  { key: 'users', label: 'ユーザー' },
  { key: 'invites', label: '招待' },
  { key: 'logins', label: 'ログイン履歴' },
  { key: 'workloads', label: 'ワークロード' },
  { key: 'limits', label: '上限' },
  { key: 'security', label: 'セキュリティ' },
  { key: 'audit', label: '監査ログ' },
]

const PAGE = 8

function generatePassword() {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789'
  let out = ''
  for (let i = 0; i < 16; i += 1) out += chars[Math.floor(Math.random() * chars.length)]
  return `${out.slice(0, 4)}-${out.slice(4, 8)}-${out.slice(8, 12)}-${out.slice(12)}`
}

export default function AdminPage() {
  const [tab, setTab] = useState<AdminTab>('overview')
  const [users, setUsers] = useState<AdminUser[]>(adminUsers)
  const [invites, setInvites] = useState<AdminInvitation[]>(adminInvitations)
  const [blocks, setBlocks] = useState<AdminBlock[]>(adminBlocks)
  const [suspicious, setSuspicious] = useState(suspiciousIps)
  const [secret, setSecret] = useState<{ title: string; note: string; value: string } | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
  const [confirm, setConfirm] = useState<{ title: string; body: string; action: () => void } | null>(null)
  const [quotaUser, setQuotaUser] = useState<AdminUser | null>(null)

  if (currentUser.role !== 'admin') {
    return (
      <div className="mx-auto max-w-[720px] px-4 py-10 lg:px-6">
        <EmptyState
          icon={<TriangleAlert className="size-5" aria-hidden />}
          title="この画面は管理者だけが開けます。"
          description="管理者に頼んで、役割を変えてもらってください。"
        />
      </div>
    )
  }

  function patchUser(id: string, updater: (user: AdminUser) => AdminUser) {
    setUsers((prev) => prev.map((u) => (u.id === id ? updater(u) : u)))
  }

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="管理"
        description="利用者・招待・ログイン履歴・上限・安全のためにブロックした IP を見ます。この画面は管理者だけが開けます。"
        terms={<TermLink term="BAN" />}
      />

      <div className="no-scrollbar -mx-4 mb-4 flex gap-1 overflow-x-auto border-b border-line px-4 lg:mx-0 lg:px-0">
        {TABS.map((item) => (
          <button
            key={item.key}
            type="button"
            onClick={() => setTab(item.key)}
            aria-current={tab === item.key ? 'page' : undefined}
            className={cn(
              'relative h-9 shrink-0 px-2.5 text-[13px] font-medium whitespace-nowrap transition-colors',
              tab === item.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {item.label}
            {tab === item.key && <span className="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground" aria-hidden />}
          </button>
        ))}
      </div>

      {tab === 'overview' && <OverviewTab />}
      {tab === 'users' && (
        <UsersTab
          users={users}
          onPatch={patchUser}
          onSecret={setSecret}
          onQuota={setQuotaUser}
          onConfirm={setConfirm}
        />
      )}
      {tab === 'invites' && (
        <InvitesTab
          invites={invites}
          setInvites={setInvites}
          onSecret={setSecret}
          onNotice={setNotice}
          onConfirm={setConfirm}
        />
      )}
      {tab === 'logins' && <LoginsTab />}
      {tab === 'workloads' && <WorkloadsTab />}
      {tab === 'limits' && <LimitsTab onSaved={() => setNotice({ title: '既定の上限を保存しました', body: 'これから新しく作る人は、この上限で始まります。' })} />}
      {tab === 'security' && (
        <SecurityTab
          blocks={blocks}
          setBlocks={setBlocks}
          suspicious={suspicious}
          setSuspicious={setSuspicious}
          onNotice={setNotice}
          onSecret={setSecret}
        />
      )}
      {tab === 'audit' && <AuditTab />}

      {secret && (
        <SecretDialog
          open
          onOpenChange={(open) => !open && setSecret(null)}
          title={secret.title}
          note={secret.note}
          value={secret.value}
        />
      )}

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>

      <ConfirmDialog
        open={Boolean(confirm)}
        onOpenChange={(open) => !open && setConfirm(null)}
        title={confirm?.title ?? ''}
        confirmLabel="実行する"
        onConfirm={() => confirm?.action()}
      >
        {confirm?.body}
      </ConfirmDialog>

      {quotaUser && (
        <QuotaDialog
          user={quotaUser}
          onClose={() => setQuotaUser(null)}
          onSave={() => {
            setQuotaUser(null)
            setNotice({ title: 'ユーザーの上限を保存しました', body: 'この利用者の上限を変えました。すぐに効きます。' })
          }}
        />
      )}
    </div>
  )
}

/* ----------------------------- 概要 ----------------------------- */

function OverviewTab() {
  const rows = [
    { label: 'ユーザー', value: `${adminOverview.users} 人`, note: `使える ${adminOverview.active_users} ・ BAN ${adminOverview.banned_users} ・ 管理者 ${adminOverview.admins}` },
    { label: 'プロジェクト', value: `${adminOverview.projects} 件`, note: '' },
    { label: 'ワークロード', value: `${adminOverview.workloads} 件`, note: '' },
    { label: 'ボリューム', value: `${adminOverview.volumes} 個`, note: `合計 ${adminOverview.volume_total_mb.toLocaleString('ja-JP')} MB` },
    { label: '24 時間のジョブの実行', value: `${adminOverview.job_runs_24h} 回`, note: '' },
    { label: '使える招待', value: `${adminOverview.active_invitations} 件`, note: '' },
    { label: 'ブロック中の IP', value: `${adminOverview.blocked_ips} 件`, note: '' },
  ]
  return (
    <TableWrap>
      <table>
        <thead>
          <tr>
            <Th>項目</Th>
            <Th className="w-[180px] text-right">数</Th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.label} className="border-t border-line">
              <Td>
                <span className="text-[13px] font-medium">{row.label}</span>
                {row.note && <span className="mt-0.5 block text-[11.5px] text-muted-foreground">{row.note}</span>}
              </Td>
              <Td className="text-right text-[15px] font-semibold tnum">{row.value}</Td>
            </tr>
          ))}
        </tbody>
      </table>
    </TableWrap>
  )
}

/* ----------------------------- ユーザー ----------------------------- */

function UsersTab({
  users,
  onPatch,
  onSecret,
  onQuota,
  onConfirm,
}: {
  users: AdminUser[]
  onPatch: (id: string, updater: (user: AdminUser) => AdminUser) => void
  onSecret: (secret: { title: string; note: string; value: string }) => void
  onQuota: (user: AdminUser) => void
  onConfirm: (confirm: { title: string; body: string; action: () => void }) => void
}) {
  const [query, setQuery] = useState('')
  const [limit, setLimit] = useState(PAGE)
  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return q ? users.filter((u) => u.user_name.toLowerCase().includes(q)) : users
  }, [users, query])
  const visible = filtered.slice(0, limit)

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="名前で探す"
          aria-label="ユーザーを名前で探す"
          className={cn(inputClass, 'sm:max-w-xs')}
        />
        <span className="text-[11.5px] text-muted-foreground tnum">{filtered.length} 人</span>
      </div>

      {visible.length === 0 ? (
        <p className="rounded-card border border-dashed border-line bg-inset px-4 py-8 text-center text-[13px] text-muted-foreground">見つかりません。</p>
      ) : (
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th>ユーザー名</Th>
                <Th className="w-[190px]">状態</Th>
                <Th className="w-[120px] text-right">プロジェクト / ワークロード</Th>
                <Th className="w-[120px]">登録した日</Th>
                <Th className="w-[52px]">
                  <span className="sr-only">操作</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {visible.map((user) => {
                const isSelf = user.id === currentUser.id
                return (
                  <tr key={user.id} className="border-t border-line hover:bg-inset/70">
                    <Td>
                      <span className="flex flex-wrap items-center gap-1.5">
                        <Mono className="text-[12.5px] font-semibold">{user.user_name}</Mono>
                        <span className={cn('rounded-md px-1.5 py-px text-[10.5px] font-medium', user.role === 'admin' ? 'bg-accent-soft text-accent' : 'bg-subtle text-muted-foreground')}>
                          {user.role === 'admin' ? '管理者' : 'ふつう'}
                        </span>
                        {isSelf && <span className="text-[11px] text-faint">あなた</span>}
                      </span>
                    </Td>
                    <Td>
                      <span className="flex flex-wrap gap-1.5">
                        <span className={cn('rounded-md px-1.5 py-0.5 text-[11px] font-medium', user.status === 'banned' ? 'bg-danger-soft text-danger' : 'bg-success-soft text-success')}>
                          {user.status === 'banned' ? 'BAN' : '使える'}
                        </span>
                        {user.locked && <span className="rounded-md bg-warning-soft px-1.5 py-0.5 text-[11px] font-medium text-warning">ロック中</span>}
                        {user.must_change_password && <span className="rounded-md bg-subtle px-1.5 py-0.5 text-[11px] font-medium text-muted-foreground">パスワードの変更待ち</span>}
                      </span>
                    </Td>
                    <Td className="text-right text-[12.5px] tnum">
                      {user.projects} / {user.workloads}
                    </Td>
                    <Td className="text-[12px] text-muted-foreground tnum">{user.created_at}</Td>
                    <Td>
                      <Dropdown
                        align="end"
                        menuClassName="w-[220px]"
                        trigger={
                          <button
                            type="button"
                            aria-haspopup="menu"
                            aria-label={`${user.user_name} の操作`}
                            className="grid size-7 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
                          >
                            <MoreHorizontal className="size-4" aria-hidden />
                          </button>
                        }
                      >
                        {(close) => (
                          <>
                            <MenuLabel>{user.user_name} を操作する</MenuLabel>
                            {user.status === 'banned' ? (
                              <MenuItem
                                disabled={isSelf}
                                onClick={() => {
                                  close()
                                  onPatch(user.id, (u) => ({ ...u, status: 'active' }))
                                  onConfirm({
                                    title: `${user.user_name} の BAN を解きますか？`,
                                    body: 'もう一度ログインできるようになります。',
                                    action: () => undefined,
                                  })
                                }}
                              >
                                BAN を解く
                              </MenuItem>
                            ) : (
                              <MenuItem
                                danger
                                disabled={isSelf}
                                onClick={() => {
                                  close()
                                  onConfirm({
                                    title: `${user.user_name} を BAN しますか？`,
                                    body: 'ログインできなくなります。作ったプロジェクトは残ります。',
                                    action: () => onPatch(user.id, (u) => ({ ...u, status: 'banned' })),
                                  })
                                }}
                              >
                                BAN する
                              </MenuItem>
                            )}
                            <MenuItem
                              disabled={!user.locked}
                              onClick={() => {
                                close()
                                onPatch(user.id, (u) => ({ ...u, locked: false }))
                              }}
                            >
                              ロックを解く
                            </MenuItem>
                            <MenuItem
                              onClick={() => {
                                close()
                                onPatch(user.id, (u) => ({ ...u, must_change_password: true }))
                                onSecret({
                                  title: `${user.user_name} の一時パスワード`,
                                  note: 'この値は 1 回だけ表示されます。本人に渡して、最初に入ったときに変更してもらってください。',
                                  value: generatePassword(),
                                })
                              }}
                            >
                              パスワードを一時発行
                            </MenuItem>
                            <MenuDivider />
                            <MenuItem
                              disabled={isSelf}
                              onClick={() => {
                                close()
                                onConfirm({
                                  title: user.role === 'admin' ? `${user.user_name} を管理者から外しますか？` : `${user.user_name} を管理者にしますか？`,
                                  body: user.role === 'admin' ? '管理画面を開けなくなります。' : '管理画面を開けるようになり、ほかの人の上限も変えられます。',
                                  action: () => onPatch(user.id, (u) => ({ ...u, role: u.role === 'admin' ? 'user' : 'admin' })),
                                })
                              }}
                            >
                              {user.role === 'admin' ? '管理者から外す' : '管理者にする'}
                            </MenuItem>
                            <MenuItem
                              onClick={() => {
                                close()
                                onQuota(user)
                              }}
                            >
                              上限を変える
                            </MenuItem>
                          </>
                        )}
                      </Dropdown>
                    </Td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </TableWrap>
      )}

      {limit < filtered.length && (
        <div className="mt-2.5 flex justify-center">
          <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + PAGE)}>
            もっと見る（残り {filtered.length - limit} 人）
          </Button>
        </div>
      )}
    </div>
  )
}

function QuotaDialog({ user, onClose, onSave }: { user: AdminUser; onClose: () => void; onSave: () => void }) {
  const fields = [
    { key: 'projects', label: 'プロジェクトの数', unit: '個' },
    { key: 'workloads', label: 'ワークロードの数', unit: '個' },
    { key: 'volumes', label: 'ボリュームの数', unit: '個' },
    { key: 'volume_total_mb', label: 'ボリュームの合計', unit: 'MB' },
    { key: 'volume_mb', label: 'ボリューム 1 つの大きさ', unit: 'MB' },
    { key: 'cpu_millis', label: 'CPU の合計', unit: 'ミリコア' },
    { key: 'memory_mb', label: 'メモリの合計', unit: 'MB' },
  ] as const
  const [values, setValues] = useState<Record<string, string>>({})

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${user.user_name} さんの上限`}
      description="空欄のものは、全員の既定の値になります。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            やめる
          </Button>
          <Button variant="primary" size="md" onClick={onSave}>
            保存する
          </Button>
        </>
      }
    >
      <div className="grid gap-3 sm:grid-cols-2">
        {fields.map((field) => (
          <Field
            key={field.key}
            label={field.label}
            htmlFor={`quota-${field.key}`}
            hint={`既定: ${(quotaDefaults[field.key] as number).toLocaleString('ja-JP')} ${field.unit}`}
          >
            <input
              id={`quota-${field.key}`}
              type="number"
              inputMode="numeric"
              value={values[field.key] ?? ''}
              placeholder="既定のまま"
              onChange={(e) => setValues((prev) => ({ ...prev, [field.key]: e.target.value }))}
              className={cn(inputClass, 'tnum')}
            />
          </Field>
        ))}
      </div>
    </Dialog>
  )
}

/* ----------------------------- 招待 ----------------------------- */

function InvitesTab({
  invites,
  setInvites,
  onSecret,
  onNotice,
  onConfirm,
}: {
  invites: AdminInvitation[]
  setInvites: React.Dispatch<React.SetStateAction<AdminInvitation[]>>
  onSecret: (secret: { title: string; note: string; value: string }) => void
  onNotice: (notice: { title: string; body: string }) => void
  onConfirm: (confirm: { title: string; body: string; action: () => void }) => void
}) {
  const [hours, setHours] = useState('168')
  const [note, setNote] = useState('')
  const [limit, setLimit] = useState(PAGE)
  const hoursNum = Number(hours)
  const hoursError = !Number.isInteger(hoursNum) || hoursNum < 1 || hoursNum > 720 ? '1〜720 時間の間で入れてください。' : ''

  const statusLabel: Record<AdminInvitation['status'], { label: string; className: string }> = {
    active: { label: '使えます', className: 'bg-success-soft text-success' },
    used: { label: '使われました', className: 'bg-subtle text-muted-foreground' },
    expired: { label: '期限切れ', className: 'bg-warning-soft text-warning' },
    revoked: { label: '取り消しました', className: 'bg-subtle text-muted-foreground' },
  }

  function issue(target?: AdminInvitation) {
    if (hoursError) return
    const code = `LN-${Math.random().toString(36).slice(2, 6).toUpperCase()}-${Math.random().toString(36).slice(2, 6).toUpperCase()}`
    const created: AdminInvitation = target
      ? {
          ...target,
          status: 'active',
          created_at: 'たった今',
          expires_at: `${hoursNum} 時間後`,
          used_by: null,
        }
      : {
          id: `inv-${Date.now().toString(36)}`,
          note: note.trim() || '（メモなし）',
          status: 'active',
          created_at: 'たった今',
          expires_at: `${hoursNum} 時間後`,
          used_by: null,
        }
    setInvites((prev) => (target ? prev.map((i) => (i.id === target.id ? created : i)) : [created, ...prev]))
    setNote('')
    onSecret({
      title: target ? '招待を再発行しました' : '招待コードを作りました',
      note: 'このコードは 1 回だけ表示されます。登録したい人に渡してください。',
      value: code,
    })
  }

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader title="招待コードを作る" description="このコードを知っている人だけが登録できます。" />
        <form
          className="px-4 pb-4 sm:px-5"
          onSubmit={(e) => {
            e.preventDefault()
            issue()
          }}
        >
          <div className="flex flex-wrap items-start gap-3">
            <Field label="使える時間（時間）" htmlFor="inv-hopurs" error={hoursError} className="w-[168px]">
              <input
                id="inv-hours"
                type="number"
                inputMode="numeric"
                min={1}
                max={720}
                value={hours}
                onChange={(e) => setHours(e.target.value)}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
            <Field label="メモ" htmlFor="inv-note" className="min-w-[200px] flex-1">
              <input
                id="inv-note"
                value={note}
                placeholder="例: 新入生向け(2027 春)"
                onChange={(e) => setNote(e.target.value)}
                className={inputClass}
              />
            </Field>
            <div className="pt-[26px]">
              <Button type="submit" variant="primary" size="md" disabled={Boolean(hoursError)}>
                <Plus className="size-4" aria-hidden />
                招待コードを作る
              </Button>
            </div>
          </div>
        </form>
      </Card>

      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th>メモ</Th>
              <Th className="w-[124px]">状態</Th>
              <Th className="w-[120px]">作った日</Th>
              <Th className="w-[140px]">期限</Th>
              <Th className="w-[110px]">使った人</Th>
              <Th className="w-[176px]">
                <span className="sr-only">操作</span>
              </Th>
            </tr>
          </thead>
          <tbody>
            {invites.slice(0, limit).map((invite) => (
              <tr key={invite.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[12.5px]">{invite.note}</Td>
                <Td>
                  <span className={cn('rounded-md px-1.5 py-0.5 text-[11px] font-medium', statusLabel[invite.status].className)}>
                    {statusLabel[invite.status].label}
                  </span>
                </Td>
                <Td className="text-[12px] text-muted-foreground tnum">{invite.created_at}</Td>
                <Td className="text-[12px] text-muted-foreground tnum">{invite.expires_at}</Td>
                <Td className="font-mono text-[12px] text-muted-foreground">{invite.used_by ?? '—'}</Td>
                <Td>
                  <div className="flex items-center justify-end gap-1">
                    {invite.status === 'active' && (
                      <Button
                        variant="ghost"
                        size="xs"
                        className="text-muted-foreground hover:text-danger"
                        onClick={() =>
                          onConfirm({
                            title: 'この招待を取り消しますか？',
                            body: 'この招待コードでは、もう登録できなくなります。',
                            action: () => {
                              setInvites((prev) => prev.map((i) => (i.id === invite.id ? { ...i, status: 'revoked' } : i)))
                              onNotice({ title: '取り消しました', body: 'この招待コードは使えなくなりました。' })
                            },
                          })
                        }
                      >
                        取り消す
                      </Button>
                    )}
                    {(invite.status === 'expired' || invite.status === 'revoked') && (
                      <Button variant="ghost" size="xs" onClick={() => issue(invite)}>
                        再発行
                      </Button>
                    )}
                  </div>
                </Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      {limit < invites.length && (
        <div className="flex justify-center">
          <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + PAGE)}>
            もっと見る
          </Button>
        </div>
      )}
    </div>
  )
}

/* ----------------------------- ログイン履歴 ----------------------------- */

function LoginsTab() {
  const [result, setResult] = useState<'all' | 'success' | 'failure'>('all')
  const [query, setQuery] = useState('')
  const [limit, setLimit] = useState(PAGE)
  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return adminLoginEvents.filter((event) => {
      if (result !== 'all' && event.result !== result) return false
      if (q && !event.user_name.toLowerCase().includes(q)) return false
      return true
    })
  }, [result, query])

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="名前で絞る"
          aria-label="名前で絞る"
          className={cn(inputClass, 'sm:max-w-[220px]')}
        />
        <Select
          aria-label="結果で絞る"
          value={result}
          onChange={(e) => setResult(e.target.value as 'all' | 'success' | 'failure')}
          className="w-[160px]"
        >
          <option value="all">すべての結果</option>
          <option value="success">成功</option>
          <option value="failure">失敗</option>
        </Select>
        <span className="text-[11.5px] text-muted-foreground tnum">{filtered.length} 件</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[120px]">いつ</Th>
              <Th className="w-[130px]">ユーザー名</Th>
              <Th className="w-[84px]">種類</Th>
              <Th>結果と理由</Th>
              <Th className="w-[120px]">IP</Th>
            </tr>
          </thead>
          <tbody>
            {filtered.slice(0, limit).map((event) => (
              <tr key={event.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[12px] text-muted-foreground tnum">{event.occurred_at}</Td>
                <Td>
                  <Mono className="text-[12px] font-medium">{event.user_name}</Mono>
                </Td>
                <Td className="text-[12.5px]">{event.kind === 'signup' ? '登録' : 'ログイン'}</Td>
                <Td>
                  {event.result === 'success' ? (
                    <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-success">
                      <Check className="size-3.5" aria-hidden />
                      成功
                    </span>
                  ) : (
                    <span className="text-[12.5px] font-medium text-danger">
                      失敗
                      {event.reason && <span className="ml-1 font-normal text-muted-foreground">（{event.reason}）</span>}
                    </span>
                  )}
                </Td>
                <Td className="font-mono text-[11.5px] text-muted-foreground">{event.ip}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      {filtered.length === 0 && <p className="mt-3 text-center text-[12.5px] text-muted-foreground">まだありません。</p>}
      {limit < filtered.length && (
        <div className="mt-2.5 flex justify-center">
          <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + PAGE)}>
            もっと見る
          </Button>
        </div>
      )}
    </div>
  )
}

/* ----------------------------- ワークロード ----------------------------- */

function WorkloadsTab() {
  const [query, setQuery] = useState('')
  const [limit, setLimit] = useState(PAGE)
  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return q ? adminWorkloads.filter((w) => w.name.toLowerCase().includes(q) || w.user_name.toLowerCase().includes(q)) : adminWorkloads
  }, [query])

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="名前で探す"
          aria-label="ワークロードを名前で探す"
          className={cn(inputClass, 'sm:max-w-xs')}
        />
        <span className="text-[11.5px] text-muted-foreground tnum">{filtered.length} 件</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[120px]">ユーザー</Th>
              <Th>プロジェクト</Th>
              <Th>ワークロード</Th>
              <Th className="w-[140px]">CPU / メモリ</Th>
              <Th className="w-[64px] text-right">台数</Th>
              <Th className="w-[110px]">作った日</Th>
            </tr>
          </thead>
          <tbody>
            {filtered.slice(0, limit).map((w) => (
              <tr key={w.id} className="border-t border-line hover:bg-inset/70">
                <Td>
                  <Mono className="text-[12px]">{w.user_name}</Mono>
                </Td>
                <Td className="text-[12.5px]">{w.project_name}</Td>
                <Td>
                  <Mono className="text-[12px] font-medium">{w.name}</Mono>
                </Td>
                <Td className="text-[12px] text-muted-foreground tnum">
                  {formatCpu(w.cpu)} コア / {w.memory_mb} MB
                </Td>
                <Td className="text-right text-[12.5px] tnum">{w.count}</Td>
                <Td className="text-[12px] text-muted-foreground tnum">{w.created_at}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      {filtered.length === 0 && <p className="mt-3 text-center text-[12.5px] text-muted-foreground">まだありません。</p>}
      {limit < filtered.length && (
        <div className="mt-2.5 flex justify-center">
          <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + PAGE)}>
            もっと見る
          </Button>
        </div>
      )}
    </div>
  )
}

/* ----------------------------- 上限 ----------------------------- */

function LimitsTab({ onSaved }: { onSaved: () => void }) {
  const fields = [
    { key: 'projects', label: 'プロジェクトの数', unit: '個' },
    { key: 'workloads', label: 'ワークロードの数', unit: '個' },
    { key: 'volumes', label: 'ボリュームの数', unit: '個' },
    { key: 'volume_total_mb', label: 'ボリュームの合計', unit: 'MB' },
    { key: 'volume_mb', label: 'ボリューム 1 つの大きさ', unit: 'MB' },
    { key: 'cpu_millis', label: 'CPU の合計', unit: 'ミリコア' },
    { key: 'memory_mb', label: 'メモリの合計', unit: 'MB' },
  ] as const
  const [values, setValues] = useState<Record<string, string>>(() =>
    Object.fromEntries(fields.map((f) => [f.key, String(quotaDefaults[f.key])])),
  )

  return (
    <Card>
      <CardHeader title="全員の既定の上限" description="あとから入る人の上限です。すでにいる人は、ユーザーの画面から変えられます。" />
      <form
        className="px-4 pb-4 sm:px-5"
        onSubmit={(e) => {
          e.preventDefault()
          onSaved()
        }}
      >
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {fields.map((field) => (
            <Field key={field.key} label={`${field.label}（${field.unit}）`} htmlFor={`limit-${field.key}`}>
              <input
                id={`limit-${field.key}`}
                type="number"
                inputMode="numeric"
                value={values[field.key] ?? ''}
                onChange={(e) => setValues((prev) => ({ ...prev, [field.key]: e.target.value }))}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
          ))}
        </div>
        <div className="mt-4">
          <Button type="submit" variant="primary" size="md">
            既定の上限を保存する
          </Button>
        </div>
      </form>
    </Card>
  )
}

/* ----------------------------- セキュリティ ----------------------------- */

function SecurityTab({
  blocks,
  setBlocks,
  suspicious,
  setSuspicious,
  onNotice,
  onSecret,
}: {
  blocks: AdminBlock[]
  setBlocks: React.Dispatch<React.SetStateAction<AdminBlock[]>>
  suspicious: typeof suspiciousIps
  setSuspicious: React.Dispatch<React.SetStateAction<typeof suspiciousIps>>
  onNotice: (notice: { title: string; body: string }) => void
  onSecret: (secret: { title: string; note: string; value: string }) => void
}) {
  const [network, setNetwork] = useState('')
  const [reason, setReason] = useState('')
  const [hours, setHours] = useState('24')
  const [touched, setTouched] = useState(false)

  const ipPattern = /^(\d{1,3}\.){3}\d{1,3}(\/\d{1,2})?$/
  const networkError =
    network.trim() === ''
      ? 'IP か範囲を入れてください。'
      : !ipPattern.test(network.trim())
        ? '例: 198.51.100.44 または 198.51.100.0/24'
        : ''
  const reasonError = reason.trim() === '' ? '理由を入れてください。' : ''

  function block(target: string, why: string) {
    setBlocks((prev) => [
      { id: `blk-${Date.now().toString(36)}`, network: target, reason: why, created_at: 'たった今', expires_at: hours === '' ? null : `${hours} 時間後` },
      ...prev,
    ])
    setSuspicious((prev) => prev.map((s) => (s.ip === target ? { ...s, blocked: true } : s)))
    onNotice({ title: 'ブロックしました', body: `${target} からのログインや登録を、しばらく受け付けません。` })
  }

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader title="IP をブロックする" description="IP アドレスか、範囲（/24 など）でブロックできます。" />
        <form
          className="px-4 pb-4 sm:px-5"
          onSubmit={(e) => {
            e.preventDefault()
            setTouched(true)
            if (networkError || reasonError) return
            block(network.trim(), reason.trim())
            setNetwork('')
            setReason('')
            setTouched(false)
          }}
        >
          <div className="flex flex-wrap items-start gap-3">
            <Field label="IP か範囲" htmlFor="blk-network" error={touched ? networkError : ''} className="w-[200px]">
              <input
                id="blk-network"
                value={network}
                spellCheck={false}
                placeholder="198.51.100.44"
                onChange={(e) => setNetwork(e.target.value)}
                className={cn(inputClass, 'font-mono text-[12.5px]')}
              />
            </Field>
            <Field label="理由" htmlFor="blk-reason" error={touched ? reasonError : ''} className="min-w-[200px] flex-1">
              <input id="blk-reason" value={reason} onChange={(e) => setReason(e.target.value)} className={inputClass} />
            </Field>
            <Field label="時間（時間）" htmlFor="blk-hours" hint="空なら期限なし" className="w-[120px]">
              <input id="blk-hours" type="number" value={hours} onChange={(e) => setHours(e.target.value)} className={cn(inputClass, 'tnum')} />
            </Field>
            <div className="pt-[26px]">
              <Button type="submit" variant="primary" size="md">
                ブロックする
              </Button>
            </div>
          </div>
        </form>
      </Card>

      <div>
        <h2 className="mb-2 text-[14px] font-semibold tracking-tight">ブロック中</h2>
        {blocks.length === 0 ? (
          <p className="rounded-card border border-dashed border-line bg-inset px-4 py-6 text-center text-[12.5px] text-muted-foreground">まだありません。</p>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <Th className="w-[170px]">IP</Th>
                  <Th>理由</Th>
                  <Th className="w-[110px]">いつから</Th>
                  <Th className="w-[120px]">いつまで</Th>
                  <Th className="w-[70px]">
                    <span className="sr-only">操作</span>
                  </Th>
                </tr>
              </thead>
              <tbody>
                {blocks.map((blockItem) => (
                  <tr key={blockItem.id} className="border-t border-line">
                    <Td>
                      <Mono className="text-[12px] font-medium">{blockItem.network}</Mono>
                    </Td>
                    <Td className="text-[12.5px]">{blockItem.reason}</Td>
                    <Td className="text-[12px] text-muted-foreground tnum">{blockItem.created_at}</Td>
                    <Td className="text-[12px] text-muted-foreground tnum">{blockItem.expires_at ?? '期限なし'}</Td>
                    <Td>
                      <Button
                        variant="ghost"
                        size="xs"
                        onClick={() => {
                          setBlocks((prev) => prev.filter((b) => b.id !== blockItem.id))
                          setSuspicious((prev) => prev.map((s) => (s.ip === blockItem.network ? { ...s, blocked: false } : s)))
                          onNotice({ title: 'ブロックを解きました', body: `${blockItem.network} から、またログインできるようになります。` })
                        }}
                      >
                        解く
                      </Button>
                    </Td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </div>

      <div>
        <h2 className="mb-2 text-[14px] font-semibold tracking-tight">怪しい IP</h2>
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th className="w-[170px]">IP</Th>
                <Th className="w-[80px] text-right">失敗</Th>
                <Th className="w-[80px] text-right">成功</Th>
                <Th className="w-[110px] text-right">試した名前</Th>
                <Th className="w-[130px]">最後</Th>
                <Th className="w-[96px]">
                  <span className="sr-only">操作</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {suspicious.map((item) => (
                <tr key={item.ip} className="border-t border-line">
                  <Td>
                    <Mono className="text-[12px] font-medium">{item.ip}</Mono>
                  </Td>
                  <Td className="text-right text-[12.5px] text-danger tnum">{item.failures}</Td>
                  <Td className="text-right text-[12.5px] tnum">{item.successes}</Td>
                  <Td className="text-right text-[12.5px] tnum">{item.user_names}</Td>
                  <Td className="text-[12px] text-muted-foreground tnum">{item.last_seen}</Td>
                  <Td>
                    {item.blocked ? (
                      <span className="text-[11.5px] text-muted-foreground">ブロック中</span>
                    ) : (
                      <Button variant="outline" size="xs" onClick={() => block(item.ip, '短い時間に何度もログインに失敗しました')}>
                        ブロックする
                      </Button>
                    )}
                  </Td>
                </tr>
              ))}
            </tbody>
          </table>
        </TableWrap>
      </div>

      <Callout tone="info">
        ブロックは、ログインと登録の入り口にだけ効きます。すでに公開しているサイトは、そのまま開けます。
      </Callout>
      <span className="sr-only">
        パスワードの一時発行は <TermLink term="一時パスワード" />
      </span>
    </div>
  )
}

/* ----------------------------- 監査ログ ----------------------------- */

function AuditTab() {
  const [action, setAction] = useState('all')
  const [limit, setLimit] = useState(PAGE)
  const actions = useMemo(() => Array.from(new Set(adminAudit.map((a) => a.action))), [])
  const filtered = useMemo(() => (action === 'all' ? adminAudit : adminAudit.filter((a) => a.action === action)), [action])

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <Select aria-label="操作で絞る" value={action} onChange={(e) => setAction(e.target.value)} className="w-[220px]">
          <option value="all">すべての操作</option>
          {actions.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </Select>
        <span className="text-[11.5px] text-muted-foreground tnum">{filtered.length} 件</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[120px]">いつ</Th>
              <Th className="w-[92px]">操作した人</Th>
              <Th>操作</Th>
              <Th className="w-[140px]">相手</Th>
              <Th className="w-[110px]">IP</Th>
            </tr>
          </thead>
          <tbody>
            {filtered.slice(0, limit).map((log: AdminAuditLog) => (
              <tr key={log.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[12px] text-muted-foreground tnum">{log.time}</Td>
                <Td>
                  <Mono className="text-[12px]">{log.actor_name}</Mono>
                </Td>
                <Td>
                  <span className="block text-[12.5px] font-medium">{log.action}</span>
                  {log.detail && <span className="mt-0.5 block text-[11.5px] text-muted-foreground">{log.detail}</span>}
                </Td>
                <Td className="text-[12.5px]">
                  <Mono>{log.target}</Mono>
                </Td>
                <Td className="font-mono text-[11.5px] text-muted-foreground">{log.ip}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      {filtered.length === 0 && <p className="mt-3 text-center text-[12.5px] text-muted-foreground">まだありません。</p>}
      {limit < filtered.length && (
        <div className="mt-2.5 flex justify-center">
          <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + PAGE)}>
            もっと見る
          </Button>
        </div>
      )}
    </div>
  )
}
