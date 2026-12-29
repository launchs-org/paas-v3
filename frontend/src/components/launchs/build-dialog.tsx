import { useState } from 'react'
import type { BuildInput, BuildMethod } from '@/api/builds'
import { Field, Segmented } from '@/components/launchs/controls'
import { Dialog } from '@/components/launchs/dialog'
import { PortsEditor, portsError, type PortInput } from '@/components/launchs/ports-editor'
import { ALIAS_PATTERN } from '@/api/routes'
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
  const [ports, setPorts] = useState<PortInput[]>([{ name: 'http', port: 8080, protocol: 'http' }])
  const [publish, setPublish] = useState(true)
  const [alias, setAlias] = useState('')
  const [touched, setTouched] = useState(false)
  const name = typedName ?? nameFrom(url)

  const urlError = URL_PATTERN.test(url.trim()) ? '' : 'https://github.com/<持ち主>/<名前> の形で入れてください。'
  const nameError = NAME_PATTERN.test(name) ? '' : '英小文字で始め、英小文字・数字・ハイフンの 40 文字以内にしてください。'
  const serviceError = portsError(ports)
  const web = ports.some((item) => item.protocol === 'http')
  const aliasError = !publish || !web || alias.trim() === '' || ALIAS_PATTERN.test(alias.trim()) ? '' : '英小文字で始め、英小文字・数字・ハイフンで 40 文字までにしてください。'

  const field = (id: string, value: string, change: (value: string) => void, placeholder: string) => (
    <input id={id} value={value} spellCheck={false} placeholder={placeholder} onChange={(event) => change(event.target.value)} className={cn(inputClass, 'font-mono text-[0.84375rem]')} />
  )

  function submit() {
    setTouched(true)
    if (urlError || nameError || serviceError || aliasError) return
    onSave({ name, url: url.trim(), branch: branch.trim(), context: context.trim(), method, dockerfile: dockerfile.trim(), ports, publish: publish && web, alias: publish && web ? alias.trim() : '' })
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
      <div className="space-y-7">
        <Field label="リポジトリの URL" htmlFor="build-url" error={touched ? urlError : ''}>
          {field('build-url', url, setUrl, 'https://github.com/owner/repo')}
        </Field>
        <div className="space-y-1.5">
          <p className="text-[0.84375rem] font-semibold">組み立て方</p>
          <Segmented
            ariaLabel="組み立て方"
            value={method}
            onChange={setMethod}
            options={[
              { value: 'dockerfile', label: 'Dockerfile' },
              { value: 'railpack', label: 'おまかせ(Railpack)' },
            ]}
          />
          <p className="text-[0.78125rem] text-muted-foreground">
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
        </div>
        <div>
          <p className="mb-1.5 text-[0.84375rem] font-semibold">サービス(アプリが待ち受けるポート)</p>
          <PortsEditor ports={ports} onChange={setPorts} />
          {touched && serviceError && <p className="mt-1 text-[0.78125rem] text-danger">{serviceError}</p>}
        </div>
        <div>
          <label className="flex items-center gap-2 text-[0.84375rem] font-medium">
            <input type="checkbox" checked={publish && web} disabled={!web} onChange={(event) => setPublish(event.target.checked)} />
            ビルドできたら、起動して外に公開する
          </label>
          {!web && <p className="mt-1 text-[0.78125rem] text-muted-foreground">公開するには、種類が http のサービスを足してください。</p>}
          {publish && web && (
            <Field label="好きな名前の URL(任意)" htmlFor="build-alias" error={touched ? aliasError : ''} className="mt-2">
              {field('build-alias', alias, (value) => setAlias(value.toLowerCase()), '例: my-app')}
            </Field>
          )}
        </div>
        <Callout tone="info">ビルドは、このプロジェクトの CPU とメモリの上限を使います。</Callout>
      </div>
    </Dialog>
  )
}
