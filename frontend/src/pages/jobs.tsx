import { Check, ChevronDown, LoaderCircle, Play, Plus, Square, Timer, TriangleAlert } from 'lucide-react'
import { Link, useParams, useSearchParams } from '@/lib/router'
import { useState } from 'react'
import { errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import { jobErrorText, jobsApi, runActive, type JobDef, type JobInput, type JobLogs, type JobRun, type RunState, type ScheduleKind, type Weekday } from '@/api/jobs'
import type { SpecTemplate } from '@/api/specs'
import { dateTime } from '@/lib/format'
import { Field, Segmented, Select, SizePicker, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import { PipelineStateMark } from '@/components/launchs/pipeline-state'
import { useStepJobs } from '@/components/launchs/running-pipelines'
import {
  Callout,
  EmptyState,
  Mono,
  PageHeader,
  TableWrap,
  Td,
  Th,
  inputClass,
} from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn, formatSize } from '@/lib/utils'

const SCHEDULE_KINDS: { value: ScheduleKind; label: string }[] = [
  { value: 'manual', label: '押したときだけ' },
  { value: 'hourly', label: '1 時間ごと' },
  { value: 'daily', label: '毎日' },
  { value: 'weekly', label: '毎週' },
]

function RunStateMark({ state }: { state: RunState }) {
  if (state === 'succeeded') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.84375rem] font-medium text-success">
        <Check className="size-3.5" aria-hidden />
        成功しました
      </span>
    )
  }
  if (state === 'failed') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.84375rem] font-medium text-danger">
        <TriangleAlert className="size-3.5" aria-hidden />
        失敗しました
      </span>
    )
  }
  if (state === 'running' || state === 'starting' || state === 'queued') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.84375rem] font-medium text-accent">
        {state === 'running' ? <LoaderCircle className="size-3.5 ls-spin" aria-hidden /> : <Square className="size-3 text-accent" aria-hidden />}
        {state === 'running' ? '実行中' : state === 'starting' ? '起動しています' : '待機中'}
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[0.84375rem] font-medium text-muted-foreground">
      <Square className="size-2.5 fill-current" aria-hidden />
      {state === 'skipped' ? 'スキップ' : '停止'}
    </span>
  )
}

type JobState = 'running' | 'ready' | 'failed' | 'blocked'

function jobStateOf(job: JobDef, runs: JobRun[]): JobState {
  const active = runs.some(
    (run) => run.job_id === job.id && (run.state === 'running' || run.state === 'starting' || run.state === 'queued'),
  )
  if (active) return 'running'
  if (!job.spec_exists) return 'blocked'
  if (job.last_run?.state === 'failed') return 'failed'
  return 'ready'
}

function JobStateMark({ state }: { state: JobState }) {
  if (state === 'running') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.8125rem] font-medium text-accent">
        <LoaderCircle className="size-3.5 ls-spin" aria-hidden />
        実行中
      </span>
    )
  }
  if (state === 'failed') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.8125rem] font-medium text-danger">
        <TriangleAlert className="size-3.5" aria-hidden />
        失敗した
      </span>
    )
  }
  if (state === 'blocked') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[0.8125rem] font-medium text-warning">
        <TriangleAlert className="size-3.5" aria-hidden />
        動かせない
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[0.8125rem] font-medium text-success">
      <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
      実行可能
    </span>
  )
}

function RunLogConsole({ run, projectId }: { run: JobRun; projectId: string }) {
  const { data, error } = useApi<JobLogs>(`/projects/${projectId}/jobs/${run.job_id}/runs/${run.id}/logs`, { refreshInterval: runActive(run.state) ? 3000 : 0 })
  const lines = (data?.items ?? []).map((line) => line.message)
  if (!data) lines.push(error ? errorText(error) : '読み込んでいます...')
  else if (lines.length === 0) lines.push('記録された行はありません。')
  const live = run.state === 'running' || run.state === 'starting' || run.state === 'queued'
  const tone =
    run.state === 'succeeded'
      ? 'text-terminal-ok'
      : run.state === 'failed'
        ? 'text-terminal-danger'
        : live
          ? 'text-terminal-fg'
          : 'text-terminal-muted'
  const label =
    run.state === 'succeeded'
      ? '成功'
      : run.state === 'failed'
        ? '失敗'
        : run.state === 'running'
          ? '実行中'
          : run.state === 'starting'
            ? '起動中'
            : run.state === 'queued'
              ? '待機中'
              : run.state === 'skipped'
                ? '飛ばした'
                : '止めた'

  return (
    <div className="overflow-hidden rounded-xl border border-line bg-terminal font-mono">
      {/* 窓のバー */}
      <div className="flex items-center gap-2.5 border-b border-white/10 bg-white/[0.04] px-3.5 py-2">
        <span className="flex gap-1.5" aria-hidden>
          <span className="size-2.5 rounded-full bg-terminal-muted/40" />
          <span className="size-2.5 rounded-full bg-terminal-muted/40" />
          <span className="size-2.5 rounded-full bg-terminal-muted/40" />
        </span>
        <span className="ml-1 truncate text-[0.78125rem] text-terminal-muted">
          {run.job_name} — {run.spec_name}
        </span>
        <span className={cn('ml-auto inline-flex shrink-0 items-center gap-1.5 text-[0.78125rem] font-medium', tone)}>
          {live && <span className="inline-block size-1.5 animate-pulse rounded-full bg-current" aria-hidden />}
          {label}
        </span>
      </div>

      {/* 流れ */}
      <div
        role="log"
        tabIndex={0}
        aria-label={`${run.job_name} のログ`}
        className="scroll-thin max-h-[58dvh] min-h-[18.75rem] overflow-auto py-3 text-[0.84375rem] leading-[1.8] text-terminal-fg"
      >
        <div className="w-max min-w-full">
          {lines.map((line, index) => {
            const command = line.startsWith('> ')
            const failed = /^(Error|Traceback|\s+at\s)/.test(line)
            return (
              <div key={index} className="flex gap-3 px-3.5 whitespace-pre">
                <span className="w-6 shrink-0 text-right text-terminal-muted/50 select-none tnum" aria-hidden>
                  {index + 1}
                </span>
                {command ? (
                  <span className="shrink-0 text-terminal-ok select-none" aria-hidden>
                    $
                  </span>
                ) : null}
                <span
                  className={cn(
                    command ? 'font-medium text-terminal-fg' : failed ? 'text-terminal-danger' : 'text-terminal-fg/85',
                  )}
                >
                  {command ? line.slice(2) : line}
                </span>
              </div>
            )
          })}
          {live && (
            <div className="flex gap-3 px-3.5 whitespace-pre" aria-hidden>
              <span className="w-6 shrink-0 text-right text-terminal-muted/50 select-none tnum">{lines.length + 1}</span>
              <span className="shrink-0 text-terminal-ok select-none">$</span>
              <span className="inline-block h-[0.9375rem] w-[0.4375rem] translate-y-[0.25rem] animate-pulse bg-terminal-fg" />
            </div>
          )}
        </div>
      </div>

      {/* 窓の下の帯 */}
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-white/10 bg-white/[0.03] px-3.5 py-1.5 text-[0.75rem] text-terminal-muted">
        <span>{dateTime(run.created_at)}</span>
        <span aria-hidden>・</span>
        <span>{run.trigger === 'manual' ? '手で動かした' : '予定どおり'}</span>
        {typeof run.exit_code === 'number' && (
          <>
            <span aria-hidden>・</span>
            <span>終了コード {run.exit_code}</span>
          </>
        )}
        <span className="ml-auto">
          {lines.length} 行{run.reason ? `・${run.reason}` : ''}
        </span>
      </div>
    </div>
  )
}

export default function JobsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const refresh = useRefresh(projectId)
  const { data: jobList, error } = useApi<{ items: JobDef[] }>(`/projects/${projectId}/jobs`)
  const { data: runList } = useApi<{ items: JobRun[] }>(`/projects/${projectId}/job-runs`)
  const { data: specList } = useApi<{ items: SpecTemplate[] }>(`/projects/${projectId}/specs`)
  const jobs = jobList?.items ?? []
  const runs = runList?.items ?? []
  const specs = specList?.items ?? []
  // spec の画面の「この spec でジョブを作る」から来たときは、その spec を選んで窓を開く。
  const presetSpec = useSearchParams().get('spec') ?? ''
  const [dialog, setDialog] = useState<{ mode: 'create' } | { mode: 'edit'; job: JobDef } | null>(presetSpec ? { mode: 'create' } : null)
  const [runTarget, setRunTarget] = useState<JobDef | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<JobDef | null>(null)
  const [logRun, setLogRun] = useState<JobRun | null>(null)
  const [limit, setLimit] = useState(6)
  const [jobsOpen, setJobsOpen] = useState(true)
  const [stateFilter, setStateFilter] = useState<'all' | JobState>('all')
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const jobsWithState = jobs.map((job) => ({ job, state: jobStateOf(job, runs) }))
  const stateCounts = {
    running: jobsWithState.filter((item) => item.state === 'running').length,
    ready: jobsWithState.filter((item) => item.state === 'ready').length,
    failed: jobsWithState.filter((item) => item.state === 'failed').length,
    blocked: jobsWithState.filter((item) => item.state === 'blocked').length,
  }
  const visibleJobs = jobsWithState.filter((item) => stateFilter === 'all' || item.state === stateFilter)
  // パイプラインの step もジョブの実行なので、同じ記録に時刻の順で混ぜる。
  const stepJobs = useStepJobs(projectId)
  const records = [
    ...runs.map((run) => ({ createdAt: run.created_at, run, stepJob: null })),
    ...stepJobs.map((stepJob) => ({ createdAt: stepJob.createdAt, run: null, stepJob })),
  ].sort((first, second) => new Date(second.createdAt).getTime() - new Date(first.createdAt).getTime())
  const visibleRecords = records.slice(0, limit)

  /** 操作を送る。うまくいかなければ、次にすることを窓で知らせる */
  async function send(action: () => Promise<unknown>, done?: { title: string; body: string }) {
    try {
      await action()
      await refresh()
      if (done) setNotice(done)
    } catch (caught) {
      await refresh()
      setNotice({ title: '失敗しました', body: jobErrorText(caught) })
    }
  }

  return (
    <div className="mx-auto w-full max-w-[100rem] px-4 py-6 lg:px-6">
      <PageHeader guide="jobs"
        title="ジョブ"
        actions={
          <Button variant="primary" size="md" onClick={() => setDialog({ mode: 'create' })}>
            <Plus className="size-4" aria-hidden />
            ジョブを作る
          </Button>
        }
      />

      {!jobList ? (
        <p role="status" className="py-10 text-center text-[0.875rem] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : jobs.length === 0 ? (
        <EmptyState
          icon={<Timer className="size-5" aria-hidden />}
          title="ジョブはまだありません。"
          description="集計やバックアップなど、決まった時刻に動かしたい仕事を作れます。"
          action={
            <Button variant="primary" size="md" onClick={() => setDialog({ mode: 'create' })}>
              <Plus className="size-4" aria-hidden />
              ジョブを作る
            </Button>
          }
        />
      ) : (
        <section className="mb-6">
          <button
            type="button"
            aria-expanded={jobsOpen}
            aria-controls="jobs-list"
            onClick={() => setJobsOpen((open) => !open)}
            className="mb-3 flex w-full items-center gap-2 rounded-lg text-left"
          >
            <ChevronDown
              className={cn('size-4 shrink-0 text-muted-foreground transition-transform', !jobsOpen && '-rotate-90')}
              aria-hidden
            />
            <span className="text-[0.875rem] font-semibold text-foreground">動かすジョブ</span>
            <span className="text-[0.8125rem] text-muted-foreground tnum">{jobs.length} 件</span>
            <span className="h-px flex-1 bg-line" aria-hidden />
            <span className="text-[0.8125rem] text-muted-foreground">{jobsOpen ? 'たたむ' : '開く'}</span>
          </button>
          {jobsOpen && (
            <div id="jobs-list">
              <div className="mb-3 flex flex-wrap items-center gap-2">
            <Segmented
              ariaLabel="状態で絞り込む"
              value={stateFilter}
              onChange={setStateFilter}
              options={[
                { value: 'all', label: <>すべて <span className="tnum text-faint">{jobs.length}</span></> },
                { value: 'running', label: <>実行中 <span className="tnum text-faint">{stateCounts.running}</span></> },
                { value: 'ready', label: <>実行可能 <span className="tnum text-faint">{stateCounts.ready}</span></> },
                { value: 'failed', label: <>失敗した <span className="tnum text-faint">{stateCounts.failed}</span></> },
                { value: 'blocked', label: <>動かせない <span className="tnum text-faint">{stateCounts.blocked}</span></> },
              ]}
            />
            <span className="text-[0.8125rem] text-muted-foreground tnum">
              {visibleJobs.length} / {jobs.length} 件
            </span>
          </div>

          {visibleJobs.length === 0 ? (
            <p className="mb-6 rounded-card border border-dashed border-line bg-inset px-4 py-8 text-center text-[0.875rem] text-muted-foreground">
              当てはまるジョブはありません。
            </p>
          ) : (
            <TableWrap>
              <table>
                <thead>
                  <tr>
                    <Th className="w-[7rem]">状態</Th>
                    <Th>ジョブ</Th>
                    <Th>いつ・次の回</Th>
                    <Th>spec と大きさ</Th>
                    <Th>前の回の結果</Th>
                    <Th className="w-[23.125rem]">操作</Th>
                  </tr>
                </thead>
                <tbody>
                  {visibleJobs.map(({ job, state }) => {
                    const last = job.last_run
                    return (
                      <tr key={job.id} className="border-t border-line transition-colors hover:bg-inset/70">
                        <Td>
                          <JobStateMark state={state} />
                        </Td>
                        <Td>
                          <span className="block font-mono text-[0.875rem] font-semibold text-foreground">
                            {job.name}
                          </span>
                          <span
                            className={cn(
                              'mt-1 inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[0.71875rem] font-medium',
                              job.schedule.kind === 'manual'
                                ? 'bg-subtle text-muted-foreground'
                                : job.enabled
                                  ? 'bg-accent-soft text-accent'
                                  : 'bg-subtle text-muted-foreground',
                            )}
                          >
                            {job.schedule.kind === 'manual' ? '手で動かす' : job.enabled ? '予定どおり動きます' : '休み中'}
                          </span>
                          {!job.spec_exists && (
                            <p className="mt-1.5 flex items-start gap-1.5 text-[0.78125rem] leading-snug text-danger">
                              <TriangleAlert className="mt-0.5 size-3 shrink-0" aria-hidden />
                              spec「{job.spec_name}」が見つかりません。
                            </p>
                          )}
                        </Td>
                        <Td className="text-[0.84375rem]">
                          <span className="block text-foreground">{job.schedule.text}</span>
                          <span className="mt-0.5 block text-[0.78125rem] text-muted-foreground">
                            次: {job.next_run_at ? dateTime(job.next_run_at) : '予定はありません'}
                          </span>
                        </Td>
                        <Td className="text-[0.84375rem]">
                          <Mono className="font-medium text-foreground">{job.spec_name}</Mono>
                          <span className="mt-0.5 block text-[0.78125rem] text-muted-foreground tnum">
                            {formatSize(job.cpu, job.memory_mb)}
                          </span>
                          <span
                            className="mt-0.5 block max-w-[17.5rem] truncate font-mono text-[0.75rem] text-faint"
                            title={job.command}
                          >
                            {job.command}
                          </span>
                        </Td>
                        <Td>
                          {last ? (
                            <>
                              <RunStateMark state={last.state} />
                              <span className="mt-0.5 block text-[0.78125rem] text-muted-foreground tnum">
                                {dateTime(last.created_at)}
                                {last.reason ? `・${last.reason}` : ''}
                              </span>
                            </>
                          ) : (
                            <span className="text-[0.8125rem] text-muted-foreground">まだ動いていません</span>
                          )}
                        </Td>
                        <Td>
                          <div className="flex flex-wrap items-center gap-1">
                            <Button
                              variant="primary"
                              size="sm"
                              disabled={!job.spec_exists}
                              title={!job.spec_exists ? 'spec が見つからないため動かせません' : undefined}
                              onClick={() => setRunTarget(job)}
                            >
                              <Play className="size-3" aria-hidden />
                              今すぐ動かす
                            </Button>
                            <Button
                              variant="outline"
                              size="sm"
                              disabled={job.schedule.kind === 'manual'}
                              title={job.schedule.kind === 'manual' ? '手で動かすジョブに予定はありません' : undefined}
                              onClick={() => void send(() => (job.enabled ? jobsApi.pause(projectId, job.id) : jobsApi.resume(projectId, job.id)))}
                            >
                              {job.enabled ? '予定を休む' : '予定を再開する'}
                            </Button>
                            <Button variant="outline" size="sm" onClick={() => setDialog({ mode: 'edit', job })}>
                              変える
                            </Button>
                            <Button
                              variant="danger-outline"
                              size="sm"
                              onClick={() => setDeleteTarget(job)}
                            >
                              削除
                            </Button>
                          </div>
                        </Td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </TableWrap>
          )}
            </div>
          )}
        </section>
      )}

      <h2 className="mb-2 text-[0.875rem] font-semibold">実行の記録</h2>
      {records.length === 0 ? (
        <p className="rounded-card border border-dashed border-line bg-inset px-4 py-8 text-center text-[0.84375rem] text-muted-foreground">
          まだ実行の記録はありません。
        </p>
      ) : (
        <>
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <Th className="w-[8.125rem]">いつ</Th>
                  <Th>ジョブ</Th>
                  <Th className="w-[8.75rem]">きっかけ</Th>
                  <Th>結果</Th>
                  <Th className="w-[7.5rem]">
                    <span className="sr-only">操作</span>
                  </Th>
                </tr>
              </thead>
              <tbody>
                {visibleRecords.map(({ run, stepJob }) => {
                  if (stepJob) {
                    const { step } = stepJob
                    return (
                      <tr key={stepJob.key} className="border-t border-line hover:bg-inset/70">
                        <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(stepJob.createdAt)}</Td>
                        <Td>
                          <span className="block font-mono text-[0.8125rem] font-medium">{stepJob.name}</span>
                          <span className="block font-mono text-[0.75rem] text-muted-foreground">{step.spec_name || '組み込み'}</span>
                        </Td>
                        <Td className="text-[0.8125rem] text-muted-foreground">パイプライン #{stepJob.number}</Td>
                        <Td>
                          <PipelineStateMark state={step.state} />
                          {step.reason && <p className="mt-0.5 text-[0.78125rem] text-muted-foreground">{step.reason}</p>}
                          {typeof step.exit_code === 'number' && (
                            <p className="mt-0.5 text-[0.78125rem] text-muted-foreground tnum">終了コード {step.exit_code}</p>
                          )}
                        </Td>
                        <Td>
                          <div className="flex justify-end">
                            <Link href={stepJob.href} className="text-[0.78125rem] font-medium text-accent hover:underline">
                              ログ
                            </Link>
                          </div>
                        </Td>
                      </tr>
                    )
                  }
                  if (!run) return null
                  const stoppable = run.state === 'queued' || run.state === 'starting' || run.state === 'running'
                  return (
                    <tr key={run.id} className="border-t border-line hover:bg-inset/70">
                      <Td className="text-[0.8125rem] text-muted-foreground tnum">{dateTime(run.created_at)}</Td>
                      <Td>
                        <span className="block font-mono text-[0.8125rem] font-medium">{run.job_name}</span>
                        <span className="block font-mono text-[0.75rem] text-muted-foreground">{run.spec_name}</span>
                      </Td>
                      <Td className="text-[0.8125rem] text-muted-foreground">{run.trigger === 'manual' ? '手で' : '予定'}</Td>
                      <Td>
                        <RunStateMark state={run.state} />
                        {run.reason && <p className="mt-0.5 text-[0.78125rem] text-muted-foreground">{run.reason}</p>}
                        {typeof run.exit_code === 'number' && (
                          <p className="mt-0.5 text-[0.78125rem] text-muted-foreground tnum">終了コード {run.exit_code}</p>
                        )}
                      </Td>
                      <Td>
                        <div className="flex items-center justify-end gap-1">
                          <Button variant="outline" size="sm" onClick={() => setLogRun(run)}>
                            ログ
                          </Button>
                          {stoppable && (
                            <Button variant="danger-outline" size="sm" onClick={() => void send(() => jobsApi.cancel(projectId, run.job_id, run.id))}>
                              停止
                            </Button>
                          )}
                        </div>
                      </Td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </TableWrap>
          {limit < records.length && (
            <div className="mt-2.5 flex justify-center">
              <Button variant="outline" size="sm" onClick={() => setLimit((count) => count + 6)}>
                もっと見る（残り {records.length - limit} 件）
              </Button>
            </div>
          )}
        </>
      )}

      {dialog && (
        <JobDialog
          initialSpecId={presetSpec}
          job={dialog.mode === 'edit' ? dialog.job : null}
          specs={specs}
          existingNames={jobs.map((job) => job.name)}
          onClose={() => setDialog(null)}
          onSave={(input) => {
            const editing = dialog.mode === 'edit' ? dialog.job : null
            setDialog(null)
            void send(() => (editing ? jobsApi.replace(projectId, editing.id, input) : jobsApi.create(projectId, input)), {
              title: editing ? 'ジョブを変更しました' : 'ジョブを作成しました',
              body: input.schedule.kind === 'manual' ? '「今すぐ動かす」から実行できます。' : '予定どおりに動きます。',
            })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(runTarget)}
        onOpenChange={(open) => !open && setRunTarget(null)}
        title={runTarget ? `${runTarget.name} をいま動かしますか？` : ''}
        confirmLabel="動かす"
        tone="primary"
        onConfirm={() => {
          if (runTarget) void send(() => jobsApi.run(projectId, runTarget.id))
        }}
      >
        {runTarget && (
          <p>
            実行の記録に 1 行増えます。前の回がまだ動いているときは、始められません。
          </p>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title={deleteTarget ? `${deleteTarget.name} を削除しますか？` : ''}
        confirmLabel="削除する"
        onConfirm={() => {
          if (!deleteTarget) return
          void send(() => jobsApi.remove(projectId, deleteTarget.id), { title: 'ジョブを削除しました', body: 'これまでの実行の記録は残ります。' })
        }}
      >
        予定もコマンドもなくなります。これまでの実行の記録は残りますが、新しい実行はされません。
      </ConfirmDialog>

      <Dialog
        open={Boolean(logRun)}
        onOpenChange={(open) => !open && setLogRun(null)}
        title={logRun ? `${logRun.job_name} のログ` : ''}
        description={logRun ? `${dateTime(logRun.created_at)} ・ ${logRun.spec_name}` : undefined}
        width="3xl"
        bodyClassName="px-3 pb-3 pt-0"
        footer={
          logRun ? (
            <>
                            <Button variant="primary" size="md" onClick={() => setLogRun(null)}>
                閉じる
              </Button>
            </>
          ) : undefined
        }
      >
        {logRun && (
          <div className="space-y-2">
            <RunLogConsole run={logRun} projectId={projectId} />
            <p className="px-1 text-[0.78125rem] text-muted-foreground">
              長いときは、最後の部分だけを出しています。
              {logRun.reason && `（${logRun.reason}）`}
            </p>
          </div>
        )}
      </Dialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}

function JobDialog({
  job,
  initialSpecId = '',
  specs,
  existingNames,
  onClose,
  onSave,
}: {
  job: JobDef | null
  initialSpecId?: string
  specs: SpecTemplate[]
  existingNames: string[]
  onClose: () => void
  onSave: (input: JobInput) => void
}) {
  const [name, setName] = useState(job?.name ?? '')
  const [picked, setSpecId] = useState(job?.spec_id ?? initialSpecId)
  const specId = picked || (specs[0]?.id ?? '')
  const [cpu, setCpu] = useState(job?.cpu ?? 0.25)
  const [memoryMb, setMemoryMb] = useState(job?.memory_mb ?? 256)
  const [command, setCommand] = useState(job?.command ?? '')
  const [kind, setKind] = useState<ScheduleKind>(job?.schedule.kind ?? 'daily')
  const [time, setTime] = useState(job?.schedule.time ?? '07:00')
  const [weekday, setWeekday] = useState<Weekday>(job?.schedule.weekday ?? 'sun')
  const [touched, setTouched] = useState(false)

  const nameError =
    name.trim() === ''
      ? '名前を入れてください。'
      : !/^[a-z0-9][a-z0-9-]{1,31}$/.test(name.trim())
        ? '英小文字と数字、ハイフンで 2〜32 文字にしてください。'
        : existingNames.includes(name.trim()) && name.trim() !== job?.name
          ? '同じ名前のジョブがすでにあります。'
          : ''
  const commandError = command.trim() === '' ? 'コマンドを入れてください。' : ''

  function scheduleText() {
    if (kind === 'manual') return '手で動かす'
    if (kind === 'once' || kind === 'cron') return job?.schedule.text ?? ''
    if (kind === 'hourly') return '毎時 0 分（日本時間）'
    if (kind === 'daily') return `毎日 ${time}（日本時間）`
    const days: Record<string, string> = { sun: '日', mon: '月', tue: '火', wed: '水', thu: '木', fri: '金', sat: '土' }
    return `毎週 ${days[weekday]}曜日 ${time}（日本時間）`
  }

  /** 予定の種類に合う項目だけを送る。画面で作れない種類(1 回だけ、cron)は、そのまま送り直す */
  function scheduleInput(): JobInput['schedule'] {
    if (kind === 'once') return { kind, at: job?.schedule.at ?? undefined }
    if (kind === 'cron') return { kind, cron: job?.schedule.cron ?? undefined }
    if (kind === 'hourly') return { kind, minute: job?.schedule.minute ?? 0 }
    if (kind === 'daily') return { kind, time }
    if (kind === 'weekly') return { kind, time, weekday }
    return { kind }
  }

  function submit() {
    setTouched(true)
    if (nameError || commandError || !specId) return
    onSave({ name: name.trim(), spec_id: specId, command: command.trim(), cpu, memory_mb: memoryMb, volumes: job?.volumes ?? {}, schedule: scheduleInput() })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={job ? 'ジョブを変更' : '新しいジョブ'}
      description="決まった時刻に、決まったコマンドを動かします。1 回の実行は 1 時間(既定)で打ち切り、失敗してもやり直しません。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            {job ? '保存する' : '作る'}
          </Button>
        </>
      }
    >
      <div className="space-y-7">
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="名前" htmlFor="job-name" error={touched ? nameError : ''}>
            <input
              id="job-name"
              value={name}
              data-autofocus
              spellCheck={false}
              placeholder="例: daily-digest"
              onChange={(event) => setName(event.target.value)}
              className={cn(inputClass, 'font-mono text-[0.84375rem]')}
            />
          </Field>
          <Field label="動かす spec" htmlFor="job-spec">
            <Select id="job-spec" value={specId} onChange={(event) => setSpecId(event.target.value)}>
              {specs.map((text) => (
                <option key={text.id} value={text.id}>
                  {text.name}
                </option>
              ))}
            </Select>
          </Field>
        </div>

        <div>
          <p className="mb-1.5 text-[0.84375rem] font-medium">大きさ</p>
          <SizePicker
            value={{ cpu, memory_mb: memoryMb }}
            onChange={(size) => {
              setCpu(size.cpu)
              setMemoryMb(size.memory_mb)
            }}
          />
        </div>

        <Field label="コマンド" htmlFor="job-command" error={touched ? commandError : ''} hint="前の回がまだ動いていたら、その回は飛ばします。">
          <input
            id="job-command"
            value={command}
            spellCheck={false}
            placeholder="例: python send_digest.py"
            onChange={(event) => setCommand(event.target.value)}
            className={cn(inputClass, 'font-mono text-[0.84375rem]')}
          />
        </Field>

        <div className="rounded-xl border border-line bg-inset p-3">
          <p className="mb-2 text-[0.84375rem] font-medium">いつ動かすか</p>
          <div className="flex flex-wrap gap-1.5">
            {SCHEDULE_KINDS.map((option) => (
              <button
                key={option.value}
                type="button"
                aria-pressed={kind === option.value}
                onClick={() => setKind(option.value)}
                className={cn(
                  'h-7 rounded-lg border px-2.5 text-[0.84375rem] font-medium transition-colors',
                  kind === option.value ? 'border-accent bg-accent-soft text-accent' : 'border-line bg-surface text-muted-foreground hover:text-foreground',
                )}
              >
                {option.label}
              </button>
            ))}
          </div>
          {kind !== 'manual' && (
            <div className="mt-3 flex flex-wrap gap-3">
              {kind === 'weekly' && (
                <Field label="曜日" htmlFor="job-weekday" className="w-[7.5rem]">
                  <Select id="job-weekday" value={weekday} onChange={(event) => setWeekday(event.target.value as Weekday)}>
                    <option value="sun">日曜日</option>
                    <option value="mon">月曜日</option>
                    <option value="tue">火曜日</option>
                    <option value="wed">水曜日</option>
                    <option value="thu">木曜日</option>
                    <option value="fri">金曜日</option>
                    <option value="sat">土曜日</option>
                  </Select>
                </Field>
              )}
              {kind !== 'hourly' && (
                <Field label="時刻（日本時間）" htmlFor="job-time" className="w-[8.75rem]">
                  <input id="job-time" type="time" value={time} onChange={(event) => setTime(event.target.value)} className={cn(inputClass, 'tnum')} />
                </Field>
              )}
            </div>
          )}
          <p className="mt-2 flex items-center gap-1.5 text-[0.78125rem] text-muted-foreground">
            <Mono>{scheduleText()}</Mono>
            <TermLink term="スケジュール" />
          </p>
        </div>

        <Callout tone="info">前の回がまだ動いていたら、その回は飛ばします。重ねて動くことはありません。</Callout>
      </div>
    </Dialog>
  )
}
