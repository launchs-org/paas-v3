// GitHub から追加したあとの表示: ビルド中の手順、失敗の理由とやり直し、完了と URL

import { Check, ExternalLink, LoaderCircle, RotateCw, X } from 'lucide-react'
import { useState } from 'react'
import useSWR from 'swr'
import { errorText } from '@/api/client'
import { githubApi, type GithubBuildStep, type GithubLink } from '@/api/github'
import { useApi, useRefresh } from '@/api/hooks'
import type { Service, Workload } from '@/api/types'
import { CopyButton } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import { Callout, EmptyState, Mono } from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { Link, useRouter } from '@/lib/router'
import { cn } from '@/lib/utils'

type StepStatus = 'done' | 'running' | 'pending' | 'failed'

// ビルドの手順。名前は workflow(backend の workflow_template.yml)のもの。
// GitHub は始まってから手順を返すので、先に全部を並べておく。
const BUILD_STEPS = [
  { name: 'Set up job', label: 'ビルドする場所を用意する' },
  { name: 'checkout', label: 'コードを取り出す' },
  { name: 'login', label: 'イメージの置き場所にログインする' },
  { name: 'build', label: 'イメージを組み立てる' },
  { name: 'push', label: 'イメージを置く' },
  { name: 'notify', label: '終わったことを知らせる' },
]

const STATUS_TEXT: Record<StepStatus, string> = { done: '終わりました', running: '実行中', pending: '待っています', failed: '失敗しました' }

/** 手順の名前を、画面の文にする(知らない名前は、そのまま出す) */
function stepLabel(name: string): string {
  return BUILD_STEPS.find((step) => step.name === name)?.label ?? name
}

/** 手順 1 つの状態 */
function statusOf(step: GithubBuildStep): StepStatus {
  if (step.status === 'completed') return step.conclusion === 'success' || step.conclusion === 'skipped' ? 'done' : 'failed'
  return step.status === 'in_progress' ? 'running' : 'pending'
}

/** 並べる手順。まだ返っていないものは「待っています」にする。後片付けは、増えて見えるだけなので出さない */
function allSteps(steps: GithubBuildStep[], built: boolean): GithubBuildStep[] {
  const known = BUILD_STEPS.map(
    ({ name }) =>
      steps.find((step) => step.name === name) ?? { name, status: built ? 'completed' : 'queued', conclusion: built ? 'success' : '' },
  )
  const others = steps.filter(
    (step) => !BUILD_STEPS.some((item) => item.name === step.name) && !step.name.startsWith('Post ') && step.name !== 'Complete job',
  )
  return [...known, ...others]
}

function StepRow({ label, status, note }: { label: string; status: StepStatus; note?: string }) {
  return (
    <li
      className={cn(
        'flex items-center gap-2.5 rounded-lg border px-2.5 py-1.5 text-[12.5px]',
        status === 'failed' ? 'border-danger-border bg-danger-soft/40' : status === 'running' ? 'border-accent bg-accent-soft/60' : 'border-line bg-inset/60',
      )}
    >
      {status === 'done' ? (
        <Check className="size-3.5 shrink-0 text-success" aria-hidden />
      ) : status === 'running' ? (
        <LoaderCircle className="size-3.5 shrink-0 ls-spin text-accent" aria-hidden />
      ) : status === 'failed' ? (
        <X className="size-3.5 shrink-0 text-danger" aria-hidden />
      ) : (
        <span className="size-3.5 shrink-0 rounded-full border border-line-strong" aria-hidden />
      )}
      <span className={cn('min-w-0 flex-1', status === 'pending' ? 'text-muted-foreground' : 'text-foreground')}>{label}</span>
      <span className="text-[11.5px] font-medium text-muted-foreground">{note ?? STATUS_TEXT[status]}</span>
    </li>
  )
}

function BuildRecordLink({ url }: { url: string }) {
  if (!url) return null
  return (
    <a href={url} target="_blank" rel="noopener noreferrer" className={buttonClass('outline', 'md')}>
      GitHub のビルドの記録を開く
      <ExternalLink className="size-3.5" aria-hidden />
    </a>
  )
}

function AddressCard({ label, value, href }: { label: string; value: string; href?: string }) {
  return (
    <div className="rounded-card border border-line bg-surface p-4 shadow-card">
      <p className="text-[11.5px] font-medium text-muted-foreground">{label}</p>
      <div className="mt-1.5 flex items-center gap-1.5">
        {href ? (
          <a href={href} target="_blank" rel="noreferrer" className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-accent hover:underline">
            {value}
          </a>
        ) : (
          <Mono className="min-w-0 flex-1 truncate">{value}</Mono>
        )}
        <CopyButton value={value} />
      </div>
    </div>
  )
}

export function GithubProgress({ projectId, linkId }: { projectId: string; linkId: string }) {
  const router = useRouter()
  const base = `/projects/${projectId}`
  const refresh = useRefresh(projectId)
  const { data: link, error, mutate } = useSWR(['github-link', projectId, linkId], () => githubApi.get(projectId, linkId), {
    refreshInterval: (latest) => (latest?.status === 'live' ? 0 : 2000),
  })
  const workload = useApi<Workload>(link?.workload_id ? `${base}/workloads/${link.workload_id}` : null, { refreshInterval: 2000 }).data
  const services = useApi<{ items: Service[] }>(link?.status === 'live' ? base + '/services' : null).data?.items ?? []
  const [failure, setFailure] = useState('')
  const [busy, setBusy] = useState(false)

  if (!link) return <EmptyState title={error ? errorText(error) : '読み込んでいます...'} />

  /** 操作を送って、読み直す */
  async function act(work: () => Promise<unknown>) {
    setBusy(true)
    setFailure('')
    try {
      await work()
      await mutate()
      await refresh()
    } catch (caught) {
      setFailure(errorText(caught))
    }
    setBusy(false)
  }

  const subtitle = (
    <p className="mt-1.5 flex flex-wrap items-center gap-x-1.5 text-[12.5px] text-muted-foreground">
      <Mono className="text-foreground">{link.workload_name}</Mono>
      <span aria-hidden>・</span>
      <Mono>{link.repository}</Mono>
      <span>({link.branch})</span>
    </p>
  )
  const failureLine = failure && (
    <p role="alert" className="text-[12.5px] text-danger">
      {failure}
    </p>
  )

  if (link.status === 'failed') {
    const deploy = link.failed_stage === 'deploy'
    return (
      <div className="space-y-4">
        <div className="rounded-card border border-danger-border bg-danger-soft/50 p-5">
          <h2 className="text-[19px] leading-snug font-semibold tracking-tight text-balance">
            {deploy ? 'ビルドは終わりましたが、起動の準備で止まりました。' : 'ビルドに失敗しました。'}
          </h2>
          {subtitle}
          <div className="mt-3 space-y-1.5 text-[12.5px] leading-relaxed">
            {link.failed_step && <p>失敗した手順: {stepLabel(link.failed_step)}</p>}
            <p className="break-words">{link.message || '理由は分かりません。'}</p>
            <p className="text-muted-foreground">
              {deploy ? '内容を確かめて、「もう一度やる」を押してください。' : 'GitHub のビルドの記録で理由を見て、コードを直して push するか、「もう一度やる」を押してください。'}
            </p>
          </div>
        </div>
        {link.build_steps.length > 0 && (
          <ul className="space-y-1.5">
            {link.build_steps.map((step) => (
              <StepRow key={step.name} label={stepLabel(step.name)} status={statusOf(step)} />
            ))}
          </ul>
        )}
        {failureLine}
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="primary" size="md" disabled={busy} onClick={() => void act(() => githubApi.retry(projectId, link.id))}>
            <RotateCw className="size-3.5" aria-hidden />
            もう一度やる
          </Button>
          <BuildRecordLink url={link.build_url} />
          <Link href={base + '/add'} className={buttonClass('ghost', 'md')}>
            追加の最初に戻る
          </Link>
        </div>
      </div>
    )
  }

  // 作り終えても(live)、コンテナが受け付けられるようになるまでは URL がつながらない。動き始めるまで、完了と言わない。
  const withoutWorkload = link.status === 'live' && !link.workload_id
  const started = withoutWorkload || (link.status === 'live' && Boolean(workload) && (workload!.ready_count > 0 || workload!.status === 'stopped'))

  if (!started) {
    const building = link.status === 'building'
    const steps = allSteps(link.build_steps, !building)
    const waiting = building && link.build_steps.length === 0
    const total = steps.length + 1
    const done = steps.filter((step) => statusOf(step) === 'done').length
    const problems = link.status === 'live' ? (workload?.problems ?? []) : []
    return (
      <div className="rounded-card border border-line bg-surface p-5 shadow-card">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0">
            <h2 className="text-[21px] leading-tight font-semibold tracking-tight">{building ? 'ビルドしています' : '起動しています'}</h2>
            {subtitle}
          </div>
          <p className="tnum text-[30px] leading-none font-semibold tracking-tight">
            {done}
            <span className="text-[16px] font-medium text-muted-foreground"> / {total}</span>
          </p>
        </div>
        <div className="mt-4 h-1.5 overflow-hidden rounded-full bg-subtle">
          <div className="h-full rounded-full bg-accent transition-[width] duration-700" style={{ width: `${(done / total) * 100}%` }} />
        </div>
        <ul className="mt-4 space-y-1.5">
          {steps.map((step, index) => (
            <StepRow
              key={step.name}
              label={stepLabel(step.name)}
              status={waiting && index === 0 ? 'running' : statusOf(step)}
              note={waiting && index === 0 ? 'GitHub が始めるのを待っています' : undefined}
            />
          ))}
          <StepRow
            label={`${link.workload_name} を起動する`}
            status={building ? 'pending' : 'running'}
            note={building ? undefined : '受け付けられるようになるのを待っています'}
          />
        </ul>
        {problems.map((problem) => (
          <Callout key={problem.code} tone="warn" title={problem.title}>
            {problem.next_steps.map((next) => (
              <p key={next}>{next}</p>
            ))}
            <Link href={`${base}/workloads/${link.workload_id}?tab=logs`} className={cn(buttonClass('outline', 'xs'), 'mt-2')}>
              ログを見る
            </Link>
          </Callout>
        ))}
        <div className="mt-4 flex flex-wrap items-center gap-3">
          <BuildRecordLink url={link.build_url} />
          <span className="text-[11.5px] text-muted-foreground">この画面を閉じても、準備は続きます。</span>
        </div>
      </div>
    )
  }

  // 起動しないことを選んだもの(spec と、ジョブ)
  if (withoutWorkload) {
    return (
      <div className="space-y-4">
        <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
          <h2 className="flex items-center gap-2 text-[20px] leading-tight font-semibold tracking-tight">
            <Check className="size-5 shrink-0 text-success" aria-hidden />
            spec ができました
          </h2>
          <p className="mt-1.5 text-[12.5px] leading-relaxed text-muted-foreground">
            push するたびに、spec が新しい版になります。起動は spec の画面から、ジョブはジョブの画面から行います。
          </p>
          {subtitle}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Link href={base + '/specs'} className={buttonClass('primary', 'md')}>
            spec を開く
          </Link>
          <Link href={base + '/jobs'} className={buttonClass('outline', 'md')}>
            ジョブを開く
          </Link>
        </div>
      </div>
    )
  }

  const addresses = services.filter((service) => service.workload_id === link.workload_id)
  return (
    <div className="space-y-4">
      <div className="rounded-card border border-success/25 bg-success-soft/50 p-5">
        <h2 className="flex items-center gap-2 text-[20px] leading-tight font-semibold tracking-tight">
          <Check className="size-5 shrink-0 text-success" aria-hidden />
          追加が終わりました
        </h2>
        {subtitle}
      </div>
      <div className="grid gap-3 md:grid-cols-2">
        {(workload?.urls ?? []).map((url) => (
          <AddressCard key={url} label="公開 URL" value={url} href={url} />
        ))}
        {addresses.map((service) => (
          <AddressCard key={service.name} label={`内部の接続先(${service.protocol.toUpperCase()})`} value={service.address} />
        ))}
      </div>
      <LinkSettings link={link} busy={busy} failure={failure} act={act} onUnlinked={() => router.push(base)} />
      <div className="flex flex-wrap items-center gap-2">
        <Link href={`${base}/workloads/${link.workload_id}`} className={buttonClass('primary', 'md')}>
          ワークロードを開く
        </Link>
        <Link href={base + '/workloads'} className={buttonClass('outline', 'md')}>
          ワークロードの一覧を見る
        </Link>
      </div>
    </div>
  )
}

/** 自動更新の切り替えと、結び付けの解除 */
function LinkSettings({
  link,
  busy,
  failure,
  act,
  onUnlinked,
}: {
  link: GithubLink
  busy: boolean
  failure: string
  act: (work: () => Promise<unknown>) => Promise<void>
  onUnlinked: () => void
}) {
  const [asking, setAsking] = useState(false)
  return (
    <div className="rounded-card border border-line bg-surface p-4 shadow-card">
      <p className="text-[13px] font-medium text-foreground">GitHub と結び付いています</p>
      <p className="mt-1 text-[12.5px] leading-relaxed text-muted-foreground">
        <Mono>{link.repository}</Mono>(ブランチ <Mono>{link.branch}</Mono>)に push すると、
        {link.auto_update ? '自動で新しい版に入れ替わります。' : 'いまは自動では入れ替えません。'}
      </p>
      {link.commit && (
        <p className="mt-1 text-[12.5px] text-muted-foreground">
          反映した commit: <Mono>{link.commit.slice(0, 7)}</Mono>
        </p>
      )}
      {failure && (
        <p role="alert" className="mt-1 text-[12.5px] text-danger">
          {failure}
        </p>
      )}
      <div className="mt-2.5 flex flex-wrap gap-1.5">
        <Button variant="outline" size="xs" disabled={busy} onClick={() => void act(() => githubApi.setAutoUpdate(link.project_id, link.id, !link.auto_update))}>
          {link.auto_update ? '自動更新を止める' : '自動更新を始める'}
        </Button>
        <Button variant="ghost" size="xs" disabled={busy} className="text-danger hover:bg-danger-soft hover:text-danger" onClick={() => setAsking(true)}>
          結び付けを解除する
        </Button>
      </div>
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title="GitHub との結び付けを解除しますか?"
        confirmLabel="解除する"
        onConfirm={() => void githubApi.unlink(link.project_id, link.id).then(onUnlinked)}
      >
        ワークロードは、そのまま動き続けます。push しても、入れ替わらなくなります。リポジトリに追加した自動更新用のファイルは、残ります。
      </ConfirmDialog>
    </div>
  )
}
