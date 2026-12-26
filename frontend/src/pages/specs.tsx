import { Check, ChevronRight, Layers, Plus, Search } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams, useRouter } from '@/lib/router'
import { useState } from 'react'
import { api, errorText } from '@/api/client'
import type { DraftSummary } from '@/api/drafts'
import { githubApi, type GithubLink } from '@/api/github'
import { useApi, useRefresh } from '@/api/hooks'
import { ALIAS_PATTERN, routeApi } from '@/api/routes'
import { useHostSuffix } from '@/api/session'
import type { SpecTemplate, SpecValues } from '@/api/specs'
import type { Route, Volume, Workload } from '@/api/types'
import { ago, envToText, parseEnvLines, workloadNameOk } from '@/lib/format'
import { Field, ReplicaPicker, Segmented, Select, SizePicker, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import { PortsEditor, portsError, type PortInput } from '@/components/launchs/ports-editor'
import {
  Callout,
  Card,
  CardHeader,
  EmptyState,
  Mono,
  PageHeader,
  inputClass,
  textareaClass,
} from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { cn } from '@/lib/utils'

type SpecFilter = 'all' | 'used' | 'unused'

export default function SpecsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const base = `/projects/${projectId}`
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const { data, error } = useApi<{ items: SpecTemplate[] }>(base + '/specs')
  const { data: draftList, mutate: reloadDrafts } = useApi<{ items: DraftSummary[] }>(base + '/drafts')
  const { data: links, mutate: reloadLinks } = useApi<{ items: GithubLink[] }>(base + '/github/links')
  const specs = data?.items ?? []
  const drafts = draftList?.items ?? []
  const builds = (links?.items ?? []).filter((link) => link.status !== 'live')
  const linkOf = (specId: string) => links?.items.find((link) => link.spec_id === specId)
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<SpecFilter>('all')
  const [openId, setOpenId] = useState<string | null>(null)
  const [launchTarget, setLaunchTarget] = useState<SpecTemplate | null>(null)
  const [editTarget, setEditTarget] = useState<SpecTemplate | null>(null)
  const [applyTarget, setApplyTarget] = useState<SpecTemplate | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<SpecTemplate | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const usedCount = specs.filter((spec) => spec.workloads.length > 0).length
  const unusedCount = specs.length - usedCount

  const keyword = query.trim().toLowerCase()
  const filtered = specs.filter((spec) => {
    if (filter === 'used' && spec.workloads.length === 0) return false
    if (filter === 'unused' && spec.workloads.length > 0) return false
    if (!keyword) return true
    const words = [spec.name, spec.image, linkOf(spec.id)?.repository ?? '', ...spec.command, ...spec.args, ...spec.env_names, ...spec.workloads.map((width) => width.name)]
    return words.join(' ').toLowerCase().includes(keyword)
  })

  /** 操作を送って、結果を窓で知らせる */
  async function run(action: () => Promise<unknown>, done?: { title: string; body: string }) {
    try {
      await action()
      await refresh()
      await Promise.all([reloadDrafts(), reloadLinks()])
      if (done) setNotice(done)
    } catch (caught) {
      await refresh()
      setNotice({ title: '失敗しました', body: errorText(caught) })
    }
  }

  const filtering = query.trim() !== '' || filter !== 'all'

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="spec"
        description="ワークロードを「こう動かしたい」という設計図です。同じ spec から、いくつものワークロードを起動できます。"
        terms={<TermLink term="spec" />}
        actions={
          <Link href={`/projects/${projectId}/add`} className={buttonClass('primary', 'md')}>
            <Plus className="size-4" aria-hidden />
            新しく作る
          </Link>
        }
      />

      {(builds.length > 0 || drafts.length > 0) && (
        <Card className="mb-4">
          <CardHeader title="作成中" description="ビルド中のものと、入力の途中の下書きです。" className="pt-3 pb-2.5" />
          <ul className="divide-y divide-line border-t border-line">
            {builds.map((build) => (
              <li key={build.id} className="flex flex-wrap items-center gap-2 px-4 py-2 sm:px-5">
                <Mono className="text-[13.5px] font-medium">{build.workload_name}</Mono>
                <span className={cn('rounded-md px-1.5 py-px text-[12px] font-medium', build.status === 'failed' ? 'bg-danger-soft text-danger' : 'bg-accent-soft text-accent')}>
                  {build.status === 'failed' ? '失敗しました' : build.status === 'deploying' ? '起動しています' : 'ビルド中'}
                </span>
                <span className="ml-auto">
                  <Link href={`/projects/${projectId}/add/code/${build.id}`} className={buttonClass('outline', 'xs')}>
                    状況を見る
                  </Link>
                </span>
              </li>
            ))}
            {drafts.map((draft) => (
              <li key={draft.id} className="flex flex-wrap items-center gap-2 px-4 py-2 sm:px-5">
                <Mono className="text-[13.5px] font-medium">{draft.title}</Mono>
                <span className="text-[12.5px] text-muted-foreground">入力の途中・{ago(draft.updated_at)}</span>
                <span className="ml-auto flex items-center gap-1.5">
                  <Link href={`/projects/${projectId}/add/code?draft=${draft.id}`} className={buttonClass('outline', 'xs')}>
                    続きから
                  </Link>
                  <Button
                    variant="ghost"
                    size="xs"
                    className="text-muted-foreground hover:text-danger"
                    onClick={() => void run(() => api.del(`${base}/drafts/${draft.id}`), { title: '下書きを削除しました', body: '入力の途中だった内容がなくなりました。' })}
                  >
                    消す
                  </Button>
                </span>
              </li>
            ))}
          </ul>
        </Card>
      )}

      {!data ? (
        <p role="status" className="py-10 text-center text-[14px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : specs.length === 0 ? (
        <EmptyState
          title="spec はまだありません。"
          description="GitHub のリポジトリやイメージから作ると、ここに設計図が残ります。"
          action={
            <Link href={`/projects/${projectId}/add`} className={buttonClass('primary', 'md')}>
              <Plus className="size-4" aria-hidden />
              新しく作る
            </Link>
          }
        />
      ) : (
        <>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <div className="relative w-full sm:w-auto sm:max-w-sm sm:flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="名前・イメージ・リポジトリで探す"
                aria-label="spec を探す"
                className={cn(inputClass, 'pl-8')}
              />
            </div>
            <Segmented
              ariaLabel="使われ方で絞り込む"
              value={filter}
              onChange={setFilter}
              options={[
                { value: 'all', label: <>すべて <span className="tnum text-faint">{specs.length}</span></> },
                { value: 'used', label: <>使用中 <span className="tnum text-faint">{usedCount}</span></> },
                { value: 'unused', label: <>未使用 <span className="tnum text-faint">{unusedCount}</span></> },
              ]}
            />
            <span className="text-[13px] text-muted-foreground tnum">
              {filtered.length} / {specs.length} 件
            </span>
            {filtering && (
              <Button
                variant="ghost"
                size="xs"
                onClick={() => {
                  setQuery('')
                  setFilter('all')
                }}
              >
                絞り込みを消す
              </Button>
            )}
          </div>

          {filtered.length === 0 ? (
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[14px] text-muted-foreground">
              条件に合う spec はありません。
            </p>
          ) : (
            <ul className="space-y-2">
              {filtered.map((spec) => {
                const used = spec.workloads.length > 0
                const open = openId === spec.id
                const link = linkOf(spec.id)
                return (
                  <li key={spec.id} className="overflow-hidden rounded-card border border-line bg-surface shadow-card">
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-2 px-3 py-2.5 sm:px-4">
                      <button
                        type="button"
                        onClick={() => setOpenId(open ? null : spec.id)}
                        aria-expanded={open}
                        className="flex min-w-0 basis-full items-center gap-2.5 text-left sm:basis-0 sm:flex-1"
                      >
                        <ChevronRight
                          className={cn('size-4 shrink-0 text-faint transition-transform', open && 'rotate-90')}
                          aria-hidden
                        />
                        <span className="grid size-9 shrink-0 place-items-center rounded-[10px] bg-kwork-soft text-kwork">
                          <Layers className="size-4" aria-hidden />
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="flex flex-wrap items-center gap-1.5">
                            <Mono className="text-[14px] font-semibold text-foreground">{spec.name}</Mono>
                            <span className="rounded-md bg-subtle px-1.5 py-px text-[11.5px] font-medium text-muted-foreground tnum">
                              v{spec.version}
                            </span>
                            {used ? (
                              <span className="text-[12px] text-muted-foreground">{spec.workloads.length} 件で使用中</span>
                            ) : (
                              <span className="rounded-md bg-success-soft px-1.5 py-px text-[11.5px] font-medium text-success">
                                未使用
                              </span>
                            )}
                          </span>
                          <span className="mt-0.5 block truncate font-mono text-[12.5px] text-muted-foreground">
                            {spec.image}
                          </span>
                        </span>
                      </button>

                      <div className="hidden items-center gap-1.5 text-[12px] text-muted-foreground xl:flex">
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">ポート {spec.ports.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">環境変数 {spec.env_names.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">ファイル {spec.file_paths.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">データ {spec.data_paths.length}</span>
                      </div>

                      <span className="hidden text-[12.5px] whitespace-nowrap text-muted-foreground tnum lg:inline">
                        更新 {ago(spec.updated_at)}
                      </span>

                      <div className="ml-auto flex items-center gap-1">
                        <Button variant="primary" size="xs" onClick={() => setLaunchTarget(spec)}>
                          起動する
                        </Button>
                        <Button
                          variant="ghost"
                          size="xs"
                          className="text-muted-foreground hover:bg-danger-soft hover:text-danger"
                          disabled={used}
                          title={used ? '使っているワークロードがあると削除できません。' : undefined}
                          onClick={() => setDeleteTarget(spec)}
                        >
                          削除する
                        </Button>
                      </div>
                    </div>

                    {open && (
                      <div className="border-t border-line bg-inset px-4 py-3.5 sm:pl-[74px]">
                        <div className="grid gap-3 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
                          <div className="space-y-2.5">
                            <div>
                              <p className="text-[12px] font-semibold text-muted-foreground">イメージ</p>
                              <p className="mt-0.5 font-mono text-[13px] break-all text-foreground">{spec.image}</p>
                            </div>
                            {(spec.command.length > 0 || spec.args.length > 0) && (
                              <div>
                                <p className="text-[12px] font-semibold text-muted-foreground">Command と Args</p>
                                <p className="mt-0.5 font-mono text-[13px] text-muted-foreground">
                                  Command: {spec.command.join(' ') || '—'}
                                  {spec.args.length > 0 && ` ・ Args: ${spec.args.join(' ')}`}
                                </p>
                              </div>
                            )}
                            {link && (
                              <p className="flex flex-wrap items-center gap-2 rounded-lg border border-line bg-surface px-2.5 py-1.5 text-[13px]">
                                <span className="font-medium">
                                  <Mono>{link.repository}</Mono> に push すると、新しい版になります。
                                </span>
                                <span className="text-muted-foreground">（{link.branch}）</span>
                                <Button
                                  variant="ghost"
                                  size="xs"
                                  className="ml-auto"
                                  onClick={() =>
                                    void run(() => githubApi.unlink(projectId, link.id), { title: '結び付けを解除しました', body: 'これからは push しても新しい版になりません。' })
                                  }
                                >
                                  結び付けを解除する
                                </Button>
                              </p>
                            )}
                          </div>

                          <div className="space-y-2.5">
                            <div>
                              <p className="mb-1.5 text-[12px] font-semibold text-muted-foreground">使っているワークロード</p>
                              {spec.workloads.length === 0 ? (
                                <p className="text-[13px] text-muted-foreground">まだありません。</p>
                              ) : (
                                <ul className="flex flex-wrap gap-1.5">
                                  {spec.workloads.map((width) => (
                                    <li key={width.id}>
                                      <Link
                                        href={`/projects/${projectId}/workloads/${width.id}`}
                                        className="inline-flex items-center gap-1.5 rounded-md border border-line bg-surface px-2 py-0.5 font-mono text-[13px] hover:border-line-strong"
                                      >
                                        {width.name}
                                        {!width.follow && <span className="text-[11.5px] text-muted-foreground">（自動の入れ替えは停止中）</span>}
                                      </Link>
                                    </li>
                                  ))}
                                </ul>
                              )}
                            </div>
                            <div className="flex flex-wrap gap-1.5 text-[12px] text-muted-foreground">
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">ポート {spec.ports.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">環境変数 {spec.env_names.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">設定ファイル {spec.file_paths.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">データのパス {spec.data_paths.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum lg:hidden">
                                更新 {ago(spec.updated_at)}
                              </span>
                            </div>
                          </div>
                        </div>

                        <div className="mt-3.5 flex flex-wrap items-center gap-1.5 border-t border-line pt-3">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => setApplyTarget(spec)}
                            disabled={!used}
                            title={!used ? '適用できるワークロードがありません' : undefined}
                          >
                            適用する
                          </Button>
                          <Button variant="outline" size="sm" onClick={() => setEditTarget(spec)}>
                            直す
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => router.push(`${base}/jobs`)}
                          >
                            ジョブにする
                          </Button>
                          {used && (
                            <span className="ml-auto text-[12.5px] text-muted-foreground">
                              使っているワークロードがあると削除できません。
                            </span>
                          )}
                        </div>
                      </div>
                    )}
                  </li>
                )
              })}
            </ul>
          )}
        </>
      )}

      {launchTarget && (
        <LaunchDialog
          projectId={projectId}
          spec={launchTarget}
          onClose={() => setLaunchTarget(null)}
          onLaunch={(body, publish) => {
            const spec = launchTarget
            setLaunchTarget(null)
            void run(
              async () => {
                const created = await api.post<Workload>(`${base}/specs/${spec.id}/launch`, body)
                if (publish?.kind === 'new') await routeApi(projectId).create({ path: '/', workload_id: created.id, port: publish.port, alias: publish.alias })
                if (publish?.kind === 'switch') await routeApi(projectId).retarget(publish.name, publish.pathId, { workload_id: created.id, port: publish.port })
                router.push(`${base}/workloads/${created.id}`)
              },
            )
          }}
        />
      )}

      {editTarget && (
        <EditSpecDialog
          projectId={projectId}
          spec={editTarget}
          onClose={() => setEditTarget(null)}
          onSave={(change) => {
            const spec = editTarget
            setEditTarget(null)
            void run(async () => {
              const result = await api.patch<{ failed: string[] }>(`${base}/specs/${spec.id}`, change)
              setNotice(
                result.failed.length > 0
                  ? { title: '保存しました', body: `次のワークロードは入れ替えられませんでした: ${result.failed.join('、')}` }
                  : { title: '新しい版にしました', body: '自動の入れ替えが有効なワークロードは、新しい版に入れ替わります。' },
              )
            })
          }}
        />
      )}

      {applyTarget && (
        <ApplyDialog
          spec={applyTarget}
          onClose={() => setApplyTarget(null)}
          onApply={(workloadId) => {
            const spec = applyTarget
            setApplyTarget(null)
            void run(() => api.post(`${base}/specs/${spec.id}/apply`, { workload_id: workloadId }), { title: '適用しました', body: '選んだワークロードに、この spec の内容を反映します。' })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => !open && setDeleteTarget(null)}
        title={deleteTarget ? `${deleteTarget.name} を削除しますか？` : ''}
        confirmLabel="削除する"
        onConfirm={() => {
          if (!deleteTarget) return
          void run(() => api.del(`${base}/specs/${deleteTarget.id}`), { title: '削除しました', body: 'この spec の履歴もなくなりました。' })
        }}
      >
        この設計図と履歴がなくなります。使っているワークロードはありません。
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}

interface LaunchBody {
  name: string
  cpu: number
  memory_mb: number
  count: number
  volumes: Record<string, string>
  ports: PortInput[]
}

/** 起動した後の公開のしかた。新しい URL を作るか、今ある URL の届け先を切り替える */
type Publish = { port: string } & ({ kind: 'new'; alias: string } | { kind: 'switch'; name: string; pathId: string })

function LaunchDialog({
  projectId,
  spec,
  onClose,
  onLaunch,
}: {
  projectId: string
  spec: SpecTemplate
  onClose: () => void
  onLaunch: (body: LaunchBody, publish: Publish | null) => void
}) {
  const suffix = useHostSuffix()
  const hasData = spec.data_paths.length > 0
  const { data: volumeList } = useApi<{ items: Volume[] }>(hasData ? `/projects/${projectId}/volumes` : null)
  const [ports, setPorts] = useState<PortInput[]>(spec.ports)
  const webPorts = ports.filter((port) => port.protocol === 'http')
  const { data: routeList } = useApi<{ items: Route[] }>(`/projects/${projectId}/routes`)
  const targets = (routeList?.items ?? []).flatMap((route) => route.paths.map((path) => ({ name: route.name, path })))
  const [name, setName] = useState(spec.workloads.length === 0 ? spec.name : `${spec.name}-${spec.workloads.length + 1}`)
  const [cpu, setCpu] = useState(0.25)
  const [memoryMb, setMemoryMb] = useState(256)
  const [count, setCount] = useState(1)
  const [publish, setPublish] = useState<'none' | 'new' | 'switch'>(spec.ports.some((port) => port.protocol === 'http') ? 'new' : 'none')
  const [alias, setAlias] = useState('')
  const [portName, setPortName] = useState('')
  const [targetId, setTargetId] = useState('')
  const [chosen, setChosen] = useState<Record<string, string>>({})
  const [touched, setTouched] = useState(false)

  const nameError = workloadNameOk(name.trim()) ? '' : '英小文字で始めて、英数字とハイフンで入れてください。'
  const port = webPorts.find((item) => item.name === portName) ?? webPorts[0]
  const mode = port ? publish : 'none'
  const target = targets.find((item) => item.path.id === targetId)
  const aliasError = mode !== 'new' || alias.trim() === '' || ALIAS_PATTERN.test(alias.trim()) ? '' : '英小文字で始め、英小文字・数字・ハイフンで 40 文字までにしてください。'
  const targetError = mode === 'switch' && !target ? '切り替える URL を選んでください。' : ''
  const serviceError = portsError(ports)

  function publishing(): Publish | null {
    if (!port || mode === 'none') return null
    if (mode === 'new') return { kind: 'new', port: port.name, alias: alias.trim() }
    return target ? { kind: 'switch', port: port.name, name: target.name, pathId: target.path.id } : null
  }
  const volumeError = spec.data_paths.some((path) => !chosen[path]) ? 'データのパスごとに、ボリュームを選んでください。' : ''

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${spec.name} を起動する`}
      description="この spec から、新しいワークロードを 1 つ作ります。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button
            variant="primary"
            size="md"
            onClick={() => {
              setTouched(true)
              if (nameError || aliasError || volumeError || targetError || serviceError) return
              onLaunch({ name: name.trim(), cpu, memory_mb: memoryMb, count: hasData ? 1 : count, volumes: chosen, ports }, publishing())
            }}
          >
            起動する
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <div>
          <Field label="ワークロードの名前" htmlFor="launch-name" error={touched ? nameError : ''}>
            <input
              id="launch-name"
              value={name}
              data-autofocus
              spellCheck={false}
              onChange={(event) => setName(event.target.value)}
              className={cn(inputClass, 'font-mono text-[13.5px]')}
            />
          </Field>
        </div>

        <div>
          <p className="mb-1.5 text-[13.5px] font-medium">サービス(アプリが待ち受けるポート)</p>
          <PortsEditor ports={ports} onChange={setPorts} />
          {touched && serviceError && <p className="mt-1 text-[12.5px] text-danger">{serviceError}</p>}
        </div>

        <div className="space-y-2">
          <p className="text-[13.5px] font-medium">外への公開</p>
          {!port ? (
            <p className="text-[12.5px] text-muted-foreground">公開するには、種類が http のサービスを足してください。</p>
          ) : (
            <>
              <Segmented
                ariaLabel="外への公開"
                value={publish}
                onChange={setPublish}
                options={[
                  { value: 'new', label: '新しい URL' },
                  { value: 'switch', label: '今ある URL を切り替える', disabled: targets.length === 0 },
                  { value: 'none', label: '公開しない' },
                ]}
              />
              {webPorts.length > 1 && mode !== 'none' && (
                <Field label="届けるサービス" htmlFor="launch-port">
                  <Select id="launch-port" value={port.name} onChange={(event) => setPortName(event.target.value)}>
                    {webPorts.map((item) => (
                      <option key={item.name} value={item.name}>
                        {item.name}({item.port})
                      </option>
                    ))}
                  </Select>
                </Field>
              )}
              {mode === 'new' && (
                <Field label={`好きな名前の URL（任意。後ろに ${suffix}）`} htmlFor="launch-alias" error={touched ? aliasError : ''}>
                  <input
                    id="launch-alias"
                    value={alias}
                    spellCheck={false}
                    placeholder="例: attendance"
                    onChange={(event) => setAlias(event.target.value.toLowerCase())}
                    className={cn(inputClass, 'font-mono text-[13.5px]')}
                  />
                </Field>
              )}
              {mode === 'switch' && (
                <Field label="切り替える URL" htmlFor="launch-target" error={touched ? targetError : ''}>
                  <Select id="launch-target" value={targetId} onChange={(event) => setTargetId(event.target.value)}>
                    <option value="">選んでください</option>
                    {targets.map((item) => (
                      <option key={item.path.id} value={item.path.id}>
                        {item.name}
                        {item.path.path}(今は {item.path.workload_name})
                      </option>
                    ))}
                  </Select>
                  <p className="mt-1 text-[12.5px] text-muted-foreground">新しいワークロードの起動が終わるまで、この URL はつながらないことがあります。</p>
                </Field>
              )}
            </>
          )}
        </div>

        <div>
          <p className="mb-1.5 text-[13.5px] font-medium">大きさ</p>
          <SizePicker
            value={{ cpu, memory_mb: memoryMb }}
            onChange={(size) => {
              setCpu(size.cpu)
              setMemoryMb(size.memory_mb)
            }}
          />
        </div>

        <div className="flex flex-wrap items-center gap-3">
          <span className="text-[13.5px] font-medium">台数</span>
          <ReplicaPicker value={count} onChange={setCount} disabled={hasData} />
          <span className="text-[12.5px] text-muted-foreground">
            {hasData
              ? `データを使うので、台数は 1 台だけです。${spec.data_paths.map((item) => `（${item}）`).join('')}`
              : '1〜5 台の間で選べます'}
          </span>
        </div>

        {spec.data_paths.map((path) => (
          <Field key={path} label={`${path} に使うボリューム`} htmlFor={`launch-volume-${path}`}>
            <Select id={`launch-volume-${path}`} value={chosen[path] ?? ''} onChange={(event) => setChosen({ ...chosen, [path]: event.target.value })}>
              <option value="">選んでください</option>
              {(volumeList?.items ?? []).map((volume) => (
                <option key={volume.id} value={volume.name}>
                  {volume.name}
                </option>
              ))}
            </Select>
          </Field>
        ))}
        {hasData && volumeList && volumeList.items.length === 0 && <Callout tone="info">先に、ボリュームの画面でボリュームを作ってください。</Callout>}
        {touched && volumeError && <Callout tone="warn">{volumeError}</Callout>}
      </div>
    </Dialog>
  )
}

function EditSpecDialog({
  projectId,
  spec,
  onClose,
  onSave,
}: {
  projectId: string
  spec: SpecTemplate
  onClose: () => void
  onSave: (change: { image: string; env?: { name: string; value: string }[] }) => void
}) {
  const { data: values } = useApi<SpecValues>(`/projects/${projectId}/specs/${spec.id}/values`, { refreshInterval: 0, revalidateOnFocus: false })
  const [image, setImage] = useState(spec.image)
  const [env, setEnv] = useState<string | null>(null)
  const [touched, setTouched] = useState(false)
  const envText = env ?? envToText(values?.env ?? [])
  const parsed = parseEnvLines(envText)
  const imageError = image.trim() === '' ? 'イメージの名前を入れてください。' : /\s/.test(image.trim()) ? '空白は入れられません。' : ''

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${spec.name} を直す`}
      description="直すと、新しい版になります。使っているワークロードは、入れ替えのときに新しい版になります。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            閉じる
          </Button>
          <Button
            variant="primary"
            size="md"
            onClick={() => {
              setTouched(true)
              if (imageError || !parsed || !values) return
              // 変えた項目だけを送る(送らない項目は、ワークロードの側で足したものも含めて、そのまま)。
              onSave({ image: image.trim(), ...(env === null ? {} : { env: parsed }) })
            }}
          >
            新しい版にする
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <Field label="イメージ" htmlFor="edit-image" error={touched ? imageError : ''}>
          <input
            id="edit-image"
            value={image}
            data-autofocus
            spellCheck={false}
            onChange={(event) => setImage(event.target.value)}
            className={cn(inputClass, 'font-mono text-[13.5px]')}
          />
        </Field>
        <Field label="環境変数" htmlFor="edit-env" hint="1 行に「名前=値」で入れてください。" error={parsed ? '' : '「名前=値」の形になっていない行があります。'}>
          <textarea
            id="edit-env"
            value={envText}
            rows={5}
            spellCheck={false}
            disabled={!values}
            onChange={(event) => setEnv(event.target.value)}
            className={cn(textareaClass, 'resize-y')}
          />
        </Field>
        {spec.workloads.length > 0 && (
          <Callout tone="warn">
            新しい版になると、次のワークロードが入れ替わります: {spec.workloads.map((width) => width.name).join('、')}
          </Callout>
        )}
      </div>
    </Dialog>
  )
}

function ApplyDialog({ spec, onClose, onApply }: { spec: SpecTemplate; onClose: () => void; onApply: (workloadId: string) => void }) {
  const [workloadId, setWorkloadId] = useState(spec.workloads[0]?.id ?? '')
  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title="この spec を適用する"
      description="選んだワークロードに、この spec の内容を反映します。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button variant="primary" size="md" disabled={!workloadId} onClick={() => onApply(workloadId)}>
            適用する
          </Button>
        </>
      }
    >
      <Field label="ワークロード" htmlFor="apply-workload">
        <Select id="apply-workload" value={workloadId} onChange={(event) => setWorkloadId(event.target.value)}>
          {spec.workloads.map((width) => (
            <option key={width.id} value={width.id}>
              {width.name}
            </option>
          ))}
        </Select>
      </Field>
      <p className="mt-3 text-[13px] text-muted-foreground">
        <Check className="mr-1 inline size-3.5 text-success" aria-hidden />
        適用すると、選んだワークロードの設定が新しい版に入れ替わります。
      </p>
    </Dialog>
  )
}
