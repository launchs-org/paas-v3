import { ArrowLeft, LoaderCircle, Plus, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { useRouter } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { Field, SizePicker, TermLink, Toggle } from '@/components/launchs/controls'
import { NoticeDialog } from '@/components/launchs/dialog'
import { Callout, Card, PageHeader, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, DOMAIN_SUFFIX, workloads } from '@/lib/mock'
import { cn, randomSuffix } from '@/lib/utils'

const NAME = /^[a-z0-9][a-z0-9-]{1,31}$/
const ENV_NAME = /^[A-Z_][A-Z0-9_]*$/

export default function AddImagePage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const router = useRouter()

  const [name, setName] = useState('')
  const [image, setImage] = useState('')
  const [port, setPort] = useState('')
  const [publish, setPublish] = useState(true)
  const [hostName, setHostName] = useState(`${`app-${randomSuffix(4)}`}`)
  const [cpu, setCpu] = useState(0.25)
  const [memoryMb, setMemoryMb] = useState(256)
  const [envs, setEnvs] = useState<{ name: string; value: string }[]>([])
  const [touched, setTouched] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [done, setDone] = useState(false)

  const portNum = Number(port)
  const nameError =
    name.trim() === '' ? '名前を入れてください。' : !NAME.test(name.trim()) ? '英小文字と数字、ハイフンで 2〜32 文字にしてください。' : workloads.some((w) => w.name === name.trim()) ? '同じ名前のワークロードがすでにあります。' : ''
  const imageError = image.trim() === '' ? 'イメージの名前を入れてください。' : /\s/.test(image.trim()) ? 'イメージの名前に空白は入れられません。' : ''
  const portError = port.trim() !== '' && (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) ? '1〜65535 の数字で入れてください。' : ''
  const hostError = publish ? (hostName.trim() === '' ? '公開 URL の名前を入れてください。' : !/^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$/.test(hostName.trim()) ? '英小文字と数字、ハイフンで 3〜32 文字にしてください。' : '') : ''
  const hasError = Boolean(nameError || imageError || portError || hostError)

  async function submit() {
    setTouched(true)
    if (hasError || submitting) return
    setSubmitting(true)
    await new Promise((resolve) => setTimeout(resolve, 900))
    setSubmitting(false)
    setDone(true)
  }

  return (
    <div className="mx-auto max-w-[760px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        追加の最初に戻る
      </Link>

      <PageHeader
        title="イメージの名前から追加する"
        description="イメージの名前をそのまま使って起動します。コードのビルドはしません。"
      />

      <form
        onSubmit={(e) => {
          e.preventDefault()
          submit()
        }}
      >
        <Card className="space-y-4 p-4 sm:p-5">
          <div className="grid gap-3.5 sm:grid-cols-2">
            <Field label="ワークロードの名前" htmlFor="img-name" error={touched ? nameError : ''} hint="構成図や一覧に出る名前です。">
              <input
                id="img-name"
                value={name}
                spellCheck={false}
                placeholder="例: redis"
                onChange={(e) => setName(e.target.value)}
                className={cn(inputClass, 'font-mono text-[12.5px]')}
              />
            </Field>
            <Field label="イメージの名前" htmlFor="img-image" error={touched ? imageError : ''} hint="Docker Hub などの名前をそのまま入れます。">
              <input
                id="img-image"
                value={image}
                spellCheck={false}
                placeholder="例: redis:7.4"
                onChange={(e) => setImage(e.target.value)}
                className={cn(inputClass, 'font-mono text-[12.5px]')}
              />
            </Field>
          </div>

          <div className="grid gap-3.5 sm:grid-cols-2">
            <Field
              label="待ち受けるポート（HTTP）"
              htmlFor="img-port"
              error={touched ? portError : ''}
              hint="空なら、通信を受けないもの（ボットや裏方）として扱います。"
            >
              <input
                id="img-port"
                type="number"
                inputMode="numeric"
                value={port}
                placeholder="例: 6379"
                onChange={(e) => setPort(e.target.value)}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
            <div className="flex flex-col justify-center gap-2 rounded-xl border border-line bg-inset px-3 py-2.5">
              <label className="flex items-center gap-2.5 text-[12.5px] font-medium">
                <Toggle checked={publish} onChange={setPublish} label="外に公開する" />
                外に公開する
              </label>
              {publish && (
                <div>
                  <div className="flex items-center gap-1.5">
                    <input
                      aria-label="公開 URL の名前"
                      value={hostName}
                      spellCheck={false}
                      onChange={(e) => setHostName(e.target.value)}
                      className={cn(inputClass, 'h-8 font-mono text-[12px]')}
                    />
                    <span className="shrink-0 font-mono text-[11.5px] text-muted-foreground">.{DOMAIN_SUFFIX}</span>
                    <button
                      type="button"
                      aria-label="別のランダムな名前にする"
                      title="別のランダムな名前にする"
                      onClick={() => setHostName(`app-${randomSuffix(4)}`)}
                      className="grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
                    >
                      <LoaderCircle className="size-3.5 ls-spin" aria-hidden style={{ animation: 'none' }} />
                    </button>
                  </div>
                  {touched && hostError && <p className="mt-1.5 text-[12px] text-danger">{hostError}</p>}
                </div>
              )}
            </div>
          </div>

          <div>
            <p className="mb-2 text-[12.5px] font-medium">
              <TermLink term="大きさ">大きさ</TermLink>
            </p>
            <SizePicker
              value={{ cpu, memory_mb: memoryMb }}
              onChange={(size) => {
                setCpu(size.cpu)
                setMemoryMb(size.memory_mb)
              }}
            />
          </div>

          <div>
            <p className="mb-2 text-[12.5px] font-medium">
              <TermLink term="環境変数">環境変数</TermLink>
            </p>
            <div className="space-y-1.5">
              {envs.map((env, index) => (
                <div key={index} className="flex items-center gap-1.5">
                  <input
                    aria-label={`環境変数の名前 ${index + 1}`}
                    value={env.name}
                    spellCheck={false}
                    placeholder="名前（例: REDIS_PASSWORD）"
                    onChange={(e) => setEnvs((prev) => prev.map((item, i) => (i === index ? { ...env, name: e.target.value } : item)))}
                    className={cn(inputClass, 'font-mono text-[12px]', env.name !== '' && !ENV_NAME.test(env.name.trim()) && 'border-danger')}
                  />
                  <input
                    aria-label={`環境変数の値 ${index + 1}`}
                    value={env.value}
                    spellCheck={false}
                    placeholder="値"
                    onChange={(e) => setEnvs((prev) => prev.map((item, i) => (i === index ? { ...env, value: e.target.value } : item)))}
                    className={cn(inputClass, 'font-mono text-[12px]')}
                  />
                  <button
                    type="button"
                    aria-label="この環境変数を外す"
                    onClick={() => setEnvs((prev) => prev.filter((_, i) => i !== index))}
                    className="grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                  >
                    <X className="size-3.5" aria-hidden />
                  </button>
                </div>
              ))}
            </div>
            <Button
              variant="outline"
              size="xs"
              className="mt-2"
              onClick={() => setEnvs((prev) => [...prev, { name: '', value: '' }])}
            >
              <Plus className="size-3.5" aria-hidden />
              環境変数を追加
            </Button>
          </div>

          <Callout tone="info">
            追加すると、ワークロードが 1 台起動します。うまく動かないときは、ログのタブでエラーを確かめてください。
          </Callout>
        </Card>

        <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
          <Link
            href={`/projects/${projectId}/add`}
            className="text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
          >
            戻る
          </Link>
          <Button type="submit" variant="primary" size="lg" disabled={submitting}>
            {submitting && <LoaderCircle className="size-4 ls-spin" aria-hidden />}
            {submitting ? '追加しています...' : 'この内容で追加する'}
          </Button>
        </div>
      </form>

      <NoticeDialog
        open={done}
        onOpenChange={(open) => {
          if (!open) router.push(`/projects/${projectId}`)
        }}
        title="追加を受け付けました"
        closeLabel="構成図を見る"
      >
        <span className="font-mono">{name.trim()}</span> を起動しています。
        {publish && (
          <>
            {' '}
            公開 URL は <span className="font-mono">https://{hostName.trim()}.{DOMAIN_SUFFIX}</span> です。
          </>
        )}{' '}
        起動が終わると、構成図で「稼働中」に変わります。
      </NoticeDialog>
    </div>
  )
}
