"use client"

// ジョブの画面(見本の job): ジョブの一覧と操作、実行の記録とログ

import { useSearchParams } from "next/navigation"
import { useState } from "react"
import useSWR from "swr"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { Chips, ErrorLine, Loading } from "@/components/ui"
import { useProjectId } from "@/lib/project"
import { ago, cpuOk, memOk } from "@/lib/format"
import { useApi } from "@/lib/hooks"
import { SizeBox } from "@/components/SizeBox"
import type { Volume } from "@/lib/types"
import type { SpecTemplate } from "@/features/specs/api"
import { jobErrorText, jobsApi, runActive, type JobDef, type JobInput, type JobRun, type RunState, type Weekday } from "./api"

const DAYS: { value: Weekday; label: string }[] = [
  { value: "mon", label: "月" },
  { value: "tue", label: "火" },
  { value: "wed", label: "水" },
  { value: "thu", label: "木" },
  { value: "fri", label: "金" },
  { value: "sat", label: "土" },
  { value: "sun", label: "日" },
]

/** 実行の状態を、画面に出す文と色にする */
export function runStateText(state: RunState): { text: string; className: string } {
  switch (state) {
    case "queued":
      return { text: "待っています", className: "" }
    case "starting":
      return { text: "起動しています", className: "" }
    case "running":
      return { text: "実行中", className: "" }
    case "succeeded":
      return { text: "✓ 成功しました", className: "st-running" }
    case "failed":
      return { text: "▲ 失敗しました", className: "st-degraded" }
    case "skipped":
      return { text: "飛ばしました", className: "" }
    default:
      return { text: "止めました", className: "" }
  }
}

/** 実行の結果の補足(理由と終了コード) */
function runDetail(run: { reason: string; exit_code: number | null }): string {
  const parts: string[] = []
  if (run.reason) parts.push(run.reason)
  if (run.exit_code !== null) parts.push("終了コード " + run.exit_code)
  return parts.join("・")
}

/** ジョブを作る、変える窓 */
function JobDialog({ projectId, specs, preset, initial, onSave, onClose }: { projectId: string; specs: SpecTemplate[]; preset?: string; initial: JobDef | null; onSave: (input: JobInput) => Promise<void>; onClose: () => void }) {
  const schedule = initial?.schedule
  const [name, setName] = useState(initial?.name ?? "")
  const [picked, setPicked] = useState(initial?.spec_id || preset || "")
  const specId = picked || (specs[0]?.id ?? "")
  const spec = specs.find((item) => item.id === specId)
  const [cpu, setCpu] = useState(String(initial?.cpu ?? 0.25))
  const [memory, setMemory] = useState(String(initial?.memory_mb ?? 256))
  const [chosen, setChosen] = useState<Record<string, string>>(initial?.volumes ?? {})
  const { data: volumes } = useApi<{ items: Volume[] }>("/projects/" + projectId + "/volumes")
  const shared = (volumes?.items ?? []).filter((volume) => volume.shared)
  const [command, setCommand] = useState(initial?.command ?? "")
  const [when, setWhen] = useState<"manual" | "once" | "repeat">(schedule ? (schedule.kind === "manual" ? "manual" : schedule.kind === "once" ? "once" : "repeat") : "manual")
  const [at, setAt] = useState(schedule?.kind === "once" && schedule.at ? schedule.at.slice(0, 16) : "")
  const [every, setEvery] = useState<"hourly" | "daily" | "weekly" | "cron">(schedule && (schedule.kind === "hourly" || schedule.kind === "daily" || schedule.kind === "weekly" || schedule.kind === "cron") ? schedule.kind : "daily")
  const [day, setDay] = useState<Weekday>(schedule?.weekday ?? "mon")
  const [time, setTime] = useState(schedule?.time ?? "07:00")
  const [minute, setMinute] = useState(schedule?.minute !== null && schedule?.minute !== undefined ? String(schedule.minute) : "0")
  const [cron, setCron] = useState(schedule?.cron ?? "")
  const [failure, setFailure] = useState("")
  const [busy, setBusy] = useState(false)
  const minuteBad = !/^[0-9]{1,2}$/.test(minute) || Number(minute) > 59
  const cronBad = !/^[0-9*,/-]+( [0-9*,/-]+){4}$/.test(cron.trim())
  const nameBad = !name.trim() || name.trim().length > 50
  const bad = nameBad || !specId || !cpuOk(cpu) || !memOk(memory) || !command.trim() || (when === "once" && !at) || (when === "repeat" && ((every === "hourly" && minuteBad) || (every === "cron" && cronBad)))
  const build = (): JobInput["schedule"] => {
    if (when === "manual") return { kind: "manual" }
    if (when === "once") return { kind: "once", at }
    if (every === "hourly") return { kind: "hourly", minute: Number(minute) }
    if (every === "daily") return { kind: "daily", time }
    if (every === "weekly") return { kind: "weekly", weekday: day, time }
    return { kind: "cron", cron: cron.trim() }
  }
  const title = initial ? "ジョブを変える" : "新しいジョブ"
  return (
    <Dialog label={title} onClose={onClose}>
      <h2>{title}</h2>
      <label>
        名前
        <input value={name} maxLength={50} onChange={(event) => setName(event.target.value)} placeholder="朝のまとめメール" />
      </label>
      <label>
        動かす spec
        <select value={specId} onChange={(event) => setPicked(event.target.value)}>
          {specs.map((item) => (
            <option key={item.id} value={item.id}>
              {item.name}
            </option>
          ))}
        </select>
      </label>
      {specs.length === 0 && <p className="sub">このプロジェクトには、まだ spec がありません。先に spec を作ってください。</p>}
      <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => { setCpu(nextCpu); setMemory(nextMemory) }} />
      {(spec?.data_paths ?? []).map((path) => (
        <label key={path}>
          {path + " に使う共有のボリューム(無ければ、つなぎません)"}
          <select value={chosen[path] ?? ""} onChange={(event) => setChosen({ ...chosen, [path]: event.target.value })}>
            <option value="">つなぎません</option>
            {shared.map((volume) => (
              <option key={volume.id} value={volume.name}>
                {volume.name}
              </option>
            ))}
          </select>
        </label>
      ))}
      <label>
        実行するコマンド
        <input className="mono" value={command} onChange={(event) => setCommand(event.target.value)} placeholder="python send_digest.py" />
      </label>
      <p className="sub">
        選んだ spec の中身と環境変数で起動して動かします。空白で区切って書きます(シェルは通らないので、「&&」や「|」は使えません)。
      </p>
      <div>
        <div className="lbl">いつ動かしますか?</div>
        <Chips
          value={when}
          onPick={setWhen}
          options={[
            { value: "manual", label: "押したとき" },
            { value: "once", label: "決めた日時に 1 回" },
            { value: "repeat", label: "決まった時間にくり返す" },
          ]}
        />
      </div>
      {when === "once" && (
        <label>
          日時(日本時間)
          <input type="datetime-local" value={at} onChange={(event) => setAt(event.target.value)} style={{ maxWidth: 260 }} />
        </label>
      )}
      {when === "repeat" && (
        <>
          <div>
            <div className="lbl">くり返し</div>
            <Chips
              value={every}
              onPick={setEvery}
              options={[
                { value: "hourly", label: "1 時間ごと" },
                { value: "daily", label: "毎日" },
                { value: "weekly", label: "毎週" },
                { value: "cron", label: "自分で書く(cron)" },
              ]}
            />
          </div>
          {every === "weekly" && (
            <div>
              <div className="lbl">曜日</div>
              <Chips value={day} onPick={setDay} options={DAYS} />
            </div>
          )}
          {(every === "daily" || every === "weekly") && (
            <label>
              時刻(日本時間)
              <input type="time" value={time} onChange={(event) => setTime(event.target.value)} style={{ maxWidth: 160 }} />
            </label>
          )}
          {every === "hourly" && (
            <>
              <label>
                毎時 何分
                <input className="short" inputMode="numeric" value={minute} onChange={(event) => setMinute(event.target.value)} />
              </label>
              {minuteBad && <ErrorLine>0 〜 59 の数字で入れてください。</ErrorLine>}
            </>
          )}
          {every === "cron" && (
            <>
              <label>
                cron の書き方
                <input className="mono" value={cron} onChange={(event) => setCron(event.target.value)} placeholder="*/5 * * * *" />
              </label>
              <p className="sub">分、時、日、月、曜日の順に、空白で区切ります。間隔は 5 分以上にしてください。</p>
              {cron && cronBad && <ErrorLine>5 つに区切って入れてください。</ErrorLine>}
            </>
          )}
          <p className="sub">前の回がまだ動いていたら、その回は飛ばします。</p>
        </>
      )}
      {failure && <ErrorLine>{failure}</ErrorLine>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          やめる
        </button>
        <button
          className="btn primary"
          disabled={bad || busy}
          onClick={async () => {
            setBusy(true)
            try {
              await onSave({ name: name.trim(), spec_id: specId, command: command.trim(), cpu: Number(cpu), memory_mb: Number(memory), volumes: chosen, schedule: build() })
              onClose()
            } catch (caught) {
              setFailure(jobErrorText(caught))
              setBusy(false)
            }
          }}
        >
          {initial ? "保存する" : "作る"}
        </button>
      </div>
    </Dialog>
  )
}

/** 実行のログを読む窓(動いている間は読み直す) */
function LogsDialog({ projectId, run, onClose }: { projectId: string; run: JobRun; onClose: () => void }) {
  const { data, error } = useSWR(["job-logs", run.id], () => jobsApi.logs(projectId, run.job_id, run.id), { refreshInterval: runActive(run.state) ? 2000 : 0 })
  return (
    <Dialog label={run.job_name + " のログ"} onClose={onClose}>
      <h2>{run.job_name + " のログ"}</h2>
      <p className="sub">{runStateText(run.state).text + (runDetail(run) ? "・" + runDetail(run) : "")}</p>
      {!data && !error && <Loading />}
      {error && <ErrorLine>{jobErrorText(error)}</ErrorLine>}
      {data && data.items.length === 0 && <p className="sub">{runActive(run.state) ? "まだ出力がありません。" : "出力はありませんでした。"}</p>}
      {data && data.items.length > 0 && (
        <pre className="logbox" aria-label="ログ" style={{ maxHeight: 360, overflow: "auto", whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
          {data.items.map((line) => (line.stream === "stderr" ? "[エラー出力] " : "") + line.message).join("\n")}
        </pre>
      )}
      {data?.truncated && <p className="sub">長いので、最後の部分だけを出しています。</p>}
      <div className="actions" style={{ justifyContent: "flex-end" }}>
        <button className="btn" onClick={onClose}>
          閉じる
        </button>
      </div>
    </Dialog>
  )
}

/** ジョブの画面 */
export function JobList() {
  const projectId = useProjectId()
  const dialogs = useDialogs()
  const { data: specs } = useApi<{ items: SpecTemplate[] }>("/projects/" + projectId + "/specs")
  // spec の画面の「ジョブにする」から来たときは、その spec を選んだ状態で窓を開く。
  const preset = useSearchParams().get("spec") ?? ""
  const { data: defs, error: defsError, mutate: reloadDefs } = useSWR(["jobs", projectId], () => jobsApi.list(projectId), { refreshInterval: 4000 })
  const { data: runs, mutate: reloadRuns } = useSWR(["job-runs", projectId], () => jobsApi.runs(projectId), { refreshInterval: 3000 })
  const [editing, setEditing] = useState<JobDef | "new" | null>(preset ? "new" : null)
  const [reading, setReading] = useState<JobRun | null>(null)
  const reload = () => Promise.all([reloadDefs(), reloadRuns()])
  const attempt = async (title: string, work: () => Promise<unknown>) => {
    try {
      await work()
      await reload()
    } catch (caught) {
      await dialogs.alert(title, jobErrorText(caught))
      await reload()
    }
  }
  return (
    <>
      <div className="titlerow">
        <h1>ジョブ</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" onClick={() => setEditing("new")}>
          ＋ ジョブを作る
        </button>
      </div>
      <div>
        <Terms items={[{ term: "job" }]} />
        <p className="sub">spec を、押したときや決まった時間に 1 回動かして、終わったら止めます。専有のボリュームは、ジョブにはつなげません(共有のボリュームはつなげます)。</p>
      </div>
      {defsError && <ErrorLine>{jobErrorText(defsError)}</ErrorLine>}
      {editing && specs && (
        <JobDialog
          projectId={projectId}
          specs={specs.items}
          preset={preset}
          initial={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
          onSave={async (input) => {
            if (editing === "new") await jobsApi.create(projectId, input)
            else await jobsApi.replace(projectId, editing.id, input)
            await reload()
          }}
        />
      )}
      {reading && <LogsDialog projectId={projectId} run={reading} onClose={() => setReading(null)} />}
      {defs && defs.length === 0 && (
        <section className="card pad">
          <p className="sub">ジョブはまだありません。</p>
        </section>
      )}
      {(defs ?? []).map((job) => {
        const last = job.last_run
        const lastState = last ? runStateText(last.state) : null
        return (
          <section className="card" key={job.id}>
            <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
              <h2 style={{ flex: "1 1 200px" }}>{job.name}</h2>
              <span className="pill">{job.schedule.kind === "manual" ? "手で動かす" : job.enabled ? "予定どおり動きます" : "休み中"}</span>
            </div>
            <div className="cardbody">
              <dl className="addr" style={{ margin: "-16px -16px 0" }}>
                <div>
                  <dt>いつ</dt>
                  <dd>{job.schedule.text}</dd>
                </div>
                {job.enabled && job.next_run_at && (
                  <div>
                    <dt>次の回</dt>
                    <dd>{new Date(job.next_run_at).toLocaleString("ja-JP")}</dd>
                  </div>
                )}
                <div>
                  <dt>spec</dt>
                  <dd>{(job.spec_exists ? job.spec_name : job.spec_name + "(もうありません)") + "・" + job.cpu + " コア・" + job.memory_mb + " MB"}</dd>
                </div>
                <div>
                  <dt>コマンド</dt>
                  <dd>
                    <code>{job.command}</code>
                  </dd>
                </div>
                {last && lastState && (
                  <div>
                    <dt>前の回</dt>
                    <dd className={lastState.className}>{lastState.text + (runDetail(last) ? "・" + runDetail(last) : "") + "(" + ago(last.created_at) + ")"}</dd>
                  </div>
                )}
              </dl>
              {!job.spec_exists && <ErrorLine>spec が無いので、動かせません。「変える」から、別の spec を選んでください。</ErrorLine>}
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
                <button
                  className="btn"
                  aria-label={job.name + " を今すぐ動かす"}
                  disabled={!job.spec_exists}
                  onClick={async () => {
                    const ok = await dialogs.confirm({ title: job.name + " を今すぐ動かしますか?", body: job.spec_name + " の中身で 1 回動かします。予定はそのままです。", label: "動かす" })
                    if (ok) await attempt("動かせませんでした", () => jobsApi.run(projectId, job.id))
                  }}
                >
                  今すぐ動かす
                </button>
                {job.schedule.kind !== "manual" && (
                  <button
                    className="btn"
                    aria-label={job.name + " の予定を" + (job.enabled ? "休む" : "再開する")}
                    onClick={() => attempt("変えられませんでした", () => (job.enabled ? jobsApi.pause(projectId, job.id) : jobsApi.resume(projectId, job.id)))}
                  >
                    {job.enabled ? "予定を休む" : "予定を再開する"}
                  </button>
                )}
                <button className="btn" aria-label={job.name + " を変える"} onClick={() => setEditing(job)}>
                  変える
                </button>
                <button
                  className="btn danger"
                  aria-label={job.name + " を削除"}
                  onClick={async () => {
                    const ok = await dialogs.confirm({ title: job.name + " を削除しますか?", body: "これからは動かなくなります。実行の記録は残ります。動いている回があるときは、止めてから削除してください。", label: "削除する" })
                    if (ok) await attempt("削除できませんでした", () => jobsApi.remove(projectId, job.id))
                  }}
                >
                  削除
                </button>
              </div>
            </div>
          </section>
        )
      })}
      <section className="card">
        <div className="cardhead">
          <h2>実行の記録</h2>
        </div>
        <div className="cardbody">
          {(!runs || runs.length === 0) && <p className="sub">{runs ? "まだありません。" : "読み込んでいます..."}</p>}
          {runs && runs.length > 0 && (
            <div style={{ overflowX: "auto" }}>
              <table className="wide">
                <thead>
                  <tr>
                    <th scope="col">いつ</th>
                    <th scope="col">ジョブ</th>
                    <th scope="col">spec</th>
                    <th scope="col">きっかけ</th>
                    <th scope="col">結果</th>
                    <th scope="col">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {runs.map((run) => {
                    const state = runStateText(run.state)
                    return (
                      <tr key={run.id}>
                        <td>{new Date(run.created_at).toLocaleString("ja-JP")}</td>
                        <td>{run.job_name}</td>
                        <td>{run.spec_name}</td>
                        <td>{run.trigger === "manual" ? "手で" : "予定"}</td>
                        <td className={state.className} style={{ overflowWrap: "anywhere" }}>
                          {state.text}
                          {runDetail(run) && <span className="sub">{"(" + runDetail(run) + ")"}</span>}
                        </td>
                        <td>
                          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                            <button className="btn" aria-label={run.job_name + " のログを見る"} onClick={() => setReading(run)}>
                              ログ
                            </button>
                            {runActive(run.state) && (
                              <button className="btn danger" aria-label={run.job_name + " の実行を止める"} onClick={() => attempt("止められませんでした", () => jobsApi.cancel(projectId, run.job_id, run.id))}>
                                止める
                              </button>
                            )}
                          </div>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </section>
    </>
  )
}
