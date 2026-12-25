import { Check, Lock } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { CopyButton, Field, Select } from '@/components/launchs/controls'
import { Dialog } from '@/components/launchs/dialog'
import { FieldError, FieldHint, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { DOMAIN_SUFFIX } from '@/lib/mock'
import type { Route, WorkloadDetail } from '@/lib/types'
import { cn, randomSuffix } from '@/lib/utils'

const VOLUME_NAME = /^[a-z][a-z0-9-]*$/
const ROUTE_NAME = /^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$/

function ChoiceCard({
  checked,
  onSelect,
  title,
  description,
}: {
  checked: boolean
  onSelect: () => void
  title: string
  description: string
}) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={checked}
      onClick={onSelect}
      className={cn(
        'flex w-full items-start gap-2.5 rounded-xl border px-3 py-2.5 text-left transition-colors',
        checked ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
      )}
    >
      <span
        className={cn(
          'mt-0.5 grid size-4 shrink-0 place-items-center rounded-full border',
          checked ? 'border-accent bg-accent' : 'border-line-strong bg-surface',
        )}
        aria-hidden
      >
        {checked && <Check className="size-3 text-primary-foreground" />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block text-[13px] font-medium text-foreground">{title}</span>
        <span className="mt-1 block text-[12px] leading-relaxed text-muted-foreground">{description}</span>
      </span>
    </button>
  )
}

/* ----------------------------- 新しいボリューム ----------------------------- */

export function NewVolumeDialog({
  open,
  onOpenChange,
  existingNames,
  onCreate,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  existingNames: string[]
  onCreate: (volume: { name: string; size_mb: number; shared: boolean }) => void
}) {
  const [name, setName] = useState('')
  const [size, setSize] = useState('')
  const [shared, setShared] = useState(false)
  const [touched, setTouched] = useState(false)

  useEffect(() => {
    if (!open) return
    setName('')
    setSize('')
    setShared(false)
    setTouched(false)
  }, [open])

  const trimmed = name.trim()
  const nameError =
    trimmed === ''
      ? '名前を入れてください。'
      : !VOLUME_NAME.test(trimmed)
        ? '小文字の英字で始めて、英数字とハイフンで入れてください。'
        : existingNames.includes(trimmed)
          ? 'この名前のボリュームがもうあります。'
          : ''
  const sizeNum = Number(size)
  const sizeError =
    size.trim() === '' || !Number.isFinite(sizeNum)
      ? '容量を入れてください。'
      : !Number.isInteger(sizeNum) || sizeNum % 1024 !== 0 || sizeNum < 1024 || sizeNum > 5120
        ? '1024 〜 5120 の、1024 の倍数で入れてください。'
        : ''
  const nameMessage = touched || name !== '' ? nameError : ''
  const sizeMessage = touched || size !== '' ? sizeError : ''

  function submit() {
    setTouched(true)
    if (nameError || sizeError) return
    onCreate({ name: trimmed, size_mb: sizeNum, shared })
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
          <Button variant="outline" size="md" onClick={() => onOpenChange(false)}>
            やめる
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            作る
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          submit()
        }}
      >
        <Field
          label="名前"
          htmlFor="new-volume-name"
          error={nameMessage}
          hint="半角の英小文字で始めて、英数字とハイフンで付けます。"
        >
          <input
            id="new-volume-name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            placeholder="photo-data"
            spellCheck={false}
            autoComplete="off"
            aria-invalid={Boolean(nameMessage) || undefined}
            className={cn(inputClass, 'font-mono text-[12.5px]', nameMessage && 'border-danger focus:border-danger')}
          />
        </Field>

        <Field label="容量(MB)" htmlFor="new-volume-size" error={sizeMessage} hint="1024 MB きざみで、1024 〜 5120 MB です。">
          <input
            id="new-volume-size"
            type="number"
            inputMode="numeric"
            step={1024}
            min={1024}
            max={5120}
            value={size}
            onChange={(event) => setSize(event.target.value)}
            placeholder="1024"
            aria-invalid={Boolean(sizeMessage) || undefined}
            className={cn(inputClass, 'font-mono text-[12.5px] tnum', sizeMessage && 'border-danger focus:border-danger')}
          />
        </Field>

        <fieldset>
          <legend className="mb-1.5 text-[12.5px] font-medium text-foreground">使い方</legend>
          <div role="radiogroup" aria-label="使い方" className="space-y-1.5">
            <ChoiceCard
              checked={!shared}
              onSelect={() => setShared(false)}
              title="1 つのワークロードだけで使う"
              description="専用のボリュームにします。"
            />
            <ChoiceCard
              checked={shared}
              onSelect={() => setShared(true)}
              title="複数で一緒に使う"
              description="複数のワークロードから同じボリュームを使えるようにします。"
            />
          </div>
        </fieldset>
      </form>
    </Dialog>
  )
}

/* ----------------------------- 新しいルート ----------------------------- */

interface RouteTarget {
  value: string
  workloadId: string
  portName: string
  label: string
}

function randomRouteName() {
  return `app-${randomSuffix(5)}`
}

export function NewRouteDialog({
  open,
  onOpenChange,
  existingHosts,
  workloads,
  onCreate,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  existingHosts: string[]
  workloads: WorkloadDetail[]
  onCreate: (route: Route) => void
}) {
  const [name, setName] = useState('')
  const [aliasName, setAliasName] = useState('')
  const [path, setPath] = useState('/')
  const [target, setTarget] = useState('')
  const [touched, setTouched] = useState(false)

  const targets = useMemo<RouteTarget[]>(
    () =>
      workloads.flatMap((workload) =>
        workload.ports
          .filter((port) => port.protocol === 'http')
          .map((port) => ({
            value: `${workload.id}::${port.name}(${port.port})`,
            workloadId: workload.id,
            portName: `${port.name}(${port.port})`,
            label: `${workload.name}(${port.port})`,
          })),
      ),
    [workloads],
  )

  /* UDP だけのワークロードは、ルートの届け先にできない */
  const nonTargets = useMemo(
    () => workloads.filter((workload) => workload.ports.length > 0 && !workload.ports.some((port) => port.protocol === 'http')),
    [workloads],
  )

  useEffect(() => {
    if (!open) return
    let next = randomRouteName()
    let guard = 0
    while (existingHosts.includes(`${next}.${DOMAIN_SUFFIX}`) && guard < 8) {
      next = randomRouteName()
      guard += 1
    }
    setName(next)
    setAliasName('')
    setPath('/')
    setTarget(targets[0]?.value ?? '')
    setTouched(false)
  }, [open, targets, existingHosts])

  const host = name ? `${name}.${DOMAIN_SUFFIX}` : ''
  const aliasTrimmed = aliasName.trim().toLowerCase()
  const aliasHost = aliasTrimmed ? `${aliasTrimmed}-run.${DOMAIN_SUFFIX}` : null

  const aliasError =
    aliasTrimmed === ''
      ? ''
      : !ROUTE_NAME.test(aliasTrimmed) || aliasTrimmed.startsWith('-') || aliasTrimmed.endsWith('-') || aliasTrimmed.length < 3 || aliasTrimmed.length > 32
        ? '小文字の英数字とハイフンで 3〜32 文字にしてください（例: attendance）。'
        : aliasHost && existingHosts.includes(aliasHost)
          ? 'この -run の URL はもう使われています。'
          : ''
  const pathError = path.trim() === '' ? 'パスを入れてください。' : !path.trim().startsWith('/') ? '/ で始まるパスを入れてください。' : ''
  const targetError =
    targets.length === 0
      ? '届け先にできるワークロードがありません。'
      : targets.some((item) => item.value === target)
        ? ''
        : '届け先のワークロードを選んでください。'

  function submit() {
    setTouched(true)
    if (!name || aliasError || pathError || targetError) return
    const chosen = targets.find((item) => item.value === target)
    if (!chosen) return
    const workload = workloads.find((item) => item.id === chosen.workloadId)
    onCreate({
      name,
      host,
      url: `https://${host}`,
      alias: aliasHost,
      alias_url: aliasHost ? `https://${aliasHost}` : null,
      paths: [
        {
          id: `rp-${Date.now().toString(36)}`,
          path: path.trim(),
          workload_id: chosen.workloadId,
          workload_name: workload?.name ?? '',
          port: chosen.portName,
          status: 'ready',
          reason: '',
        },
      ],
    })
    onOpenChange(false)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title="新しいルート"
      description="公開 URL を作り、最初のパスの届け先を決めます。"
      width="md"
      footer={
        <>
          <Button variant="outline" size="md" onClick={() => onOpenChange(false)}>
            やめる
          </Button>
          <Button variant="primary" size="md" onClick={submit} disabled={targets.length === 0}>
            作る
          </Button>
        </>
      }
    >
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          submit()
        }}
      >
        <div>
          <p className="mb-1.5 text-[12.5px] font-medium text-foreground">割り当てられる URL</p>
          <div className="flex h-[34px] items-center gap-2 rounded-lg border border-line bg-subtle/60 px-2.5">
            <Lock className="size-3.5 shrink-0 text-faint" aria-hidden />
            <span className="min-w-0 flex-1 truncate font-mono text-[12.5px] text-foreground" title={`https://${host}`}>
              https://{host}
            </span>
            <CopyButton value={`https://${host}`} />
          </div>
          <FieldHint>自動で割り当てられます。この URL は変えられません。</FieldHint>
        </div>

        <Field
          label="追加の URL（任意）"
          htmlFor="new-route-alias"
          error={touched ? aliasError : ''}
          hint={aliasHost ? `${aliasHost} を追加します。` : '空欄なら、追加の URL は作りません。'}
        >
          <div
            className={cn(
              'flex h-[34px] items-center rounded-lg border bg-surface px-2.5 text-[12.5px] focus-within:ring-2 focus-within:ring-accent/15',
              touched && aliasError ? 'border-danger' : 'border-line hover:border-line-strong focus-within:border-accent',
            )}
          >
            <span className="shrink-0 font-mono text-muted-foreground select-none">https://</span>
            <input
              id="new-route-alias"
              value={aliasName}
              onChange={(event) => setAliasName(event.target.value)}
              aria-label="追加する -run URL の名前"
              aria-invalid={Boolean(touched && aliasError) || undefined}
              spellCheck={false}
              autoComplete="off"
              placeholder="attendance"
              className="min-w-0 flex-1 bg-transparent px-0.5 font-mono text-[12.5px] text-foreground outline-none placeholder:text-faint"
            />
            <span className="shrink-0 font-mono text-muted-foreground select-none">-run.{DOMAIN_SUFFIX}</span>
          </div>
        </Field>

        <div className="grid gap-3 sm:grid-cols-2">
          <Field
            label="最初のパス"
            htmlFor="new-route-path"
            error={touched ? pathError : ''}
            hint="あとからパスを足して、別のワークロードへ届けられます。"
          >
            <input
              id="new-route-path"
              value={path}
              onChange={(event) => setPath(event.target.value)}
              spellCheck={false}
              autoComplete="off"
              placeholder="/"
              aria-invalid={Boolean(touched && pathError) || undefined}
              className={cn(inputClass, 'font-mono text-[12.5px]', touched && pathError && 'border-danger focus:border-danger')}
            />
          </Field>

          <div>
            <label htmlFor="new-route-target" className="mb-1.5 block text-[12.5px] font-medium text-foreground">
              届け先のワークロード
            </label>
            {targets.length === 0 ? (
              <p
                role="alert"
                className="rounded-xl border border-warning/30 bg-warning-soft/70 px-3 py-2.5 text-[12.5px] leading-relaxed text-foreground"
              >
                届け先にできるワークロードがありません。HTTP のポートを持つワークロードが要ります。UDP や TCP だけのワークロードには届けられません。
              </p>
            ) : (
              <>
                <Select id="new-route-target" value={target} onChange={(event) => setTarget(event.target.value)} invalid={Boolean(touched && targetError)}>
                  {targets.map((item) => (
                    <option key={item.value} value={item.value}>
                      {item.label}
                    </option>
                  ))}
                </Select>
                {touched && targetError && <FieldError>{targetError}</FieldError>}
              </>
            )}
          </div>
        </div>

        {nonTargets.length > 0 && (
          <p className="rounded-lg border border-line bg-inset px-3 py-2 text-[11.5px] leading-relaxed text-muted-foreground">
            UDP や TCP だけのワークロード（{nonTargets.map((workload) => workload.name).join('、')}）には届けられません。HTTP のポートを持つワークロードだけが届け先に選べます。
          </p>
        )}
      </form>
    </Dialog>
  )
}
