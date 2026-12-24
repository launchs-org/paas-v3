"use client"

// ジョブの画面(見本の job)。API ができるまでは「準備中」と書いて、押せなくする

import { useState } from "react"
import useSWR from "swr"
import { Dialog, Terms, useDialogs } from "@/components/Dialog"
import { Chips, ComingSoon, ErrorLine } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useProjectId, useWorkloads } from "@/lib/project"
import { jobsApi, type JobDef, type JobInput, type JobTrigger } from "./api"

const DAYS = ["月", "火", "水", "木", "金", "土", "日"]

/** きっかけを、画面に出す文にする */
export function triggerText(trigger: JobTrigger): string {
  if (trigger.kind === "manual") return "「今すぐ動かす」を押したとき"
  if (trigger.kind === "once") return trigger.at.replace("T", " ") + " に 1 回"
  if (trigger.every === "hour") return "毎時 " + trigger.minute + " 分"
  if (trigger.every === "day") return "毎日 " + trigger.time
  if (trigger.every === "week") return "毎週" + trigger.day + "曜 " + trigger.time
  return "cron " + trigger.cron
}

/** ジョブを作る、変える窓 */
function JobDialog({ workloads, initial, onSave, onClose }: { workloads: { id: string; name: string }[]; initial: JobDef | null; onSave: (input: JobInput) => Promise<void>; onClose: () => void }) {
  const first = initial?.trigger
  const [name, setName] = useState(initial?.name ?? "")
  const [workloadId, setWorkloadId] = useState(initial?.workloadId ?? workloads[0]?.id ?? "")
  const [command, setCommand] = useState(initial?.command ?? "")
  const [when, setWhen] = useState<"manual" | "once" | "repeat">(first?.kind ?? "manual")
  const [at, setAt] = useState(first?.kind === "once" ? first.at : "")
  const [every, setEvery] = useState<"hour" | "day" | "week" | "cron">(first?.kind === "repeat" ? first.every : "day")
  const [day, setDay] = useState(first?.kind === "repeat" && first.every === "week" ? first.day : "月")
  const [time, setTime] = useState(first?.kind === "repeat" && (first.every === "day" || first.every === "week") ? first.time : "07:00")
  const [minute, setMinute] = useState(first?.kind === "repeat" && first.every === "hour" ? String(first.minute) : "0")
  const [cron, setCron] = useState(first?.kind === "repeat" && first.every === "cron" ? first.cron : "")
  const [failure, setFailure] = useState("")
  const minuteBad = !/^[0-9]{1,2}$/.test(minute) || Number(minute) > 59
  const cronBad = !/^[0-9*,/-]+( [0-9*,/-]+){4}$/.test(cron.trim())
  const bad = !name.trim() || !workloadId || (when === "once" && !at) || (when === "repeat" && ((every === "hour" && minuteBad) || (every === "cron" && cronBad)))
  const build = (): JobTrigger => {
    if (when === "manual") return { kind: "manual" }
    if (when === "once") return { kind: "once", at }
    if (every === "hour") return { kind: "repeat", every, minute: Number(minute) }
    if (every === "day") return { kind: "repeat", every, time }
    if (every === "week") return { kind: "repeat", every, day, time }
    return { kind: "repeat", every, cron: cron.trim() }
  }
  const title = initial ? "ジョブを変える" : "新しいジョブ"
  return (
    <Dialog label={title} onClose={onClose}>
      <h2>{title}</h2>
      <label>
        名前
        <input value={name} onChange={(event) => setName(event.target.value)} placeholder="朝のまとめメール" />
      </label>
      <div>
        <div className="lbl">動かすワークロード</div>
        <Chips value={workloadId} onPick={setWorkloadId} options={workloads.map((item) => ({ value: item.id, label: item.name }))} />
      </div>
      <label>
        実行するコマンド
        <input className="mono" value={command} onChange={(event) => setCommand(event.target.value)} placeholder="python send_digest.py" />
      </label>
      <p className="sub">選んだワークロードと同じ中身と環境変数で、別に 1 つ起動して動かします。空のままなら、いつもの起動のコマンドを使います。</p>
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
          日時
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
                { value: "hour", label: "1 時間ごと" },
                { value: "day", label: "毎日" },
                { value: "week", label: "毎週" },
                { value: "cron", label: "自分で書く(cron)" },
              ]}
            />
          </div>
          {every === "week" && (
            <div>
              <div className="lbl">曜日</div>
              <Chips value={day} onPick={setDay} options={DAYS.map((item) => ({ value: item, label: item }))} />
            </div>
          )}
          {(every === "day" || every === "week") && (
            <label>
              時刻(日本時間)
              <input type="time" value={time} onChange={(event) => setTime(event.target.value)} style={{ maxWidth: 160 }} />
            </label>
          )}
          {every === "hour" && (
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
                <input className="mono" value={cron} onChange={(event) => setCron(event.target.value)} placeholder="0 7 * * 1-5" />
              </label>
              <p className="sub">分、時、日、月、曜日の順に、空白で区切ります。</p>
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
          disabled={bad}
          onClick={async () => {
            try {
              await onSave({ id: initial?.id, name: name.trim(), workloadId, command: command.trim(), trigger: build(), enabled: initial?.enabled })
              onClose()
            } catch (caught) {
              setFailure(errorText(caught))
            }
          }}
        >
          {initial ? "保存する" : "作る"}
        </button>
      </div>
    </Dialog>
  )
}

/** ジョブの画面 */
export function JobList() {
  const projectId = useProjectId()
  const dialogs = useDialogs()
  const { data: workloads } = useWorkloads()
  const ready = jobsApi.available
  const { data: defs, mutate: reloadDefs } = useSWR(ready ? ["jobs", projectId] : null, () => jobsApi.list(projectId), { refreshInterval: 4000 })
  const { data: runs, mutate: reloadRuns } = useSWR(ready ? ["job-runs", projectId] : null, () => jobsApi.runs(projectId), { refreshInterval: 4000 })
  const [editing, setEditing] = useState<JobDef | "new" | null>(null)
  const reload = () => Promise.all([reloadDefs(), reloadRuns()])
  const attempt = async (title: string, work: () => Promise<void>) => {
    try {
      await work()
      await reload()
    } catch (caught) {
      await dialogs.alert(title, errorText(caught))
    }
  }
  return (
    <>
      <div className="titlerow">
        <h1>ジョブ</h1>
        <span style={{ flex: 1 }} />
        <button className="btn primary" disabled={!ready} onClick={() => setEditing("new")}>
          {ready ? "＋ ジョブを作る" : "＋ ジョブを作る(準備中)"}
        </button>
      </div>
      <div>
        <Terms items={[{ term: "job" }]} />
        <p className="sub">ワークロードを、押したときや決まった時間に 1 回動かして、終わったら止めます。</p>
      </div>
      {!ready && (
        <ComingSoon title="ジョブ">
          使えるようになるまで、少し待ってください。専有のボリュームは、ジョブにはつなげません(共有のボリュームはつなげます)。
        </ComingSoon>
      )}
      {editing && (
        <JobDialog
          workloads={workloads?.items ?? []}
          initial={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
          onSave={async (input) => {
            await jobsApi.save(projectId, input)
            await reload()
          }}
        />
      )}
      {ready && defs && defs.length === 0 && (
        <section className="card pad">
          <p className="sub">ジョブはまだありません。</p>
        </section>
      )}
      {(defs ?? []).map((job) => (
        <section className="card" key={job.id}>
          <div className="cardhead" style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
            <h2 style={{ flex: "1 1 200px" }}>{job.name}</h2>
            <span className="pill">{job.trigger.kind === "manual" ? "手で動かす" : job.enabled ? "予定どおり動きます" : "休み中"}</span>
          </div>
          <div className="cardbody">
            <dl className="addr" style={{ margin: "-16px -16px 0" }}>
              <div>
                <dt>いつ</dt>
                <dd>{triggerText(job.trigger)}</dd>
              </div>
              <div>
                <dt>ワークロード</dt>
                <dd>{job.workloadName}</dd>
              </div>
              <div>
                <dt>コマンド</dt>
                <dd>
                  <code>{job.command || "いつもの起動のコマンド"}</code>
                </dd>
              </div>
            </dl>
            <div style={{ display: "flex", gap: 8, flexWrap: "wrap", alignItems: "center" }}>
              <button
                className="btn"
                aria-label={job.name + " を今すぐ動かす"}
                onClick={async () => {
                  const ok = await dialogs.confirm({ title: job.name + " を今すぐ動かしますか?", body: job.workloadName + " と同じ中身で 1 回動かします。予定はそのままです。", label: "動かす" })
                  if (ok) await attempt("動かせませんでした", () => jobsApi.run(projectId, job.id))
                }}
              >
                今すぐ動かす
              </button>
              {job.trigger.kind !== "manual" && (
                <button className="btn" aria-label={job.name + " の予定を" + (job.enabled ? "休む" : "再開する")} onClick={() => attempt("変えられませんでした", () => jobsApi.setEnabled(projectId, job.id, !job.enabled))}>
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
                  const ok = await dialogs.confirm({ title: job.name + " を削除しますか?", body: "これからは動かなくなります。実行の記録は残ります。", label: "削除する" })
                  if (ok) await attempt("削除できませんでした", () => jobsApi.remove(projectId, job.id))
                }}
              >
                削除
              </button>
            </div>
          </div>
        </section>
      ))}
      <section className="card">
        <div className="cardhead">
          <h2>実行の記録</h2>
        </div>
        <div className="cardbody">
          {(!runs || runs.length === 0) && <p className="sub">{ready ? "まだありません。" : "準備ができると、ここに並びます。"}</p>}
          {runs && runs.length > 0 && (
            <div style={{ overflowX: "auto" }}>
              <table className="wide">
                <thead>
                  <tr>
                    <th scope="col">いつ</th>
                    <th scope="col">ジョブ</th>
                    <th scope="col">ワークロード</th>
                    <th scope="col">きっかけ</th>
                    <th scope="col">結果</th>
                  </tr>
                </thead>
                <tbody>
                  {runs.map((run) => (
                    <tr key={run.id}>
                      <td>{new Date(run.startedAt).toLocaleString("ja-JP")}</td>
                      <td>{run.jobName}</td>
                      <td>{run.workloadName}</td>
                      <td>{run.how === "manual" ? "手で" : "予定"}</td>
                      <td className={run.ok ? "st-running" : "st-degraded"}>{run.ok ? "✓ 終わりました" : "▲ 失敗しました"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </section>
    </>
  )
}
