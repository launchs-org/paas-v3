// CLI の認可ページ。`launchs login` が出したリンクを開いて、許可すると、CLI がトークンを受け取る。

import { useState } from 'react'
import { useSearchParams } from 'react-router'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import { useUser } from '@/api/session'
import { tokensApi, type CliAuthorization } from '@/api/tokens'
import { Field } from '@/components/launchs/controls'
import { TokenGrantFields, useTokenGrant } from '@/components/launchs/token-grant'
import { Callout, Card, CardHeader, PageHeader, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'

export default function CliLoginPage() {
  const [search, setSearch] = useSearchParams()
  const code = (search.get('code') ?? '').trim().toUpperCase()
  const [typed, setTyped] = useState('')
  const [result, setResult] = useState<'approved' | 'denied' | null>(null)
  const [failure, setFailure] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { data: user } = useUser()
  const { data, error } = useApi<CliAuthorization>(code && !result ? `/cli/authorizations/${encodeURIComponent(code)}` : null, { refreshInterval: 0 })
  const grant = useTokenGrant()

  async function decide(decision: 'approved' | 'denied') {
    setSubmitting(true)
    setFailure('')
    try {
      if (decision === 'approved') await tokensApi.approve(code, grant.grant)
      else await tokensApi.deny(code)
      setResult(decision)
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setSubmitting(false)
  }

  return (
    <div className="mx-auto w-full max-w-[35rem] px-4 py-6">
      <PageHeader title="CLI のログインを許可する" description={user ? `${user.user_name} さんとして、ターミナルの launchs コマンドに操作を許します。` : ''} />
      {result ? (
        <Callout tone={result === 'approved' ? 'success' : 'warn'} title={result === 'approved' ? '許可しました' : '拒否しました'}>
          {result === 'approved' ? 'ターミナルに戻ってください。この画面は閉じてかまいません。' : 'CLI には何も渡していません。'}
        </Callout>
      ) : !code || error ? (
        <Card>
          <CardHeader title="確認コードを入れる" description="ターミナルに出ている 8 文字のコードです。" />
          <form
            className="space-y-3 px-4 pb-4 sm:px-5"
            onSubmit={(event) => {
              event.preventDefault()
              setSearch({ code: typed.trim().toUpperCase() })
            }}
          >
            {error && (
              <Callout tone="warn" title="このコードは使えません">
                期限が切れたか、すでに使われています。ターミナルで launchs login をもう一度実行してください。
              </Callout>
            )}
            <Field label="確認コード" htmlFor="cli-code">
              <input id="cli-code" className={inputClass} value={typed} placeholder="XXXX-XXXX" autoComplete="off" onChange={(event) => setTyped(event.target.value)} />
            </Field>
            <Button variant="primary" size="md" type="submit" disabled={typed.trim() === ''}>
              次へ
            </Button>
          </form>
        </Card>
      ) : !data ? (
        <p role="status" className="py-10 text-center text-[0.875rem] text-muted-foreground">読み込んでいます...</p>
      ) : (
        <Card>
          <div className="space-y-4 px-4 py-4 sm:px-5">
            <div className="rounded-xl border border-line bg-inset px-4 py-3 text-center">
              <p className="text-[0.78125rem] text-muted-foreground">ターミナルのコードと同じか確かめてください</p>
              <p className="mt-1 font-mono text-[1.375rem] font-semibold tracking-widest">{data.user_code}</p>
              <p className="mt-1 text-[0.78125rem] text-muted-foreground">
                端末: {data.client_name || '名前なし'}・接続元: {data.ip}
              </p>
            </div>
            <Callout tone="warn" title="自分で始めたときだけ許可してください">
              launchs login を実行した覚えがなければ、「拒否する」を押してください。許可すると、相手があなたとして操作できるようになります。
            </Callout>
            <TokenGrantFields state={grant} />
            {failure && (
              <Callout tone="warn" title="失敗しました">
                {failure}
              </Callout>
            )}
            <div className="flex justify-end gap-2">
              <Button variant="outline" size="md" disabled={submitting} onClick={() => void decide('denied')}>
                拒否する
              </Button>
              <Button variant="primary" size="md" disabled={submitting || !grant.ready} onClick={() => void decide('approved')}>
                許可する
              </Button>
            </div>
          </div>
        </Card>
      )}
    </div>
  )
}
