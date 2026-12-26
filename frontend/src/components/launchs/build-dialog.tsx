import { useState } from 'react'
import type { BuildInput, BuildMethod } from '@/api/builds'
import { Field, Segmented } from '@/components/launchs/controls'
import { Dialog } from '@/components/launchs/dialog'
import { Callout, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const URL_PATTERN = /^https:\/\/github\.com\/[A-Za-z0-9][A-Za-z0-9-]*\/[A-Za-z0-9._-]+?(\.git)?\/?$/
const NAME_PATTERN = /^[a-z]([-a-z0-9]{0,38}[a-z0-9])?$/

/** URL の最後の名前から、登録の名前の候補を作る */
function nameFrom(url: string): string {
  const last = url.replace(/\/+$/, '').replace(/\.git$/, '').split('/').pop() ?? ''
  return last
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^[^a-z]+/, '')
    .slice(0, 40)
    .replace(/-+$/, '')
}

export function BuildDialog({ onClose, onSave }: { onClose: () => void; onSave: (input: BuildInput) => void }) {
  const [url, setUrl] = useState('')
  const [typedName, setName] = useState<string | null>(null)
  const [branch, setBranch] = useState('main')
  const [method, setMethod] = useState<BuildMethod>('dockerfile')
  const [dockerfile, setDockerfile] = useState('Dockerfile')
  const [context, setContext] = useState('.')
  const [port, setPort] = useState('')
  const [touched, setTouched] = useState(false)
  const name = typedName ?? nameFrom(url)

  const urlError = URL_PATTERN.test(url.trim()) ? '' : 'https://github.com/<持ち主>/<名前> の形で入れてください。'
  const nameError = NAME_PATTERN.test(name) ? '' : '英小文字で始め、英小文字・数字・ハイフンの 40 文字以内にしてください。'
  const portError = port === '' || (Number.isInteger(Number(port)) && Number(port) >= 1 && Number(port) <= 65535) ? '' : '1〜65535 で入れてください。'

  const field = (id: string, value: string, change: (value: string) => void, placeholder: string) => (
    <input id={id} value={value} spellCheck={false} placeholder={placeholder} onChange={(event) => change(event.target.value)} className={cn(inputClass, 'font-mono text-[13.5px]')} />
  )

  function submit() {
    setTouched(true)
    if (urlError || nameError || portError) return
    onSave({ name, url: url.trim(), branch: branch.trim(), context: context.trim(), method, dockerfile: dockerfile.trim(), port: Number(port) || 0 })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title="リポジトリからビルド"
      description="公開の GitHub のリポジトリをビルドして、spec を作ります。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            ビルドする
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <Field label="リポジトリの URL" htmlFor="build-url" error={touched ? urlError : ''}>
          {field('build-url', url, setUrl, 'https://github.com/owner/repo')}
        </Field>
        <div className="space-y-1.5">
          <p className="text-[13.5px] font-semibold">組み立て方</p>
          <Segmented
            ariaLabel="組み立て方"
            value={method}
            onChange={setMethod}
            options={[
              { value: 'dockerfile', label: 'Dockerfile' },
              { value: 'railpack', label: 'おまかせ(Railpack)' },
            ]}
          />
          <p className="text-[12.5px] text-muted-foreground">
            {method === 'dockerfile' ? 'リポジトリの Dockerfile のとおりに組み立てます。' : 'コードを見て、組み立て方を自動で決めます。ポートは環境変数 PORT を読むアプリが多いので、spec で合わせてください。'}
          </p>
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="ブランチ" htmlFor="build-branch">
            {field('build-branch', branch, setBranch, 'main')}
          </Field>
          <Field label="名前" htmlFor="build-name" error={touched ? nameError : ''} hint="できる spec の名前になります。">
            {field('build-name', name, setName, 'my-app')}
          </Field>
          {method === 'dockerfile' && (
            <Field label="Dockerfile の場所" htmlFor="build-dockerfile" hint="リポジトリの直下からのパスです。">
              {field('build-dockerfile', dockerfile, setDockerfile, 'Dockerfile')}
            </Field>
          )}
          <Field label="ビルドするフォルダ" htmlFor="build-context">
            {field('build-context', context, setContext, '.')}
          </Field>
          <Field label="待ち受けるポート(なければ空)" htmlFor="build-port" error={touched ? portError : ''}>
            {field('build-port', port, setPort, '8080')}
          </Field>
        </div>
        <Callout tone="info">ビルドは、このプロジェクトの CPU とメモリの上限を使います。</Callout>
      </div>
    </Dialog>
  )
}
