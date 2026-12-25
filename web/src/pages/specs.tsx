import { Check, ChevronRight, Layers, Plus, Search } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import { Field, ReplicaPicker, Segmented, Select, SizePicker, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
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
import { DOMAIN_SUFFIX, specBuilds, specDrafts, specs as seedSpecs } from '@/lib/mock'
import type { SpecTemplate } from '@/lib/types'
import { cn, randomSuffix } from '@/lib/utils'

type SpecFilter = 'all' | 'used' | 'unused'

export default function SpecsPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? 'prj-attendance'
  const [specs, setSpecs] = useState<SpecTemplate[]>(seedSpecs)
  const [drafts, setDrafts] = useState(specDrafts)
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

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return specs.filter((spec) => {
      if (filter === 'used' && spec.workloads.length === 0) return false
      if (filter === 'unused' && spec.workloads.length > 0) return false
      if (!q) return true
      const haystack = [
        spec.name,
        spec.image,
        spec.github?.repository ?? '',
        ...spec.command,
        ...spec.args,
        ...spec.env_names,
        ...spec.workloads.map((w) => w.name),
      ]
        .join(' ')
        .toLowerCase()
      return haystack.includes(q)
    })
  }, [specs, query, filter])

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

      {(specBuilds.length > 0 || drafts.length > 0) && (
        <Card className="mb-4">
          <CardHeader title="作成中" description="ビルド中のものと、入力の途中の下書きです。" className="pt-3 pb-2.5" />
          <ul className="divide-y divide-line border-t border-line">
            {specBuilds.map((build) => (
              <li key={build.id} className="flex flex-wrap items-center gap-2 px-4 py-2 sm:px-5">
                <Mono className="text-[12.5px] font-medium">{build.name}</Mono>
                <span className="rounded-md bg-accent-soft px-1.5 py-px text-[11px] font-medium text-accent">{build.state}</span>
                <span className="ml-auto">
                  <Link href={`/projects/${projectId}/add/code/link-1`} className={buttonClass('outline', 'xs')}>
                    状況を見る
                  </Link>
                </span>
              </li>
            ))}
            {drafts.map((draft) => (
              <li key={draft.id} className="flex flex-wrap items-center gap-2 px-4 py-2 sm:px-5">
                <Mono className="text-[12.5px] font-medium">{draft.name}</Mono>
                <span className="text-[11.5px] text-muted-foreground">入力の途中・{draft.saved_minutes_ago} 分前</span>
                <span className="ml-auto flex items-center gap-1.5">
                  <Link href={`/projects/${projectId}/add/code`} className={buttonClass('outline', 'xs')}>
                    続きから
                  </Link>
                  <Button
                    variant="ghost"
                    size="xs"
                    className="text-muted-foreground hover:text-danger"
                    onClick={() => {
                      setDrafts((prev) => prev.filter((d) => d.id !== draft.id))
                      setNotice({ title: '下書きを消しました', body: '入力の途中だった内容がなくなりました。' })
                    }}
                  >
                    消す
                  </Button>
                </span>
              </li>
            ))}
          </ul>
        </Card>
      )}

      {specs.length === 0 ? (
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
                onChange={(e) => setQuery(e.target.value)}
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
            <span className="text-[12px] text-muted-foreground tnum">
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
            <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[13px] text-muted-foreground">
              条件に合う spec はありません。
            </p>
          ) : (
            <ul className="space-y-2">
              {filtered.map((spec) => {
                const used = spec.workloads.length > 0
                const open = openId === spec.id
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
                            <Mono className="text-[13px] font-semibold text-foreground">{spec.name}</Mono>
                            <span className="rounded-md bg-subtle px-1.5 py-px text-[10.5px] font-medium text-muted-foreground tnum">
                              v{spec.version}
                            </span>
                            {used ? (
                              <span className="text-[11px] text-muted-foreground">{spec.workloads.length} 件で使用中</span>
                            ) : (
                              <span className="rounded-md bg-success-soft px-1.5 py-px text-[10.5px] font-medium text-success">
                                未使用
                              </span>
                            )}
                          </span>
                          <span className="mt-0.5 block truncate font-mono text-[11.5px] text-muted-foreground">
                            {spec.image}
                          </span>
                        </span>
                      </button>

                      <div className="hidden items-center gap-1.5 text-[11px] text-muted-foreground xl:flex">
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">ポート {spec.ports.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">環境変数 {spec.env_names.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">ファイル {spec.file_paths.length}</span>
                        <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 tnum">データ {spec.data_paths.length}</span>
                      </div>

                      <span className="hidden text-[11.5px] whitespace-nowrap text-muted-foreground tnum lg:inline">
                        更新 {spec.updated_at}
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
                              <p className="text-[11px] font-semibold tracking-wide text-muted-foreground">イメージ</p>
                              <p className="mt-0.5 font-mono text-[12px] break-all text-foreground">{spec.image}</p>
                            </div>
                            {(spec.command.length > 0 || spec.args.length > 0) && (
                              <div>
                                <p className="text-[11px] font-semibold tracking-wide text-muted-foreground">Command と Args</p>
                                <p className="mt-0.5 font-mono text-[12px] text-muted-foreground">
                                  Command: {spec.command.join(' ') || '—'}
                                  {spec.args.length > 0 && ` ・ Args: ${spec.args.join(' ')}`}
                                </p>
                              </div>
                            )}
                            {spec.github && (
                              <p className="flex flex-wrap items-center gap-2 rounded-lg border border-line bg-surface px-2.5 py-1.5 text-[12px]">
                                <span className="font-medium">
                                  <Mono>{spec.github.repository}</Mono> に push すると、新しい版になります。
                                </span>
                                <span className="text-muted-foreground">（{spec.github.branch}）</span>
                                <Button
                                  variant="ghost"
                                  size="xs"
                                  className="ml-auto"
                                  onClick={() => setNotice({ title: '結び付けを解除しました', body: 'これからは push しても新しい版になりません。' })}
                                >
                                  結び付けを解除する
                                </Button>
                              </p>
                            )}
                          </div>

                          <div className="space-y-2.5">
                            <div>
                              <p className="mb-1.5 text-[11px] font-semibold tracking-wide text-muted-foreground">使っているワークロード</p>
                              {spec.workloads.length === 0 ? (
                                <p className="text-[12px] text-muted-foreground">まだありません。</p>
                              ) : (
                                <ul className="flex flex-wrap gap-1.5">
                                  {spec.workloads.map((w) => (
                                    <li key={w.id}>
                                      <Link
                                        href={`/projects/${projectId}/workloads/${w.id}`}
                                        className="inline-flex items-center gap-1.5 rounded-md border border-line bg-surface px-2 py-0.5 font-mono text-[12px] hover:border-line-strong"
                                      >
                                        {w.name}
                                        {!w.follow && <span className="text-[10.5px] text-muted-foreground">（自動の入れ替えは停止中）</span>}
                                      </Link>
                                    </li>
                                  ))}
                                </ul>
                              )}
                            </div>
                            <div className="flex flex-wrap gap-1.5 text-[11px] text-muted-foreground">
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">ポート {spec.ports.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">環境変数 {spec.env_names.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">設定ファイル {spec.file_paths.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum">データのパス {spec.data_paths.length}</span>
                              <span className="rounded-md border border-line bg-surface px-1.5 py-0.5 tnum lg:hidden">
                                更新 {spec.updated_at}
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
                            onClick={() =>
                              setNotice({ title: 'ジョブの画面へ', body: 'ジョブの画面から「ジョブを作る」で、この spec を選べます。' })
                            }
                          >
                            ジョブにする
                          </Button>
                          {used && (
                            <span className="ml-auto text-[11.5px] text-muted-foreground">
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
          spec={launchTarget}
          onClose={() => setLaunchTarget(null)}
          onDone={(workloadName, host) => {
            setSpecs((prev) =>
              prev.map((s) =>
                s.id === launchTarget.id
                  ? { ...s, workloads: [...s.workloads, { id: `wl-${workloadName}`, name: workloadName, follow: true }] }
                  : s,
              ),
            )
            setLaunchTarget(null)
            setNotice({
              title: '起動を始めました',
              body: `${workloadName} を起動しています。${host ? `公開 URL は https://${host}.${DOMAIN_SUFFIX} です。` : '外には公開しません。'}`,
            })
          }}
        />
      )}

      {editTarget && (
        <EditSpecDialog
          spec={editTarget}
          onClose={() => setEditTarget(null)}
          onSave={(image) => {
            setSpecs((prev) =>
              prev.map((s) => (s.id === editTarget.id ? { ...s, image, version: s.version + 1, updated_at: 'たった今' } : s)),
            )
            setEditTarget(null)
            setNotice({ title: '新しい版にしました', body: '使っているワークロードは、次の入れ替えで新しい版になります。' })
          }}
        />
      )}

      {applyTarget && (
        <ApplyDialog
          spec={applyTarget}
          onClose={() => setApplyTarget(null)}
          onApply={() => {
            setApplyTarget(null)
            setNotice({ title: '適用しました', body: '選んだワークロードに、この spec の内容を反映します。' })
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
          setSpecs((prev) => prev.filter((s) => s.id !== deleteTarget.id))
          setNotice({ title: '削除しました', body: 'この spec の履歴もなくなりました。' })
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

function LaunchDialog({
  spec,
  onClose,
  onDone,
}: {
  spec: SpecTemplate
  onClose: () => void
  onDone: (workloadName: string, host: string) => void
}) {
  const [name, setName] = useState(`${spec.name}-2`)
  const [cpu, setCpu] = useState(0.25)
  const [memoryMb, setMemoryMb] = useState(256)
  const [count, setCount] = useState(1)
  const [hostName, setHostName] = useState('')
  const [touched, setTouched] = useState(false)

  const hasData = spec.data_paths.length > 0
  const nameError =
    name.trim() === ''
      ? '名前を入れてください。'
      : !/^[a-z0-9][a-z0-9-]{1,31}$/.test(name.trim())
        ? '英小文字と数字、ハイフンで 2〜32 文字にしてください。'
        : ''
  const hostError =
    hostName.trim() !== '' && !/^[a-z0-9][a-z0-9-]{1,30}[a-z0-9]$/.test(hostName.trim())
      ? '英小文字と数字、ハイフンで 3〜32 文字にしてください。'
      : ''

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
            やめる
          </Button>
          <Button
            variant="primary"
            size="md"
            onClick={() => {
              setTouched(true)
              if (nameError || hostError) return
              onDone(name.trim(), hostName.trim())
            }}
          >
            起動する
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="ワークロードの名前" htmlFor="launch-name" error={touched ? nameError : ''}>
            <input
              id="launch-name"
              value={name}
              data-autofocus
              spellCheck={false}
              onChange={(e) => setName(e.target.value)}
              className={cn(inputClass, 'font-mono text-[12.5px]')}
            />
          </Field>
          <Field
            label="公開 URL（空なら公開しない）"
            htmlFor="launch-host"
            error={touched ? hostError : ''}
            aside={
              <button
                type="button"
                onClick={() => setHostName(`app-${randomSuffix(4)}`)}
                className="text-[11.5px] font-medium text-accent hover:underline"
              >
                ランダムな公開 URL を入れる
              </button>
            }
          >
            <input
              id="launch-host"
              value={hostName}
              spellCheck={false}
              placeholder="例: attendance-demo"
              onChange={(e) => setHostName(e.target.value)}
              className={cn(inputClass, 'font-mono text-[12.5px]')}
            />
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

        <div className="flex flex-wrap items-center gap-3">
          <span className="text-[12.5px] font-medium">台数</span>
          <ReplicaPicker value={count} onChange={setCount} disabled={hasData} />
          <span className="text-[11.5px] text-muted-foreground">
            {hasData
              ? `データを使うので、台数は 1 台だけです。${spec.data_paths.map((p) => `（${p}）`).join('')}`
              : '1〜5 台の間で選べます'}
          </span>
        </div>

        {hasData && (
          <Callout tone="info">
            データのパス {spec.data_paths.join('、')} には、ためておくボリュームを用意します。
          </Callout>
        )}
      </div>
    </Dialog>
  )
}

function EditSpecDialog({
  spec,
  onClose,
  onSave,
}: {
  spec: SpecTemplate
  onClose: () => void
  onSave: (image: string) => void
}) {
  const [image, setImage] = useState(spec.image)
  const [envText, setEnvText] = useState(spec.env_names.map((n) => `${n}=`).join('\n'))
  const [touched, setTouched] = useState(false)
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
              if (imageError) return
              onSave(image.trim())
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
            onChange={(e) => setImage(e.target.value)}
            className={cn(inputClass, 'font-mono text-[12.5px]')}
          />
        </Field>
        <Field label="環境変数" htmlFor="edit-env" hint="1 行に「名前=値」で入れてください。値は保存したあと見えなくなります。">
          <textarea
            id="edit-env"
            value={envText}
            rows={5}
            spellCheck={false}
            onChange={(e) => setEnvText(e.target.value)}
            className={cn(textareaClass, 'resize-y')}
          />
        </Field>
        {spec.workloads.length > 0 && (
          <Callout tone="warn">
            新しい版になると、次のワークロードが入れ替わります: {spec.workloads.map((w) => w.name).join('、')}
          </Callout>
        )}
      </div>
    </Dialog>
  )
}

function ApplyDialog({ spec, onClose, onApply }: { spec: SpecTemplate; onClose: () => void; onApply: () => void }) {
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
            やめる
          </Button>
          <Button variant="primary" size="md" disabled={!workloadId} onClick={onApply}>
            適用する
          </Button>
        </>
      }
    >
      <Field label="ワークロード" htmlFor="apply-workload">
        <Select id="apply-workload" value={workloadId} onChange={(e) => setWorkloadId(e.target.value)}>
          {spec.workloads.map((w) => (
            <option key={w.id} value={w.id}>
              {w.name}
            </option>
          ))}
        </Select>
      </Field>
      <p className="mt-3 text-[12px] text-muted-foreground">
        <Check className="mr-1 inline size-3.5 text-success" aria-hidden />
        適用すると、選んだワークロードの設定が新しい版に入れ替わります。
      </p>
    </Dialog>
  )
}
