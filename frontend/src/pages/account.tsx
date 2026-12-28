import { Check, TriangleAlert } from 'lucide-react'
import { useState } from 'react'
import { api, errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import { useUser } from '@/api/session'
import type { LoginEvent, Quota } from '@/api/types'
import { dateTime } from '@/lib/format'
import { useRouter } from '@/lib/router'
import { Field, UsageBar } from '@/components/launchs/controls'
import { Callout, Card, CardHeader, PageHeader, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { ApiTokensCard } from '@/components/launchs/api-tokens'
import { CliGuideCard } from '@/components/launchs/cli-guide'

export default function AccountPage() {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [touched, setTouched] = useState(false)
  const [changed, setChanged] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState('')
  const router = useRouter()
  const { data: user, mutate } = useUser()
  // 一時パスワードの間は、backend がパスワードの変更以外を断る(403)ので、上限と履歴は読まない。
  const locked = !user || user.must_change_password
  const { data: quota } = useApi<Quota>(locked ? null : '/quota')
  const { data: history } = useApi<{ items: LoginEvent[] }>(locked ? null : '/auth/login-history', { refreshInterval: 0 })
  const events = history?.items ?? []

  const currentError = current === '' ? '今のパスワードを入れてください。' : ''
  const nextError = next === '' ? '新しいパスワードを入れてください。' : next.length < 12 ? '12 文字以上で入れてください。' : next === current ? '今のパスワードとは別のものにしてください。' : ''
  const confirmError = confirm === '' ? 'もう一度入れてください。' : confirm !== next ? '新しいパスワードと一致しません。' : ''

  async function submit() {
    setTouched(true)
    setChanged(false)
    if (currentError || nextError || confirmError) return
    setSubmitting(true)
    setFailure('')
    try {
      await api.post('/auth/password', { current_password: current, new_password: next })
      const forced = user?.must_change_password
      await mutate()
      setChanged(true)
      setCurrent('')
      setNext('')
      setConfirm('')
      setTouched(false)
      if (forced) router.push('/')
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setSubmitting(false)
  }

  if (!user) return null

  return (
    <div className="mx-auto w-full max-w-[1200px] px-4 py-6 lg:px-6">
      <PageHeader title="アカウント" description={`${user.user_name} さんの上限と使用量、パスワード、ログインの履歴です。`} />

      {user.must_change_password && (
        <Callout tone="warn" title="パスワードを変えてください" className="mb-4">
          一時パスワードで入っています。下の「パスワード」から新しいものに変えると、ほかの画面が使えるようになります。
        </Callout>
      )}

      <div className="space-y-4">
        {!locked && <ApiTokensCard />}
        {!locked && <CliGuideCard />}
        {quota && (
        <Card>
          <CardHeader
            title={`${user.user_name} さんの上限と使用量`}
            description="上限は管理者が変えられます。上限に近づくと、ここに色で出ます。"
          />
          <div className="grid gap-x-8 gap-y-4 px-4 pb-4 sm:grid-cols-2 sm:px-5">
            <UsageBar label="プロジェクト" value={quota.usage.projects} max={quota.limits.projects} unit="個" />
            <UsageBar label="ワークロード" value={quota.usage.workloads} max={quota.limits.workloads} unit="個" />
            <UsageBar label="ボリューム" value={quota.usage.volumes} max={quota.limits.volumes} unit="個" />
            <UsageBar label="ボリュームの合計" value={quota.usage.volume_total_mb} max={quota.limits.volume_total_mb} unit="MB" />
            <UsageBar
              label="CPU の合計"
              value={Math.round(quota.usage.cpu_millis / 100) / 10}
              max={Math.round(quota.limits.cpu_millis / 100) / 10}
              unit="コア"
            />
            <UsageBar label="メモリの合計" value={quota.usage.memory_mb} max={quota.limits.memory_mb} unit="MB" />
          </div>
          <p className="border-t border-line px-4 py-2.5 text-[12.5px] text-muted-foreground sm:px-5">
            CPU とメモリの合計は、ワークロードすべての「大きさ × 台数」の合計です。右の値が上限です。
          </p>
        </Card>
        )}

        <Card>
          <CardHeader title="パスワード" description="12 文字以上の、ほかでは使っていないものにしてください。" />
          <form
            className="px-4 pb-4 sm:px-5"
            onSubmit={(event) => {
              event.preventDefault()
              submit()
            }}
          >
            <div className="grid gap-3 sm:grid-cols-3">
              <Field label="今のパスワード" htmlFor="pw-current" error={touched ? currentError : ''}>
                <input
                  id="pw-current"
                  type="password"
                  autoComplete="current-password"
                  value={current}
                  onChange={(event) => setCurrent(event.target.value)}
                  className={inputClass}
                />
              </Field>
              <Field label="新しいパスワード" htmlFor="pw-next" error={touched ? nextError : ''}>
                <input
                  id="pw-next"
                  type="password"
                  autoComplete="new-password"
                  value={next}
                  onChange={(event) => setNext(event.target.value)}
                  className={inputClass}
                />
              </Field>
              <Field label="新しいパスワード（もう一度）" htmlFor="pw-confirm" error={touched ? confirmError : ''}>
                <input
                  id="pw-confirm"
                  type="password"
                  autoComplete="new-password"
                  value={confirm}
                  onChange={(event) => setConfirm(event.target.value)}
                  className={inputClass}
                />
              </Field>
            </div>
            <div className="mt-3 flex flex-wrap items-center gap-2">
              <Button type="submit" variant="primary" size="md" disabled={submitting}>
                {submitting ? '変えています...' : 'パスワードを変える'}
              </Button>
              {failure && (
                <span className="text-[13.5px] text-danger" role="alert">
                  {failure}
                </span>
              )}
              {changed && (
                <span className="inline-flex items-center gap-1.5 text-[13.5px] text-success" role="status">
                  <Check className="size-3.5" aria-hidden />
                  パスワードを変更しました。
                </span>
              )}
            </div>
          </form>
        </Card>

        <Card>
          <CardHeader title="ログインの履歴" description="最近の登録とログインです。見に覚えのないものがあれば、パスワードを変えてください。" />
          <div className="px-4 pb-4 sm:px-5">
            {events.length === 0 ? (
              <p className="rounded-xl border border-dashed border-line bg-inset px-4 py-8 text-center text-[13.5px] text-muted-foreground">
                まだ記録はありません。
              </p>
            ) : (
              <TableWrap className="shadow-none">
                <table>
                  <thead>
                    <tr className="bg-inset/70">
                      <Th className="w-[140px]">いつ</Th>
                      <Th className="w-[92px]">できごと</Th>
                      <Th>結果</Th>
                      <Th className="w-[130px]">場所（IP）</Th>
                    </tr>
                  </thead>
                  <tbody>
                    {events.map((event, index) => (
                      <tr key={index} className="border-t border-line">
                        <Td className="text-[13px] text-muted-foreground tnum">{dateTime(event.occurred_at)}</Td>
                        <Td className="text-[13.5px]">{event.kind === 'signup' ? '登録' : 'ログイン'}</Td>
                        <Td>
                          {event.result === 'success' ? (
                            <span className="inline-flex items-center gap-1.5 text-[13.5px] font-medium text-success">
                              <Check className="size-3.5" aria-hidden />
                              成功
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1.5 text-[13.5px] font-medium text-danger">
                              <TriangleAlert className="size-3.5" aria-hidden />
                              失敗
                              {event.reason && <span className="font-normal text-muted-foreground">（{event.reason}）</span>}
                            </span>
                          )}
                        </Td>
                        <Td className="font-mono text-[12.5px] text-muted-foreground">{event.ip}</Td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </TableWrap>
            )}
          </div>
        </Card>
      </div>
    </div>
  )
}
