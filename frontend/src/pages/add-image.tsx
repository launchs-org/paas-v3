import { ArrowLeft, LoaderCircle, Plus, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { useRouter } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { Field, SizePicker, TermLink, Toggle } from '@/components/launchs/controls'
import { Callout, Card, PageHeader, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { api, errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { ALIAS_PATTERN, routeApi } from '@/api/routes'
import { useAuthConfig, useHostSuffix } from '@/api/session'
import type { Workload } from '@/api/types'
import { workloadNameOk } from '@/lib/format'
import { cn } from '@/lib/utils'

const ENV_NAME = /^[A-Z_][A-Z0-9_]*$/

export default function AddImagePage() {
  const projectId = useParams<{ id: string }>().id as string
  const router = useRouter()
  const base = `/projects/${projectId}`
  const refresh = useRefresh(projectId)
  const suffix = useHostSuffix()
  const scheme = useAuthConfig().data?.url_scheme ?? 'https'
  const workloads = useApi<{ items: Workload[] }>(base + '/workloads').data?.items ?? []

  const [name, setName] = useState('')
  const [image, setImage] = useState('')
  const [port, setPort] = useState('')
  const [publish, setPublish] = useState(true)
  const [hostName, setHostName] = useState('')
  const [cpu, setCpu] = useState(0.25)
  const [memoryMb, setMemoryMb] = useState(256)
  const [envs, setEnvs] = useState<{ name: string; value: string }[]>([])
  const [touched, setTouched] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState('')
  // ワークロードは作れたが URL が作れなかったときは、二重に作らないように覚えておく。
  const [created, setCreated] = useState<Workload | null>(null)

  const portNum = Number(port)
  const nameError =
    name.trim() === '' ? '名前を入れてください。' : !workloadNameOk(name.trim()) ? '英小文字で始めて、英数字とハイフンで入れてください。' : !created && workloads.some((workload) => workload.name === name.trim()) ? '同じ名前のワークロードがすでにあります。' : ''
  const imageError = image.trim() === '' ? 'イメージの名前を入れてください。' : /\s/.test(image.trim()) ? 'イメージの名前に空白は入れられません。' : ''
  const portError = port.trim() !== '' && (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) ? '1〜65535 の数字で入れてください。' : ''
  const publishes = publish && port.trim() !== ''
  const alias = hostName.trim()
  const hostError = publishes && alias !== '' && !ALIAS_PATTERN.test(alias) ? '英小文字で始め、英小文字・数字・ハイフンで 40 文字までにしてください(末尾はハイフン以外)。' : ''
  const envError = envs.some((env) => env.name.trim() === '' ? env.value !== '' : !ENV_NAME.test(env.name.trim()))
  const hasError = Boolean(nameError || imageError || portError || hostError || envError)

  async function submit() {
    setTouched(true)
    if (hasError || submitting) return
    setSubmitting(true)
    setFailure('')
    try {
      const workload =
        created ??
        (await api.post<Workload>(base + '/workloads', {
          name: name.trim(),
          image: image.trim(),
          cpu,
          memory_mb: memoryMb,
          env: envs.filter((env) => env.name.trim() !== '').map((env) => ({ name: env.name.trim(), value: env.value })),
          ports: port.trim() === '' ? [] : [{ name: 'http', port: portNum, protocol: 'http' }],
        }))
      setCreated(workload)
      if (publishes) await routeApi(projectId).create({ path: '/', workload_id: workload.id, port: 'http', alias })
      await refresh()
      router.push(`${base}/workloads/${workload.id}`)
    } catch (caught) {
      await refresh()
      setFailure(errorText(caught))
      setSubmitting(false)
    }
  }

  return (
    <div className="mx-auto max-w-[47.5rem] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[0.84375rem] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        追加の最初に戻る
      </Link>

      <PageHeader
        title="イメージの名前から追加する"
        description="イメージの名前をそのまま使って起動します。コードのビルドはしません。"
      />

      <form
        onSubmit={(event) => {
          event.preventDefault()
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
                onChange={(event) => setName(event.target.value)}
                className={cn(inputClass, 'font-mono text-[0.84375rem]')}
              />
            </Field>
            <Field label="イメージの名前" htmlFor="img-image" error={touched ? imageError : ''} hint="Docker Hub などの名前をそのまま入れます。">
              <input
                id="img-image"
                value={image}
                spellCheck={false}
                placeholder="例: redis:7.4"
                onChange={(event) => setImage(event.target.value)}
                className={cn(inputClass, 'font-mono text-[0.84375rem]')}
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
                onChange={(event) => setPort(event.target.value)}
                className={cn(inputClass, 'tnum')}
              />
            </Field>
            <div className="flex flex-col justify-center gap-2 rounded-xl border border-line bg-inset px-3 py-2.5">
              <label className="flex items-center gap-2.5 text-[0.84375rem] font-medium">
                <Toggle checked={publish} onChange={setPublish} label="外に公開する" />
                外に公開する
              </label>
              {publishes && (
                <div>
                  <p className="mb-1.5 text-[0.78125rem] leading-relaxed text-muted-foreground">URL は自動で決まります。好きな名前の URL も足せます(任意)。</p>
                  <div className="flex items-center gap-1.5">
                    <span className="shrink-0 font-mono text-[0.78125rem] text-muted-foreground">{scheme}://</span>
                    <input
                      aria-label="好きな名前の URL"
                      value={hostName}
                      spellCheck={false}
                      placeholder="好きな名前"
                      onChange={(event) => setHostName(event.target.value.toLowerCase())}
                      className={cn(inputClass, 'h-8 min-w-0 font-mono text-[0.8125rem]')}
                    />
                  </div>
                  <p className="mt-1 truncate font-mono text-[0.78125rem] text-muted-foreground">{suffix}</p>
                  {hostError && <p className="mt-1.5 text-[0.8125rem] text-danger">{hostError}</p>}
                </div>
              )}
              {publish && !publishes && <p className="text-[0.78125rem] text-muted-foreground">公開するには、ポートを入れてください。</p>}
            </div>
          </div>

          <div>
            <p className="mb-2 text-[0.84375rem] font-medium">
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
            <p className="mb-2 text-[0.84375rem] font-medium">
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
                    onChange={(event) => setEnvs((prev) => prev.map((item, indexItem) => (indexItem === index ? { ...env, name: event.target.value } : item)))}
                    className={cn(inputClass, 'font-mono text-[0.8125rem]', env.name !== '' && !ENV_NAME.test(env.name.trim()) && 'border-danger')}
                  />
                  <input
                    aria-label={`環境変数の値 ${index + 1}`}
                    value={env.value}
                    spellCheck={false}
                    placeholder="値"
                    onChange={(event) => setEnvs((prev) => prev.map((item, indexItem) => (indexItem === index ? { ...env, value: event.target.value } : item)))}
                    className={cn(inputClass, 'font-mono text-[0.8125rem]')}
                  />
                  <button
                    type="button"
                    aria-label="この環境変数を外す"
                    onClick={() => setEnvs((prev) => prev.filter((_, indexItem) => indexItem !== index))}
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

        {failure && (
          <p role="alert" className="mt-3 text-[0.84375rem] text-danger">
            {created ? 'ワークロードは作れましたが、公開 URL を作れませんでした。' : ''}
            {failure}
          </p>
        )}

        <div className="mt-4 flex flex-wrap items-center justify-between gap-2">
          <Link
            href={`/projects/${projectId}/add`}
            className="text-[0.84375rem] font-medium text-muted-foreground hover:text-foreground"
          >
            戻る
          </Link>
          <Button type="submit" variant="primary" size="lg" disabled={submitting}>
            {submitting && <LoaderCircle className="size-4 ls-spin" aria-hidden />}
            {submitting ? '追加しています...' : 'この内容で追加する'}
          </Button>
        </div>
      </form>

    </div>
  )
}
