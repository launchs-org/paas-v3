import { ArrowLeft, Check, Eye, EyeOff, LoaderCircle, RefreshCw } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams, useRouter } from '@/lib/router'
import { useEffect, useMemo, useState } from 'react'
import { CopyButton, Field, Select, Toggle } from '@/components/launchs/controls'
import { EmptyState, Mono, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { DOMAIN_SUFFIX, templateDetail } from '@/lib/mock'
import type { TemplateVariable } from '@/lib/types'
import { cn, formatSize, randomSuffix } from '@/lib/utils'

type Stage = 'confirm' | 'applying' | 'done'

const STEPS = ['選ぶ', '確かめる', '準備中', '追加完了']

function randomPassword(length: number) {
  const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789'
  let out = ''
  for (let i = 0; i < length; i += 1) out += chars[Math.floor(Math.random() * chars.length)]
  return out
}

export default function TemplateConfirmPage() {
  const params = useParams<{ id: string; tid: string }>()
  const router = useRouter()
  const projectId = params?.id ?? 'prj-attendance'
  const tid = params?.tid ?? ''
  const detail = useMemo(() => templateDetail(tid), [tid])

  const [stage, setStage] = useState<Stage>('confirm')
  const [values, setValues] = useState<Record<string, string>>({})
  const [autoValues, setAutoValues] = useState<Record<string, string>>({})
  const [generated, setGenerated] = useState<Record<string, boolean>>({})
  const [hostName, setHostName] = useState(`${params?.tid ?? 'app'}-run`)
  const [sizes, setSizes] = useState<Record<string, { cpu: number; memory_mb: number }>>({})
  const [volumeSizes, setVolumeSizes] = useState<Record<string, number>>({})
  const [touched, setTouched] = useState(false)
  const [doneCount, setDoneCount] = useState(0)
  const [showPasswords, setShowPasswords] = useState(false)

  useEffect(() => {
    if (!detail) return
    const initial: Record<string, string> = {}
    const auto: Record<string, string> = {}
    const gen: Record<string, boolean> = {}
    detail.variables.forEach((variable) => {
      if (variable.type === 'password' && variable.generate) {
        auto[variable.name] = randomPassword(variable.length ?? 20)
        gen[variable.name] = true
        initial[variable.name] = ''
      } else {
        initial[variable.name] = variable.default ?? ''
        gen[variable.name] = false
      }
    })
    setValues(initial)
    setAutoValues(auto)
    setGenerated(gen)
    setSizes(Object.fromEntries(detail.workloads.map((w) => [w.name, { cpu: w.cpu, memory_mb: w.memory_mb }])))
    setVolumeSizes(Object.fromEntries(detail.volumes.map((v) => [v.name, v.size_mb])))
  }, [detail])

  const steps = useMemo(() => {
    if (!detail) return []
    const list: { group: string; name: string }[] = []
    detail.volumes.forEach((volume) => list.push({ group: '準備', name: `ボリューム ${volume.name} を作る` }))
    detail.workloads.forEach((workload) => list.push({ group: '起動', name: `${workload.name} を起動する` }))
    list.push({ group: 'ネットワーク', name: '公開 URL をつなぐ' })
    return list
  }, [detail])

  useEffect(() => {
    if (stage !== 'applying') return
    if (doneCount >= steps.length) {
      const timer = window.setTimeout(() => setStage('done'), 500)
      return () => window.clearTimeout(timer)
    }
    const timer = window.setTimeout(() => setDoneCount((n) => n + 1), 650)
    return () => window.clearTimeout(timer)
  }, [stage, doneCount, steps.length])

  if (!detail) {
    return (
      <div className="mx-auto max-w-[760px] px-4 py-10 lg:px-6">
        <EmptyState title="テンプレートが見つかりません。" description="追加の最初から選び直してください。" />
      </div>
    )
  }

  function variableError(variable: TemplateVariable): string {
    const value = values[variable.name] ?? ''
    if (generated[variable.name]) return ''
    if (variable.type === 'string') {
      if (value.trim() === '') return '入れてください。'
      if (variable.max_length && value.length > variable.max_length) return `${variable.max_length} 文字までにしてください。`
      return ''
    }
    if (variable.type === 'integer') {
      const num = Number(value)
      if (value.trim() === '' || !Number.isInteger(num)) return '数字で入れてください。'
      if (variable.min !== undefined && num < variable.min) return `${variable.min} 以上にしてください。`
      if (variable.max !== undefined && num > variable.max) return `${variable.max} 以下にしてください。`
      return ''
    }
    if (variable.type === 'password') {
      if (value.length < (variable.min_length ?? 12)) return `${variable.min_length ?? 12} 文字以上で入れてください。`
      return ''
    }
    return ''
  }

  const hasErrors = detail.variables.some((variable) => variableError(variable) !== '')
  const host = `${hostName.trim()}.${DOMAIN_SUFFIX}`
  const firstWorkload = detail.workloads[0]
  const internalAddress = firstWorkload ? `${firstWorkload.name}.attendance.cluster.local:${firstWorkload.ports[0]?.port ?? 80}` : '—'
  const stageIndex = STEPS.indexOf(stage === 'confirm' ? '確かめる' : stage === 'applying' ? '準備中' : '追加完了')

  return (
    <div className="mx-auto max-w-[860px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/add`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        テンプレートを選び直す
      </Link>

      <ol className="mb-5 flex flex-wrap items-center gap-1.5 text-[12px]">
        {STEPS.map((step, index) => (
          <li key={step} className="flex items-center gap-1.5">
            <span
              className={cn(
                'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 font-medium',
                index < stageIndex
                  ? 'border-success/30 bg-success-soft text-success'
                  : index === stageIndex
                    ? 'border-foreground bg-foreground text-background'
                    : 'border-line bg-surface text-muted-foreground',
              )}
            >
              {index < stageIndex && <Check className="size-3" aria-hidden />}
              {step}
            </span>
            {index < STEPS.length - 1 && <span className="text-faint" aria-hidden>→</span>}
          </li>
        ))}
      </ol>

      {stage === 'confirm' && (
        <>
          <h1 className="text-[22px] leading-tight font-semibold tracking-tight">{detail.name} を追加します</h1>
          <p className="mt-1.5 max-w-2xl text-[13px] leading-relaxed text-muted-foreground">
            {detail.description} このまま追加できます。あとから大きさや環境変数は変えられます。
          </p>

          <div className="mt-5 space-y-4">
            <section className="rounded-card border border-line bg-surface p-4 shadow-card">
              <h2 className="mb-2 text-[13.5px] font-semibold tracking-tight">公開 URL</h2>
              <div className="flex flex-wrap items-center gap-1.5">
                <input
                  aria-label="公開 URL の名前"
                  value={hostName}
                  spellCheck={false}
                  onChange={(e) => setHostName(e.target.value)}
                  className={cn(inputClass, 'max-w-[220px] font-mono text-[12.5px]')}
                />
                <span className="font-mono text-[12px] text-muted-foreground">.{DOMAIN_SUFFIX}</span>
                <Button
                  variant="ghost"
                  size="xs"
                  onClick={() => setHostName(`${detail.id}-${randomSuffix(4)}`)}
                >
                  <RefreshCw className="size-3" aria-hidden />
                  別の名前にする
                </Button>
              </div>
              <p className="mt-1.5 text-[11.5px] text-muted-foreground">
                この URL で外から開けるようにします（HTTP）。あとからルートの画面で変えられます。
              </p>
            </section>

            <section className="rounded-card border border-line bg-surface p-4 shadow-card">
              <h2 className="mb-3 text-[13.5px] font-semibold tracking-tight">{detail.name} の質問</h2>
              <div className="space-y-3.5">
                {detail.variables.map((variable) => (
                  <Field key={variable.name} label={variable.label} htmlFor={`var-${variable.name}`} error={touched ? variableError(variable) : ''}>
                    {variable.type === 'boolean' ? (
                      <label className="flex items-center gap-2 text-[12.5px] text-muted-foreground">
                        <Toggle
                          checked={(values[variable.name] ?? '') === 'true'}
                          onChange={(checked) => setValues((prev) => ({ ...prev, [variable.name]: String(checked) }))}
                          label={variable.label}
                        />
                        {(values[variable.name] ?? '') === 'true' ? 'はい' : 'いいえ'}
                      </label>
                    ) : variable.type === 'choice' ? (
                      <Select
                        id={`var-${variable.name}`}
                        value={values[variable.name] ?? ''}
                        onChange={(e) => setValues((prev) => ({ ...prev, [variable.name]: e.target.value }))}
                      >
                        {variable.options?.map((option) => (
                          <option key={option.value} value={option.value}>
                            {option.label}
                          </option>
                        ))}
                      </Select>
                    ) : variable.type === 'password' ? (
                      <div className="space-y-2">
                        <div className="flex flex-wrap gap-1.5">
                          <button
                            type="button"
                            aria-pressed={generated[variable.name]}
                            onClick={() => setGenerated((prev) => ({ ...prev, [variable.name]: true }))}
                            className={cn(
                              'h-7 rounded-lg border px-2.5 text-[12.5px] font-medium transition-colors',
                              generated[variable.name] ? 'border-accent bg-accent-soft text-accent' : 'border-line bg-surface text-muted-foreground',
                            )}
                          >
                            自動で作る
                          </button>
                          <button
                            type="button"
                            aria-pressed={!generated[variable.name]}
                            onClick={() => setGenerated((prev) => ({ ...prev, [variable.name]: false }))}
                            className={cn(
                              'h-7 rounded-lg border px-2.5 text-[12.5px] font-medium transition-colors',
                              !generated[variable.name] ? 'border-accent bg-accent-soft text-accent' : 'border-line bg-surface text-muted-foreground',
                            )}
                          >
                            自分で決める
                          </button>
                        </div>
                        {generated[variable.name] ? (
                          <p className="text-[11.5px] text-muted-foreground">追加が終わったあと、作ったパスワードを 1 回だけ表示します。</p>
                        ) : (
                          <input
                            id={`var-${variable.name}`}
                            type="password"
                            value={values[variable.name] ?? ''}
                            autoComplete="new-password"
                            onChange={(e) => setValues((prev) => ({ ...prev, [variable.name]: e.target.value }))}
                            className={inputClass}
                          />
                        )}
                      </div>
                    ) : (
                      <input
                        id={`var-${variable.name}`}
                        type={variable.type === 'integer' ? 'number' : 'text'}
                        value={values[variable.name] ?? ''}
                        onChange={(e) => setValues((prev) => ({ ...prev, [variable.name]: e.target.value }))}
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
                          onChange={(e) => {
                            const [cpu, memory_mb] = e.target.value.split('/').map(Number)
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
                      onChange={(e) => setVolumeSizes((prev) => ({ ...prev, [volume.name]: Number(e.target.value) }))}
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
                    {detail.workloads.map((w) => (
                      <tr key={`wl-${w.name}`} className="border-t border-line">
                        <Td className="text-[12.5px]">ワークロード</Td>
                        <Td>
                          <Mono className="font-medium">{w.name}</Mono>
                          {w.database && <span className="ml-2 rounded-md bg-subtle px-1.5 py-px text-[10.5px] text-muted-foreground">データベース</span>}
                        </Td>
                      </tr>
                    ))}
                    {detail.volumes.map((v) => (
                      <tr key={`vol-${v.name}`} className="border-t border-line">
                        <Td className="text-[12.5px]">ボリューム</Td>
                        <Td>
                          <Mono className="font-medium">{v.name}</Mono>
                          <span className="ml-2 text-[11.5px] text-muted-foreground tnum">{volumeSizes[v.name] ?? v.size_mb} MB</span>
                        </Td>
                      </tr>
                    ))}
                    {detail.workloads
                      .filter((w) => w.ports.some((p) => p.protocol === 'http'))
                      .map((w) => (
                        <tr key={`route-${w.name}`} className="border-t border-line">
                          <Td className="text-[12.5px]">公開 URL</Td>
                          <Td>
                            <Mono className="font-medium">{host}</Mono>
                            <span className="ml-2 text-[11.5px] text-muted-foreground">→ {w.name}</span>
                          </Td>
                        </tr>
                      ))}
                  </tbody>
                </table>
              </TableWrap>
            </section>
          </div>

          <div className="mt-5 flex flex-wrap items-center justify-between gap-2">
            <Link href={`/projects/${projectId}/add`} className="text-[12.5px] font-medium text-muted-foreground hover:text-foreground">
              戻る
            </Link>
            <Button
              variant="primary"
              size="lg"
              onClick={() => {
                setTouched(true)
                if (hasErrors) return
                setDoneCount(0)
                setStage('applying')
              }}
            >
              この内容で追加する
            </Button>
          </div>
        </>
      )}

      {stage === 'applying' && (
        <div className="rounded-card border border-line bg-surface p-5 shadow-card">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h1 className="text-[20px] font-semibold tracking-tight">プロビジョニングしています</h1>
              <p className="mt-1 text-[12.5px] text-muted-foreground">ボリュームやワークロードを、順番に用意しています。</p>
            </div>
            <div className="text-right">
              <p className="text-[11.5px] text-muted-foreground">済み / 全部</p>
              <p className="text-[26px] leading-none font-semibold tnum">
                {Math.min(doneCount, steps.length)}
                <span className="text-[16px] text-muted-foreground"> / {steps.length}</span>
              </p>
            </div>
          </div>

          <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-subtle">
            <div
              className="h-full rounded-full bg-accent transition-[width] duration-500"
              style={{ width: `${(Math.min(doneCount, steps.length) / Math.max(1, steps.length)) * 100}%` }}
            />
          </div>

          <div className="mt-4 space-y-3">
            {['準備', '起動', 'ネットワーク'].map((group) => {
              const items = steps.filter((step) => step.group === group)
              if (items.length === 0) return null
              return (
                <div key={group}>
                  <p className="mb-1.5 text-[11.5px] font-semibold tracking-wide text-muted-foreground">{group}</p>
                  <ul className="space-y-1">
                    {items.map((step) => {
                      const index = steps.indexOf(step)
                      const done = index < doneCount
                      const running = index === doneCount
                      return (
                        <li key={step.name} className="flex items-center gap-2 rounded-lg border border-line bg-inset px-2.5 py-1.5 text-[12.5px]">
                          {done ? (
                            <Check className="size-3.5 text-success" aria-hidden />
                          ) : running ? (
                            <LoaderCircle className="size-3.5 ls-spin text-accent" aria-hidden />
                          ) : (
                            <span className="size-3.5 rounded-full border border-line-strong" aria-hidden />
                          )}
                          <span className={cn('flex-1', done ? 'text-foreground' : running ? 'text-foreground' : 'text-muted-foreground')}>{step.name}</span>
                          <span className={cn('text-[11.5px]', done ? 'text-success' : running ? 'text-accent' : 'text-muted-foreground')}>
                            {done ? '終わりました' : running ? '実行中' : '待っています'}
                          </span>
                        </li>
                      )
                    })}
                  </ul>
                </div>
              )
            })}
          </div>

          <p className="mt-4 text-[11.5px] text-muted-foreground">この画面を閉じても、準備は続きます。</p>
        </div>
      )}

      {stage === 'done' && (
        <div className="space-y-4">
          <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
            <h1 className="flex items-center gap-2 text-[20px] font-semibold tracking-tight">
              <Check className="size-5 text-success" aria-hidden />
              追加が終わりました
            </h1>
            <p className="mt-1 text-[12.5px] text-muted-foreground">{detail.name} を用意しました。すぐに使い始められます。</p>
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="rounded-card border border-line bg-surface p-4 shadow-card">
              <p className="text-[11.5px] text-muted-foreground">公開 URL</p>
              <div className="mt-1.5 flex items-center gap-1.5">
                <Mono className="min-w-0 flex-1 truncate">https://{host}</Mono>
                <CopyButton value={`https://${host}`} />
              </div>
            </div>
            <div className="rounded-card border border-line bg-surface p-4 shadow-card">
              <p className="text-[11.5px] text-muted-foreground">内部の接続先</p>
              <div className="mt-1.5 flex items-center gap-1.5">
                <Mono className="min-w-0 flex-1 truncate">{internalAddress}</Mono>
                <CopyButton value={internalAddress} />
              </div>
            </div>
          </div>

          {Object.keys(autoValues).length > 0 && (
            <div className="rounded-card border border-line bg-surface p-4 shadow-card">
              <div className="flex items-center justify-between gap-2">
                <p className="text-[13px] font-medium">自動で作ったパスワード</p>
                <Button variant="ghost" size="xs" onClick={() => setShowPasswords((v) => !v)}>
                  {showPasswords ? <EyeOff className="size-3.5" aria-hidden /> : <Eye className="size-3.5" aria-hidden />}
                  {showPasswords ? '隠す' : '見る'}
                </Button>
              </div>
              <ul className="mt-2 space-y-1.5">
                {detail.variables
                  .filter((variable) => generated[variable.name] && autoValues[variable.name])
                  .map((variable) => (
                    <li key={variable.name} className="flex items-center gap-2 rounded-lg border border-line bg-inset px-2.5 py-1.5">
                      <Mono className="shrink-0 text-[12px] text-muted-foreground">{variable.label}</Mono>
                      <Mono className="min-w-0 flex-1 truncate">{showPasswords ? autoValues[variable.name] : '••••••••••••'}</Mono>
                      {showPasswords && <CopyButton value={autoValues[variable.name]} />}
                    </li>
                  ))}
              </ul>
              <p className="mt-2 text-[11.5px] text-muted-foreground">メモしてから、この画面を閉じてください。</p>
            </div>
          )}

          <p className="text-[12.5px] leading-relaxed text-muted-foreground">{detail.notes}</p>

          <div className="flex flex-wrap items-center gap-2">
            <Link href={`/projects/${projectId}/workloads`} className={buttonClass('primary', 'md')}>
              ワークロードの一覧を見る
            </Link>
            <Link href={`/projects/${projectId}`} className={buttonClass('outline', 'md')}>
              構成図を見る
            </Link>
            <Button variant="ghost" size="md" onClick={() => router.push(`/projects/${projectId}/add`)}>
              続けて追加する
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}
