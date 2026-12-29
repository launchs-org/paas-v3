import { Check, MoreHorizontal, Plus, TriangleAlert } from 'lucide-react'
import { useState } from 'react'
import useSWR, { useSWRConfig } from 'swr'
import useSWRInfinite from 'swr/infinite'
import { ADMIN_TABS, adminApi, type AdminAuditLog, type AdminInvitation, type AdminLoginEvent, type AdminUser, type AdminWorkload, type Page, type QuotaDefaults, type QuotaValues } from '@/api/admin'
import { errorText } from '@/api/client'
import { useUser } from '@/api/session'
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
import { dateTime } from '@/lib/format'
import { cn, formatCpu } from '@/lib/utils'

const QUOTA_FIELDS = [
  { key: 'projects', label: 'プロジェクトの数', unit: '個' },
  { key: 'workloads', label: 'ワークロードの数', unit: '個' },
  { key: 'volumes', label: 'ボリュームの数', unit: '個' },
  { key: 'volume_total_mb', label: 'ボリュームの合計', unit: 'MB' },
  { key: 'volume_mb', label: 'ボリューム 1 つの大きさ', unit: 'MB' },
  { key: 'cpu_millis', label: 'CPU の合計', unit: 'ミリコア' },
  { key: 'memory_mb', label: 'メモリの合計', unit: 'MB' },
] as const

type Ask = (confirm: { title: string; body: string; action: () => Promise<unknown> }) => void
type Run = (action: () => Promise<unknown>) => Promise<boolean>
type ShowSecret = (secret: { title: string; note: string; value: string }) => void

/** 管理者の一覧を、続きを読みながら取る */
function usePages<T>(key: string, fetch: (cursor?: string) => Promise<Page<T>>) {
  const { data, error, size, setSize, mutate, isLoading } = useSWRInfinite<Page<T>>(
    (index, previous: Page<T> | null) => (index > 0 && !previous?.next_cursor ? null : ['admin', key, previous?.next_cursor ?? '']),
    (parts: string[]) => fetch(parts[2] || undefined),
  )
  return {
    items: data?.flatMap((page) => page.items) ?? [],
    hasMore: Boolean(data?.[data.length - 1]?.next_cursor),
    loading: isLoading,
    error,
    more: () => void setSize(size + 1),
    reload: () => mutate(),
  }
}

/** 一覧の下の「もっと見る」と、読み込みの様子 */
function ListFooter({ list }: { list: { items: unknown[]; hasMore: boolean; loading: boolean; error: unknown; more: () => void } }) {
  return (
    <>
      {list.items.length === 0 && (
        <p className="mt-3 text-center text-[0.84375rem] text-muted-foreground">
          {list.error ? errorText(list.error) : list.loading ? '読み込んでいます...' : 'まだありません。'}
        </p>
      )}
      {list.hasMore && (
        <div className="mt-2.5 flex justify-center">
          <Button variant="outline" size="sm" onClick={list.more}>
            もっと見る
          </Button>
        </div>
      )}
    </>
  )
}

export default function AdminPage() {
  const [tab, setTab] = useState<string>('overview')
  const user = useUser().data
  const { mutate } = useSWRConfig()
  const [secret, setSecret] = useState<{ title: string; note: string; value: string } | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
  const [confirm, setConfirm] = useState<{ title: string; body: string; action: () => Promise<unknown> } | null>(null)
  const [quotaUser, setQuotaUser] = useState<AdminUser | null>(null)

  if (!user) return null
  if (user.role !== 'admin') {
    return (
      <div className="mx-auto max-w-[45rem] px-4 py-10 lg:px-6">
        <EmptyState
          icon={<TriangleAlert className="size-5" aria-hidden />}
          title="この画面は管理者だけが開けます。"
          description="管理者に頼んで、役割を変えてもらってください。"
        />
      </div>
    )
  }

  // 操作のあとは、管理の画面の一覧を全部読み直す。
  const run: Run = async (action) => {
    try {
      await action()
      return true
    } catch (caught) {
      setNotice({ title: '失敗しました', body: errorText(caught) })
      return false
    } finally {
      await mutate(() => true)
    }
  }

  return (
    <div className="mx-auto w-full max-w-[100rem] px-4 py-6 lg:px-6">
      <PageHeader
        title="管理"
        description="利用者・招待・ログイン履歴・上限・安全のためにブロックした IP を見ます。この画面は管理者だけが開けます。"
        terms={<TermLink term="BAN" />}
      />

      <div className="no-scrollbar -mx-4 mb-4 flex gap-1 overflow-x-auto border-b border-line px-4 lg:mx-0 lg:px-0">
        {ADMIN_TABS.map((item) => (
          <button
            key={item.key}
            type="button"
            onClick={() => setTab(item.key)}
            aria-current={tab === item.key ? 'page' : undefined}
            className={cn(
              'relative h-9 shrink-0 px-2.5 text-[0.875rem] font-medium whitespace-nowrap transition-colors',
              tab === item.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
            )}
          >
            {item.label}
            {tab === item.key && <span className="absolute inset-x-2 bottom-0 h-[2px] rounded-full bg-foreground" aria-hidden />}
          </button>
        ))}
      </div>

      {tab === 'overview' && <OverviewTab />}
      {tab === 'users' && <UsersTab selfId={user.id} run={run} onSecret={setSecret} onQuota={setQuotaUser} onConfirm={setConfirm} />}
      {tab === 'invitations' && <InvitesTab run={run} onSecret={setSecret} onConfirm={setConfirm} />}
      {tab === 'logins' && <LoginsTab />}
      {tab === 'workloads' && <WorkloadsTab />}
      {tab === 'limits' && <LimitsTab run={run} onSaved={() => setNotice({ title: '既定の上限を保存しました', body: '自分の上限を持たない人には、この値が効きます。' })} />}
      {tab === 'security' && <SecurityTab run={run} />}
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
        onConfirm={() => confirm && void run(confirm.action)}
      >
        {confirm?.body}
      </ConfirmDialog>

      {quotaUser && <QuotaDialog key={quotaUser.id} user={quotaUser} run={run} onClose={() => setQuotaUser(null)} />}
    </div>
  )
}

/* ----------------------------- 概要 ----------------------------- */

function registryNote(used: number, capacity: number): string {
  if (capacity <= 0) return ''
  const percent = Math.round((used / capacity) * 100)
  const note = `ディスク ${Math.round(capacity / 1073741824)} GB の ${percent}%`
  return percent >= 80 ? `${note}。残りが少なくなっています。ディスクを広げるか、不要なものを削除してください` : note
}

function OverviewTab() {
  const { data: adminOverview, error } = useSWR(['admin', 'overview'], () => adminApi.overview())
  if (!adminOverview) return <p className="text-center text-[0.84375rem] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
  const rows = [
    { label: 'ユーザー', value: `${adminOverview.users} 人`, note: `使える ${adminOverview.active_users} ・ BAN ${adminOverview.banned_users} ・ 管理者 ${adminOverview.admins}` },
    { label: 'プロジェクト', value: `${adminOverview.projects} 件`, note: '' },
    { label: 'ワークロード', value: `${adminOverview.workloads} 件`, note: '' },
    { label: 'ボリューム', value: `${adminOverview.volumes} 個`, note: `合計 ${adminOverview.volume_total_mb.toLocaleString('ja-JP')} MB` },
    {
      label: 'レジストリ',
      value: `${Math.round(adminOverview.registry_used_bytes / 1048576).toLocaleString('ja-JP')} MB`,
      note: registryNote(adminOverview.registry_used_bytes, adminOverview.registry_capacity_bytes),
    },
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
            <Th className="w-[11.25rem] text-right">数</Th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.label} className="border-t border-line">
              <Td>
                <span className="text-[0.875rem] font-medium">{row.label}</span>
                {row.note && <span className="mt-0.5 block text-[0.78125rem] text-muted-foreground">{row.note}</span>}
              </Td>
              <Td className="text-right text-[0.9375rem] font-semibold tnum">{row.value}</Td>
            </tr>
          ))}
        </tbody>
      </table>
    </TableWrap>
  )
}

/* ----------------------------- ユーザー ----------------------------- */

function UsersTab({
  selfId,
  run,
  onSecret,
  onQuota,
  onConfirm,
}: {
  selfId: string
  run: Run
  onSecret: ShowSecret
  onQuota: (user: AdminUser) => void
  onConfirm: Ask
}) {
  const [query, setQuery] = useState('')
  const list = usePages<AdminUser>('users:' + query.trim(), (cursor) => adminApi.users(query.trim(), cursor))
  const visible = list.items

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="名前で探す"
          aria-label="ユーザーを名前で探す"
          className={cn(inputClass, 'sm:max-w-xs')}
        />
        <span className="text-[0.78125rem] text-muted-foreground tnum">{visible.length} 人を表示</span>
      </div>

      {visible.length === 0 ? null : (
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th>ユーザー名</Th>
                <Th className="w-[11.875rem]">状態</Th>
                <Th className="w-[7.5rem] text-right">プロジェクト / ワークロード</Th>
                <Th className="w-[7.5rem]">登録した日</Th>
                <Th className="w-[3.25rem]">
                  <span className="sr-only">操作</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {visible.map((user) => {
                const isSelf = user.id === selfId
                return (
                  <tr key={user.id} className="border-t border-line hover:bg-inset/70">
                    <Td>
                      <span className="flex flex-wrap items-center gap-1.5">
                        <Mono className="text-[0.84375rem] font-semibold">{user.user_name}</Mono>
                        <span className={cn('rounded-md px-1.5 py-px text-[0.71875rem] font-medium', user.role === 'admin' ? 'bg-accent-soft text-accent' : 'bg-subtle text-muted-foreground')}>
                          {user.role === 'admin' ? '管理者' : 'ふつう'}
                        </span>
                        {isSelf && <span className="text-[0.75rem] text-faint">あなた</span>}
                      </span>
                    </Td>
                    <Td>
                      <span className="flex flex-wrap gap-1.5">
                        <span className={cn('rounded-md px-1.5 py-0.5 text-[0.75rem] font-medium', user.status === 'banned' ? 'bg-danger-soft text-danger' : 'bg-success-soft text-success')}>
                          {user.status === 'banned' ? 'BAN' : '使える'}
                        </span>
                        {user.locked && <span className="rounded-md bg-warning-soft px-1.5 py-0.5 text-[0.75rem] font-medium text-warning">ロック中</span>}
                        {user.must_change_password && <span className="rounded-md bg-subtle px-1.5 py-0.5 text-[0.75rem] font-medium text-muted-foreground">パスワードの変更待ち</span>}
                      </span>
                    </Td>
                    <Td className="text-right text-[0.84375rem] tnum">
                      {user.projects} / {user.workloads}
                    </Td>
                    <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(user.created_at)}</Td>
                    <Td>
                      <Dropdown
                        align="end"
                        menuClassName="w-[13.75rem]"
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
                                  onConfirm({
                                    title: `${user.user_name} の BAN を解きますか?`,
                                    body: 'もう一度ログインできるようになります。',
                                    action: () => adminApi.unban(user.id),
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
                                    title: `${user.user_name} を BAN しますか?`,
                                    body: 'ログインできなくなります。作ったプロジェクトは残ります。',
                                    action: () => adminApi.ban(user.id),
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
                                void run(() => adminApi.unlock(user.id))
                              }}
                            >
                              ロックを解く
                            </MenuItem>
                            <MenuItem
                              onClick={() => {
                                close()
                                onConfirm({
                                  title: `${user.user_name} に一時パスワードを出しますか?`,
                                  body: '今のパスワードでは入れなくなります。',
                                  action: async () => {
                                    const issued = await adminApi.resetPassword(user.id)
                                    onSecret({
                                      title: `${user.user_name} の一時パスワード`,
                                      note: 'この値は 1 回だけ表示されます。本人に渡して、最初に入ったときに変更してもらってください。',
                                      value: issued.password,
                                    })
                                  },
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
                                  action: () => adminApi.setRole(user.id, user.role === 'admin' ? 'user' : 'admin'),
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

      <ListFooter list={list} />
    </div>
  )
}

function QuotaDialog({ user, run, onClose }: { user: AdminUser; run: Run; onClose: () => void }) {
  const { data, error } = useSWR(['admin', 'quota', user.id], () => adminApi.quota(user.id))
  // 直していない間は、今の上書きの値を出す。
  const [edited, setEdited] = useState<Record<string, string> | null>(null)
  const current = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, data?.overrides[field.key]?.toString() ?? '']))
  const values: Record<string, string> = edited ?? current
  const defaults = useSWR(['admin', 'quota-defaults'], () => adminApi.quotaDefaults()).data

  async function save() {
    const body = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, values[field.key] === '' ? null : Number(values[field.key])])) as unknown as QuotaValues
    if (await run(() => adminApi.setQuota(user.id, body))) onClose()
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${user.user_name} さんの上限`}
      description={error ? errorText(error) : '空欄のものは、全員の既定の値になります。'}
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button variant="primary" size="md" disabled={!data} onClick={() => void save()}>
            保存する
          </Button>
        </>
      }
    >
      <div className="grid gap-3 sm:grid-cols-2">
        {QUOTA_FIELDS.map((field) => (
          <Field
            key={field.key}
            label={field.label}
            htmlFor={`quota-${field.key}`}
            hint={defaults ? `既定: ${defaults[field.key].toLocaleString('ja-JP')} ${field.unit}` : ''}
          >
            <input
              id={`quota-${field.key}`}
              type="number"
              inputMode="numeric"
              value={values[field.key] ?? ''}
              placeholder="既定のまま"
              onChange={(event) => setEdited({ ...values, [field.key]: event.target.value })}
              className={cn(inputClass, 'tnum')}
            />
          </Field>
        ))}
      </div>
    </Dialog>
  )
}

/* ----------------------------- 招待 ----------------------------- */

function InvitesTab({ run, onSecret, onConfirm }: { run: Run; onSecret: ShowSecret; onConfirm: Ask }) {
  const [hours, setHours] = useState('168')
  const [note, setNote] = useState('')
  const list = usePages<AdminInvitation>('invitations', (cursor) => adminApi.invitations(cursor))
  const invites = list.items
  const hoursNum = Number(hours)
  const hoursError = !Number.isInteger(hoursNum) || hoursNum < 1 || hoursNum > 720 ? '1〜720 時間の間で入れてください。' : ''

  const statusLabel: Record<AdminInvitation['status'], { label: string; className: string }> = {
    active: { label: '使えます', className: 'bg-success-soft text-success' },
    used: { label: '使われました', className: 'bg-subtle text-muted-foreground' },
    expired: { label: '期限切れ', className: 'bg-warning-soft text-warning' },
    revoked: { label: '取り消し済み', className: 'bg-subtle text-muted-foreground' },
  }

  function issue(memo: string) {
    if (hoursError) return
    void run(async () => {
      const created = await adminApi.createInvitation(hoursNum, memo)
      setNote('')
      onSecret({ title: '招待コードを作りました', note: 'このコードは 1 回だけ表示されます。登録したい人に渡してください。', value: created.code })
    })
  }

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader title="招待コードを作る" description="このコードを知っている人だけが登録できます。" />
        <form
          className="px-4 pb-4 sm:px-5"
          onSubmit={(event) => {
            event.preventDefault()
            issue(note.trim())
          }}
        >
          <div className="flex flex-wrap items-start gap-3">
            <Field label="使える時間（時間）" htmlFor="inv-hours" error={hoursError} className="w-[10.5rem]">
              <input
                id="inv-hours"
                type="number"
                inputMode="numeric"
                min={1}
                max={720}
                value={hours}
                onChange={(event) => setHours(event.target.value)}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
            <Field label="メモ" htmlFor="inv-note" className="min-w-[12.5rem] flex-1">
              <input
                id="inv-note"
                value={note}
                placeholder="例: 新入生向け(2027 春)"
                onChange={(event) => setNote(event.target.value)}
                className={inputClass}
              />
            </Field>
            <div className="pt-[1.625rem]">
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
              <Th className="w-[7.75rem]">状態</Th>
              <Th className="w-[7.5rem]">作った日</Th>
              <Th className="w-[8.75rem]">期限</Th>
              <Th className="w-[6.875rem]">使った人</Th>
              <Th className="w-[11rem]">
                <span className="sr-only">操作</span>
              </Th>
            </tr>
          </thead>
          <tbody>
            {invites.map((invite) => (
              <tr key={invite.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[0.84375rem]">{invite.note || '(メモなし)'}</Td>
                <Td>
                  <span className={cn('rounded-md px-1.5 py-0.5 text-[0.75rem] font-medium', statusLabel[invite.status].className)}>
                    {statusLabel[invite.status].label}
                  </span>
                </Td>
                <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(invite.created_at)}</Td>
                <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(invite.expires_at)}</Td>
                <Td className="font-mono text-[0.8125rem] text-muted-foreground">{invite.used_by ?? '—'}</Td>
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
                            action: () => adminApi.revokeInvitation(invite.id),
                          })
                        }
                      >
                        取り消す
                      </Button>
                    )}
                    {(invite.status === 'expired' || invite.status === 'revoked') && (
                      <Button variant="ghost" size="xs" onClick={() => issue(invite.note)}>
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
      <ListFooter list={list} />
    </div>
  )
}

/* ----------------------------- ログイン履歴 ----------------------------- */

function LoginsTab() {
  const [result, setResult] = useState<'all' | 'success' | 'failure'>('all')
  const [query, setQuery] = useState('')
  const list = usePages<AdminLoginEvent>(`logins:${result}:${query.trim()}`, (cursor) => adminApi.loginEvents(result === 'all' ? '' : result, query.trim(), cursor))

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="名前で絞る"
          aria-label="名前で絞る"
          className={cn(inputClass, 'sm:max-w-[13.75rem]')}
        />
        <Select
          aria-label="結果で絞る"
          value={result}
          onChange={(event) => setResult(event.target.value as 'all' | 'success' | 'failure')}
          className="w-[10rem]"
        >
          <option value="all">すべての結果</option>
          <option value="success">成功</option>
          <option value="failure">失敗</option>
        </Select>
        <span className="text-[0.78125rem] text-muted-foreground tnum">{list.items.length} 件を表示</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[7.5rem]">いつ</Th>
              <Th className="w-[8.125rem]">ユーザー名</Th>
              <Th className="w-[5.25rem]">種類</Th>
              <Th>結果と理由</Th>
              <Th className="w-[7.5rem]">IP</Th>
            </tr>
          </thead>
          <tbody>
            {list.items.map((event) => (
              <tr key={event.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(event.occurred_at)}</Td>
                <Td>
                  <Mono className="text-[0.8125rem] font-medium">{event.user_name}</Mono>
                </Td>
                <Td className="text-[0.84375rem]">{event.kind === 'signup' ? '登録' : 'ログイン'}</Td>
                <Td>
                  {event.result === 'success' ? (
                    <span className="inline-flex items-center gap-1.5 text-[0.84375rem] font-medium text-success">
                      <Check className="size-3.5" aria-hidden />
                      成功
                    </span>
                  ) : (
                    <span className="text-[0.84375rem] font-medium text-danger">
                      失敗
                      {event.reason && <span className="ml-1 font-normal text-muted-foreground">（{event.reason}）</span>}
                    </span>
                  )}
                </Td>
                <Td className="font-mono text-[0.78125rem] text-muted-foreground">{event.ip}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      <ListFooter list={list} />
    </div>
  )
}

/* ----------------------------- ワークロード ----------------------------- */

function WorkloadsTab() {
  const [query, setQuery] = useState('')
  const list = usePages<AdminWorkload>('workloads:' + query.trim(), (cursor) => adminApi.workloads(query.trim(), cursor))

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="名前で探す"
          aria-label="ワークロードを名前で探す"
          className={cn(inputClass, 'sm:max-w-xs')}
        />
        <span className="text-[0.78125rem] text-muted-foreground tnum">{list.items.length} 件を表示</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[7.5rem]">ユーザー</Th>
              <Th>プロジェクト</Th>
              <Th>ワークロード</Th>
              <Th className="w-[8.75rem]">CPU / メモリ</Th>
              <Th className="w-[4rem] text-right">台数</Th>
              <Th className="w-[6.875rem]">作った日</Th>
            </tr>
          </thead>
          <tbody>
            {list.items.map((workload) => (
              <tr key={workload.id} className="border-t border-line hover:bg-inset/70">
                <Td>
                  <Mono className="text-[0.8125rem]">{workload.user_name}</Mono>
                </Td>
                <Td className="text-[0.84375rem]">{workload.project_name}</Td>
                <Td>
                  <Mono className="text-[0.8125rem] font-medium">{workload.name}</Mono>
                </Td>
                <Td className="text-[0.8125rem] text-muted-foreground tnum">
                  {formatCpu(workload.cpu)} コア / {workload.memory_mb} MB
                </Td>
                <Td className="text-right text-[0.84375rem] tnum">{workload.count}</Td>
                <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(workload.created_at)}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      <ListFooter list={list} />
    </div>
  )
}

/* ----------------------------- 上限 ----------------------------- */

function LimitsTab({ run, onSaved }: { run: Run; onSaved: () => void }) {
  const { data, error } = useSWR(['admin', 'quota-defaults'], () => adminApi.quotaDefaults())
  const [edited, setEdited] = useState<Record<string, string> | null>(null)
  const current = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, data?.[field.key]?.toString() ?? '']))
  const values: Record<string, string> = edited ?? current

  async function save() {
    if (!data || QUOTA_FIELDS.some((field) => values[field.key] === '')) return
    const body = Object.fromEntries(QUOTA_FIELDS.map((field) => [field.key, Number(values[field.key])])) as unknown as QuotaDefaults
    if (await run(() => adminApi.setQuotaDefaults(body))) {
      setEdited(null)
      onSaved()
    }
  }

  return (
    <Card>
      <CardHeader title="全員の既定の上限" description={error ? errorText(error) : '自分の上限を持たない人に効きます。一人ずつの値は、ユーザーの画面で変えます。'} />
      <form
        className="px-4 pb-4 sm:px-5"
        onSubmit={(event) => {
          event.preventDefault()
          void save()
        }}
      >
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {QUOTA_FIELDS.map((field) => (
            <Field key={field.key} label={`${field.label}（${field.unit}）`} htmlFor={`limit-${field.key}`}>
              <input
                id={`limit-${field.key}`}
                type="number"
                inputMode="numeric"
                value={values[field.key] ?? ''}
                onChange={(event) => setEdited({ ...values, [field.key]: event.target.value })}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
          ))}
        </div>
        <div className="mt-4">
          <Button type="submit" variant="primary" size="md" disabled={!data}>
            既定の上限を保存する
          </Button>
        </div>
      </form>
    </Card>
  )
}

/* ----------------------------- セキュリティ ----------------------------- */

function SecurityTab({ run }: { run: Run }) {
  const [network, setNetwork] = useState('')
  const [reason, setReason] = useState('')
  const [hours, setHours] = useState('24')
  const [touched, setTouched] = useState(false)
  const blocks = useSWR(['admin', 'blocks'], () => adminApi.blocks()).data?.items ?? []
  const suspicious = useSWR(['admin', 'suspicious'], () => adminApi.suspiciousIps()).data?.items ?? []

  const ipPattern = /^([0-9]{1,3}\.){3}[0-9]{1,3}(\/[0-9]{1,2})?$|^[0-9a-fA-F:]+(\/[0-9]{1,3})?$/
  const networkError =
    network.trim() === ''
      ? 'IP か範囲を入れてください。'
      : !ipPattern.test(network.trim())
        ? '例: 198.51.100.44 または 198.51.100.0/24'
        : ''
  const reasonError = reason.trim() === '' ? '理由を入れてください。' : ''

  const block = (target: string, why: string) => run(() => adminApi.block(target, why, hours === '' ? undefined : Number(hours)))

  return (
    <div className="space-y-4">
      <Card>
        <CardHeader title="IP をブロックする" description="IP アドレスか、範囲（/24 など）でブロックできます。" />
        <form
          className="px-4 pb-4 sm:px-5"
          onSubmit={(event) => {
            event.preventDefault()
            setTouched(true)
            if (networkError || reasonError) return
            void block(network.trim(), reason.trim()).then((ok) => {
              if (!ok) return
              setNetwork('')
              setReason('')
              setTouched(false)
            })
          }}
        >
          <div className="flex flex-wrap items-start gap-3">
            <Field label="IP か範囲" htmlFor="blk-network" error={touched ? networkError : ''} className="w-[12.5rem]">
              <input
                id="blk-network"
                value={network}
                spellCheck={false}
                placeholder="198.51.100.44"
                onChange={(event) => setNetwork(event.target.value)}
                className={cn(inputClass, 'font-mono text-[0.84375rem]')}
              />
            </Field>
            <Field label="理由" htmlFor="blk-reason" error={touched ? reasonError : ''} className="min-w-[12.5rem] flex-1">
              <input id="blk-reason" value={reason} onChange={(event) => setReason(event.target.value)} className={inputClass} />
            </Field>
            <Field label="時間（時間）" htmlFor="blk-hours" hint="空なら期限なし" className="w-[7.5rem]">
              <input id="blk-hours" type="number" value={hours} onChange={(event) => setHours(event.target.value)} className={cn(inputClass, 'tnum')} />
            </Field>
            <div className="pt-[1.625rem]">
              <Button type="submit" variant="primary" size="md">
                ブロックする
              </Button>
            </div>
          </div>
        </form>
      </Card>

      <div>
        <h2 className="mb-2 text-[0.875rem] font-semibold">ブロック中</h2>
        {blocks.length === 0 ? (
          <p className="rounded-card border border-dashed border-line bg-inset px-4 py-6 text-center text-[0.84375rem] text-muted-foreground">まだありません。</p>
        ) : (
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <Th className="w-[10.625rem]">IP</Th>
                  <Th>理由</Th>
                  <Th className="w-[6.875rem]">いつから</Th>
                  <Th className="w-[7.5rem]">いつまで</Th>
                  <Th className="w-[4.375rem]">
                    <span className="sr-only">操作</span>
                  </Th>
                </tr>
              </thead>
              <tbody>
                {blocks.map((blockItem) => (
                  <tr key={blockItem.id} className="border-t border-line">
                    <Td>
                      <Mono className="text-[0.8125rem] font-medium">{blockItem.network}</Mono>
                    </Td>
                    <Td className="text-[0.84375rem]">{blockItem.reason}</Td>
                    <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(blockItem.created_at)}</Td>
                    <Td className="text-[0.8125rem] text-muted-foreground tnum">{blockItem.expires_at ? dateTime(blockItem.expires_at) : '期限なし'}</Td>
                    <Td>
                      <Button
                        variant="ghost"
                        size="xs"
                        onClick={() => void run(() => adminApi.unblock(blockItem.id))}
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
        <h2 className="mb-2 text-[0.875rem] font-semibold">怪しい IP</h2>
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th className="w-[10.625rem]">IP</Th>
                <Th className="w-[5rem] text-right">失敗</Th>
                <Th className="w-[5rem] text-right">成功</Th>
                <Th className="w-[6.875rem] text-right">試した名前</Th>
                <Th className="w-[8.125rem]">最後</Th>
                <Th className="w-[6rem]">
                  <span className="sr-only">操作</span>
                </Th>
              </tr>
            </thead>
            <tbody>
              {suspicious.map((item) => (
                <tr key={item.ip} className="border-t border-line">
                  <Td>
                    <Mono className="text-[0.8125rem] font-medium">{item.ip}</Mono>
                  </Td>
                  <Td className="text-right text-[0.84375rem] text-danger tnum">{item.failures}</Td>
                  <Td className="text-right text-[0.84375rem] tnum">{item.successes}</Td>
                  <Td className="text-right text-[0.84375rem] tnum">{item.user_names}</Td>
                  <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(item.last_seen)}</Td>
                  <Td>
                    {item.blocked ? (
                      <span className="text-[0.78125rem] text-muted-foreground">ブロック中</span>
                    ) : (
                      <Button variant="outline" size="xs" onClick={() => void block(item.ip, '短い時間に何度もログインに失敗しました')}>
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
  const [action, setAction] = useState('')
  const list = usePages<AdminAuditLog>('audit:' + action, (cursor) => adminApi.auditLogs(action, cursor))
  // 絞り込みの選択肢は、絞っていないときに読んだ分から作る。
  const all = usePages<AdminAuditLog>('audit:', (cursor) => adminApi.auditLogs('', cursor))
  const actions = Array.from(new Set(all.items.map((log) => log.action)))

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <Select aria-label="操作で絞る" value={action} onChange={(event) => setAction(event.target.value)} className="w-[13.75rem]">
          <option value="">すべての操作</option>
          {actions.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </Select>
        <span className="text-[0.78125rem] text-muted-foreground tnum">{list.items.length} 件を表示</span>
      </div>
      <TableWrap>
        <table>
          <thead>
            <tr>
              <Th className="w-[7.5rem]">いつ</Th>
              <Th className="w-[5.75rem]">操作した人</Th>
              <Th>操作</Th>
              <Th className="w-[8.75rem]">相手</Th>
              <Th className="w-[6.875rem]">IP</Th>
            </tr>
          </thead>
          <tbody>
            {list.items.map((log) => (
              <tr key={log.id} className="border-t border-line hover:bg-inset/70">
                <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(log.time)}</Td>
                <Td>
                  <Mono className="text-[0.8125rem]">{log.actor_name}</Mono>
                </Td>
                <Td>
                  <span className="block text-[0.84375rem] font-medium">{log.action}</span>
                  {log.detail && <span className="mt-0.5 block text-[0.78125rem] text-muted-foreground">{log.detail}</span>}
                </Td>
                <Td className="text-[0.84375rem]">
                  <Mono>{log.target}</Mono>
                </Td>
                <Td className="font-mono text-[0.78125rem] text-muted-foreground">{log.ip}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </TableWrap>
      <ListFooter list={list} />
    </div>
  )
}
