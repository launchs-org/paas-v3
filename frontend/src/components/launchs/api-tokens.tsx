// API トークンの画面の「API トークン」。CLI や AI が使うトークンの、発行、一覧、失効。

import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import { useProjects } from '@/api/session'
import { tokensApi, type ApiToken } from '@/api/tokens'
import { Field } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, SecretDialog } from '@/components/launchs/dialog'
import { SCOPE_LABEL, TokenGrantFields, useTokenGrant } from '@/components/launchs/token-grant'
import { Callout, Card, CardHeader, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { dateTime } from '@/lib/format'

/** 期限の表示。切れているものは、そう分かるようにする */
function expiryText(token: ApiToken) {
  if (!token.expires_at) return '無期限'
  const date = new Date(token.expires_at)
  const day = date.toLocaleDateString('ja-JP')
  return date.getTime() < Date.now() ? `${day}(期限切れ)` : day
}

export function ApiTokensCard() {
  const { data, error, mutate } = useApi<{ items: ApiToken[] }>('/api-tokens')
  const { data: projects } = useProjects()
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('')
  const [issued, setIssued] = useState('')
  const [revoking, setRevoking] = useState<ApiToken | null>(null)
  const [failure, setFailure] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const grant = useTokenGrant()
  const tokens = data?.items ?? []
  const projectNames = (ids: string[]) =>
    ids.length === 0 ? 'すべて' : ids.map((id) => projects?.items.find((project) => project.id === id)?.name ?? '今は無いプロジェクト').join('、')

  async function issue() {
    setSubmitting(true)
    setFailure('')
    try {
      const token = await tokensApi.issue(name.trim(), grant.grant)
      await mutate()
      setCreating(false)
      setName('')
      setIssued(token.token ?? '')
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setSubmitting(false)
  }

  async function revoke(token: ApiToken) {
    setFailure('')
    try {
      await tokensApi.revoke(token.id)
    } catch (caught) {
      setFailure(errorText(caught))
    }
    await mutate()
  }

  return (
    <Card>
      <CardHeader
        title="API トークン"
        description="CLI(launchs コマンド)や AI が、あなたの代わりに操作するための鍵です。パスワードと同じように扱ってください。"
        actions={
          <Button variant="outline" size="sm" onClick={() => setCreating(true)}>
            トークンを発行する
          </Button>
        }
      />
      <div className="px-4 pb-4 sm:px-5">
        {(failure || error) && !creating && (
          <Callout tone="warn" title="失敗しました" className="mb-3">
            {failure || errorText(error)}
          </Callout>
        )}
        {tokens.length === 0 ? (
          <p className="text-[0.84375rem] text-muted-foreground">トークンはありません。`launchs login` を実行すると、ここに増えます。</p>
        ) : (
          <TableWrap className="shadow-none">
            <table className="w-full border-collapse">
              <thead>
                <tr className="bg-inset/70">
                  <Th>名前</Th>
                  <Th>権限</Th>
                  <Th>対象</Th>
                  <Th>期限</Th>
                  <Th>最後に使った時刻</Th>
                  <Th>
                    <span className="sr-only">操作</span>
                  </Th>
                </tr>
              </thead>
              <tbody>
                {tokens.map((token) => (
                  <tr key={token.id} className="border-t border-line">
                    <Td>
                      <span className="block text-[0.84375rem]">{token.name}</span>
                      <span className="block font-mono text-[0.75rem] text-muted-foreground">{token.prefix}…</span>
                    </Td>
                    <Td className="text-[0.8125rem] whitespace-nowrap">{SCOPE_LABEL[token.scope]}</Td>
                    <Td className="text-[0.8125rem]">{projectNames(token.project_ids)}</Td>
                    <Td className="text-[0.8125rem] whitespace-nowrap tnum">{expiryText(token)}</Td>
                    <Td className="text-[0.8125rem] whitespace-nowrap text-muted-foreground tnum">{token.last_used_at ? dateTime(token.last_used_at) : 'まだ使っていません'}</Td>
                    <Td className="text-right">
                      <Button variant="danger-outline" size="xs" onClick={() => setRevoking(token)}>
                        失効させる
                      </Button>
                    </Td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </div>

      <Dialog
        open={creating}
        onOpenChange={setCreating}
        title="API トークンを発行する"
        footer={
          <>
            <Button variant="outline" size="md" onClick={() => setCreating(false)}>
              キャンセル
            </Button>
            <Button variant="primary" size="md" disabled={submitting || name.trim() === '' || !grant.ready} onClick={() => void issue()}>
              発行する
            </Button>
          </>
        }
      >
        <div className="space-y-4">
          {failure && (
            <Callout tone="warn" title="発行できません">
              {failure}
            </Callout>
          )}
          <Field label="名前" htmlFor="token-name" hint="どこで使うかを書いておくと、後で見分けられます。">
            <input id="token-name" className={inputClass} value={name} maxLength={60} onChange={(event) => setName(event.target.value)} />
          </Field>
          <TokenGrantFields state={grant} />
        </div>
      </Dialog>

      <SecretDialog
        open={issued !== ''}
        onOpenChange={(open) => !open && setIssued('')}
        title="トークンを発行しました"
        note="この値は、今だけ表示します。控えてから閉じてください。"
        value={issued}
      />
      <ConfirmDialog
        open={revoking !== null}
        onOpenChange={(open) => !open && setRevoking(null)}
        title="このトークンを失効させますか?"
        confirmLabel="失効させる"
        onConfirm={() => revoking && void revoke(revoking)}
      >
        「{revoking?.name}」を使っている CLI や AI は、すぐに使えなくなります。元に戻せません。
      </ConfirmDialog>
    </Card>
  )
}
