import { ArrowLeft, Check, Eye, EyeOff, LoaderCircle, RefreshCw } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams, useRouter, useSearchParams } from '@/lib/router'
import { useState } from 'react'
import { CopyButton, Field, Select, Toggle } from '@/components/launchs/controls'
import { EmptyState, Mono, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { api, errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { ALIAS_PATTERN } from '@/api/routes'
import { useAuthConfig, useHostSuffix } from '@/api/session'
import type { ApplyStep, Route, Service, TemplateApply, TemplateApplyValues, TemplateDetail, TemplateOverrides, TemplateVariable, Workload } from '@/api/types'
import { cn, formatSize, randomSuffix } from '@/lib/utils'

const PATTERNS_HINT = '使えない文字か、形が合いません。'

export default function TemplateConfirmPage() {
  const params = useParams<{ id: string; tid: string }>()
  const projectId = params.id as string
  const tid = params.tid as string
  const router = useRouter()
  const base = `/projects/${projectId}`
  // 適用の番号は URL に持つ。再読み込みしても、進み具合の画面に戻れる。
  const applyId = useSearchParams().get('apply') ?? ''
  const refresh = useRefresh(projectId)
  const suffix = useHostSuffix()
  const scheme = useAuthConfig().data?.url_scheme ?? 'https'
  const { data: detail, error } = useApi<TemplateDetail>('/templates/' + tid, { refreshInterval: 0 })
  const routes = useApi<{ items: Route[] }>(base + '/routes').data?.items ?? []

  const [values, setValues] = useState<Record<string, string>>({})
  const [own, setOwn] = useState<Record<string, boolean>>({})
  const [nameInput, setNameInput] = useState<string | null>(null)
  const [randomPart, setRandomPart] = useState(() => randomSuffix(4))
  const [sizes, setSizes] = useState<Record<string, { cpu: number; memory_mb: number }>>({})
  const [volumeSizes, setVolumeSizes] = useState<Record<string, number>>({})
  const [touched, setTouched] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [failure, setFailure] = useState('')

  if (!detail) {
    return (
      <div className="mx-auto max-w-[760px] px-4 py-10 lg:px-6">
        <EmptyState title={error ? errorText(error) : '読み込んでいます...'} />
      </div>
    )
  }

  const hostName = nameInput ?? `${detail.id}-${randomPart}`
  const valueOf = (variable: TemplateVariable) => values[variable.name] ?? variable.default ?? ''
  // 自動で作れるパスワードは、自分で決めると選んだときだけ送る。
  const generatedOf = (variable: TemplateVariable) => variable.type === 'password' && variable.generate && !own[variable.name]

  function variableError(variable: TemplateVariable): string {
    const value = valueOf(variable)
    if (generatedOf(variable)) return ''
    if (variable.type === 'string') {
      if (value.trim() === '') return '入れてください。'
      if (variable.pattern && !new RegExp(variable.pattern).test(value)) return PATTERNS_HINT
      if (variable.min_length && value.length < variable.min_length) return `${variable.min_length} 文字以上で入れてください。`
      if (variable.max_length && value.length > variable.max_length) return `${variable.max_length} 文字までにしてください。`
    }
    if (variable.type === 'integer') {
      const num = Number(value)
      if (value.trim() === '' || !Number.isInteger(num)) return '数字で入れてください。'
      if (variable.min !== undefined && num < variable.min) return `${variable.min} 以上にしてください。`
      if (variable.max !== undefined && num > variable.max) return `${variable.max} 以下にしてください。`
    }
    if (variable.type === 'password' && value.length < (variable.min_length ?? 12)) return `${variable.min_length ?? 12} 文字以上で入れてください。`
    return ''
  }

  const nameError = !detail.needs_name
    ? ''
    : !ALIAS_PATTERN.test(hostName)
      ? '小文字の英数字とハイフンで入れてください(先頭と末尾はハイフン以外)。'
      : !applyId && routes.some((route) => route.name === hostName)
        ? 'この名前はすでに使われています。'
        : ''
  const volumeError = detail.volumes.some((volume) => {
    const size = volumeSizes[volume.name] ?? volume.size_mb
    return !Number.isInteger(size) || size % 1024 !== 0 || size < 1024
  })
  const hasErrors = Boolean(nameError) || volumeError || detail.variables.some((variable) => variableError(variable) !== '')

  async function submit() {
    if (!detail) return
    setTouched(true)
    if (hasErrors || submitting) return
    setSubmitting(true)
    setFailure('')
    // 既定から変えたところだけを送る。
    const overrides: TemplateOverrides = { workloads: {}, volumes: {} }
    for (const workload of detail.workloads) {
      const size = sizes[workload.name]
      if (size && (size.cpu !== workload.cpu || size.memory_mb !== workload.memory_mb)) overrides.workloads[workload.name] = size
    }
    for (const volume of detail.volumes) {
      const size = volumeSizes[volume.name]
      if (size !== undefined && size !== volume.size_mb) overrides.volumes[volume.name] = { size_mb: size }
    }
    const send = Object.fromEntries(detail.variables.filter((variable) => !generatedOf(variable)).map((variable) => [variable.name, valueOf(variable)]))
    try {
      const apply = await api.post<TemplateApply>(base + '/template-applies', {
        template_id: detail.id,
        ...(detail.needs_name ? { name: hostName } : {}),
        values: send,
        overrides,
      })
      await refresh()
      router.push(`${base}/add/template/${detail.id}?apply=${apply.id}`)
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setSubmitting(false)
  }

  return (
    <div className="mx-auto max-w-[860px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        テンプレートを選び直す
      </Link>

      {applyId ? (
        <TemplateProgress projectId={projectId} template={detail} applyId={applyId} />
      ) : (
        <>
          <h1 className="text-[22px] leading-tight font-semibold tracking-tight">{detail.name} を追加します</h1>
          <p className="mt-1.5 max-w-2xl text-[13px] leading-relaxed text-muted-foreground">
            {detail.description} このまま追加できます。あとから大きさや環境変数は変えられます。
          </p>

          <div className="mt-5 space-y-4">
            {detail.needs_name && (
              <section className="rounded-card border border-line bg-surface p-4 shadow-card">
                <h2 className="mb-2 text-[13.5px] font-semibold tracking-tight">公開 URL</h2>
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="font-mono text-[12px] text-muted-foreground">{scheme}://</span>
                  <input
                    aria-label="公開 URL の名前"
                    value={hostName}
                    spellCheck={false}
                    onChange={(event) => setNameInput(event.target.value.trim().toLowerCase())}
                    className={cn(inputClass, 'max-w-[220px] font-mono text-[12.5px]')}
                  />
                  <span className="font-mono text-[12px] text-muted-foreground">{suffix}</span>
                  <Button
                    variant="ghost"
                    size="xs"
                    onClick={() => {
                      setRandomPart(randomSuffix(4))
                      setNameInput(null)
                    }}
                  >
                    <RefreshCw className="size-3" aria-hidden />
                    別の名前にする
                  </Button>
                </div>
                {nameError && <p className="mt-1.5 text-[12px] text-danger">{nameError}</p>}
              </section>
            )}

            <section className="rounded-card border border-line bg-surface p-4 shadow-card">
              <h2 className="mb-3 text-[13.5px] font-semibold tracking-tight">{detail.name} の質問</h2>
              <div className="space-y-3.5">
                {detail.variables.map((variable) => (
                  <Field key={variable.name} label={variable.label} htmlFor={`var-${variable.name}`} error={touched ? variableError(variable) : ''}>
                    {variable.type === 'boolean' ? (
                      <label className="flex items-center gap-2 text-[12.5px] text-muted-foreground">
                        <Toggle
                          checked={valueOf(variable) === 'true'}
                          onChange={(checked) => setValues((prev) => ({ ...prev, [variable.name]: String(checked) }))}
                          label={variable.label}
                        />
                        {valueOf(variable) === 'true' ? 'はい' : 'いいえ'}
                      </label>
                    ) : variable.type === 'choice' ? (
                      <Select
                        id={`var-${variable.name}`}
                        value={valueOf(variable)}
                        onChange={(event) => setValues((prev) => ({ ...prev, [variable.name]: event.target.value }))}
                      >
                        {variable.options?.map((option) => (
                          <option key={option.value} value={option.value}>
                            {option.label}
                          </option>
                        ))}
                      </Select>
                    ) : variable.type === 'password' ? (
                      <div className="space-y-2">
                        {variable.generate && (
                          <div className="flex flex-wrap gap-1.5">
                            {[false, true].map((mine) => (
                              <button
                                key={String(mine)}
                                type="button"
                                aria-pressed={Boolean(own[variable.name]) === mine}
                                onClick={() => setOwn((prev) => ({ ...prev, [variable.name]: mine }))}
                                className={cn(
                                  'h-7 rounded-lg border px-2.5 text-[12.5px] font-medium transition-colors',
                                  Boolean(own[variable.name]) === mine ? 'border-accent bg-accent-soft text-accent' : 'border-line bg-surface text-muted-foreground',
                                )}
                              >
                                {mine ? '自分で決める' : '自動で作る'}
                              </button>
                            ))}
                          </div>
                        )}
                        {generatedOf(variable) ? (
                          <p className="text-[11.5px] text-muted-foreground">追加が終わった画面で、作ったパスワードを確かめられます。</p>
                        ) : (
                          <input
                            id={`var-${variable.name}`}
                            type="password"
                            value={values[variable.name] ?? ''}
                            autoComplete="new-password"
                            onChange={(event) => setValues((prev) => ({ ...prev, [variable.name]: event.target.value }))}
                            className={inputClass}
                          />
                        )}
                      </div>
                    ) : (
                      <input
                        id={`var-${variable.name}`}
                        type={variable.type === 'integer' ? 'number' : 'text'}
                        value={valueOf(variable)}
                        onChange={(event) => setValues((prev) => ({ ...prev, [variable.name]: event.target.value }))}
                        className={cn(inputClass, variable.type === 'integer' && 'tnum')}
                      />
                    )}
                  </Field>
                ))}
              </div>
            </section>

            <details className="rounded-card border border-line bg-surface p-4 shadow-card">
              <summary className="cursor-pointer text-[13.5px] font-semibold tracking-tight">詳しい設定（大きさ・ボリューム）</summary>
              <div className="mt-3 space-y-3">
                {detail.workloads.map((workload) => {
                  const size = sizes[workload.name]
                  return (
                    <div key={workload.name} className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-line bg-inset px-3 py-2">
                      <Mono className="font-medium">{workload.name}</Mono>
                      <span className="flex items-center gap-2 text-[12px] text-muted-foreground">
                        {size && formatSize(size.cpu, size.memory_mb)}
                        <Select
                          aria-label={`${workload.name} の大きさ`}
                          value={`${size?.cpu}/${size?.memory_mb}`}
                          className="w-[184px] [&_select]:h-7 [&_select]:text-[12px]"
                          onChange={(event) => {
                            const [cpu, memory_mb] = event.target.value.split('/').map(Number)
                            setSizes((prev) => ({ ...prev, [workload.name]: { cpu, memory_mb } }))
                          }}
                        >
                          {[
                            [0.25, 256],
                            [0.5, 512],
                            [1, 1024],
                            [1, 2048],
                            [2, 4096],
                          ].map(([cpu, memory]) => (
                            <option key={`${cpu}/${memory}`} value={`${cpu}/${memory}`}>
                              {cpu} コア / {memory} MB
                            </option>
                          ))}
                        </Select>
                      </span>
                    </div>
                  )
                })}
                {detail.volumes.map((volume) => (
                  <div key={volume.name} className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-line bg-inset px-3 py-2">
                    <Mono className="font-medium">{volume.name}</Mono>
                    <input
                      aria-label={`${volume.name} の容量（MB）`}
                      type="number"
                      inputMode="numeric"
                      value={volumeSizes[volume.name] ?? volume.size_mb}
                      onChange={(event) => setVolumeSizes((prev) => ({ ...prev, [volume.name]: Number(event.target.value) }))}
                      className={cn(inputClass, 'h-7 w-[120px] tnum')}
                    />
                  </div>
                ))}
              </div>
            </details>

            <section>
              <h2 className="mb-2 text-[13.5px] font-semibold tracking-tight">作るもの</h2>
              <TableWrap>
                <table>
                  <thead>
                    <tr>
                      <Th className="w-[120px]">種類</Th>
                      <Th>名前</Th>
                    </tr>
                  </thead>
                  <tbody>
                    {detail.workloads.map((width) => (
                      <tr key={`wl-${width.name}`} className="border-t border-line">
                        <Td className="text-[12.5px]">ワークロード</Td>
                        <Td>
                          <Mono className="font-medium">{width.name}</Mono>
                          {width.database && <span className="ml-2 rounded-md bg-subtle px-1.5 py-px text-[10.5px] text-muted-foreground">データベース</span>}
                        </Td>
                      </tr>
                    ))}
                    {detail.volumes.map((value) => (
                      <tr key={`vol-${value.name}`} className="border-t border-line">
                        <Td className="text-[12.5px]">ボリューム</Td>
                        <Td>
                          <Mono className="font-medium">{value.name}</Mono>
                          <span className="ml-2 text-[11.5px] text-muted-foreground tnum">{volumeSizes[value.name] ?? value.size_mb} MB</span>
                        </Td>
                      </tr>
                    ))}
                    {detail.workloads
                      .filter((width) => detail.needs_name && width.ports.some((port) => port.protocol === 'http'))
                      .slice(0, 1)
                      .map((width) => (
                        <tr key={`route-${width.name}`} className="border-t border-line">
                          <Td className="text-[12.5px]">公開 URL</Td>
                          <Td>
                            <Mono className="font-medium">{hostName + suffix}</Mono>
                            <span className="ml-2 text-[11.5px] text-muted-foreground">→ {width.name}</span>
                          </Td>
                        </tr>
                      ))}
                  </tbody>
                </table>
              </TableWrap>
            </section>
          </div>

          {failure && (
            <p role="alert" className="mt-4 text-[12.5px] text-danger">
              {failure}
            </p>
          )}

          <div className="mt-5 flex flex-wrap items-center justify-between gap-2">
            <Link href={`/projects/${projectId}/add`} className="text-[12.5px] font-medium text-muted-foreground hover:text-foreground">
              戻る
            </Link>
            <Button variant="primary" size="lg" disabled={submitting} onClick={() => void submit()}>
              {submitting && <LoaderCircle className="size-4 ls-spin" aria-hidden />}
              この内容で追加する
            </Button>
          </div>
        </>
      )}
    </div>
  )
}

const STEP_TEXT: Record<ApplyStep['kind'], { group: string; text: (name: string) => string }> = {
  volume: { group: '準備', text: (name) => `ボリューム ${name} を作る` },
  workload: { group: '起動', text: (name) => `${name} を起動する` },
  route: { group: 'ネットワーク', text: (name) => `公開 URL をつなぐ(${name})` },
}

/** 適用の進み具合と、終わった画面 */
function TemplateProgress({ projectId, template, applyId }: { projectId: string; template: TemplateDetail; applyId: string }) {
  const router = useRouter()
  const base = `/projects/${projectId}`
  const scheme = useAuthConfig().data?.url_scheme ?? 'https'
  const suffix = useHostSuffix()
  const { data: apply, error } = useApi<TemplateApply>(`${base}/template-applies/${applyId}`, { refreshInterval: 2000 })
  // 適用の記録は「作り終えた」時点で成功になる。コンテナが受け付けられるまでは URL がつながらないので、
  // 作ったワークロードが全部動き始めるまで、完了と言わない。
  const created = apply?.status === 'succeeded'
  const workloads = useApi<{ items: Workload[] }>(created ? base + '/workloads' : null, { refreshInterval: 2000 }).data?.items
  const starting = (apply?.steps ?? [])
    .filter((step) => step.kind === 'workload' && step.resource_id)
    .filter((step) => {
      const workload = workloads?.find((item) => item.id === step.resource_id)
      return !workload || (workload.ready_count === 0 && workload.status !== 'stopped')
    })
  const finished = created && Boolean(workloads) && starting.length === 0
  const applied = useApi<TemplateApplyValues>(finished ? `${base}/template-applies/${applyId}/values` : null, { refreshInterval: 0 }).data
  const services = useApi<{ items: Service[] }>(finished ? base + '/services' : null, { refreshInterval: 0 }).data?.items ?? []
  const [showPasswords, setShowPasswords] = useState(false)

  if (!apply) {
    return <EmptyState title={error ? errorText(error) : '読み込んでいます...'} />
  }

  if (!finished) {
    const failed = apply.status === 'failed'
    const waiting = new Set(starting.map((step) => step.resource_id))
    const steps = apply.steps.map((step) =>
      created && step.kind === 'workload' && (!workloads || waiting.has(step.resource_id)) ? { ...step, status: 'running' as const } : step,
    )
    const done = steps.filter((step) => step.status === 'done').length
    return (
      <div className="rounded-card border border-line bg-surface p-5 shadow-card">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h1 className="text-[20px] font-semibold tracking-tight">{failed ? '途中で止まりました' : 'プロビジョニングしています'}</h1>
            <p className="mt-1 text-[12.5px] text-muted-foreground">
              {failed ? apply.error || '理由は分かりません。' : '受け付けられるようになるまで、少し時間がかかります。'}
            </p>
          </div>
          <p className="text-[26px] leading-none font-semibold tnum">
            {done}
            <span className="text-[16px] text-muted-foreground"> / {steps.length}</span>
          </p>
        </div>
        <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-subtle">
          <div className="h-full rounded-full bg-accent transition-[width] duration-500" style={{ width: `${(done / Math.max(1, steps.length)) * 100}%` }} />
        </div>
        <ul className="mt-4 space-y-1">
          {steps.map((step) => (
            <li key={step.kind + step.name} className="flex items-center gap-2 rounded-lg border border-line bg-inset px-2.5 py-1.5 text-[12.5px]">
              {step.status === 'done' ? (
                <Check className="size-3.5 text-success" aria-hidden />
              ) : step.status === 'running' && !failed ? (
                <LoaderCircle className="size-3.5 ls-spin text-accent" aria-hidden />
              ) : (
                <span className="size-3.5 rounded-full border border-line-strong" aria-hidden />
              )}
              <span className="flex-1">{STEP_TEXT[step.kind].text(step.name)}</span>
              <span className="text-[11.5px] text-muted-foreground">
                {step.status === 'done' ? '終わりました' : step.status === 'failed' ? '失敗しました' : step.status === 'running' && !failed ? '実行中' : '待っています'}
              </span>
            </li>
          ))}
        </ul>
        {failed ? (
          <p className="mt-4 text-[12.5px] leading-relaxed text-muted-foreground">
            できたものは残っています。<Link href={base + '/workloads'} className="text-accent underline">ワークロードの一覧</Link>で確かめてください。
          </p>
        ) : (
          <p className="mt-4 text-[11.5px] text-muted-foreground">この画面を閉じても、準備は続きます。うまく進まないときは、ワークロードのログを確かめてください。</p>
        )}
      </div>
    )
  }

  const url = template.needs_name ? `${scheme}://${apply.name}${suffix}` : ''
  const ids = new Set(apply.steps.filter((step) => step.kind === 'workload').map((step) => step.resource_id))
  const addresses = services.filter((service) => ids.has(service.workload_id))
  const passwords = template.variables.filter((variable) => variable.type === 'password' && applied?.values[variable.name])
  return (
    <div className="space-y-4">
      <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
        <h1 className="flex items-center gap-2 text-[20px] font-semibold tracking-tight">
          <Check className="size-5 text-success" aria-hidden />
          追加が終わりました
        </h1>
        <p className="mt-1 text-[12.5px] text-muted-foreground">{template.name} を用意しました。すぐに使い始められます。</p>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        {url && (
          <div className="rounded-card border border-line bg-surface p-4 shadow-card">
            <p className="text-[11.5px] text-muted-foreground">公開 URL</p>
            <div className="mt-1.5 flex items-center gap-1.5">
              <a href={url} target="_blank" rel="noreferrer" className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-accent hover:underline">
                {url}
              </a>
              <CopyButton value={url} />
            </div>
          </div>
        )}
        {addresses.map((service) => (
          <div key={service.workload_id + service.name} className="rounded-card border border-line bg-surface p-4 shadow-card">
            <p className="text-[11.5px] text-muted-foreground">内部の接続先({service.workload_name})</p>
            <div className="mt-1.5 flex items-center gap-1.5">
              <Mono className="min-w-0 flex-1 truncate">{service.address}</Mono>
              <CopyButton value={service.address} />
            </div>
          </div>
        ))}
      </div>

      {passwords.length > 0 && (
        <div className="rounded-card border border-line bg-surface p-4 shadow-card">
          <div className="flex items-center justify-between gap-2">
            <p className="text-[13px] font-medium">パスワード</p>
            <Button variant="ghost" size="xs" onClick={() => setShowPasswords((value) => !value)}>
              {showPasswords ? <EyeOff className="size-3.5" aria-hidden /> : <Eye className="size-3.5" aria-hidden />}
              {showPasswords ? '隠す' : '見る'}
            </Button>
          </div>
          <ul className="mt-2 space-y-1.5">
            {passwords.map((variable) => (
              <li key={variable.name} className="flex items-center gap-2 rounded-lg border border-line bg-inset px-2.5 py-1.5">
                <span className="shrink-0 text-[12px] text-muted-foreground">{variable.label}</span>
                <Mono className="min-w-0 flex-1 truncate">{showPasswords ? applied?.values[variable.name] : '••••••••••••'}</Mono>
                {showPasswords && <CopyButton value={applied?.values[variable.name] ?? ''} />}
              </li>
            ))}
          </ul>
        </div>
      )}

      {applied?.notes && <p className="text-[12.5px] leading-relaxed whitespace-pre-wrap text-muted-foreground">{applied.notes}</p>}

      <div className="flex flex-wrap items-center gap-2">
        <Link href={`${base}/workloads`} className={buttonClass('primary', 'md')}>
          ワークロードの一覧を見る
        </Link>
        <Link href={base} className={buttonClass('outline', 'md')}>
          構成図を見る
        </Link>
        <Button variant="ghost" size="md" onClick={() => router.push(`${base}/add`)}>
          続けて追加する
        </Button>
      </div>
    </div>
  )
}
