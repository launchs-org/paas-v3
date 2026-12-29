import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react'
import { useState } from 'react'
import type { Pipeline, PipelineInput } from '@/api/pipelines'
import type { SpecTemplate } from '@/api/specs'
import type { Volume } from '@/api/types'
import { Field, Select, SizePicker, Toggle } from '@/components/launchs/controls'
import { Dialog } from '@/components/launchs/dialog'
import { Callout, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** 画面で編集中の step。key は、並べ替えても入力欄がついてくるための番号 */
interface StepDraft {
  key: number
  name: string
  spec_id: string
  command: string
  cpu: number
  memory_mb: number
  retries: string
  minutes: string
  /** 保存してある制限時間(秒)。新しい step には無い */
  timeout_seconds?: number
  volumes: Record<string, string>
}

const NAME_PATTERN = /^[a-z]([-a-z0-9]*[a-z0-9])?$/
// パイプラインの名前と step の名前を合わせた長さの上限(backend と同じ)
const MAX_NAME_AND_STEP = 55
const MAX_STEPS = 20

function newStep(key: number): StepDraft {
  return { key, name: 'step-' + key, spec_id: '', command: '', cpu: 0.25, memory_mb: 256, retries: '0', minutes: '60', volumes: {} }
}

/** 保存してある秒数を、入力欄の分にする */
function toMinutes(timeout: number): string {
  return String(Math.round(timeout / 60))
}

/** 分の入力を秒にする。1〜1440 の整数でなければ null。
 * 秒単位で保存してある値は入力欄では分に丸まるので、入力を変えていなければ元の秒数のまま返す */
function seconds(minutes: string, original?: number): number | null {
  if (original !== undefined && minutes === toMinutes(original)) return original
  const value = Number(minutes)
  return Number.isInteger(value) && value >= 1 && value <= 1440 ? value * 60 : null
}

export function PipelineDialog({
  pipeline,
  specs,
  volumes,
  onClose,
  onSave,
}: {
  pipeline: Pipeline | null
  specs: SpecTemplate[]
  volumes: Volume[]
  onClose: () => void
  onSave: (input: PipelineInput) => void
}) {
  const [name, setName] = useState(pipeline?.name ?? '')
  const [minutes, setMinutes] = useState(toMinutes(pipeline?.timeout_seconds ?? 3600))
  const [useWorkspace, setUseWorkspace] = useState(Boolean(pipeline?.workspace))
  const [sizeMb, setSizeMb] = useState(pipeline?.workspace?.size_mb ?? 1024)
  const [path, setPath] = useState(pipeline?.workspace?.path ?? '/workspace')
  const [steps, setSteps] = useState<StepDraft[]>(() =>
    pipeline
      ? pipeline.steps.map((step, index) => ({ ...step, key: index + 1, retries: String(step.retries), minutes: toMinutes(step.timeout_seconds) }))
      : [newStep(1)],
  )
  const [nextKey, setNextKey] = useState((pipeline?.steps.length ?? 1) + 1)
  const [touched, setTouched] = useState(false)
  const shared = volumes.filter((volume) => volume.shared)
  const specOf = (step: StepDraft) => specs.find((spec) => spec.id === step.spec_id) ?? specs[0]

  const nameError = !NAME_PATTERN.test(name) ? '英小文字で始め、英小文字・数字・ハイフンで入れてください(末尾にハイフンは使えません)。' : ''
  const timeoutError = seconds(minutes, pipeline?.timeout_seconds) === null ? '1〜1440 分で入れてください。' : ''
  const pathError = useWorkspace && !/^\/[^/]+(\/[^/]+)*$/.test(path) ? '/workspace のような絶対パスを入れてください。' : ''

  function stepError(step: StepDraft, index: number): string {
    if (!NAME_PATTERN.test(step.name)) return 'step の名前は、英小文字で始め、英小文字・数字・ハイフンにしてください。'
    if (steps.findIndex((other) => other.name === step.name) !== index) return 'step の名前が重なっています。'
    if (name.length + step.name.length > MAX_NAME_AND_STEP) return `パイプラインの名前と合わせて ${MAX_NAME_AND_STEP} 文字までにしてください。`
    if (!specOf(step)) return 'spec を選んでください。'
    if (step.command.trim() === '') return 'コマンドを入れてください。'
    const retries = Number(step.retries)
    if (!Number.isInteger(retries) || retries < 0 || retries > 10) return 'やり直しは 0〜10 回にしてください。'
    if (seconds(step.minutes, step.timeout_seconds) === null) return '制限時間は 1〜1440 分で入れてください。'
    return ''
  }

  const change = (key: number, patch: Partial<StepDraft>) => setSteps((list) => list.map((step) => (step.key === key ? { ...step, ...patch } : step)))

  function move(index: number, offset: number) {
    setSteps((list) => {
      const next = [...list]
      const [moved] = next.splice(index, 1)
      next.splice(index + offset, 0, moved)
      return next
    })
  }

  function submit() {
    setTouched(true)
    if (nameError || timeoutError || pathError || steps.some((step, index) => stepError(step, index))) return
    onSave({
      name,
      timeout_seconds: seconds(minutes, pipeline?.timeout_seconds) as number,
      workspace: useWorkspace ? { size_mb: sizeMb, path } : null,
      steps: steps.map((step) => ({
        name: step.name,
        spec_id: specOf(step).id,
        command: step.command.trim(),
        cpu: step.cpu,
        memory_mb: step.memory_mb,
        retries: Number(step.retries),
        timeout_seconds: seconds(step.minutes, step.timeout_seconds) as number,
        volumes: step.volumes,
      })),
    })
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => !open && onClose()}
      title={pipeline ? 'パイプラインを変更' : '新しいパイプライン'}
      description="step を上から順に 1 つずつ実行します。前の step が失敗すると、後ろは実行しません。"
      width="lg"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={onClose}>
            キャンセル
          </Button>
          <Button variant="primary" size="md" onClick={submit}>
            {pipeline ? '保存する' : '作る'}
          </Button>
        </>
      }
    >
      <div className="space-y-7">
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="名前" htmlFor="pipeline-name" error={touched ? nameError : ''}>
            <input
              id="pipeline-name"
              value={name}
              data-autofocus
              spellCheck={false}
              placeholder="例: report"
              onChange={(event) => setName(event.target.value)}
              className={cn(inputClass, 'font-mono text-[0.84375rem]')}
            />
          </Field>
          <Field label="全体の制限時間(分)" htmlFor="pipeline-timeout" error={touched ? timeoutError : ''}>
            <input id="pipeline-timeout" type="number" min={1} max={1440} value={minutes} onChange={(event) => setMinutes(event.target.value)} className={cn(inputClass, 'tnum')} />
          </Field>
        </div>

        <div className="rounded-xl border border-line bg-inset p-3">
          <div className="flex items-center gap-2">
            <Toggle checked={useWorkspace} onChange={setUseWorkspace} label="作業用の領域を使う" />
            <span className="text-[0.84375rem] font-medium">作業用の領域を使う</span>
          </div>
          <p className="mt-1.5 text-[0.78125rem] text-muted-foreground">step の間でファイルを渡せます。実行のたびに作り、終わると消えます。</p>
          {useWorkspace && (
            <div className="mt-3 grid gap-3 sm:grid-cols-2">
              <Field label="大きさ" htmlFor="pipeline-workspace-size">
                <Select id="pipeline-workspace-size" value={String(sizeMb)} onChange={(event) => setSizeMb(Number(event.target.value))}>
                  {Array.from(new Set([1024, 2048, 4096, sizeMb]))
                    .sort((first, second) => first - second)
                    .map((size) => (
                      <option key={size} value={size}>
                        {size.toLocaleString('ja-JP')} MB
                      </option>
                    ))}
                </Select>
              </Field>
              <Field label="置くパス" htmlFor="pipeline-workspace-path" error={touched ? pathError : ''}>
                <input id="pipeline-workspace-path" value={path} spellCheck={false} onChange={(event) => setPath(event.target.value)} className={cn(inputClass, 'font-mono text-[0.84375rem]')} />
              </Field>
            </div>
          )}
        </div>

        <ol className="space-y-3">
          {steps.map((step, index) => {
            const spec = specOf(step)
            const id = 'step-' + step.key
            return (
              <li key={step.key} className="rounded-xl border border-line bg-surface p-3">
                <div className="mb-2 flex items-center gap-1">
                  <span className="mr-auto text-[0.84375rem] font-semibold tnum">step {index + 1}</span>
                  <Button variant="ghost" size="icon-xs" aria-label={`step ${index + 1} を上へ`} disabled={index === 0} onClick={() => move(index, -1)}>
                    <ArrowUp className="size-3.5" aria-hidden />
                  </Button>
                  <Button variant="ghost" size="icon-xs" aria-label={`step ${index + 1} を下へ`} disabled={index === steps.length - 1} onClick={() => move(index, 1)}>
                    <ArrowDown className="size-3.5" aria-hidden />
                  </Button>
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    aria-label={`step ${index + 1} を削除`}
                    disabled={steps.length === 1}
                    onClick={() => setSteps((list) => list.filter((other) => other.key !== step.key))}
                  >
                    <Trash2 className="size-3.5" aria-hidden />
                  </Button>
                </div>
                <div className="grid gap-3 sm:grid-cols-2">
                  <Field label="名前" htmlFor={id + '-name'}>
                    <input id={id + '-name'} value={step.name} spellCheck={false} onChange={(event) => change(step.key, { name: event.target.value })} className={cn(inputClass, 'font-mono text-[0.84375rem]')} />
                  </Field>
                  <Field label="動かす spec" htmlFor={id + '-spec'}>
                    <Select id={id + '-spec'} value={spec?.id ?? ''} onChange={(event) => change(step.key, { spec_id: event.target.value, volumes: {} })}>
                      {specs.map((item) => (
                        <option key={item.id} value={item.id}>
                          {item.name}
                        </option>
                      ))}
                    </Select>
                  </Field>
                </div>
                <Field label="コマンド" htmlFor={id + '-command'} className="mt-3" hint="/dev/termination-log に書いた内容(4 KiB まで)は、実行の画面に「出力」として出ます。">
                  <input
                    id={id + '-command'}
                    value={step.command}
                    spellCheck={false}
                    placeholder="例: sh -c 'date > /workspace/date.txt'"
                    onChange={(event) => change(step.key, { command: event.target.value })}
                    className={cn(inputClass, 'font-mono text-[0.84375rem]')}
                  />
                </Field>
                <div className="mt-3">
                  <p className="mb-1.5 text-[0.84375rem] font-medium">大きさ</p>
                  <SizePicker value={{ cpu: step.cpu, memory_mb: step.memory_mb }} onChange={(size) => change(step.key, size)} ariaLabel={`step ${index + 1} の大きさ`} />
                </div>
                <div className="mt-3 grid gap-3 sm:grid-cols-2">
                  <Field label="失敗したときのやり直し(回)" htmlFor={id + '-retries'}>
                    <input id={id + '-retries'} type="number" min={0} max={10} value={step.retries} onChange={(event) => change(step.key, { retries: event.target.value })} className={cn(inputClass, 'tnum')} />
                  </Field>
                  <Field label="step の制限時間(分)" htmlFor={id + '-timeout'}>
                    <input id={id + '-timeout'} type="number" min={1} max={1440} value={step.minutes} onChange={(event) => change(step.key, { minutes: event.target.value })} className={cn(inputClass, 'tnum')} />
                  </Field>
                </div>
                {spec && spec.data_paths.length > 0 && (
                  <div className="mt-3 grid gap-3 sm:grid-cols-2">
                    {spec.data_paths.map((dataPath) => (
                      <Field key={dataPath} label={`${dataPath} のボリューム`} htmlFor={id + dataPath} hint="共有のボリュームだけ選べます。">
                        <Select id={id + dataPath} value={step.volumes[dataPath] ?? ''} onChange={(event) => change(step.key, { volumes: { ...step.volumes, [dataPath]: event.target.value } })}>
                          <option value="">つながない</option>
                          {shared.map((volume) => (
                            <option key={volume.id} value={volume.name}>
                              {volume.name}
                            </option>
                          ))}
                        </Select>
                      </Field>
                    ))}
                  </div>
                )}
                {touched && stepError(step, index) && (
                  <p role="alert" className="mt-2 text-[0.8125rem] text-danger">
                    {stepError(step, index)}
                  </p>
                )}
              </li>
            )
          })}
        </ol>

        <Button
          variant="outline"
          size="sm"
          disabled={steps.length >= MAX_STEPS}
          onClick={() => {
            setSteps((list) => [...list, newStep(nextKey)])
            setNextKey((key) => key + 1)
          }}
        >
          <Plus className="size-3.5" aria-hidden />
          step を足す
        </Button>

        {specs.length === 0 && <Callout tone="warn">先に spec を作ってください。step は spec から動かします。</Callout>}
      </div>
    </Dialog>
  )
}
