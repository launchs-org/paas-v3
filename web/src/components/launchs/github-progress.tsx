import { Check, ExternalLink, LoaderCircle, RotateCw, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { useEffect, useMemo, useState } from 'react'
import { CopyButton, TermLink } from '@/components/launchs/controls'
import { Callout, Mono } from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { DOMAIN_SUFFIX } from '@/lib/mock'
import { cn } from '@/lib/utils'

export type ProgressInitial = 'building' | 'failed' | 'starting-failed' | 'live'

type Mode = 'running' | 'build-failed' | 'start-failed' | 'live' | 'spec-done'

const BUILD_STEPS = [
  'ビルドする場所を用意する',
  'コードを取り出す',
  'イメージの置き場所にログインする',
  'イメージを組み立てる',
  'イメージを置く',
  '終わったことを知らせる',
]

const BUILD_FAILED_INDEX = 3

function StepMark({ status }: { status: 'done' | 'running' | 'pending' | 'failed' }) {
  if (status === 'done') return <Check className="size-3.5 shrink-0 text-success" aria-hidden />
  if (status === 'running') return <LoaderCircle className="size-3.5 shrink-0 ls-spin text-accent" aria-hidden />
  if (status === 'failed') return <X className="size-3.5 shrink-0 text-danger" aria-hidden />
  return <span className="size-3.5 shrink-0 rounded-full border border-line-strong" aria-hidden />
}

function stepStatusLabel(status: 'done' | 'running' | 'pending' | 'failed', isStart: boolean, isFirst: boolean) {
  if (status === 'done') return '終わりました'
  if (status === 'failed') return '失敗しました'
  if (status === 'running') return isStart ? '受け付けられるようになるのを待っています' : '実行中'
  return isFirst ? 'GitHub が始めるのを待っています' : '待っています'
}

export function GithubProgress({
  projectId,
  name,
  repository,
  branch,
  publish,
  hostName,
  runMode = 'workload',
  initialState = 'building',
  onPhaseChange,
}: {
  projectId: string
  name: string
  repository: string
  branch: string
  publish: boolean
  hostName: string
  runMode?: 'workload' | 'job' | 'spec'
  initialState?: ProgressInitial
  onPhaseChange?: (phase: 'preparing' | 'done') => void
}) {
  const startsWorkload = runMode === 'workload'
  const steps = useMemo(
    () => [...BUILD_STEPS, ...(startsWorkload ? [`${name} を起動する`] : [])],
    [name, startsWorkload],
  )
  const total = steps.length
  const startIndex = BUILD_STEPS.length

  const [mode, setMode] = useState<Mode>(() => {
    if (initialState === 'failed') return 'build-failed'
    if (initialState === 'starting-failed') return 'start-failed'
    if (initialState === 'live') return 'live'
    return 'running'
  })
  const [done, setDone] = useState(() => {
    if (initialState === 'live') return total
    if (initialState === 'starting-failed') return startIndex
    if (initialState === 'failed') return BUILD_FAILED_INDEX
    return 0
  })

  /* 準備の進みを 1 つずつ進める */
  useEffect(() => {
    if (mode !== 'running') return
    const delay = done === 0 ? 600 : 720
    const timer = window.setTimeout(() => {
      setDone((value) => {
        const next = Math.min(total, value + 1)
        if (next >= total) {
          setMode(startsWorkload ? 'live' : 'spec-done')
        }
        return next
      })
    }, delay)
    return () => window.clearTimeout(timer)
  }, [mode, done, total, startsWorkload])

  useEffect(() => {
    if (mode === 'running') onPhaseChange?.('preparing')
    if (mode === 'live' || mode === 'spec-done' || mode === 'build-failed' || mode === 'start-failed') {
      onPhaseChange?.('done')
    }
  }, [mode, onPhaseChange])

  function retry() {
    setDone(0)
    setMode('running')
  }

  const failedIndex = mode === 'build-failed' ? BUILD_FAILED_INDEX : mode === 'start-failed' ? startIndex : null

  function statusOf(index: number): 'done' | 'running' | 'pending' | 'failed' {
    if (failedIndex !== null) {
      if (index < failedIndex) return 'done'
      if (index === failedIndex) return 'failed'
      return 'pending'
    }
    if (mode === 'live' || mode === 'spec-done') return 'done'
    if (index < done) return 'done'
    if (index === done) return 'running'
    return 'pending'
  }

  const live = mode === 'live'
  const specDone = mode === 'spec-done'
  const failed = failedIndex !== null

  /* -------------------------- 失敗 -------------------------- */

  if (failed) {
    const startFailed = mode === 'start-failed'
    const failedStep = steps[failedIndex ?? 0]
    const reason = startFailed
      ? 'アプリが起動してから、受け付けられるようになりませんでした。ポートの番号や起動のコマンドが合っているか確かめてください。'
      : 'Dockerfile のとおりにイメージを組み立てる途中で止まりました。必要なファイルが見つからないか、手順の書き方に誤りがあるようです。'
    const nextStep = startFailed
      ? '内容を確かめて、「もう一度やる」を押してください。'
      : 'GitHub のビルドの記録で理由を見て、コードを直して push するか、「もう一度やる」を押してください。'

    return (
      <div className="space-y-4">
        <div className="rounded-card border border-danger-border bg-danger-soft/50 p-5">
          <h1 className="text-[19px] leading-snug font-semibold tracking-tight text-balance">
            何が起きたか:{startFailed ? 'ビルドは終わりましたが、起動の準備で止まりました。' : 'ビルドに失敗しました。'}
          </h1>
          <p className="mt-1.5 text-[12.5px] text-muted-foreground">
            <Mono className="text-foreground">{name}</Mono>・<Mono>{repository}</Mono>({branch})
          </p>
          <dl className="mt-3 space-y-2 text-[12.5px] leading-relaxed">
            <div>
              <dt className="inline font-medium text-foreground">失敗した手順:</dt>
              <dd className="inline">
                <Mono>{failedStep}</Mono>
              </dd>
            </div>
            <div>
              <dt className="inline font-medium text-foreground">理由:</dt>
              <dd className="inline text-muted-foreground">{reason}</dd>
            </div>
            <div>
              <dt className="inline font-medium text-foreground">次にすること:</dt>
              <dd className="inline text-muted-foreground">{nextStep}</dd>
            </div>
          </dl>
        </div>

        {startFailed && (
          <Callout tone="warn" title="起動できないとき">
            <p>{reason}</p>
            <div className="mt-2 flex flex-wrap gap-1.5">
              <Link href={`/projects/${projectId}/logs`} className={buttonClass('outline', 'xs')}>
                ログを見る
              </Link>
              <Link href={`/projects/${projectId}/workloads`} className={buttonClass('outline', 'xs')}>
                ポートを確かめる
              </Link>
            </div>
          </Callout>
        )}

        <div className="rounded-card border border-line bg-surface p-4 shadow-card">
          <h2 className="mb-2 text-[12px] font-semibold tracking-wide text-muted-foreground">手順の一覧</h2>
          <ul className="space-y-1.5">
            {steps.map((step, index) => {
              const status = statusOf(index)
              const isStart = index >= startIndex
              return (
                <li
                  key={step}
                  className={cn(
                    'flex items-center gap-2.5 rounded-lg border px-2.5 py-1.5 text-[12.5px]',
                    status === 'failed' ? 'border-danger-border bg-danger-soft/40' : 'border-line bg-inset/60',
                  )}
                >
                  <StepMark status={status} />
                  <span className={cn('min-w-0 flex-1', status === 'pending' ? 'text-muted-foreground' : 'text-foreground')}>{step}</span>
                  <span
                    className={cn(
                      'text-[11.5px] font-medium',
                      status === 'done'
                        ? 'text-success'
                        : status === 'failed'
                          ? 'text-danger'
                          : status === 'running'
                            ? 'text-accent'
                            : 'text-muted-foreground',
                    )}
                  >
                    {stepStatusLabel(status, isStart, index === 0)}
                  </span>
                </li>
              )
            })}
          </ul>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button variant="primary" size="md" onClick={retry}>
            <RotateCw className="size-3.5" aria-hidden />
            もう一度やる
          </Button>
          <a href="#build-log" className={buttonClass('outline', 'md')}>
            GitHub のビルドの記録を開く
            <ExternalLink className="size-3.5" aria-hidden />
          </a>
          <Link href={`/projects/${projectId}/add`} className={buttonClass('ghost', 'md')}>
            追加の最初に戻る
          </Link>
        </div>
      </div>
    )
  }

  /* -------------------------- 完了(起動した) -------------------------- */

  if (live) {
    const publicUrl = `https://${hostName}-run.${DOMAIN_SUFFIX}`
    const internalAddress = `${name}.attendance.cluster.local:3000`
    const detailUrl = `https://app.${DOMAIN_SUFFIX}/projects/${projectId}/workloads/${name}`
    return (
      <div className="space-y-4">
        <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
          <h1 className="flex items-center gap-2 text-[20px] leading-tight font-semibold tracking-tight">
            <Check className="size-5 shrink-0 text-success" aria-hidden />
            追加が終わりました
          </h1>
          <p className="mt-1.5 flex flex-wrap items-center gap-x-1.5 text-[12.5px] text-muted-foreground">
            <Mono className="text-foreground">{name}</Mono>
            <span aria-hidden>・</span>
            <Mono>{repository}</Mono>
            <span>({branch})</span>
          </p>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-[12px]">
            <TermLink term="公開 URL">公開 URL</TermLink>
            <TermLink term="内部の名前と IP">内部の名前</TermLink>
          </div>
        </div>

        <div className="grid gap-3 md:grid-cols-2">
          <div className="rounded-card border border-line bg-surface p-4 shadow-card">
            <p className="text-[11.5px] font-medium text-muted-foreground">公開 URL</p>
            {publish ? (
              <div className="mt-1.5 flex items-center gap-1.5">
                <a
                  href={publicUrl}
                  target="_blank"
                  rel="noreferrer"
                  className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-accent hover:underline"
                >
                  {publicUrl}
                </a>
                <CopyButton value={publicUrl} />
              </div>
            ) : (
              <p className="mt-1.5 text-[12.5px] text-muted-foreground">外には公開していません。</p>
            )}
          </div>
          <div className="rounded-card border border-line bg-surface p-4 shadow-card">
            <p className="text-[11.5px] font-medium text-muted-foreground">内部の接続先</p>
            <p className="mt-1.5 text-[12px] font-medium text-foreground">
              <Mono>{name}</Mono>
            </p>
            <div className="mt-1 flex items-center gap-1.5">
              <Mono className="min-w-0 flex-1 truncate text-muted-foreground">{internalAddress}</Mono>
              <CopyButton value={internalAddress} />
            </div>
            <p className="mt-1 text-[11.5px] text-muted-foreground">TCP</p>
          </div>
        </div>

        <div className="rounded-card border border-line bg-surface p-4 shadow-card">
          <p className="text-[11.5px] font-medium text-muted-foreground">プロジェクトの詳細 URL(自分用。ログインが必要です)</p>
          <div className="mt-1.5 flex items-center gap-1.5">
            <Mono className="min-w-0 flex-1 truncate">{detailUrl}</Mono>
            <CopyButton value={detailUrl} />
          </div>
        </div>

        <div className="rounded-card border border-line bg-surface p-4 shadow-card">
          <p className="text-[13px] font-medium text-foreground">GitHub と結び付いています</p>
          <p className="mt-1 text-[12.5px] leading-relaxed text-muted-foreground">
            <Mono>{repository}</Mono>(ブランチ <Mono>{branch}</Mono>)に push すると、自動で新しい版に入れ替わります。
          </p>
          <p className="mt-1 text-[12.5px] text-muted-foreground">
            反映した commit: <Mono>9f2c1ab</Mono>
          </p>
          <div className="mt-2.5 flex flex-wrap gap-1.5">
            <Button variant="outline" size="xs">
              自動更新を止める
            </Button>
            <Button variant="ghost" size="xs" className="text-danger hover:bg-danger-soft hover:text-danger">
              結び付けを解除する
            </Button>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Link href={`/projects/${projectId}/workloads/wl-web`} className={buttonClass('primary', 'md')}>
            ワークロードを開く
          </Link>
          <Link href={`/projects/${projectId}/workloads`} className={buttonClass('outline', 'md')}>
            ワークロードの一覧を見る
          </Link>
        </div>
      </div>
    )
  }

  /* -------------------------- 完了(起動しない) -------------------------- */

  if (specDone) {
    return (
      <div className="space-y-4">
        <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
          <h1 className="flex items-center gap-2 text-[20px] leading-tight font-semibold tracking-tight">
            <Check className="size-5 shrink-0 text-success" aria-hidden />
            spec ができました
          </h1>
          <p className="mt-1.5 text-[12.5px] leading-relaxed text-muted-foreground">
            push するたびに、spec が新しい版になります。起動は spec の画面から、ジョブはジョブの画面から行います。
          </p>
          <p className="mt-1.5 flex flex-wrap items-center gap-x-1.5 text-[12.5px] text-muted-foreground">
            <Mono className="text-foreground">{name}</Mono>
            <span aria-hidden>・</span>
            <Mono>{repository}</Mono>
            <span>({branch})</span>
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Link href={`/projects/${projectId}/specs`} className={buttonClass('primary', 'md')}>
            spec を開く
          </Link>
          <Link href={`/projects/${projectId}/jobs`} className={buttonClass('outline', 'md')}>
            ジョブを開く
          </Link>
        </div>
      </div>
    )
  }

  /* -------------------------- 準備中 -------------------------- */

  const heading = done >= startIndex && startsWorkload ? '起動しています' : 'ビルドしています'
  const doneCount = Math.min(done, total)

  return (
    <div className="rounded-card border border-line bg-surface p-5 shadow-card">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-[21px] leading-tight font-semibold tracking-tight">{heading}</h1>
          <p className="mt-1.5 flex flex-wrap items-center gap-x-1.5 text-[12.5px] text-muted-foreground">
            <Mono className="text-foreground">{name}</Mono>
            <span aria-hidden>・</span>
            <Mono>{repository}</Mono>
            <span>({branch})</span>
          </p>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-[12px]">
            <TermLink term="コンテナ">コンテナ</TermLink>
            <TermLink term="プロビジョニング">プロビジョニング</TermLink>
          </div>
        </div>
        <div className="shrink-0 text-right">
          <p className="text-[11.5px] text-muted-foreground">済み / 全部</p>
          <p className="tnum text-[30px] leading-none font-semibold tracking-tight">
            {doneCount}
            <span className="text-[16px] font-medium text-muted-foreground"> / {total}</span>
          </p>
        </div>
      </div>

      <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-subtle">
        <div
          className="h-full rounded-full bg-accent transition-[width] duration-700"
          style={{ width: `${(doneCount / total) * 100}%` }}
        />
      </div>

      <div className="mt-4 space-y-4">
        <section>
          <h2 className="mb-1.5 text-[11.5px] font-semibold tracking-wide text-muted-foreground">ビルド</h2>
          <ul className="space-y-1.5">
            {BUILD_STEPS.map((step, index) => {
              const status = statusOf(index)
              return (
                <li
                  key={step}
                  className={cn(
                    'flex items-center gap-2.5 rounded-lg border px-2.5 py-1.5 text-[12.5px]',
                    status === 'running' ? 'border-accent bg-accent-soft/60' : 'border-line bg-inset/60',
                  )}
                >
                  <StepMark status={status} />
                  <span className={cn('min-w-0 flex-1', status === 'pending' ? 'text-muted-foreground' : 'text-foreground')}>
                    {step}
                  </span>
                  <span
                    className={cn(
                      'text-[11.5px] font-medium',
                      status === 'done'
                        ? 'text-success'
                        : status === 'running'
                          ? 'text-accent'
                          : status === 'failed'
                            ? 'text-danger'
                            : 'text-muted-foreground',
                    )}
                  >
                    {stepStatusLabel(status, false, index === 0)}
                  </span>
                </li>
              )
            })}
          </ul>
        </section>

        {startsWorkload && (
          <section>
            <h2 className="mb-1.5 text-[11.5px] font-semibold tracking-wide text-muted-foreground">起動</h2>
            <ul className="space-y-1.5">
              {steps.slice(startIndex).map((step, offset) => {
                const index = startIndex + offset
                const status = statusOf(index)
                return (
                  <li
                    key={step}
                    className={cn(
                      'flex items-center gap-2.5 rounded-lg border px-2.5 py-1.5 text-[12.5px]',
                      status === 'running' ? 'border-accent bg-accent-soft/60' : 'border-line bg-inset/60',
                    )}
                  >
                    <StepMark status={status} />
                    <span className={cn('min-w-0 flex-1', status === 'pending' ? 'text-muted-foreground' : 'text-foreground')}>
                      {step}
                    </span>
                    <span
                      className={cn(
                        'text-[11.5px] font-medium',
                        status === 'done' ? 'text-success' : status === 'running' ? 'text-accent' : 'text-muted-foreground',
                      )}
                    >
                      {stepStatusLabel(status, true, false)}
                    </span>
                  </li>
                )
              })}
            </ul>
          </section>
        )}
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-3">
        <a
          href="#build-log"
          className="inline-flex items-center gap-1 text-[12.5px] font-medium text-accent underline-offset-4 hover:underline"
        >
          GitHub のビルドの記録を開く
          <ExternalLink className="size-3.5" aria-hidden />
        </a>
        <span className="text-[11.5px] text-muted-foreground">この画面を閉じても、準備は続きます。</span>
      </div>
    </div>
  )
}
