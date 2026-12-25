import { ArrowRight, HardDrive, LoaderCircle, Plus, Trash2, Unplug, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { useMemo, useState } from 'react'
import { Field, Select } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import { FieldError, FieldHint, Mono, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { errorText } from '@/api/client'
import { useRefresh } from '@/api/hooks'
import { useQuota } from '@/api/session'
import type { Volume, Workload } from '@/api/types'
import { volumeApi } from '@/api/volumes'
import { cn } from '@/lib/utils'

const STEP_MB = 1024

function VolumeStatus({ status }: { status: Volume['status'] }) {
  const ready = status === 'ready'
  return (
    <span
      className={cn(
        'inline-flex h-5 items-center gap-1.5 rounded-full px-2 text-[11px] leading-none font-medium whitespace-nowrap',
        ready ? 'bg-success-soft text-success' : 'bg-accent-soft text-accent',
      )}
    >
      {ready ? (
        <span className="inline-block size-1.5 rounded-full bg-success" aria-hidden />
      ) : (
        <LoaderCircle className="size-3 ls-spin" aria-hidden />
      )}
      {ready ? '利用可能' : '準備中'}
    </span>
  )
}

export function VolumePanel({
  volume,
  projectId,
  workloads,
  onClose,
}: {
  volume: Volume
  projectId: string
  workloads: Workload[]
  onClose: () => void
}) {
  const refresh = useRefresh(projectId)
  const actions = volumeApi(projectId)
  const { data: quota } = useQuota()
  const [failure, setFailure] = useState('')
  // 1 つの上限と、合計の残りの、小さい方まで増やせる。
  const headroom = Math.max(0, (quota?.limits.volume_total_mb ?? 0) - (quota?.usage.volume_total_mb ?? 0))
  const maxMb = Math.min(quota?.limits.volume_mb ?? 0, volume.size_mb + headroom)

  /** 操作を送る。うまくいかなければ理由を出す */
  async function run(action: () => Promise<unknown>) {
    setFailure('')
    try {
      await action()
      await refresh()
      return true
    } catch (caught) {
      await refresh()
      setFailure(errorText(caught))
      return false
    }
  }
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [detachTarget, setDetachTarget] = useState<{ workload_id: string; workload_name: string; path: string } | null>(null)

  /* -------------------------- 容量を増やす -------------------------- */
  const [sizeText, setSizeText] = useState(String(volume.size_mb + STEP_MB))
  const [sizeTouched, setSizeTouched] = useState(false)
  const sizeNum = Number(sizeText)
  const sizeError =
    sizeText.trim() === '' || !Number.isFinite(sizeNum)
      ? '新しい容量を入れてください。'
      : !Number.isInteger(sizeNum) || sizeNum % STEP_MB !== 0
        ? '1024 の倍数で入れてください。'
        : sizeNum <= volume.size_mb
          ? 'いまの容量より大きくしてください。容量は小さくできません。'
          : sizeNum > maxMb
            ? `上限を超えます。このボリュームは ${maxMb.toLocaleString('ja-JP')} MB まで増やせます。`
            : ''

  function expand() {
    setSizeTouched(true)
    if (sizeError) return
    void run(() => actions.grow(volume.id, sizeNum))
  }

  /* -------------------------- つなぐ / 外す -------------------------- */
  const [connecting, setConnecting] = useState(false)
  const connectedIds = useMemo(() => new Set(volume.mounted_by.map((mount) => mount.workload_id)), [volume.mounted_by])
  const connectable = workloads.filter((workload) => !connectedIds.has(workload.id))
  const [connectWorkload, setConnectWorkload] = useState('')
  const [connectPath, setConnectPath] = useState('')
  const [connectTouched, setConnectTouched] = useState(false)

  const selectedWorkload = connectWorkload || connectable[0]?.id || ''
  const mountPath = connectPath.trim()
  const connectError =
    selectedWorkload === ''
      ? 'つなぐワークロードを選んでください。'
      : mountPath === ''
        ? '/ で始まるフォルダの場所を入れてください。'
        : !mountPath.startsWith('/')
          ? '/ で始まるフォルダの場所を入れてください。'
          : volume.mounted_by.some((mount) => mount.path === mountPath)
            ? '同じ場所にすでにつながっています。'
            : ''

  function connect() {
    setConnectTouched(true)
    if (connectError) return
    const workload = workloads.find((item) => item.id === selectedWorkload)
    if (!workload) return
    void run(() => actions.attach(workload.id, volume.name, mountPath))
    setConnectWorkload('')
    setConnectPath('')
    setConnectTouched(false)
    setConnecting(false)
  }

  const busy = volume.status !== 'ready'

  return (
    <>
      <header className="flex items-start gap-2.5 border-b border-line px-4 py-3">
        <span className="mt-0.5 grid size-9 shrink-0 place-items-center rounded-[10px] bg-kvol-soft text-kvol">
          <HardDrive className="size-4.5" aria-hidden />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <h2 className="truncate font-mono text-[14px] font-semibold tracking-tight">{volume.name}</h2>
            <VolumeStatus status={volume.status} />
          </div>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="この窓を閉じる"
          className="-mt-0.5 -mr-1.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
        >
          <X className="size-4" aria-hidden />
        </button>
      </header>

      <div className="scroll-thin min-h-0 flex-1 space-y-3 overflow-y-auto px-4 py-3.5">
        {/* 容量 */}
        <section className="rounded-card border border-line bg-surface">
          <div className="border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">容量</h3>
          </div>
          <div className="px-3.5 py-3">
            <p className="flex items-baseline gap-1.5">
              <span className="tnum text-[30px] leading-none font-semibold tracking-tight">
                {volume.size_mb.toLocaleString('ja-JP')}
              </span>
              <span className="text-[12.5px] font-medium text-muted-foreground">MB</span>
              <span className="ml-2 text-[11.5px] text-muted-foreground">
                {volume.shared ? '共有（複数のワークロードで使う）' : '専用（1 つのワークロードだけで使う）'}
              </span>
            </p>

            <div className="mt-3 rounded-xl border border-line bg-inset/60 p-3">
              <p className="text-[12px] font-medium text-foreground">容量を増やす</p>
              <div className="mt-2 flex flex-wrap items-center gap-1.5">
                {[1024, 2048, 4096].map((step) => (
                  <Button
                    key={step}
                    variant="outline"
                    size="xs"
                    disabled={busy}
                    onClick={() => {
                      setSizeText(String(volume.size_mb + step))
                      setSizeTouched(true)
                    }}
                  >
                    +{step.toLocaleString('ja-JP')} MB
                  </Button>
                ))}
              </div>
              <div className="mt-2.5 flex flex-wrap items-start gap-2">
                <div className="w-[160px]">
                  <label htmlFor="volume-new-size" className="sr-only">
                    新しい容量（MB）
                  </label>
                  <div className="relative">
                    <input
                      id="volume-new-size"
                      type="number"
                      inputMode="numeric"
                      step={1024}
                      min={volume.size_mb + 1024}
                      max={maxMb}
                      value={sizeText}
                      disabled={busy}
                      onChange={(event) => setSizeText(event.target.value)}
                      aria-invalid={Boolean(sizeTouched && sizeError) || undefined}
                      className={cn(
                        inputClass,
                        'pr-9 text-right font-mono tnum',
                        sizeTouched && sizeError && 'border-danger focus:border-danger',
                      )}
                    />
                    <span className="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2 text-[11.5px] text-muted-foreground">
                      MB
                    </span>
                  </div>
                </div>
                <Button variant="primary" size="sm" disabled={busy} onClick={expand}>
                  拡大する
                </Button>
              </div>
              {sizeTouched && sizeError ? (
                <FieldError>{sizeError}</FieldError>
              ) : (
                <FieldHint>容量は増やせますが、小さくすることはできません。1024 MB きざみで、最大 {maxMb.toLocaleString('ja-JP')} MB です。</FieldHint>
              )}
            </div>
          </div>
        </section>

        {/* マウント先 */}
        <section className="rounded-card border border-line bg-surface">
          <div className="flex items-center justify-between gap-2 border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">マウント先</h3>
            {!connecting && (
              <Button
                variant="outline"
                size="xs"
                disabled={busy || connectable.length === 0}
                title={connectable.length === 0 ? 'つなげられるワークロードがありません。' : undefined}
                onClick={() => {
                  setConnecting(true)
                  setConnectTouched(false)
                  setConnectPath('')
                }}
              >
                <Plus className="size-3.5" aria-hidden />
                ワークロードにつなぐ
              </Button>
            )}
          </div>

          <div className="px-3.5 py-3">
            {volume.mounted_by.length === 0 ? (
              <p className="text-[12.5px] text-muted-foreground">どのワークロードにもつながっていません。</p>
            ) : (
              <ul className="space-y-1.5">
                {volume.mounted_by.map((mount) => (
                  <li
                    key={`${mount.workload_id}-${mount.path}`}
                    className="flex flex-wrap items-center gap-x-1.5 gap-y-1 rounded-lg border border-line bg-inset/60 px-2 py-1.5"
                  >
                    <Link
                      href={`/projects/${projectId}/workloads/${mount.workload_id}`}
                      className="font-mono text-[12px] font-medium text-foreground underline-offset-4 hover:text-accent hover:underline"
                    >
                      {mount.workload_name}
                    </Link>
                    <ArrowRight className="size-3.5 shrink-0 text-faint" aria-hidden />
                    <span className="min-w-0 flex-1 truncate" title={mount.path}>
                      <Mono className="text-muted-foreground">{mount.path}</Mono>
                    </span>
                    <Button variant="ghost" size="xs" onClick={() => setDetachTarget(mount)}>
                      <Unplug className="size-3.5" aria-hidden />
                      外す
                    </Button>
                  </li>
                ))}
              </ul>
            )}

            {connecting && (
              <form
                className="mt-2.5 space-y-2.5 rounded-xl border border-accent-border bg-accent-soft/30 p-2.5"
                onSubmit={(event) => {
                  event.preventDefault()
                  connect()
                }}
              >
                <div className="grid gap-2.5 sm:grid-cols-2">
                  <Field label="ワークロード" htmlFor="volume-connect-workload">
                    <Select
                      id="volume-connect-workload"
                      value={selectedWorkload}
                      onChange={(event) => setConnectWorkload(event.target.value)}
                    >
                      {connectable.map((workload) => (
                        <option key={workload.id} value={workload.id}>
                          {workload.name}
                        </option>
                      ))}
                    </Select>
                  </Field>
                  <Field label="マウントするパス" htmlFor="volume-connect-path">
                    <input
                      id="volume-connect-path"
                      value={connectPath}
                      onChange={(event) => setConnectPath(event.target.value)}
                      onBlur={() => setConnectTouched(true)}
                      placeholder="/app/data"
                      spellCheck={false}
                      className={cn(
                        inputClass,
                        'font-mono text-[12px]',
                        connectTouched && connectError && 'border-danger focus:border-danger',
                      )}
                    />
                  </Field>
                </div>
                {connectTouched && connectError && <FieldError>{connectError}</FieldError>}
                <div className="flex gap-1.5">
                  <Button type="submit" variant="primary" size="xs">
                    つなぐ
                  </Button>
                  <Button
                    variant="ghost"
                    size="xs"
                    onClick={() => {
                      setConnecting(false)
                      setConnectTouched(false)
                    }}
                  >
                    やめる
                  </Button>
                </div>
              </form>
            )}

            <p className="mt-2 text-[11.5px] leading-relaxed text-muted-foreground">
              ワークロードを削除しても、ボリュームと中身は残ります。
            </p>
          </div>
        </section>

        {/* 削除 */}
        <section className="rounded-card border border-line bg-surface px-3.5 py-3">
          {volume.mounted_by.length === 0 ? (
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="min-w-0">
                <p className="text-[12.5px] font-medium text-foreground">ボリュームを削除する</p>
                <p className="mt-0.5 text-[11.5px] leading-relaxed text-muted-foreground">
                  中に入っているデータも消えます。元に戻せません。
                </p>
              </div>
              <Button
                variant="danger-outline"
                size="sm"
                disabled={busy}
                onClick={() => setDeleteOpen(true)}
              >
                <Trash2 className="size-3.5" aria-hidden />
                削除する
              </Button>
            </div>
          ) : (
            <p className="text-[11.5px] leading-relaxed text-muted-foreground">
              ワークロードにつないでいる間は削除できません。先にマウント先から外してください。
            </p>
          )}
        </section>
      </div>

      {failure && (
        <p role="alert" className="border-t border-line px-4 py-2 text-[12px] text-danger">
          {failure}
        </p>
      )}

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="ボリュームを削除しますか?"
        confirmLabel="削除する"
        onConfirm={() => void run(() => actions.remove(volume.id)).then((ok) => ok && onClose())}
      >
        <p>
          <Mono>{volume.name}</Mono> と、中に入っているデータが消えます。この操作は元に戻せません。
        </p>
      </ConfirmDialog>

      <ConfirmDialog
        open={Boolean(detachTarget)}
        onOpenChange={(open) => !open && setDetachTarget(null)}
        title="マウントを外しますか?"
        confirmLabel="外す"
        onConfirm={() => {
          if (!detachTarget) return
          void run(() => actions.detach(detachTarget.workload_id, volume.name))
        }}
      >
        {detachTarget && (
          <p>
            <Mono>{detachTarget.workload_name}</Mono> の <Mono>{detachTarget.path}</Mono> から、このボリュームを外します。ワークロードを起動し直すと、このボリュームを使わなくなります。中のデータは残ります。
          </p>
        )}
      </ConfirmDialog>
    </>
  )
}
