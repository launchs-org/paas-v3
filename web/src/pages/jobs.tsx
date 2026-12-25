import { Check, ChevronDown, LoaderCircle, Play, Plus, Square, Timer, TriangleAlert } from 'lucide-react'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import { CopyButton, Field, Segmented, Select, SizePicker, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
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
import { jobs as seedJobs, jobRuns as seedRuns, specs } from '@/lib/mock'
import type { JobDef, JobRun, RunState, ScheduleKind } from '@/lib/types'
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
      <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-success">
        <Check className="size-3.5" aria-hidden />
        成功しました
      </span>
    )
  }
  if (state === 'failed') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-danger">
        <TriangleAlert className="size-3.5" aria-hidden />
        失敗しました
      </span>
    )
  }
  if (state === 'running' || state === 'starting' || state === 'queued') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-accent">
        {state === 'running' ? <LoaderCircle className="size-3.5 ls-spin" aria-hidden /> : <Square className="size-3 text-accent" aria-hidden />}
        {state === 'running' ? '実行中' : state === 'starting' ? '起動しています' : '待っています'}
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[12.5px] font-medium text-muted-foreground">
      <Square className="size-2.5 fill-current" aria-hidden />
      {state === 'skipped' ? '飛ばしました' : '止めました'}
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
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-accent">
        <LoaderCircle className="size-3.5 ls-spin" aria-hidden />
        実行中
      </span>
    )
  }
  if (state === 'failed') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-danger">
        <TriangleAlert className="size-3.5" aria-hidden />
        失敗した
      </span>
    )
  }
  if (state === 'blocked') {
    return (
      <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-warning">
        <TriangleAlert className="size-3.5" aria-hidden />
        動かせない
      </span>
    )
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-[12px] font-medium text-success">
      <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
      実行可能
    </span>
  )
}

const SAMPLE_LOG: Record<RunState, string[]> = {
  succeeded: [
    '> python send_digest.py',
    '接続先を確かめています... ok',
    '対象: 2026-12-25 の出欠 18 件',
    'まとめを作りました: 12 人ぶん',
    '送信しました（12 通）',
    'おわりました（終了コード 0）',
  ],
  failed: [
    '> node scripts/cleanup.mjs',
    'uploads を走査しています...',
    'Error: EACCES: permission denied, unlink \'/app/public/uploads/old/2024-04.jpg\'',
    '    at async unlink (node:fs/promises:123:14)',
    'おわりました（終了コード 1）',
  ],
  running: ['> sh backup.sh', 'mysqldump: 書き出しています... 42%'],
  starting: ['> コンテナを起動しています...'],
  queued: ['> 順番を待っています...'],
  skipped: ['前の回がまだ動いていたため、この回は飛ばしました。'],
  cancelled: ['手で止めました。'],
}

function RunLogConsole({ run }: { run: JobRun }) {
  const lines = SAMPLE_LOG[run.state] ?? []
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
        <span className="ml-1 truncate text-[11.5px] text-terminal-muted">
          {run.job_name} — {run.spec_name}
        </span>
        <span className={cn('ml-auto inline-flex shrink-0 items-center gap-1.5 text-[11.5px] font-medium', tone)}>
          {live && <span className="inline-block size-1.5 animate-pulse rounded-full bg-current" aria-hidden />}
          {label}
        </span>
      </div>

      {/* 流れ */}
      <div
        role="log"
        tabIndex={0}
        aria-label={`${run.job_name} のログ`}
        className="scroll-thin max-h-[58dvh] min-h-[300px] overflow-auto py-3 text-[12.5px] leading-[1.8] text-terminal-fg"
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
              <span className="inline-block h-[15px] w-[7px] translate-y-[4px] animate-pulse bg-terminal-fg" />
            </div>
          )}
        </div>
      </div>

      {/* 窓の下の帯 */}
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-t border-white/10 bg-white/[0.03] px-3.5 py-1.5 text-[11px] text-terminal-muted">
        <span>{run.created_at}</span>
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
  const params = useParams<{ id: string }>()
  const [jobs, setJobs] = useState<JobDef[]>(seedJobs)
  const [runs, setRuns] = useState<JobRun[]>(seedRuns)
  const [dialog, setDialog] = useState<{ mode: 'create' } | { mode: 'edit'; job: JobDef } | null>(null)
  const [runTarget, setRunTarget] = useState<JobDef | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<JobDef | null>(null)
  const [logRun, setLogRun] = useState<JobRun | null>(null)
  const [limit, setLimit] = useState(6)
  const [jobsOpen, setJobsOpen] = useState(true)
  const [stateFilter, setStateFilter] = useState<'all' | JobState>('all')
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const jobsWithState = useMemo(() => jobs.map((job) => ({ job, state: jobStateOf(job, runs) })), [jobs, runs])
  const stateCounts = useMemo(
    () => ({
      running: jobsWithState.filter((item) => item.state === 'running').length,
      ready: jobsWithState.filter((item) => item.state === 'ready').length,
      failed: jobsWithState.filter((item) => item.state === 'failed').length,
      blocked: jobsWithState.filter((item) => item.state === 'blocked').length,
    }),
    [jobsWithState],
  )
  const visibleJobs = jobsWithState.filter((item) => stateFilter === 'all' || item.state === stateFilter)

  const sortedRuns = useMemo(
    () => [...runs].sort((a, b) => b.created_at.localeCompare(a.created_at, 'ja')),
    [runs],
  )
  const visibleRuns = sortedRuns.slice(0, limit)

  function startRun(job: JobDef) {
    const id = `run-${Date.now().toString(36)}`
    const run: JobRun = {
      id,
      job_id: job.id,
      job_name: job.name,
      spec_name: job.spec_name,
      trigger: 'manual',
      state: 'starting',
      reason: '',
      exit_code: null,
      created_at: 'たった今',
    }
    setRuns((prev) => [run, ...prev])
    setJobs((prev) => prev.map((j) => (j.id === job.id ? { ...j, last_run: { id, state: 'starting', reason: '', exit_code: null, created_at: 'たった今' } } : j)))
    window.setTimeout(() => setRuns((prev) => prev.map((r) => (r.id === id ? { ...r, state: 'running' } : r))), 1400)
    window.setTimeout(() => {
      setRuns((prev) => prev.map((r) => (r.id === id ? { ...r, state: 'succeeded', exit_code: 0 } : r)))
      setJobs((prev) =>
        prev.map((j) => (j.id === job.id ? { ...j, last_run: { id, state: 'succeeded', reason: '', exit_code: 0, created_at: 'たった今' } } : j)),
      )
    }, 4200)
  }

  function stopRun(run: JobRun) {
    setRuns((prev) => prev.map((r) => (r.id === run.id ? { ...r, state: 'cancelled', reason: '手で止めました' } : r)))
  }

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="ジョブ"
        description="一度だけ、または決まった時刻に動かす仕事です。サイトの裏で行う集計やバックアップに向いています。"
        terms={<TermLink term="ジョブ" />}
        actions={
          <Button variant="primary" size="md" onClick={() => setDialog({ mode: 'create' })}>
            <Plus className="size-4" aria-hidden />
            ジョブを作る
          </Button>
        }
      />

      {jobs.length === 0 ? (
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
            <span className="text-[14px] font-semibold tracking-tight text-foreground">動かすジョブ</span>
            <span className="text-[12px] text-muted-foreground tnum">{jobs.length} 件</span>
            <span className="h-px flex-1 bg-line" aria-hidden />
            <span className="text-[12px] text-muted-foreground">{jobsOpen ? 'たたむ' : '開く'}</span>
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
            <span className="text-[12px] text-muted-foreground tnum">
              {visibleJobs.length} / {jobs.length} 件
            </span>
          </div>

          {visibleJobs.length === 0 ? (
            <p className="mb-6 rounded-card border border-dashed border-line bg-inset px-4 py-8 text-center text-[13px] text-muted-foreground">
              当てはまるジョブはありません。
            </p>
          ) : (
            <TableWrap>
              <table>
                <thead>
                  <tr>
                    <Th className="w-[112px]">状態</Th>
                    <Th>ジョブ</Th>
                    <Th>いつ・次の回</Th>
                    <Th>spec と大きさ</Th>
                    <Th>前の回の結果</Th>
                    <Th className="w-[370px]">操作</Th>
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
                          <span className="block font-mono text-[13px] font-semibold tracking-tight text-foreground">
                            {job.name}
                          </span>
                          <span
                            className={cn(
                              'mt-1 inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[10.5px] font-medium',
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
                            <p className="mt-1.5 flex items-start gap-1.5 text-[11.5px] leading-snug text-danger">
                              <TriangleAlert className="mt-0.5 size-3 shrink-0" aria-hidden />
                              spec「{job.spec_name}」が見つかりません。
                            </p>
                          )}
                        </Td>
                        <Td className="text-[12.5px]">
                          <span className="block text-foreground">{job.schedule.text}</span>
                          <span className="mt-0.5 block text-[11.5px] text-muted-foreground">
                            次: {job.next_run_at ?? '予定はありません'}
                          </span>
                        </Td>
                        <Td className="text-[12.5px]">
                          <Mono className="font-medium text-foreground">{job.spec_name}</Mono>
                          <span className="mt-0.5 block text-[11.5px] text-muted-foreground tnum">
                            {formatSize(job.cpu, job.memory_mb)}
                          </span>
                          <span
                            className="mt-0.5 block max-w-[280px] truncate font-mono text-[11px] text-faint"
                            title={job.command}
                          >
                            {job.command}
                          </span>
                        </Td>
                        <Td>
                          {last ? (
                            <>
                              <RunStateMark state={last.state} />
                              <span className="mt-0.5 block text-[11.5px] text-muted-foreground tnum">
                                {last.created_at}
                                {last.reason ? `・${last.reason}` : ''}
                              </span>
                            </>
                          ) : (
                            <span className="text-[12px] text-muted-foreground">まだ動いていません</span>
                          )}
                        </Td>
                        <Td>
                          <div className="flex flex-wrap items-center gap-1">
                            <Button
                              variant="primary"
                              size="xs"
                              disabled={!job.spec_exists}
                              title={!job.spec_exists ? 'spec が見つからないため動かせません' : undefined}
                              onClick={() => setRunTarget(job)}
                            >
                              <Play className="size-3" aria-hidden />
                              今すぐ動かす
                            </Button>
                            <Button
                              variant="outline"
                              size="xs"
                              disabled={job.schedule.kind === 'manual'}
                              title={job.schedule.kind === 'manual' ? '手で動かすジョブに予定はありません' : undefined}
                              onClick={() => setJobs((prev) => prev.map((j) => (j.id === job.id ? { ...j, enabled: !j.enabled } : j)))}
                            >
                              {job.enabled ? '予定を休む' : '予定を再開する'}
                            </Button>
                            <Button variant="ghost" size="xs" onClick={() => setDialog({ mode: 'edit', job })}>
                              変える
                            </Button>
                            <Button
                              variant="ghost"
                              size="xs"
                              className="text-muted-foreground hover:text-danger"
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

      <h2 className="mb-2 text-[14px] font-semibold tracking-tight">実行の記録</h2>
      {sortedRuns.length === 0 ? (
        <p className="rounded-card border border-dashed border-line bg-inset px-4 py-8 text-center text-[12.5px] text-muted-foreground">
          まだ実行の記録はありません。
        </p>
      ) : (
        <>
          <TableWrap>
            <table>
              <thead>
                <tr>
                  <Th className="w-[130px]">いつ</Th>
                  <Th>ジョブ</Th>
                  <Th className="w-[76px]">きっかけ</Th>
                  <Th>結果</Th>
                  <Th className="w-[120px]">
                    <span className="sr-only">操作</span>
                  </Th>
                </tr>
              </thead>
              <tbody>
                {visibleRuns.map((run) => {
                  const stoppable = run.state === 'queued' || run.state === 'starting' || run.state === 'running'
                  return (
                    <tr key={run.id} className="border-t border-line hover:bg-inset/70">
                      <Td className="text-[12px] text-muted-foreground tnum">{run.created_at}</Td>
                      <Td>
                        <span className="block font-mono text-[12px] font-medium">{run.job_name}</span>
                        <span className="block font-mono text-[11px] text-muted-foreground">{run.spec_name}</span>
                      </Td>
                      <Td className="text-[12px] text-muted-foreground">{run.trigger === 'manual' ? '手で' : '予定'}</Td>
                      <Td>
                        <RunStateMark state={run.state} />
                        {run.reason && <p className="mt-0.5 text-[11.5px] text-muted-foreground">{run.reason}</p>}
                        {typeof run.exit_code === 'number' && (
                          <p className="mt-0.5 text-[11.5px] text-muted-foreground tnum">終了コード {run.exit_code}</p>
                        )}
                      </Td>
                      <Td>
                        <div className="flex items-center justify-end gap-1">
                          <Button variant="ghost" size="xs" onClick={() => setLogRun(run)}>
                            ログ
                          </Button>
                          {stoppable && (
                            <Button variant="ghost" size="xs" className="text-danger hover:bg-danger-soft" onClick={() => stopRun(run)}>
                              止める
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
          {limit < sortedRuns.length && (
            <div className="mt-2.5 flex justify-center">
              <Button variant="outline" size="sm" onClick={() => setLimit((n) => n + 6)}>
                もっと見る（残り {sortedRuns.length - limit} 件）
              </Button>
            </div>
          )}
        </>
      )}

      {dialog && (
        <JobDialog
          job={dialog.mode === 'edit' ? dialog.job : null}
          existingNames={jobs.map((j) => j.name)}
          onClose={() => setDialog(null)}
          onSave={(job) => {
            setJobs((prev) => (dialog.mode === 'edit' ? prev.map((j) => (j.id === job.id ? job : j)) : [...prev, job]))
            setDialog(null)
            setNotice({
              title: dialog.mode === 'edit' ? 'ジョブを変えました' : 'ジョブを作りました',
              body: job.schedule.kind === 'manual' ? '「今すぐ動かす」から実行できます。' : `次は ${job.next_run_at ?? '予定どおり'} に動きます。`,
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
          if (runTarget) startRun(runTarget)
        }}
      >
        {runTarget && (
          <p>
            実行の記録に 1 行増えます。前の回がまだ動いているときは、終わるのを待たずに新しい回が始まります。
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
          setJobs((prev) => prev.filter((j) => j.id !== deleteTarget.id))
          setNotice({ title: 'ジョブを削除しました', body: 'これまでの実行の記録は残ります。' })
        }}
      >
        予定もコマンドもなくなります。これまでの実行の記録は残りますが、新しい実行はされません。
      </ConfirmDialog>

      <Dialog
        open={Boolean(logRun)}
        onOpenChange={(open) => !open && setLogRun(null)}
        title={logRun ? `${logRun.job_name} のログ` : ''}
        description={logRun ? `${logRun.created_at} ・ ${logRun.spec_name}` : undefined}
        width="3xl"
        bodyClassName="px-3 pb-3 pt-0"
        footer={
          logRun ? (
            <>
              <CopyButton value={(SAMPLE_LOG[logRun.state] ?? []).join('\n')} label />
              <Button variant="primary" size="md" onClick={() => setLogRun(null)}>
                閉じる
              </Button>
            </>
          ) : undefined
        }
      >
        {logRun && (
          <div className="space-y-2">
            <RunLogConsole run={logRun} />
            <p className="px-1 text-[11.5px] text-muted-foreground">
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
  existingNames,
  onClose,
  onSave,
}: {
  job: JobDef | null
  existingNames: string[]
  onClose: () => void
  onSave: (job: JobDef) => void
}) {
  const [name, setName] = useState(job?.name ?? '')
  const [specId, setSpecId] = useState(job?.spec_id ?? specs[0]?.id ?? '')
  const [cpu, setCpu] = useState(job?.cpu ?? 0.25)
  const [memoryMb, setMemoryMb] = useState(job?.memory_mb ?? 256)
  const [command, setCommand] = useState(job?.command ?? '')
  const [kind, setKind] = useState<ScheduleKind>(job?.schedule.kind ?? 'daily')
  const [time, setTime] = useState('07:00')
  const [weekday, setWeekday] = useState('sun')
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
    if (kind === 'hourly') return '毎時 0 分（日本時間）'
    if (kind === 'daily') return `毎日 ${time}（日本時間）`
    const days: Record<string, string> = { sun: '日', mon: '月', tue: '火', wed: '水', thu: '木', fri: '金', sat: '土' }
    return `毎週 ${days[weekday]}曜日 ${time}（日本時間）`
  }

  function submit() {
    setTouched(true)
    if (nameError || commandError) return
    const spec = specs.find((s) => s.id === specId)
    onSave({
      id: job?.id ?? `job-${Date.now().toString(36)}`,
      name: name.trim(),
      spec_id: specId,
      spec_name: spec?.name ?? 'unknown',
      spec_exists: Boolean(spec),
      cpu,
      memory_mb: memoryMb,
      command: command.trim(),
      schedule: { kind, text: scheduleText() },
      enabled: job?.enabled ?? true,
      next_run_at: kind === 'manual' ? null : '12月26日 07:00',
      last_run: job?.last_run ?? null,
    })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={job ? 'ジョブを変える' : '新しいジョブ'}
      description="決まった時刻に、決まったコマンドを動かします。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            やめる
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            {job ? '保存する' : '作る'}
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="名前" htmlFor="job-name" error={touched ? nameError : ''}>
            <input
              id="job-name"
              value={name}
              data-autofocus
              spellCheck={false}
              placeholder="例: daily-digest"
              onChange={(e) => setName(e.target.value)}
              className={cn(inputClass, 'font-mono text-[12.5px]')}
            />
          </Field>
          <Field label="動かす spec" htmlFor="job-spec">
            <Select id="job-spec" value={specId} onChange={(e) => setSpecId(e.target.value)}>
              {specs.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}（v{s.version}）
                </option>
              ))}
            </Select>
          </Field>
        </div>

        <div>
          <p className="mb-1.5 text-[12.5px] font-medium">大きさ</p>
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
            onChange={(e) => setCommand(e.target.value)}
            className={cn(inputClass, 'font-mono text-[12.5px]')}
          />
        </Field>

        <div className="rounded-xl border border-line bg-inset p-3">
          <p className="mb-2 text-[12.5px] font-medium">いつ動かすか</p>
          <div className="flex flex-wrap gap-1.5">
            {SCHEDULE_KINDS.map((option) => (
              <button
                key={option.value}
                type="button"
                aria-pressed={kind === option.value}
                onClick={() => setKind(option.value)}
                className={cn(
                  'h-7 rounded-lg border px-2.5 text-[12.5px] font-medium transition-colors',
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
                <Field label="曜日" htmlFor="job-weekday" className="w-[120px]">
                  <Select id="job-weekday" value={weekday} onChange={(e) => setWeekday(e.target.value)}>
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
                <Field label="時刻（日本時間）" htmlFor="job-time" className="w-[140px]">
                  <input id="job-time" type="time" value={time} onChange={(e) => setTime(e.target.value)} className={cn(inputClass, 'tnum')} />
                </Field>
              )}
            </div>
          )}
          <p className="mt-2 flex items-center gap-1.5 text-[11.5px] text-muted-foreground">
            <Mono>{scheduleText()}</Mono>
            <TermLink term="スケジュール" />
          </p>
        </div>

        <Callout tone="info">前の回がまだ動いていたら、その回は飛ばします。重ねて動くことはありません。</Callout>
      </div>
    </Dialog>
  )
}
