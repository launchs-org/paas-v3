import { Check, TriangleAlert } from 'lucide-react'
import { useState } from 'react'
import { Field, UsageBar } from '@/components/launchs/controls'
import { Callout, Card, CardHeader, PageHeader, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { currentUser, myLimits, myLoginEvents, myUsage } from '@/lib/mock'
import { cn, formatCpu } from '@/lib/utils'

export default function AccountPage() {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [touched, setTouched] = useState(false)
  const [changed, setChanged] = useState(false)
  const [submitting, setSubmitting] = useState(false)

  const currentError = current === '' ? '今のパスワードを入れてください。' : ''
  const nextError = next === '' ? '新しいパスワードを入れてください。' : next.length < 12 ? '12 文字以上で入れてください。' : next === current ? '今のパスワードとは別のものにしてください。' : ''
  const confirmError = confirm === '' ? 'もう一度入れてください。' : confirm !== next ? '新しいパスワードと一致しません。' : ''

  async function submit() {
    setTouched(true)
    setChanged(false)
    if (currentError || nextError || confirmError) return
    setSubmitting(true)
    await new Promise((resolve) => setTimeout(resolve, 500))
    setSubmitting(false)
    setChanged(true)
    setCurrent('')
    setNext('')
    setConfirm('')
    setTouched(false)
  }

  return (
    <div className="mx-auto w-full max-w-[1200px] px-4 py-6 lg:px-6">
      <PageHeader title="アカウント" description={`${currentUser.user_name} さんの上限と使用量、パスワード、ログインの履歴です。`} />

      {currentUser.must_change_password && (
        <Callout tone="warn" title="パスワードを変えてください" className="mb-4">
          一時パスワードで入っています。下の「パスワード」から新しいものに変えると、ほかの画面が使えるようになります。
        </Callout>
      )}

      <div className="space-y-4">
        <Card>
          <CardHeader
            title={`${currentUser.user_name} さんの上限と使用量`}
            description="上限は管理者が変えられます。上限に近づくと、ここに色で出ます。"
          />
          <div className="grid gap-x-8 gap-y-4 px-4 pb-4 sm:grid-cols-2 sm:px-5">
            <UsageBar label="プロジェクト" value={myUsage.projects} max={myLimits.projects} unit="個" />
            <UsageBar label="ワークロード" value={myUsage.workloads} max={myLimits.workloads} unit="個" />
            <UsageBar label="ボリューム" value={myUsage.volumes} max={myLimits.volumes} unit="個" />
            <UsageBar label="ボリュームの合計" value={myUsage.volume_total_mb} max={myLimits.volume_total_mb} unit="MB" />
            <UsageBar
              label="CPU の合計"
              value={Math.round(myUsage.cpu_millis / 100) / 10}
              max={Math.round(myLimits.cpu_millis / 100) / 10}
              unit="コア"
            />
            <UsageBar label="メモリの合計" value={myUsage.memory_mb} max={myLimits.memory_mb} unit="MB" />
          </div>
          <p className="border-t border-line px-4 py-2.5 text-[11.5px] text-muted-foreground sm:px-5">
            CPU とメモリの合計は、ワークロードすべての「大きさ × 台数」の合計です。右の値が上限です。
          </p>
        </Card>

        <Card>
          <CardHeader title="パスワード" description="12 文字以上の、ほかでは使っていないものにしてください。" />
          <form
            className="px-4 pb-4 sm:px-5"
            onSubmit={(e) => {
              e.preventDefault()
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
                  onChange={(e) => setCurrent(e.target.value)}
                  className={inputClass}
                />
              </Field>
              <Field label="新しいパスワード" htmlFor="pw-next" error={touched ? nextError : ''}>
                <input
                  id="pw-next"
                  type="password"
                  autoComplete="new-password"
                  value={next}
                  onChange={(e) => setNext(e.target.value)}
                  className={inputClass}
                />
              </Field>
              <Field label="新しいパスワード（もう一度）" htmlFor="pw-confirm" error={touched ? confirmError : ''}>
                <input
                  id="pw-confirm"
                  type="password"
                  autoComplete="new-password"
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  className={inputClass}
                />
              </Field>
            </div>
            <div className="mt-3 flex flex-wrap items-center gap-2">
              <Button type="submit" variant="primary" size="md" disabled={submitting}>
                {submitting ? '変えています...' : 'パスワードを変える'}
              </Button>
              {changed && (
                <span className="inline-flex items-center gap-1.5 text-[12.5px] text-success" role="status">
                  <Check className="size-3.5" aria-hidden />
                  パスワードを変えました。
                </span>
              )}
            </div>
          </form>
        </Card>

        <Card>
          <CardHeader title="ログインの履歴" description="最近の登録とログインです。見に覚えのないものがあれば、パスワードを変えてください。" />
          <div className="px-4 pb-4 sm:px-5">
            {myLoginEvents.length === 0 ? (
              <p className="rounded-xl border border-dashed border-line bg-inset px-4 py-8 text-center text-[12.5px] text-muted-foreground">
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
                    {myLoginEvents.map((event, index) => (
                      <tr key={index} className="border-t border-line">
                        <Td className="text-[12px] text-muted-foreground tnum">{event.occurred_at}</Td>
                        <Td className="text-[12.5px]">{event.kind === 'signup' ? '登録' : 'ログイン'}</Td>
                        <Td>
                          {event.result === 'success' ? (
                            <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-success">
                              <Check className="size-3.5" aria-hidden />
                              成功
                            </span>
                          ) : (
                            <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-danger">
                              <TriangleAlert className="size-3.5" aria-hidden />
                              失敗
                              {event.reason && <span className="font-normal text-muted-foreground">（{event.reason}）</span>}
                            </span>
                          )}
                        </Td>
                        <Td className="font-mono text-[11.5px] text-muted-foreground">{event.ip}</Td>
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
