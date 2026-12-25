import { ChevronRight, HardDrive, Plus, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import { Field, Select, TermLink, UsageBar } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import {
  Callout,
  EmptyState,
  FieldError,
  Mono,
  PageHeader,
  inputClass,
} from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, myLimits, volumes as seedVolumes } from '@/lib/mock'
import type { Mounted, Volume } from '@/lib/types'
import { cn } from '@/lib/utils'

const NAME = /^[a-z0-9][a-z0-9-]{1,31}$/

const STATUS_TEXT: Record<Volume['status'], string> = {
  creating: '作っています',
  ready: '利用可能',
  resizing: '広げています',
  deleting: '削除しています',
}

export default function VolumesPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const [items, setItems] = useState<Volume[]>(() => seedVolumes.map((v) => ({ ...v, mounted_by: [...v.mounted_by] })))
  const [openId, setOpenId] = useState<string | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [growId, setGrowId] = useState<string | null>(null)
  const [attachId, setAttachId] = useState<string | null>(null)
  const [detachTarget, setDetachTarget] = useState<{ volumeId: string; mount: Mounted } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Volume | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const usedMb = useMemo(() => items.reduce((sum, v) => sum + v.size_mb, 0), [items])

  function patch(id: string, updater: (volume: Volume) => Volume) {
    setItems((prev) => prev.map((v) => (v.id === id ? updater(v) : v)))
  }

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="ボリューム"
        description="アプリを止めても消えない、データの置き場所です。ワークロードにマウント(つなぐ)して、読み書きします。"
        terms={
          <>
            <TermLink term="ボリューム" />
            <TermLink term="マウント" />
            <TermLink term="共有ボリューム" />
          </>
        }
        actions={
          <Button variant="primary" size="md" onClick={() => setCreateOpen(true)}>
            <Plus className="size-4" aria-hidden />
            ボリュームを作る
          </Button>
        }
      />

      <div className="mb-4 grid gap-3 rounded-card border border-line bg-surface px-4 py-3 shadow-card sm:grid-cols-2">
        <UsageBar label="ボリュームの数" value={items.length} max={myLimits.volumes} unit="個" />
        <UsageBar label="ボリュームの合計" value={usedMb} max={myLimits.volume_total_mb} unit="MB" />
      </div>

      {items.length === 0 ? (
        <EmptyState
          icon={<HardDrive className="size-5" aria-hidden />}
          title="ボリュームはまだありません。"
          description="画像やデータベースのデータなど、消したくないものを入れておく場所を作れます。"
          action={
            <Button variant="primary" size="md" onClick={() => setCreateOpen(true)}>
              <Plus className="size-4" aria-hidden />
              ボリュームを作る
            </Button>
          }
        />
      ) : (
        <ul className="space-y-2">
          {items.map((volume) => {
            const open = openId === volume.id
            return (
              <li key={volume.id} className="overflow-hidden rounded-card border border-line bg-surface shadow-card">
                <div className="flex flex-wrap items-center gap-x-3 gap-y-2 px-3 py-2.5 sm:px-4">
                  <button
                    type="button"
                    onClick={() => setOpenId(open ? null : volume.id)}
                    aria-expanded={open}
                    className="flex min-w-0 flex-1 items-center gap-2.5 text-left"
                  >
                    <ChevronRight className={cn('size-4 shrink-0 text-faint transition-transform', open && 'rotate-90')} aria-hidden />
                    <span className="grid size-9 shrink-0 place-items-center rounded-[10px] bg-kvol-soft text-kvol">
                      <HardDrive className="size-4" aria-hidden />
                    </span>
                    <span className="min-w-0">
                      <span className="flex flex-wrap items-center gap-1.5">
                        <Mono className="text-[13px] font-semibold text-foreground">{volume.name}</Mono>
                        <span className="rounded-md bg-subtle px-1.5 py-px text-[10.5px] font-medium text-muted-foreground">
                          {volume.shared ? '共有' : '専用'}
                        </span>
                        {volume.status !== 'ready' && (
                          <span className="rounded-md bg-accent-soft px-1.5 py-px text-[10.5px] font-medium text-accent">
                            {STATUS_TEXT[volume.status]}
                          </span>
                        )}
                      </span>
                      <span className="mt-0.5 block text-[11.5px] text-muted-foreground tnum">
                        {volume.size_mb.toLocaleString('ja-JP')} MB ・ つないでいる {volume.mounted_by.length} 件
                      </span>
                    </span>
                  </button>
                  <Button variant="outline" size="xs" onClick={() => setGrowId(volume.id)}>
                    容量を増やす
                  </Button>
                </div>

                {open && (
                  <div className="border-t border-line bg-inset px-4 py-3.5">
                    <p className="mb-2 text-[11.5px] font-semibold tracking-wide text-muted-foreground">つないでいるワークロード</p>
                    {volume.mounted_by.length === 0 ? (
                      <p className="text-[12.5px] text-muted-foreground">どこにもつないでいません。つなぐと、ワークロードから読み書きできるようになります。</p>
                    ) : (
                      <ul className="space-y-1.5">
                        {volume.mounted_by.map((mount) => (
                          <li key={mount.workload_id} className="flex flex-wrap items-center gap-2 rounded-lg border border-line bg-surface px-2.5 py-1.5">
                            <Link
                              href={`/projects/${projectId}/workloads/${mount.workload_id}`}
                              className="font-mono text-[12px] font-medium text-foreground underline-offset-4 hover:underline"
                            >
                              {mount.workload_name}
                            </Link>
                            <span className="text-faint" aria-hidden>
                              →
                            </span>
                            <Mono className="min-w-0 flex-1 truncate">{mount.path}</Mono>
                            <Button
                              variant="ghost"
                              size="xs"
                              className="text-muted-foreground hover:text-danger"
                              onClick={() => setDetachTarget({ volumeId: volume.id, mount })}
                            >
                              <X className="size-3.5" aria-hidden />
                              外す
                            </Button>
                          </li>
                        ))}
                      </ul>
                    )}

                    <div className="mt-3 flex flex-wrap items-center gap-2">
                      <Button variant="outline" size="sm" onClick={() => setAttachId(volume.id)}>
                        <Plus className="size-3.5" aria-hidden />
                        ワークロードにつなぐ
                      </Button>
                      <Button
                        variant="danger-outline"
                        size="sm"
                        disabled={volume.mounted_by.length > 0}
                        title={volume.mounted_by.length > 0 ? 'つないでいるワークロードがあると削除できません。先に外してください。' : undefined}
                        onClick={() => setDeleteTarget(volume)}
                      >
                        ボリュームを削除する
                      </Button>
                      {volume.mounted_by.length > 0 && (
                        <span className="text-[11.5px] text-muted-foreground">削除するには、先にすべて外します。</span>
                      )}
                    </div>
                  </div>
                )}
              </li>
            )
          })}
        </ul>
      )}

      {/* 新しいボリューム */}
      <CreateVolumeDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        existing={items.map((v) => v.name)}
        remainingMb={myLimits.volume_total_mb - usedMb}
        onCreated={(volume) => {
          setItems((prev) => [...prev, volume])
          setOpenId(volume.id)
          setNotice({ title: 'ボリュームを作りました', body: `${volume.name} を用意しました。ワークロードからつないで使えます。` })
        }}
      />

      {/* 容量を増やす */}
      {growId && (
        <GrowDialog
          volume={items.find((v) => v.id === growId) ?? null}
          remainingMb={myLimits.volume_total_mb - usedMb}
          onClose={() => setGrowId(null)}
          onGrow={(nextMb) => {
            patch(growId, (v) => ({ ...v, size_mb: nextMb }))
            setGrowId(null)
            setNotice({ title: '容量を増やしました', body: `新しい容量は ${nextMb.toLocaleString('ja-JP')} MB です。小さくは戻せません。` })
          }}
        />
      )}

      {/* つなぐ */}
      {attachId && items.some((v) => v.id === attachId) && (
        <AttachDialog
          volume={items.find((v) => v.id === attachId)!}
          onClose={() => setAttachId(null)}
          onAttach={(mount) => {
            patch(attachId, (v) => ({ ...v, mounted_by: [...v.mounted_by, mount] }))
            setAttachId(null)
            setNotice({ title: 'つなぎました', body: 'つないだ内容は、ワークロードを起動し直すと使われます。' })
          }}
        />
      )}

      <ConfirmDialog
        open={Boolean(detachTarget)}
        onOpenChange={(open) => !open && setDetachTarget(null)}
        title="マウントを外しますか？"
        confirmLabel="外す"
        onConfirm={() => {
          if (!detachTarget) return
          patch(detachTarget.volumeId, (v) => ({
            ...v,
            mounted_by: v.mounted_by.filter((m) => m.workload_id !== detachTarget.mount.workload_id),
          }))
          setNotice({ title: '外しました', body: 'ボリュームの中身は残っています。ワークロードを起動し直すと、新しい形で動きます。' })
        }}
      >
        {detachTarget && (
          <p>
            <Mono>{detachTarget.mount.workload_name}</Mono> の <Mono>{detachTarget.mount.path}</Mono> から、このボリュームを外します。ボリュームの中身は消えませんが、このまま新しいワークロードで使うと、元のデータは見えなくなります。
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
          setItems((prev) => prev.filter((v) => v.id !== deleteTarget.id))
          setNotice({ title: '削除しました', body: 'ボリュームと、入っていたデータがなくなりました。元には戻せません。' })
        }}
      >
        保存していたデータがぜんぶなくなります。この操作は元に戻せません。
      </ConfirmDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}

/* ----------------------------- 窓 ----------------------------- */

function CreateVolumeDialog({
  open,
  onOpenChange,
  existing,
  remainingMb,
  onCreated,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  existing: string[]
  remainingMb: number
  onCreated: (volume: Volume) => void
}) {
  const [name, setName] = useState('')
  const [size, setSize] = useState('1024')
  const [shared, setShared] = useState(false)
  const [touched, setTouched] = useState(false)

  const sizeNum = Number(size)
  const nameError =
    name.trim() === ''
      ? '名前を入れてください。'
      : !NAME.test(name.trim())
        ? '英小文字と数字、ハイフンで 2〜32 文字にしてください。'
        : existing.includes(name.trim())
          ? '同じ名前のボリュームがすでにあります。'
          : ''
  const sizeError =
    !Number.isInteger(sizeNum) || sizeNum < 64
      ? '64 MB 以上にしてください。'
      : sizeNum > myLimits.volume_mb
        ? `1 つのボリュームは ${myLimits.volume_mb.toLocaleString('ja-JP')} MB までです。`
        : sizeNum > remainingMb
          ? `合計の上限を超えます。残りは ${remainingMb.toLocaleString('ja-JP')} MB です。`
          : ''

  function submit() {
    setTouched(true)
    if (nameError || sizeError) return
    onCreated({
      id: `vol-${Date.now().toString(36)}`,
      name: name.trim(),
      size_mb: sizeNum,
      shared,
      status: 'ready',
      reason: '',
      mounted_by: [],
      created_at: 'たった今',
    })
    onOpenChange(false)
    setTouched(false)
    setName('')
    setSize('1024')
    setShared(false)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title="新しいボリューム"
      description="アプリを止めても消えない、データの置き場所を作ります。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={() => onOpenChange(false)}>
            やめる
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            作る
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <Field label="名前" htmlFor="vol-name" hint="英小文字と数字、ハイフンで 2〜32 文字。後から変えられません。" error={touched ? nameError : ''}>
          <input
            id="vol-name"
            value={name}
            data-autofocus
            spellCheck={false}
            placeholder="例: uploads"
            onChange={(e) => setName(e.target.value)}
            className={cn(inputClass, 'font-mono text-[12.5px]')}
          />
        </Field>
        <Field label="容量（MB）" htmlFor="vol-size" hint={`64〜${myLimits.volume_mb.toLocaleString('ja-JP')} MB。残りは ${remainingMb.toLocaleString('ja-JP')} MB です。`} error={touched ? sizeError : ''}>
          <input
            id="vol-size"
            type="number"
            inputMode="numeric"
            min={64}
            step={64}
            value={size}
            onChange={(e) => setSize(e.target.value)}
            className={cn(inputClass, 'tnum')}
          />
        </Field>
        <fieldset>
          <legend className="mb-1.5 text-[12.5px] font-medium">使い方</legend>
          <div className="grid gap-2 sm:grid-cols-2">
            {[
              { value: false, title: '1 つのワークロードだけで使う', desc: 'ふつうはこちら。1 台のワークロードが読み書きします。' },
              { value: true, title: '複数で一緒に使う', desc: '同じボリュームを、複数のワークロードから読み書きします。' },
            ].map((option) => (
              <button
                key={String(option.value)}
                type="button"
                role="radio"
                aria-checked={shared === option.value}
                onClick={() => setShared(option.value)}
                className={cn(
                  'rounded-xl border px-3 py-2.5 text-left transition-colors',
                  shared === option.value ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
                )}
              >
                <span className="block text-[12.5px] font-medium">{option.title}</span>
                <span className="mt-0.5 block text-[11.5px] leading-snug text-muted-foreground">{option.desc}</span>
              </button>
            ))}
          </div>
        </fieldset>
      </div>
    </Dialog>
  )
}

function GrowDialog({
  volume,
  remainingMb,
  onClose,
  onGrow,
}: {
  volume: Volume | null
  remainingMb: number
  onClose: () => void
  onGrow: (nextMb: number) => void
}) {
  const [value, setValue] = useState(String(volume ? volume.size_mb + 1024 : 1024))
  const [touched, setTouched] = useState(false)
  if (!volume) return null
  const next = Number(value)
  const maxNext = volume.size_mb + remainingMb
  const error =
    !Number.isInteger(next) || next <= volume.size_mb
      ? `今の ${volume.size_mb.toLocaleString('ja-JP')} MB より大きくしてください。`
      : next > maxNext
        ? `合計の上限を超えます。増やせるのはあと ${remainingMb.toLocaleString('ja-JP')} MB です。`
        : ''

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${volume.name} の容量を増やす`}
      description="増やしたぶんは、そのまま使えるようになります。"
      width="sm"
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
              if (error) return
              onGrow(next)
            }}
          >
            増やす
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <div className="flex items-center justify-between rounded-lg border border-line bg-inset px-3 py-2 text-[13px]">
          <span className="text-muted-foreground">今の容量</span>
          <span className="font-medium tnum">{volume.size_mb.toLocaleString('ja-JP')} MB</span>
        </div>
        <Field label="新しい容量（MB）" htmlFor="grow-size" error={touched ? error : ''}>
          <input
            id="grow-size"
            type="number"
            inputMode="numeric"
            value={value}
            data-autofocus
            onChange={(e) => setValue(e.target.value)}
            className={cn(inputClass, 'tnum')}
          />
        </Field>
        <div className="flex flex-wrap gap-1.5">
          {[1024, 2048, 4096].map((add) => (
            <Button
              key={add}
              variant="outline"
              size="xs"
              disabled={volume.size_mb + add > maxNext}
              title={volume.size_mb + add > maxNext ? '合計の上限を超えます' : undefined}
              onClick={() => setValue(String(volume.size_mb + add))}
            >
              +{add.toLocaleString('ja-JP')} MB
            </Button>
          ))}
        </div>
        <Callout tone="warn">
          小さくは戻せません。増やす前に中身の写し(スナップショット)を残しておくと安心です。
        </Callout>
      </div>
    </Dialog>
  )
}

function AttachDialog({
  volume,
  onClose,
  onAttach,
}: {
  volume: Volume
  onClose: () => void
  onAttach: (mount: Mounted) => void
}) {
  const candidateWorkloads = ['attendance-web', 'attendance-api', 'attendance-db', 'reminder-worker'].filter(
    (name) => !volume.mounted_by.some((m) => m.workload_name === name),
  )
  const [workload, setWorkload] = useState(candidateWorkloads[0] ?? '')
  const [path, setPath] = useState('')
  const [touched, setTouched] = useState(false)
  const pathError =
    path.trim() === ''
      ? 'つなぐ先のパスを入れてください。'
      : !path.trim().startsWith('/')
        ? 'パスは / で始めてください（例: /data）。'
        : volume.mounted_by.some((m) => m.path === path.trim())
          ? '同じパスにすでにつながっています。'
          : ''

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={`${volume.name} をワークロードにつなぐ`}
      description="つないだボリュームは、ワークロードの中の 1 つのパスから読み書きできるようになります。"
      width="sm"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            やめる
          </Button>
          <Button
            variant="primary"
            size="md"
            disabled={candidateWorkloads.length === 0}
            onClick={() => {
              setTouched(true)
              if (pathError || !workload) return
              onAttach({ workload_id: `wl-${workload.split('-')[1] ?? workload}`, workload_name: workload, path: path.trim(), read_only: false })
            }}
          >
            つなぐ
          </Button>
        </>
      }
    >
      {candidateWorkloads.length === 0 ? (
        <Callout tone="info">つなげるワークロードがありません。先にワークロードを追加してください。</Callout>
      ) : (
        <div className="space-y-3.5">
          <Field label="ワークロード" htmlFor="attach-workload">
            <Select id="attach-workload" value={workload} onChange={(e) => setWorkload(e.target.value)}>
              {candidateWorkloads.map((name) => (
                <option key={name} value={name}>
                  {name}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="マウントするパス" htmlFor="attach-path" error={touched ? pathError : ''} hint="ワークロードの中の、読み書きしたい場所です。">
            <input
              id="attach-path"
              value={path}
              data-autofocus
              spellCheck={false}
              placeholder="例: /data"
              onChange={(e) => setPath(e.target.value)}
              className={cn(inputClass, 'font-mono text-[12.5px]')}
            />
          </Field>
          <Callout tone="warn">つないだ内容は、ワークロードを起動し直すと使われます。</Callout>
        </div>
      )}
    </Dialog>
  )
}
