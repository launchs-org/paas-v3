"use client"

// 起動設定と設定ファイルのタブ(v2 と同じ): 表で直して、差分を確かめてから反映する

import { useState } from "react"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine, Loading } from "@/components/ui"
import { cpuOk, memOk, sizeText } from "@/lib/format"
import { useApi } from "@/lib/hooks"
import type { WorkloadValues } from "@/lib/types"
import { FileEditor, filesBad, type FileDraft } from "@/features/workloads/SpecFields"
import type { TabProps } from "@/features/workloads/tabs"
import { useApply } from "./apply"
import { ApplyBar, diffByKey, RemoveButton } from "./parts"

/** 環境変数の 1 行 */
type Row = [name: string, value: string]

const ENV_NAME = /^[A-Za-z_][A-Za-z0-9_]*$/

/** 秘密の値を含む、今の設定を読む */
function useValues(projectId: string, workloadId: string) {
  return useApi<WorkloadValues>("/projects/" + projectId + "/workloads/" + workloadId + "/values", { refreshInterval: 0, revalidateOnFocus: false })
}

/** 環境変数の表 */
function EnvTable({ rows, onChange }: { rows: Row[]; onChange: (rows: Row[]) => void }) {
  const put = (index: number, row: Row) => onChange(rows.map((item, at) => (at === index ? row : item)))
  return (
    <section className="card pad">
      <div className="cardrow">
        <h2 className="grow">環境変数</h2>
        <button className="btn" onClick={() => onChange([...rows, ["", ""]])}>
          ＋ 追加
        </button>
      </div>
      {rows.length === 0 && <p className="sub">環境変数はありません。</p>}
      {rows.map(([name, value], index) => (
        <div className="kvrow" key={index}>
          <input className="mono" aria-label="環境変数の名前" placeholder="NAME" value={name} onChange={(event) => put(index, [event.target.value.trim(), value])} />
          <input className="mono" aria-label={(name || "新しい環境変数") + " の値"} placeholder="値" value={value} onChange={(event) => put(index, [name, event.target.value])} />
          <RemoveButton label={(name || "この行") + " を外す"} onClick={() => onChange(rows.filter((_, at) => at !== index))} />
        </div>
      ))}
    </section>
  )
}

/** 起動設定のタブ: 環境変数、コマンド、引数、大きさ */
export function ConfigTab({ projectId, workload }: TabProps) {
  const apply = useApply(projectId, workload)
  const { data: values, mutate } = useValues(projectId, workload.id)
  const [rows, setRows] = useState<Row[] | null>(null)
  const [command, setCommand] = useState<string | null>(null)
  const [args, setArgs] = useState<string | null>(null)
  const [size, setSize] = useState<{ cpu: string; memory: string } | null>(null)
  if (!values) return <Loading />

  const current: Row[] = values.env.map((item) => [item.name, item.value ?? ""])
  const env = rows ?? current
  const names = env.map(([name]) => name)
  const envBad = env.some(([name]) => !ENV_NAME.test(name)) || new Set(names).size !== names.length
  const words = (text: string) => text.split(/\s+/).filter(Boolean)
  const nowCommand = workload.command.join(" ")
  const nowArgs = workload.args.join(" ")
  const cpu = size?.cpu ?? String(workload.cpu)
  const memory = size?.memory ?? String(workload.memory_mb)
  const sizeChanged = Number(cpu) !== workload.cpu || Number(memory) !== workload.memory_mb
  const diff = [
    ...diffByKey(new Map(current), new Map(env), "環境変数"),
    ...(command !== null && command.trim() !== nowCommand ? ["~ コマンド"] : []),
    ...(args !== null && args.trim() !== nowArgs ? ["~ 引数"] : []),
    ...(sizeChanged ? ["~ 大きさ " + sizeText(workload.cpu, workload.memory_mb) + " → " + sizeText(Number(cpu), Number(memory))] : []),
  ]
  const discard = () => {
    setRows(null)
    setCommand(null)
    setArgs(null)
    setSize(null)
  }
  const send = async () => {
    const change = {
      ...(rows === null ? {} : { env: env.map(([name, value]) => ({ name, value })) }),
      ...(command === null ? {} : { command: words(command) }),
      ...(args === null ? {} : { args: words(args) }),
      ...(sizeChanged ? { cpu: Number(cpu), memory_mb: Number(memory) } : {}),
    }
    if (await apply(change, diff)) {
      discard()
      await mutate()
    }
  }
  return (
    <>
      <ApplyBar diff={diff} disabled={envBad || !cpuOk(cpu) || !memOk(memory)} onDiscard={discard} onApply={send} />
      <EnvTable rows={env} onChange={setRows} />
      {envBad && <ErrorLine>環境変数の名前は英数字と _ で、重ならないように入れてください。</ErrorLine>}
      <section className="card pad">
        <label>
          Command
          <input className="mono" value={command ?? nowCommand} placeholder="イメージのデフォルト" onChange={(event) => setCommand(event.target.value)} />
        </label>
        <label>
          Args
          <input className="mono" value={args ?? nowArgs} placeholder="スペース区切り" onChange={(event) => setArgs(event.target.value)} />
        </label>
      </section>
      <section className="card pad">
        <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => setSize({ cpu: nextCpu, memory: nextMemory })} />
      </section>
    </>
  )
}

/** 設定ファイルのタブ */
export function FilesTab({ projectId, workload }: TabProps) {
  const apply = useApply(projectId, workload)
  const { data: values, mutate } = useValues(projectId, workload.id)
  const [draft, setDraft] = useState<FileDraft[] | null>(null)
  if (!values) return <Loading />

  const current = values.files.map((file) => ({ path: file.path, content: file.content ?? "" }))
  const files = draft ?? current
  const diff = diffByKey(new Map(current.map((file) => [file.path, file.content])), new Map(files.map((file) => [file.path, file.content])), "ファイル")
  const send = async () => {
    if (await apply({ files }, diff)) {
      setDraft(null)
      await mutate()
    }
  }
  return (
    <>
      <ApplyBar diff={diff} disabled={filesBad(files)} onDiscard={() => setDraft(null)} onApply={send} />
      <section className="card pad">
        <FileEditor files={files} onChange={setDraft} />
      </section>
    </>
  )
}
