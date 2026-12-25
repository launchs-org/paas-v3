import {
  ArrowLeft,
  Boxes,
  Check,
  Database,
  ExternalLink,
  Pencil,
  Plus,
  RotateCw,
  Server,
  Square,
  Timer,
  Trash2,
  X,
} from 'lucide-react'
import { Link } from '@/lib/router'
import { useRouter } from '@/lib/router'
import { useState } from 'react'
import { api, ApiError, errorText } from '@/api/client'
import { githubApi } from '@/api/github'
import { useRefresh } from '@/api/hooks'
import type { Mount, Port, Workload } from '@/api/types'
import { workloadApi, type EnvRow, type FileRow, type WorkloadChange, type WorkloadDetail } from '@/api/workload'
import { dateTime } from '@/lib/format'
import {
  CopyButton,
  DiffBar,
  Field,
  ReplicaPicker,
  Select,
  SizePicker,
  TermLink,
  type DiffRow,
} from '@/components/launchs/controls'
import { ConfirmDialog, NoticeDialog } from '@/components/launchs/dialog'
import { LogViewer } from '@/components/launchs/log-viewer'
import { MetricsPanel } from '@/components/launchs/metrics'
import { Callout, FieldError, Mono, StatusMark, inputClass, textareaClass } from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { cn, formatSize } from '@/lib/utils'

export type PanelTab = 'overview' | 'run' | 'mounts' | 'files' | 'services' | 'metrics' | 'logs' | 'scaling' | 'versions'

const TABS: { key: PanelTab; label: string }[] = [
  { key: 'overview', label: '概要' },
  { key: 'run', label: '起動設定' },
  { key: 'mounts', label: 'マウント' },
  { key: 'files', label: '設定ファイル' },
  { key: 'services', label: 'サービス' },
  { key: 'metrics', label: 'メトリクス' },
  { key: 'logs', label: 'ログ' },
  { key: 'scaling', label: 'スケーリング' },
  { key: 'versions', label: '更新履歴' },
]

const ENV_NAME = /^[A-Z_][A-Z0-9_]*$/
const PORT_NAME = /^[a-z][a-z0-9-]*$/

interface DraftState {
  cpu: number
  memory_mb: number
  count: number
  command: string
  args: string
  envs: EnvRow[]
  files: FileRow[]
  mounts: Mount[]
  ports: Port[]
}

/** 変えた項目だけを、API の形にする。値を変えていない env とファイルは、値を省いて今の値を残す */
function changeOf(base: DraftState, draft: DraftState): WorkloadChange {
  const words = (text: string) => text.split(/\s+/).filter(Boolean)
  const same = (first: unknown, second: unknown) => JSON.stringify(first) === JSON.stringify(second)
  const change: WorkloadChange = {}
  if (draft.cpu !== base.cpu) change.cpu = draft.cpu
  if (draft.memory_mb !== base.memory_mb) change.memory_mb = draft.memory_mb
  if (draft.command !== base.command) change.command = words(draft.command)
  if (draft.args !== base.args) change.args = words(draft.args)
  if (!same(draft.envs, base.envs)) {
    change.env = draft.envs.map((env) => (base.envs.some((second) => second.name === env.name && second.value === env.value) ? { name: env.name } : { name: env.name, value: env.value }))
  }
  if (!same(draft.files, base.files)) {
    change.files = draft.files.map((file) => (base.files.some((second) => second.path === file.path && second.content === file.content) ? { path: file.path } : { path: file.path, content: file.content }))
  }
  if (!same(draft.ports, base.ports)) change.ports = draft.ports
  return change
}

function toDraft(workload: WorkloadDetail): DraftState {
  return {
    cpu: workload.cpu,
    memory_mb: workload.memory_mb,
    count: workload.count,
    command: workload.command.join(' '),
    args: workload.args.join(' '),
    envs: workload.env.map((env) => ({ ...env })),
    files: workload.files.map((file) => ({ ...file })),
    mounts: workload.mounts.map((mount) => ({ ...mount })),
    ports: workload.ports.map((port) => ({ ...port })),
  }
}

function WorkloadIcon({ workload, className }: { workload: WorkloadDetail; className?: string }) {
  const Icon = workload.database ? Database : workload.ports.length === 0 ? Timer : workload.name.includes('api') ? Server : Boxes
  return <Icon className={className} aria-hidden />
}

function readDroppedFile(file: File, onText: (text: string) => void) {
  file.text().then(onText).catch(() => undefined)
}

export function WorkloadPanel({
  workload,
  projectId,
  variant = 'sheet',
  onClose,
  initialTab = 'overview',
}: {
  workload: WorkloadDetail
  projectId: string
  variant?: 'sheet' | 'page'
  onClose?: () => void
  initialTab?: PanelTab
}) {
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const actions = workloadApi(projectId, workload.id)
  const [tab, setTab] = useState<PanelTab>(initialTab)
  // 直している内容。触っていない間は null で、サーバーの今の値をそのまま出す(読み直しで入力が消えないように)。
  const [edited, setEdited] = useState<DraftState | null>(null)
  const [picked, setPicked] = useState<number | null>(null)

  const [stopOpen, setStopOpen] = useState(false)
  const [restartOpen, setRestartOpen] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [applyOpen, setApplyOpen] = useState(false)
  const [rollbackVersion, setRollbackVersion] = useState<number | null>(null)
  const [gitUnlinkOpen, setGitUnlinkOpen] = useState(false)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)
  const [portsTouched, setPortsTouched] = useState(false)

  const base = toDraft(workload)
  const draft = edited ?? base
  const setDraft = (change: (current: DraftState) => DraftState) => setEdited((current) => change(current ?? base))
  const scalingCount = picked ?? workload.count
  const setScalingCount = (count: number) => setPicked(count)
  const status = workload.status
  const appliedVersion = workload.spec_version
  const reflectedAt = workload.last_reflected_at ? dateTime(workload.last_reflected_at) : null
  const autoUpdate = workload.github?.auto_update ?? false
  const allVolumes = workload.volumes.map((volume) => volume.name)

  /** 操作を送って、結果を窓で知らせる */
  async function run(action: () => Promise<unknown>, done?: { title: string; body: string }) {
    try {
      await action()
      await refresh()
      if (done) setNotice(done)
      return true
    } catch (caught) {
      await refresh()
      setNotice({ title: 'うまくいきませんでした', body: errorText(caught) })
      return false
    }
  }

  /* -------------------------- 差分 -------------------------- */

  const diffRows = ((): DiffRow[] => {
    const rows: DiffRow[] = []
    if (draft.cpu !== base.cpu || draft.memory_mb !== base.memory_mb) {
      rows.push({ kind: 'changed', text: `大きさを ${formatSize(draft.cpu, draft.memory_mb)} に変更` })
    }
    if (draft.count !== base.count) rows.push({ kind: 'changed', text: `台数を ${draft.count} 台に変更` })
    if (draft.command !== base.command) rows.push({ kind: 'changed', text: 'Command を変更' })
    if (draft.args !== base.args) rows.push({ kind: 'changed', text: 'Args を変更' })

    const baseEnv = new Map(base.envs.map((env) => [env.name, env]))
    const draftEnv = new Map(draft.envs.map((env) => [env.name, env]))
    draft.envs.forEach((env) => {
      const before = baseEnv.get(env.name)
      if (!before) rows.push({ kind: 'added', text: `環境変数 ${env.name} を追加` })
      else if (before.value !== env.value || before.secret !== env.secret) {
        rows.push({ kind: 'changed', text: `環境変数 ${env.name} を変更` })
      }
    })
    base.envs.forEach((env) => {
      if (!draftEnv.has(env.name)) rows.push({ kind: 'removed', text: `環境変数 ${env.name} を削除` })
    })

    const baseFiles = new Map(base.files.map((file) => [file.path, file]))
    const draftFiles = new Map(draft.files.map((file) => [file.path, file]))
    draft.files.forEach((file) => {
      const before = baseFiles.get(file.path)
      if (!before) rows.push({ kind: 'added', text: `設定ファイル ${file.path} を追加` })
      else if (before.content !== file.content || before.secret !== file.secret) {
        rows.push({ kind: 'changed', text: `設定ファイル ${file.path} を変更` })
      }
    })
    base.files.forEach((file) => {
      if (!draftFiles.has(file.path)) rows.push({ kind: 'removed', text: `設定ファイル ${file.path} を削除` })
    })

    const mountKey = (mount: Mount) => `${mount.volume}:${mount.path}`
    const baseMounts = new Set(base.mounts.map(mountKey))
    const draftMounts = new Set(draft.mounts.map(mountKey))
    draft.mounts.forEach((mount) => {
      if (!baseMounts.has(mountKey(mount))) rows.push({ kind: 'added', text: `マウント ${mount.path} を追加` })
    })
    base.mounts.forEach((mount) => {
      if (!draftMounts.has(mountKey(mount))) rows.push({ kind: 'removed', text: `マウント ${mount.path} を外す` })
    })

    const portKey = (port: Port) => `${port.name}:${port.port}:${port.protocol}`
    const basePorts = new Set(base.ports.map(portKey))
    const draftPorts = new Set(draft.ports.map(portKey))
    draft.ports.forEach((port) => {
      if (!basePorts.has(portKey(port))) rows.push({ kind: 'added', text: `ポート ${port.name || '(未入力)'} を追加` })
    })
    base.ports.forEach((port) => {
      if (!draftPorts.has(portKey(port))) rows.push({ kind: 'removed', text: `ポート ${port.name} を削除` })
    })
    draft.ports.forEach((port) => {
      const before = base.ports.find((item) => item.name === port.name)
      if (before && portKey(before) !== portKey(port)) rows.push({ kind: 'changed', text: `ポート ${port.name} を変更` })
    })

    return rows
  })()

  const portError = (port: Port, index: number): string => {
    const name = port.name.trim()
    if (name === '') return 'ポートの名前を入れてください。'
    if (!PORT_NAME.test(name)) return '小文字の英字で始めて、英数字とハイフンで入れてください。'
    if (draft.ports.some((item, indexItem) => indexItem !== index && item.name.trim() === name)) return '同じ名前のポートがもうあります。'
    if (!Number.isInteger(port.port) || port.port < 1 || port.port > 65535) return '1 〜 65535 の数字を入れてください。'
    return ''
  }
  const hasPortError = draft.ports.some((port, index) => portError(port, index) !== '')

  // 自動の入れ替えを止めているもの(古い版に戻した)は、このワークロードだけを直す。
  const follows = workload.spec?.workloads.find((used) => used.id === workload.id)?.follow ?? false
  const otherWorkloads = follows ? (workload.spec?.workloads ?? []).filter((used) => used.id !== workload.id && used.follow).map((used) => used.name) : []

  const routeHits = workload.routes.flatMap((route) =>
    route.paths
      .filter((path) => path.workload_id === workload.id)
      .map((path) => ({ host: route.alias || route.host, url: route.alias_url || route.url, path: path.path, port: path.port })),
  )

  function discard() {
    setEdited(null)
    setPortsTouched(false)
  }

  /** 直した項目だけを送る。spec を追っているワークロードは spec を直す(同じ spec を使うものにも反映される) */
  async function applyDraft() {
    setApplyOpen(false)
    const ok = await run(async () => {
      const change = changeOf(base, draft)
      if (Object.keys(change).length > 0) {
        if (workload.spec && follows) {
          const result = await api.patch<{ failed: string[] }>(`/projects/${projectId}/specs/${workload.spec.id}`, change)
          if (result.failed.length > 0) throw new ApiError(409, 'apply_failed', `次のワークロードは入れ替えられませんでした: ${result.failed.join('、')}`)
        } else {
          await actions.update(change)
        }
      }
      for (const mount of base.mounts) {
        if (!draft.mounts.some((next) => next.volume === mount.volume && next.path === mount.path)) await actions.unmount(mount.volume)
      }
      for (const mount of draft.mounts) {
        if (!base.mounts.some((before) => before.volume === mount.volume && before.path === mount.path)) await actions.mount(mount.volume, mount.path)
      }
      if (draft.count !== base.count) await actions.scale(draft.count)
    }, { title: '反映しました', body: 'コンテナの入れ替えが終わると、状態の表示が切り替わります。前の版には、更新履歴のタブから戻せます。' })
    if (ok) {
      setEdited(null)
      setPicked(null)
      setPortsTouched(false)
    }
  }

  const diffBar = (className?: string) =>
    diffRows.length > 0 ? (
      <DiffBar
        rows={diffRows}
        onDiscard={discard}
        onApply={() => setApplyOpen(true)}
        applyDisabled={tab === 'services' && hasPortError}
        className={cn('static', className)}
        note="破棄すると、反映前の変更はぜんぶ元に戻ります。"
      />
    ) : null

  /* -------------------------- 概要 -------------------------- */

  function renderOverview() {
    const problem = workload.problems[0]
    const containers = workload.containers.filter((container) => container.state !== 'terminated')
    const running = status === 'running'
    return (
      <div className="space-y-5">
        {problem && (
          <Callout tone="danger" title={`何が起きたか:${problem.title}`}>
            <p className="mt-1.5 font-medium text-foreground">考えられる理由</p>
            <ul className="mt-1 list-disc space-y-1 pl-4">
              {problem.causes.map((cause) => (
                <li key={cause}>{cause}</li>
              ))}
            </ul>
            <p className="mt-2.5 font-medium text-foreground">次にすること</p>
            <ol className="mt-1 list-decimal space-y-1 pl-4">
              {problem.next_steps.map((step) => (
                <li key={step}>{step}</li>
              ))}
            </ol>
          </Callout>
        )}

        <Section title="スケール">
          <div className="flex flex-wrap items-center gap-2.5">
            <Button
              variant="outline"
              size="sm"
              aria-label="台数を 1 つ減らす"
              disabled={draft.count <= 0}
              onClick={() => setDraft((data) => ({ ...data, count: Math.max(0, data.count - 1) }))}
            >
              −
            </Button>
            <span className="min-w-9 text-center tnum text-[26px] leading-none font-semibold">{draft.count}</span>
            <span className="-ml-1 text-[12.5px] text-muted-foreground">台</span>
            <Button
              variant="outline"
              size="sm"
              aria-label="台数を 1 つ増やす"
              disabled={draft.count >= 5}
              onClick={() => setDraft((data) => ({ ...data, count: Math.min(5, data.count + 1) }))}
            >
              ＋
            </Button>
            <span className="text-[11.5px] text-muted-foreground">
              0〜5 台(今は <span className="tnum">{workload.ready_count} 台</span>が稼働中)
            </span>
          </div>
          {draft.count !== base.count && (
            <div className="mt-2.5 flex flex-wrap items-center gap-2 rounded-lg border border-warning/30 bg-warning-soft/60 px-2.5 py-2 text-[12px]">
              <span className="font-medium tnum">
                {base.count} → {draft.count} に変更
              </span>
              <Button variant="ghost" size="xs" onClick={() => setDraft((data) => ({ ...data, count: base.count }))}>
                戻す
              </Button>
              <Button variant="primary" size="xs" onClick={() => setApplyOpen(true)}>
                反映する
              </Button>
            </div>
          )}
        </Section>

        <Section title="コンテナ">
          {containers.length === 0 ? (
            <p className="text-[12.5px] text-muted-foreground">稼働中のコンテナはありません。</p>
          ) : (
            <ul className="space-y-1.5">
              {containers.map((container) => (
                <li key={container.name}>
                  <button
                    type="button"
                    onClick={() => setTab('logs')}
                    className="flex w-full flex-wrap items-center gap-x-2 gap-y-1 rounded-lg border border-line bg-inset/60 px-2 py-1.5 text-left transition-colors hover:border-line-strong hover:bg-subtle"
                  >
                    <Mono className="min-w-0 flex-1 truncate font-medium">{container.name}</Mono>
                    <span
                      className={cn(
                        'inline-flex items-center gap-1 text-[11px] font-medium',
                        container.state === 'running' ? 'text-success' : 'text-accent',
                      )}
                    >
                      {container.state === 'running' ? (
                        <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
                      ) : (
                        <span className="inline-block size-1.5 rounded-full bg-accent" aria-hidden />
                      )}
                      {container.state === 'running' ? '稼働中' : '起動中'}
                    </span>
                    <span className="text-[11px] text-muted-foreground tnum">再起動 {container.restarts} 回</span>
                    <span className="text-[11px] text-muted-foreground tnum">{container.started_at}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Section>

        <Section title="公開 URL">
          {workload.urls.length === 0 ? (
            <p className="text-[12.5px] text-muted-foreground">外には公開していません。</p>
          ) : (
            <ul className="space-y-1.5">
              {workload.urls.map((url) => (
                <li key={url} className="rounded-lg border border-line bg-inset/60 px-2 py-1.5">
                  <div className="flex items-center gap-1.5">
                    {running ? (
                      <a
                        href={url}
                        target="_blank"
                        rel="noreferrer"
                        className="min-w-0 flex-1 truncate font-mono text-[12px] text-accent hover:underline"
                      >
                        {url}
                      </a>
                    ) : (
                      <span className="min-w-0 flex-1 truncate font-mono text-[12px] text-muted-foreground">{url}</span>
                    )}
                    <ExternalLink className="size-3.5 shrink-0 text-faint" aria-hidden />
                    <CopyButton value={url} />
                  </div>
                  {!running && (
                    <p className="mt-1 text-[11.5px] text-muted-foreground">まだ動き始めていないので、今は開けません。</p>
                  )}
                </li>
              ))}
            </ul>
          )}
        </Section>

        {workload.github && (
          <Section title="GitHub の結び付き">
            <div className="rounded-xl border border-line bg-inset/60 p-3">
              <p className="text-[12.5px] font-medium text-foreground">GitHub と結び付いています</p>
              <p className="mt-1 text-[12px] leading-relaxed text-muted-foreground">
                <Mono>{workload.github.repository}</Mono> の <Mono>{workload.github.branch}</Mono> に push すると、
                {autoUpdate ? '新しい版を作って自動で入れ替わります。' : 'いまは自動では入れ替えません。'}
              </p>
              <p className="mt-1 text-[12px] text-muted-foreground">
                反映した commit: <Mono>{workload.github.commit || 'まだありません'}</Mono>
              </p>
              <div className="mt-2 flex flex-wrap gap-1.5">
                <Button
                  variant="outline"
                  size="xs"
                  onClick={() => {
                    const link = workload.github!
                    void run(() => githubApi.setAutoUpdate(projectId, link.id, !autoUpdate), {
                      title: autoUpdate ? '自動更新を止めました' : '自動更新を始めました',
                      body: autoUpdate ? 'これから push しても、自動では入れ替わりません。' : 'これから push するたびに、新しい版に入れ替わります。',
                    })
                  }}
                >
                  {autoUpdate ? '自動更新を止める' : '自動更新を始める'}
                </Button>
                <Button
                  variant="ghost"
                  size="xs"
                  className="text-danger hover:bg-danger-soft hover:text-danger"
                  onClick={() => setGitUnlinkOpen(true)}
                >
                  結び付けを解除する
                </Button>
              </div>
            </div>
          </Section>
        )}

        <Section title="詳しいこと">
          <dl className="grid grid-cols-2 gap-x-4 gap-y-3">
            <ItemList label="中身">
              {workload.origin.kind === 'github'
                ? 'GitHub のリポジトリ'
                : workload.origin.kind === 'template'
                  ? `テンプレート「${workload.origin.template_name}」`
                  : 'イメージ'}
            </ItemList>
            <ItemList label="スペックの版">
              <span className="tnum">v{appliedVersion}</span>
              <span className="ml-1.5 text-[11.5px] text-success">反映中</span>
              {diffRows.length > 0 && <span className="ml-1.5 text-[11.5px] text-warning">未反映の変更あり</span>}
            </ItemList>
            <ItemList label="作成">{dateTime(workload.created_at)}</ItemList>
            <ItemList label="最後に反映した日時">{reflectedAt ?? 'まだありません'}</ItemList>
            <ItemList label="環境変数">
              <span className="tnum">{draft.envs.length} 件</span>
            </ItemList>
            <ItemList label="マウント">
              <span className="tnum">{draft.mounts.length} 件</span>
            </ItemList>
            <ItemList label="内部の名前" className="col-span-2">
              <Mono className="break-all">{workload.internal_address}</Mono>
            </ItemList>
            <ItemList label="spec" className="col-span-2">
              {workload.spec ? (
                <Link href={`/projects/${projectId}/specs`} className="font-mono text-[12px] text-accent underline-offset-4 hover:underline">
                  {workload.spec.name}
                </Link>
              ) : (
                <span className="text-muted-foreground">使っていません</span>
              )}
            </ItemList>
          </dl>
        </Section>
      </div>
    )
  }

  /* -------------------------- 起動設定 -------------------------- */

  function renderRun() {
    return (
      <div className="space-y-5">
        {diffBar()}
        <Section title="環境変数">
          <p className="mb-2 text-[12px] leading-relaxed text-muted-foreground">
            <TermLink term="環境変数">環境変数</TermLink>は、アプリに外から渡す名前と値の組です。保存した値は、このプロジェクトの持ち主だけが読めます。
          </p>
          {draft.envs.length > 0 && (
            <div className="mb-1.5 flex items-center gap-2 px-2.5 text-[11px] text-muted-foreground">
              <span className="w-[40%]">名前</span>
              <span>値</span>
            </div>
          )}
          {draft.envs.length === 0 ? (
            <p className="rounded-xl border border-dashed border-line bg-inset px-3 py-4 text-center text-[12.5px] text-muted-foreground">
              環境変数はまだありません。
            </p>
          ) : (
            <ul className="space-y-1.5">
              {draft.envs.map((env, index) => (
                <EnvRowEditor
                  key={env.name}
                  index={index}
                  env={env}
                  changed={
                    Boolean(base.envs.find((second) => second.name === env.name)) &&
                    (base.envs.find((second) => second.name === env.name)?.value !== env.value ||
                      base.envs.find((second) => second.name === env.name)?.secret !== env.secret)
                  }
                  added={!base.envs.some((second) => second.name === env.name)}
                  existingNames={draft.envs.filter((_, indexItem) => indexItem !== index).map((event) => event.name)}
                  onSave={(next) => setDraft((data) => ({ ...data, envs: data.envs.map((event, indexItem) => (indexItem === index ? next : event)) }))}
                  onRemove={() => setDraft((data) => ({ ...data, envs: data.envs.filter((_, indexItem) => indexItem !== index) }))}
                />
              ))}
            </ul>
          )}
          <AddEnv
            existingNames={draft.envs.map((event) => event.name)}
            onAdd={(env) => setDraft((data) => ({ ...data, envs: [...data.envs, env] }))}
          />
        </Section>

        <Section title="起動のしかた">
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label="Command" htmlFor="wl-command" hint="空なら、イメージに入っている決まりのまま動きます。">
              <input
                id="wl-command"
                value={draft.command}
                onChange={(event) => setDraft((data) => ({ ...data, command: event.target.value }))}
                placeholder="例: uvicorn"
                className={cn(inputClass, 'font-mono text-[12px]')}
                spellCheck={false}
              />
            </Field>
            <Field label="Args" htmlFor="wl-args" hint="Command の後ろに付く言葉です。空白で区切ります。">
              <input
                id="wl-args"
                value={draft.args}
                onChange={(event) => setDraft((data) => ({ ...data, args: event.target.value }))}
                placeholder="例: app.main:app --port 8000"
                className={cn(inputClass, 'font-mono text-[12px]')}
                spellCheck={false}
              />
            </Field>
          </div>
        </Section>

        <Section title="大きさ">
          <p className="mb-2.5 text-[12.5px] leading-relaxed text-muted-foreground">
            <TermLink term="大きさ">大きさ</TermLink>は 1 台あたりに使える CPU とメモリです。
          </p>
          <SizePicker
            value={{ cpu: draft.cpu, memory_mb: draft.memory_mb }}
            onChange={(size) => setDraft((data) => ({ ...data, ...size }))}
          />
        </Section>
      </div>
    )
  }

  /* -------------------------- マウント -------------------------- */

  function renderMounts() {
    const usedVolumes = draft.mounts.map((mount) => mount.volume)
    return (
      <div className="space-y-5">
        {diffBar()}
        <Section title="マウント">
          <p className="mb-2.5 text-[12px] leading-relaxed text-muted-foreground">
            <TermLink term="ボリューム">ボリューム</TermLink>をアプリの中のパスに
            <TermLink term="マウント">マウント</TermLink>すると、その場所に書いたものが消えずに残ります。
          </p>
          {draft.mounts.length === 0 ? (
            <p className="rounded-xl border border-dashed border-line bg-inset px-3 py-4 text-center text-[12.5px] text-muted-foreground">
              マウントしているボリュームはありません。
            </p>
          ) : (
            <ul className="space-y-1.5">
              {draft.mounts.map((mount, index) => (
                <li key={`${index}-${mount.volume}`} className="flex flex-wrap items-center gap-1.5 rounded-xl border border-line bg-inset/60 px-2 py-1.5">
                  <Select
                    aria-label={`${index + 1} 行目のボリューム`}
                    value={mount.volume}
                    onChange={(event) =>
                      setDraft((data) => ({
                        ...data,
                        mounts: data.mounts.map((mount, indexItem) => (indexItem === index ? { ...mount, volume: event.target.value } : mount)),
                      }))
                    }
                    className="w-[164px] [&>select]:h-8 [&>select]:text-[12px]"
                  >
                    {Array.from(new Set([mount.volume, ...allVolumes])).map((name) => (
                      <option key={name} value={name}>
                        {name}
                      </option>
                    ))}
                  </Select>
                  <span className="text-faint" aria-hidden>
                    →
                  </span>
                  <input
                    value={mount.path}
                    onChange={(event) =>
                      setDraft((data) => ({
                        ...data,
                        mounts: data.mounts.map((mount, indexItem) => (indexItem === index ? { ...mount, path: event.target.value } : mount)),
                      }))
                    }
                    aria-label={`${mount.volume} をマウントするパス`}
                    placeholder="/app/data"
                    spellCheck={false}
                    className={cn(
                      inputClass,
                      'h-8 min-w-0 flex-1 font-mono text-[12px]',
                      !mount.path.startsWith('/') && 'border-danger focus:border-danger',
                    )}
                  />
                  <button
                    type="button"
                    aria-label={`${mount.volume} のマウントを外す`}
                    onClick={() => setDraft((data) => ({ ...data, mounts: data.mounts.filter((_, indexItem) => indexItem !== index) }))}
                    className="grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                  >
                    <X className="size-3.5" aria-hidden />
                  </button>
                </li>
              ))}
            </ul>
          )}
          {draft.mounts.some((mount) => !mount.path.trim().startsWith('/')) && (
            <FieldError>/ で始まるフォルダの場所を入れてください。</FieldError>
          )}
          <AddMount
            volumes={allVolumes.filter((name) => !usedVolumes.includes(name))}
            existing={draft.mounts.map((mount) => mount.path)}
            onAdd={(mount) => setDraft((data) => ({ ...data, mounts: [...data.mounts, mount] }))}
          />
          <p className="mt-2 text-[11.5px] leading-relaxed text-muted-foreground">
            ワークロードを削除しても、ボリュームは残ります。
          </p>
        </Section>
      </div>
    )
  }

  /* -------------------------- 設定ファイル -------------------------- */

  function renderFiles() {
    return (
      <div className="space-y-5">
        {diffBar()}
        <Section title="設定ファイル">
          <p className="mb-2.5 text-[12px] leading-relaxed text-muted-foreground">
            <TermLink term="設定ファイル">設定ファイル</TermLink>は、コードを変えずに差し替えたいファイルです。指定した場所に置きます。秘密の値は
            <TermLink term="環境変数">環境変数</TermLink>に入れてください。
          </p>
          {draft.files.length === 0 && (
            <p className="rounded-xl border border-dashed border-line bg-inset px-3 py-4 text-center text-[12.5px] text-muted-foreground">
              置いている設定ファイルはありません。
            </p>
          )}
          <div className="space-y-2.5">
            {draft.files.map((file, index) => (
              <div key={`${index}-${file.path}`} className="rounded-xl border border-line bg-inset/60 p-2.5">
                <div className="mb-1.5 flex flex-wrap items-center gap-1.5">
                  <div className="min-w-0 flex-1">
                    <label htmlFor={`file-path-${index}`} className="mb-1 block text-[11.5px] text-muted-foreground">
                      置き場所(アプリの中のパス)
                    </label>
                    <input
                      id={`file-path-${index}`}
                      value={file.path}
                      spellCheck={false}
                      placeholder="/app/config.yaml"
                      onChange={(event) =>
                        setDraft((data) => ({
                          ...data,
                          files: data.files.map((file, indexItem) => (indexItem === index ? { ...file, path: event.target.value } : file)),
                        }))
                      }
                      className={cn(
                        inputClass,
                        'h-8 font-mono text-[12px]',
                        !file.path.startsWith('/') && 'border-danger focus:border-danger',
                      )}
                    />
                  </div>
                  <div className="flex items-center gap-1.5 self-end">
                    <Button
                      variant="ghost"
                      size="xs"
                      className="text-danger hover:bg-danger-soft hover:text-danger"
                      onClick={() => setDraft((data) => ({ ...data, files: data.files.filter((_, indexItem) => indexItem !== index) }))}
                    >
                      <Trash2 className="size-3.5" aria-hidden />
                      このファイルを外す
                    </Button>
                  </div>
                </div>
                <textarea
                  aria-label={`${file.path || '設定ファイル'} の中身`}
                  value={file.secret ? '' : file.content}
                  disabled={file.secret}
                  placeholder={file.secret ? '秘密の値は、書き写して変更します' : '貼り付けるか、ファイルをドロップします'}
                  rows={4}
                  spellCheck={false}
                  onDragOver={(event) => event.preventDefault()}
                  onDrop={(event) => {
                    event.preventDefault()
                    const dropped = event.dataTransfer.files[0]
                    if (!dropped || file.secret) return
                    readDroppedFile(dropped, (text) =>
                      setDraft((data) => ({
                        ...data,
                        files: data.files.map((file, indexItem) => (indexItem === index ? { ...file, content: text } : file)),
                      })),
                    )
                  }}
                  onChange={(event) =>
                    setDraft((data) => ({
                      ...data,
                      files: data.files.map((file, indexItem) => (indexItem === index ? { ...file, content: event.target.value } : file)),
                    }))
                  }
                  className={cn(textareaClass, 'resize-y')}
                />
                {!file.path.startsWith('/') && <FieldError>/ で始まるファイルの場所を入れてください。</FieldError>}
              </div>
            ))}
          </div>
          <AddFile
            existing={draft.files.map((file) => file.path)}
            onAdd={(file) => setDraft((data) => ({ ...data, files: [...data.files, file] }))}
          />
        </Section>
      </div>
    )
  }

  /* -------------------------- サービス -------------------------- */

  function renderServices() {
    const linkedHost = draft.envs.find((env) => env.name === 'DATABASE_HOST')?.value
    const connect = (database: Workload) =>
      setDraft((data) => ({
        ...data,
        envs: [
          ...data.envs.filter((env) => env.name !== 'DATABASE_HOST' && env.name !== 'DATABASE_PORT'),
          { name: 'DATABASE_HOST', value: database.name, secret: false },
          { name: 'DATABASE_PORT', value: String(database.ports[0]?.port ?? ''), secret: false },
        ],
      }))
    return (
      <div className="space-y-5">
        {diffBar()}
        <Section title="内部の名前">
          <div className="flex items-center gap-1.5 rounded-lg border border-line bg-inset/60 px-2 py-1.5">
            <Mono className="min-w-0 flex-1 truncate">{workload.internal_address}</Mono>
            <CopyButton value={workload.internal_address} />
          </div>
          <p className="mt-1.5 text-[11.5px] leading-relaxed text-muted-foreground">
            同じプロジェクトの中のワークロードから、この名前で届きます。外からは届きません。
          </p>
        </Section>

        <Section title="公開ポート">
          {draft.ports.length === 0 ? (
            <p className="rounded-xl border border-dashed border-line bg-inset px-3 py-4 text-center text-[12.5px] text-muted-foreground">
              開いているポートはありません。
            </p>
          ) : (
            <ul className="space-y-1.5">
              {draft.ports.map((port, index) => {
                const error = portsTouched ? portError(port, index) : ''
                return (
                  <li key={index} className="rounded-xl border border-line bg-inset/60 px-2 py-1.5">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <input
                        value={port.name}
                        aria-label={`${index + 1} 行目のポートの名前`}
                        placeholder="web"
                        spellCheck={false}
                        onChange={(event) =>
                          setDraft((data) => ({
                            ...data,
                            ports: data.ports.map((port, indexItem) => (indexItem === index ? { ...port, name: event.target.value } : port)),
                          }))
                        }
                        className={cn(inputClass, 'h-8 w-[120px] font-mono text-[12px]')}
                      />
                      <input
                        value={Number.isFinite(port.port) ? String(port.port) : ''}
                        aria-label={`${port.name || 'ポート'} の番号`}
                        type="number"
                        inputMode="numeric"
                        min={1}
                        max={65535}
                        onChange={(event) =>
                          setDraft((data) => ({
                            ...data,
                            ports: data.ports.map((portItem, indexItem) => (indexItem === index ? { ...portItem, port: Number(event.target.value) } : portItem)),
                          }))
                        }
                        className={cn(inputClass, 'h-8 w-[92px] text-right font-mono text-[12px] tnum')}
                      />
                      <Select
                        aria-label={`${port.name || 'ポート'} の種類`}
                        value={port.protocol}
                        onChange={(event) =>
                          setDraft((data) => ({
                            ...data,
                            ports: data.ports.map((port, indexItem) =>
                              indexItem === index ? { ...port, protocol: event.target.value as Port['protocol'] } : port,
                            ),
                          }))
                        }
                        className="w-[96px] [&>select]:h-8 [&>select]:text-[12px]"
                      >
                        <option value="http">HTTP</option>
                        <option value="tcp">TCP</option>
                        <option value="udp">UDP</option>
                      </Select>
                      <button
                        type="button"
                        aria-label={`${port.name || 'このポート'} を削除`}
                        onClick={() => setDraft((data) => ({ ...data, ports: data.ports.filter((_, indexItem) => indexItem !== index) }))}
                        className="grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                      >
                        <X className="size-3.5" aria-hidden />
                      </button>
                    </div>
                    {error && <FieldError>{error}</FieldError>}
                  </li>
                )
              })}
            </ul>
          )}
          <Button
            variant="outline"
            size="xs"
            className="mt-2"
            onClick={() => {
              setPortsTouched(true)
              setDraft((data) => ({ ...data, ports: [...data.ports, { name: '', port: 8000, protocol: 'http' }] }))
            }}
          >
            <Plus className="size-3.5" aria-hidden />
            追加
          </Button>
        </Section>

        <Section title="公開 URL">
          {routeHits.length === 0 ? (
            <p className="text-[12.5px] text-muted-foreground">このワークロードへ届く公開 URL はありません。</p>
          ) : (
            <ul className="space-y-1.5">
              {routeHits.map((hit) => (
                <li key={`${hit.host}-${hit.path}`} className="flex flex-wrap items-center gap-1.5 rounded-lg border border-line bg-inset/60 px-2 py-1.5 text-[12px]">
                  <Mono className="min-w-0 truncate font-medium">{hit.host}</Mono>
                  <Mono className="text-muted-foreground">{hit.path}</Mono>
                </li>
              ))}
            </ul>
          )}
          <Link href={`/projects/${projectId}/routes`} className={cn(buttonClass('outline', 'xs'), 'mt-2')}>
            ルートを開く
            <ExternalLink className="size-3.5" aria-hidden />
          </Link>
        </Section>

        <Section title="データベースにつなぐ">
          {workload.databases.length === 0 ? (
            <Link href={`/projects/${projectId}/add`} className={buttonClass('outline', 'sm')}>
              データベースを追加する
            </Link>
          ) : (
            <ul className="space-y-1.5">
              {workload.databases.map((database) => (
                <li key={database.id} className="flex items-center justify-between gap-2 rounded-lg border border-line bg-inset/60 px-2.5 py-1.5">
                  <Mono className="min-w-0 truncate">{database.name}</Mono>
                  {linkedHost === database.name ? (
                    <span className="inline-flex items-center gap-1 text-[12px] font-medium text-success">
                      <Check className="size-3.5" aria-hidden />
                      {workload.env.some((env) => env.name === 'DATABASE_HOST' && env.value === database.name) ? 'つながっています' : '反映するとつながります'}
                    </span>
                  ) : (
                    <Button variant="outline" size="xs" onClick={() => connect(database)}>
                      つなぐ
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          )}
          <p className="mt-1.5 text-[11.5px] leading-relaxed text-muted-foreground">
            データベースは、別のワークロードとして、あとからテンプレートで追加します。
          </p>
        </Section>
      </div>
    )
  }

  /* -------------------------- ログ -------------------------- */

  function renderLogs() {
    return <LogViewer path={`/projects/${projectId}/workloads/${workload.id}/logs`} />
  }

  /* -------------------------- スケーリング -------------------------- */

  function renderScaling() {
    return (
      <div className="space-y-5">
        <Section title="台数">
          <div className="flex flex-wrap items-center gap-2.5">
            <ReplicaPicker value={scalingCount} onChange={setScalingCount} min={0} max={5} />
            <Button
              variant="outline"
              size="sm"
              disabled={scalingCount === base.count}
              onClick={() => {
                const next = scalingCount
                void run(() => actions.scale(next), { title: '台数を変えました', body: `台数を ${next} 台に変更しました。` }).then(() => setPicked(null))
              }}
            >
              台数を変える
            </Button>
          </div>
          <p className="mt-2 text-[11.5px] leading-relaxed text-muted-foreground">
            0 台にすると止まります。2 台以上にすると、1 台が止まっても開けます。
          </p>
        </Section>

        <Section title="大きさ">
          <SizePicker
            value={{ cpu: draft.cpu, memory_mb: draft.memory_mb }}
            onChange={(size) => setDraft((data) => ({ ...data, ...size }))}
          />
          <Button
            variant="outline"
            size="sm"
            className="mt-2.5"
            disabled={draft.cpu === base.cpu && draft.memory_mb === base.memory_mb}
            onClick={() => setApplyOpen(true)}
          >
            大きさを変える
          </Button>
        </Section>

        <Section title="コンテナ">
          <div className="relative scroll-thin overflow-x-auto rounded-xl border border-line">
            <table className="w-full min-w-[520px] text-left text-[12px]">
              <thead className="bg-inset/60 text-[11px] text-muted-foreground">
                <tr>
                  <th scope="col" className="px-2.5 py-1.5 font-medium">名前</th>
                  <th scope="col" className="px-2.5 py-1.5 font-medium">状態</th>
                  <th scope="col" className="px-2.5 py-1.5 font-medium">版</th>
                  <th scope="col" className="px-2.5 py-1.5 font-medium">起動し直した回数</th>
                  <th scope="col" className="px-2.5 py-1.5 font-medium">始まった時刻</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-line">
                {workload.containers.map((container) => (
                  <tr key={container.name}>
                    <td className="px-2.5 py-1.5 font-mono text-[11.5px]">{container.name}</td>
                    <td className="px-2.5 py-1.5">
                      <span className={cn('font-medium', container.state === 'running' ? 'text-success' : container.state === 'starting' ? 'text-accent' : 'text-muted-foreground')}>
                        {container.state === 'running' ? '稼働中' : container.state === 'starting' ? '起動中' : '止まりました'}
                      </span>
                    </td>
                    <td className="px-2.5 py-1.5 font-mono tnum">v{container.spec_version}</td>
                    <td className="px-2.5 py-1.5 tnum">{container.restarts} 回</td>
                    <td className="px-2.5 py-1.5 whitespace-nowrap text-muted-foreground tnum">{container.started_at}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Section>

        <Section title="いつ落ちて、いつ直ったか">
          {workload.scaling_events.length === 0 ? (
            <p className="text-[12.5px] text-muted-foreground">まだ記録はありません。</p>
          ) : (
            <div className="relative scroll-thin overflow-x-auto rounded-xl border border-line">
              <table className="w-full min-w-[420px] text-left text-[12px]">
                <thead className="bg-inset/60 text-[11px] text-muted-foreground">
                  <tr>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">時刻</th>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">状態</th>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">台数と版</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {workload.scaling_events.map((event, index) => (
                    <tr key={`${event.time}-${index}`}>
                      <td className="px-2.5 py-1.5 whitespace-nowrap text-muted-foreground tnum">{event.time}</td>
                      <td className="px-2.5 py-1.5">{event.state}</td>
                      <td className="px-2.5 py-1.5 tnum">
                        {event.count} 台・v{event.version}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Section>

        <Section title="終わったコンテナ">
          {workload.terminated.length === 0 ? (
            <p className="text-[12.5px] text-muted-foreground">まだありません。</p>
          ) : (
            <div className="relative scroll-thin overflow-x-auto rounded-xl border border-line">
              <table className="w-full min-w-[480px] text-left text-[12px]">
                <thead className="bg-inset/60 text-[11px] text-muted-foreground">
                  <tr>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">時刻</th>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">名前</th>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">理由</th>
                    <th scope="col" className="px-2.5 py-1.5 font-medium">終了コード</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  {workload.terminated.map((container) => (
                    <tr key={container.name}>
                      <td className="px-2.5 py-1.5 whitespace-nowrap text-muted-foreground tnum">{container.started_at}</td>
                      <td className="px-2.5 py-1.5 font-mono text-[11.5px]">{container.name}</td>
                      <td className="px-2.5 py-1.5 text-muted-foreground">{container.reason ?? '—'}</td>
                      <td className="px-2.5 py-1.5 font-mono tnum">{typeof container.exit_code === 'number' ? container.exit_code : '—'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Section>
      </div>
    )
  }

  /* -------------------------- 更新履歴 -------------------------- */

  function renderVersions() {
    return (
      <div className="space-y-3">
        <p className="text-[12.5px] leading-relaxed text-muted-foreground">
          <TermLink term="反映">反映</TermLink>するたびに、<TermLink term="バージョン">バージョン</TermLink>が 1 つ増えます。前のバージョンに戻すと、その時点の設定に
          <TermLink term="ロールバック">ロールバック</TermLink>できます。
        </p>
        <ol className="space-y-2">
          {workload.versions.map((version) => {
            const isCurrent = version.version === appliedVersion
            return (
              <li
                key={version.version}
                className={cn('rounded-xl border px-3 py-2.5', isCurrent ? 'border-accent-border bg-accent-soft/50' : 'border-line bg-surface')}
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="flex items-center gap-2">
                    <span className="font-mono text-[13px] font-semibold tnum">v{version.version}</span>
                    {isCurrent && (
                      <span className="inline-flex items-center gap-1 rounded-full bg-accent-soft px-2 py-0.5 text-[11px] font-medium text-accent">
                        <Check className="size-3" aria-hidden />
                        今の版
                      </span>
                    )}
                  </span>
                  <span className="text-[11.5px] text-muted-foreground tnum">{dateTime(version.created_at)}</span>
                </div>
                <p className="mt-1 font-mono text-[11.5px] text-muted-foreground break-all">{version.image}</p>
                <p className="mt-1 text-[11.5px] text-muted-foreground tnum">{formatSize(version.cpu, version.memory_mb)}</p>
                {version.changes.length > 0 && (
                  <ul className="mt-1.5 space-y-0.5">
                    {version.changes.map((change) => (
                      <li key={change.text} className="flex items-start gap-1.5 text-[12px] text-foreground/85">
                        <span className="mt-1.5 inline-block size-1 shrink-0 rounded-full bg-faint" aria-hidden />
                        {change.text}
                      </li>
                    ))}
                  </ul>
                )}
                {!isCurrent && (
                  <div className="mt-2">
                    <Button size="xs" variant="outline" onClick={() => setRollbackVersion(version.version)}>
                      <RotateCw className="size-3.5" aria-hidden />
                      この版に戻す
                    </Button>
                  </div>
                )}
              </li>
            )
          })}
        </ol>
      </div>
    )
  }

  const body = (
    <>
      {tab === 'overview' && renderOverview()}
      {tab === 'run' && renderRun()}
      {tab === 'mounts' && renderMounts()}
      {tab === 'files' && renderFiles()}
      {tab === 'services' && renderServices()}
      {tab === 'metrics' && <MetricsPanel projectId={projectId} workloadId={workload.id} />}
      {tab === 'logs' && renderLogs()}
      {tab === 'scaling' && renderScaling()}
      {tab === 'versions' && renderVersions()}
    </>
  )

  const dialogs = (
    <>
      <ConfirmDialog
        open={stopOpen}
        onOpenChange={setStopOpen}
        title={`${workload.name} を止めますか?`}
        confirmLabel="止める"
        onConfirm={() => void run(actions.stop, { title: '止めています', body: 'もう一度始めるときは「もう一度始める」を押してください。データは残ります。' })}
      >
        止めると、公開 URL からは開けなくなり、動いていたコンテナは止まります。ボリュームの中身は残ります。
      </ConfirmDialog>

      <ConfirmDialog
        open={restartOpen}
        onOpenChange={setRestartOpen}
        title="起動し直しますか?"
        confirmLabel="起動し直す"
        tone="primary"
        onConfirm={() => void run(actions.restart, { title: '起動し直しを始めました', body: '同じ設定のまま、コンテナを入れ替えます。' })}
      >
        同じ設定のまま、コンテナを新しいものに入れ替えます。少しの間、応答が遅くなることがあります。
      </ConfirmDialog>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="ワークロードを削除しますか?"
        confirmLabel="削除する"
        onConfirm={() =>
          void run(actions.remove).then((ok) => {
            if (!ok) return
            if (onClose) onClose()
            else router.push(`/projects/${projectId}/workloads`)
          })
        }
      >
        <p>消えるもの:このワークロード、そのサービス、スペックの履歴。残るもの:ボリュームのデータ。</p>
        {workload.urls.length > 0 && (
          <p className="mt-1.5 text-danger">公開 URL がこのワークロードを向いていると、削除できません。</p>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={applyOpen}
        onOpenChange={setApplyOpen}
        title="この内容で反映しますか?"
        confirmLabel="反映する"
        tone="primary"
        onConfirm={() => {
          if (tab === 'services') setPortsTouched(true)
          if (tab === 'services' && hasPortError) return
          void applyDraft()
        }}
      >
        <p>反映すると、新しいバージョン（v{appliedVersion + 1}）としてコンテナが入れ替わります。</p>
        {otherWorkloads.length > 0 && (
          <p className="mt-1.5">
            同じ spec を使う次のワークロードにも、同じ変更が反映されます: <Mono>{otherWorkloads.join('、')}</Mono>
          </p>
        )}
        {diffRows.length > 0 && (
          <ul className="mt-2 space-y-1 text-[12.5px]">
            {diffRows.map((row, index) => (
              <li key={index} className="flex items-start gap-1.5">
                <span
                  className={cn(
                    'font-mono font-semibold',
                    row.kind === 'added' ? 'text-success' : row.kind === 'removed' ? 'text-danger' : 'text-warning',
                  )}
                  aria-hidden
                >
                  {row.kind === 'added' ? '+' : row.kind === 'removed' ? '-' : '~'}
                </span>
                {row.text}
              </li>
            ))}
          </ul>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={rollbackVersion !== null}
        onOpenChange={(open) => !open && setRollbackVersion(null)}
        title="前の版に戻しますか?"
        confirmLabel="戻す"
        tone="primary"
        onConfirm={() => {
          if (rollbackVersion === null) return
          const version = rollbackVersion
          void run(() => actions.rollback(version), { title: `v${version} に戻しています`, body: 'その版の中身を新しい版として反映します。' })
        }}
      >
        戻すと、いまの設定は新しい版として残ります。戻したあとも、もう一度前へ進められます。
      </ConfirmDialog>

      <ConfirmDialog
        open={gitUnlinkOpen}
        onOpenChange={setGitUnlinkOpen}
        title="GitHub との結び付きを解除しますか?"
        confirmLabel="解除する"
        onConfirm={() => {
          const link = workload.github
          if (link) void run(() => githubApi.unlink(projectId, link.id), { title: '結び付きを解除しました', body: 'ワークロードはそのまま動き続けます。' })
        }}
      >
        解除すると、push しても自動で入れ替わらなくなります。ワークロードはそのまま動き続けます。
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </>
  )

  const tabsRow = (className?: string) => (
    <div className={cn('no-scrollbar flex gap-3 overflow-x-auto', className)}>
      {TABS.map((item) => (
        <button
          key={item.key}
          type="button"
          onClick={() => setTab(item.key)}
          aria-current={tab === item.key ? 'page' : undefined}
          className={cn(
            'relative h-8 shrink-0 text-[12.5px] font-medium whitespace-nowrap transition-colors',
            tab === item.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground',
          )}
        >
          {item.label}
          {tab === item.key && <span className="absolute inset-x-0 -bottom-px h-[2px] rounded-full bg-foreground" aria-hidden />}
        </button>
      ))}
    </div>
  )

  const headerActions = (
    <>
      {status === 'stopped' ? (
        <Button
          variant="outline"
          size="xs"
          onClick={() => void run(actions.start, { title: 'もう一度始めました', body: 'コンテナを起動しています。' })}
        >
          もう一度始める
        </Button>
      ) : (
        <Button variant="outline" size="xs" onClick={() => setStopOpen(true)}>
          <Square className="size-3" aria-hidden />
          止める
        </Button>
      )}
      <Button variant="outline" size="xs" onClick={() => setRestartOpen(true)}>
        <RotateCw className="size-3.5" aria-hidden />
        起動し直す
      </Button>
      <Button
        variant="ghost"
        size="xs"
        className="text-danger hover:bg-danger-soft hover:text-danger"
        onClick={() => setDeleteOpen(true)}
      >
        <Trash2 className="size-3.5" aria-hidden />
        削除
      </Button>
    </>
  )

  const heading = (
    <div className="flex items-start gap-2.5">
      <span className="mt-0.5 grid size-9 shrink-0 place-items-center rounded-[10px] bg-kwork-soft text-kwork">
        <WorkloadIcon workload={workload} className="size-4.5" />
      </span>
      <div className="min-w-0 flex-1">
        <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
          <h2 className="truncate font-mono text-[14px] font-semibold tracking-tight">{workload.name}</h2>
          <StatusMark status={status} variant="pill" />
          <span className="text-[11.5px] text-muted-foreground tnum">{formatSize(draft.cpu, draft.memory_mb)}</span>
        </div>
        <p className="mt-0.5 font-mono text-[11px] break-all text-muted-foreground">{workload.image}</p>
      </div>
      {variant === 'sheet' && onClose && (
        <button
          type="button"
          onClick={onClose}
          aria-label="この窓を閉じる"
          className="-mt-0.5 -mr-1.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
        >
          <X className="size-4" aria-hidden />
        </button>
      )}
    </div>
  )

  if (variant === 'page') {
    return (
      <div>
        <Link
          href={`/projects/${projectId}/workloads`}
          className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-3.5" aria-hidden />
          ワークロードの一覧
        </Link>
        {heading}
        <div className="mt-3 flex flex-wrap items-center gap-1.5">{headerActions}</div>
        <div className="mt-3 border-b border-line">{tabsRow('pt-1')}</div>
        <div className="mt-4 space-y-3">{body}</div>
        {dialogs}
      </div>
    )
  }

  return (
    <>
      <header className="border-b border-line px-4 pt-3.5">
        {heading}
        <div className="mt-2 flex flex-wrap items-center gap-1.5">{headerActions}</div>
        <div className="mt-2">{tabsRow()}</div>
      </header>
      <div className="scroll-thin min-h-0 flex-1 overflow-y-auto px-4 py-3.5">{body}</div>
      {dialogs}
    </>
  )
}

/* ----------------------------- 小部品 ----------------------------- */

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section>
      <h3 className="mb-1.5 text-[11.5px] font-semibold tracking-wide text-muted-foreground">{title}</h3>
      {children}
    </section>
  )
}

function ItemList({ label, children, className }: { label: string; children: React.ReactNode; className?: string }) {
  return (
    <div className={className}>
      <dt className="text-[11.5px] text-muted-foreground">{label}</dt>
      <dd className="mt-0.5 text-[13px] break-words">{children}</dd>
    </div>
  )
}

function EnvRowEditor({
  env,
  changed,
  added,
  existingNames,
  onSave,
  onRemove,
}: {
  index: number
  env: EnvRow
  changed: boolean
  added: boolean
  existingNames: string[]
  onSave: (next: EnvRow) => void
  onRemove: () => void
}) {
  const [editing, setEditing] = useState(false)
  const [value, setValue] = useState(env.value)

  return (
    <li className={cn('rounded-xl border px-2.5 py-2', added ? 'border-success/30 bg-success-soft/40' : changed ? 'border-warning/30 bg-warning-soft/40' : 'border-line bg-surface')}>
      <div className="flex items-start gap-2">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <Mono className="font-medium text-foreground">{env.name}</Mono>
            {env.secret && (
              <span className="rounded bg-subtle px-1.5 py-px text-[10.5px] font-medium text-muted-foreground">秘密</span>
            )}
            {added && <span className="rounded bg-success-soft px-1.5 py-px text-[10.5px] font-medium text-success">追加</span>}
            {changed && <span className="rounded bg-warning-soft px-1.5 py-px text-[10.5px] font-medium text-warning">変更</span>}
          </div>
          {!editing ? (
            <p className={cn('mt-1 font-mono text-[11.5px] break-all', env.secret ? 'text-faint' : 'text-muted-foreground')}>
              {env.secret ? '••••••••••••••••' : env.value || '（空）'}
            </p>
          ) : (
            <div className="mt-2 space-y-2">
              <label className="sr-only" htmlFor={`env-value-${env.name}`}>
                {env.name} の値
              </label>
              <input
                id={`env-value-${env.name}`}
                value={value}
                onChange={(event) => setValue(event.target.value)}
                autoFocus
                spellCheck={false}
                placeholder={env.secret ? '新しい値を入れてください' : ''}
                className={cn(inputClass, 'font-mono text-[12px]')}
              />
              <div className="flex items-center gap-1.5">
                <Button
                  size="xs"
                  variant="primary"
                  disabled={value.trim() === ''}
                  onClick={() => {
                    onSave({ ...env, value })
                    setEditing(false)
                  }}
                >
                  保存
                </Button>
                <Button
                  size="xs"
                  variant="ghost"
                  onClick={() => {
                    setEditing(false)
                    setValue(env.value)
                  }}
                >
                  やめる
                </Button>
                {value.trim() === '' && <span className="text-[11.5px] text-danger">値は空にできません</span>}
              </div>
            </div>
          )}
        </div>
        {!editing && (
          <div className="flex shrink-0 items-center gap-0.5">
            <button
              type="button"
              onClick={() => {
                setValue(env.secret ? '' : env.value)
                setEditing(true)
              }}
              aria-label={`${env.name} を変更`}
              title="変更する"
              className="grid size-7 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
            >
              <Pencil className="size-3.5" aria-hidden />
            </button>
            <button
              type="button"
              onClick={onRemove}
              aria-label={`${env.name} を削除`}
              title="削除する"
              className="grid size-7 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
            >
              <X className="size-3.5" aria-hidden />
            </button>
          </div>
        )}
      </div>
      {existingNames.length < 0 && null}
    </li>
  )
}

function AddEnv({ existingNames, onAdd }: { existingNames: string[]; onAdd: (env: EnvRow) => void }) {
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')
  const [value, setValue] = useState('')
  const [touched, setTouched] = useState(false)

  const trimmed = name.trim()
  const nameError =
    trimmed === ''
      ? '名前を入れてください。'
      : !ENV_NAME.test(trimmed)
        ? '大文字の英字・数字・_ だけで付けてください（例: API_URL）。'
        : existingNames.includes(trimmed)
          ? '同じ名前がすでにあります。'
          : ''
  const valueError = value.trim() === '' ? '値を入れてください。' : ''

  if (!open) {
    return (
      <Button variant="outline" size="xs" className="mt-2" onClick={() => setOpen(true)}>
        <Plus className="size-3.5" aria-hidden />
        追加
      </Button>
    )
  }

  return (
    <form
      className="mt-2 space-y-2.5 rounded-xl border border-accent-border bg-accent-soft/30 p-3"
      onSubmit={(event) => {
        event.preventDefault()
        setTouched(true)
        if (nameError || valueError) return
        onAdd({ name: trimmed, value: value.trim(), secret: false })
        setName('')
        setValue('')
        setTouched(false)
        setOpen(false)
      }}
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label="名前" htmlFor="add-env-name" error={touched ? nameError : ''}>
          <input
            id="add-env-name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="例: API_URL"
            spellCheck={false}
            data-autofocus
            className={cn(inputClass, 'font-mono text-[12px]')}
          />
        </Field>
        <Field label="値" htmlFor="add-env-value" error={touched ? valueError : ''}>
          <input
            id="add-env-value"
            value={value}
            onChange={(event) => setValue(event.target.value)}
            placeholder="例: https://api.example.com"
            spellCheck={false}
            className={cn(inputClass, 'font-mono text-[12px]')}
          />
        </Field>
      </div>
      <div className="flex items-center gap-1.5">
        <Button type="submit" variant="primary" size="sm">
          追加する
        </Button>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => {
            setOpen(false)
            setTouched(false)
            setName('')
            setValue('')
          }}
        >
          やめる
        </Button>
      </div>
    </form>
  )
}

function AddMount({
  volumes: volumeNames,
  existing,
  onAdd,
}: {
  volumes: string[]
  existing: string[]
  onAdd: (mount: Mount) => void
}) {
  const [open, setOpen] = useState(false)
  const [volume, setVolume] = useState(volumeNames[0] ?? '')
  const [path, setPath] = useState('')
  const [touched, setTouched] = useState(false)

  const pathError =
    path.trim() === ''
      ? 'つなぐ先のパスを入れてください。'
      : !path.trim().startsWith('/')
        ? 'パスは / で始めてください（例: /data）。'
        : existing.includes(path.trim())
          ? '同じパスにすでにつながっています。'
          : ''

  if (volumeNames.length === 0 && !open) {
    return <p className="mt-2 text-[11.5px] text-muted-foreground">つなげるボリュームがありません。</p>
  }

  if (!open) {
    return (
      <Button variant="outline" size="xs" className="mt-2" onClick={() => setOpen(true)}>
        <Plus className="size-3.5" aria-hidden />
        追加
      </Button>
    )
  }

  return (
    <form
      className="mt-2 space-y-2 rounded-xl border border-accent-border bg-accent-soft/30 p-2.5"
      onSubmit={(event) => {
        event.preventDefault()
        setTouched(true)
        const chosen = volume || volumeNames[0]
        if (pathError || !chosen) return
        onAdd({ volume: chosen, path: path.trim() })
        setPath('')
        setTouched(false)
        setOpen(false)
      }}
    >
      <div className="grid gap-2.5 sm:grid-cols-2">
        <Field label="ボリューム" htmlFor="mount-volume">
          <Select id="mount-volume" value={volume || volumeNames[0] || ''} onChange={(event) => setVolume(event.target.value)}>
            {volumeNames.map((name) => (
              <option key={name} value={name}>
                {name}
              </option>
            ))}
          </Select>
        </Field>
        <Field label="マウントするパス" htmlFor="mount-path" error={touched ? pathError : ''}>
          <input
            id="mount-path"
            value={path}
            onChange={(event) => setPath(event.target.value)}
            placeholder="/app/data"
            spellCheck={false}
            className={cn(inputClass, 'font-mono text-[12px]')}
          />
        </Field>
      </div>
      <div className="flex gap-1.5">
        <Button type="submit" variant="primary" size="xs">
          追加する
        </Button>
        <Button variant="ghost" size="xs" onClick={() => setOpen(false)}>
          やめる
        </Button>
      </div>
    </form>
  )
}

function AddFile({ existing, onAdd }: { existing: string[]; onAdd: (file: FileRow) => void }) {
  const [open, setOpen] = useState(false)
  const [path, setPath] = useState('')
  const [content, setContent] = useState('')
  const [touched, setTouched] = useState(false)

  const pathError =
    path.trim() === ''
      ? '置く場所を入れてください。'
      : !path.trim().startsWith('/')
        ? '/ で始まるファイルの場所を入れてください。'
        : existing.includes(path.trim())
          ? '同じ場所のファイルがあります。'
          : ''
  const contentError = content.trim() === '' ? '中身を入れてください。' : ''

  if (!open) {
    return (
      <Button variant="outline" size="xs" className="mt-2" onClick={() => setOpen(true)}>
        <Plus className="size-3.5" aria-hidden />
        ファイルを追加する
      </Button>
    )
  }

  return (
    <form
      className="mt-2 space-y-2.5 rounded-xl border border-accent-border bg-accent-soft/30 p-2.5"
      onSubmit={(event) => {
        event.preventDefault()
        setTouched(true)
        if (pathError || contentError) return
        onAdd({ path: path.trim(), content, secret: false })
        setPath('')
        setContent('')
        setTouched(false)
        setOpen(false)
      }}
    >
      <Field label="置き場所(アプリの中のパス)" htmlFor="file-path" error={touched ? pathError : ''}>
        <input
          id="file-path"
          value={path}
          onChange={(event) => setPath(event.target.value)}
          placeholder="/app/config.yaml"
          spellCheck={false}
          className={cn(inputClass, 'font-mono text-[12px]')}
        />
      </Field>
      <Field label="中身" htmlFor="file-content" error={touched ? contentError : ''}>
        <textarea
          id="file-content"
          value={content}
          onChange={(event) => setContent(event.target.value)}
          rows={4}
          spellCheck={false}
          placeholder="貼り付けるか、ファイルをドロップします"
          onDragOver={(event) => event.preventDefault()}
          onDrop={(event) => {
            event.preventDefault()
            const dropped = event.dataTransfer.files[0]
            if (dropped) readDroppedFile(dropped, setContent)
          }}
          className={cn(textareaClass, 'resize-y')}
        />
      </Field>
      <div className="flex gap-1.5">
        <Button type="submit" variant="primary" size="xs">
          追加する
        </Button>
        <Button variant="ghost" size="xs" onClick={() => setOpen(false)}>
          やめる
        </Button>
      </div>
    </form>
  )
}
