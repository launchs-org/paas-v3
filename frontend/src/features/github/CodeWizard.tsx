"use client"

// 自分のコード(GitHub)から追加する、9 つの質問の画面(見本の wizard)。
// 段階 3 の API ができるまでは「準備中」と書いて、押せなくする(API の呼び出しは ./api.ts だけ)。

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useState } from "react"
import useSWR from "swr"
import { Terms } from "@/components/Dialog"
import { publicUrl, useAppConfig } from "@/components/Providers"
import { ComingSoon, ErrorLine, Loading, SizeBox } from "@/components/ui"
import { errorText } from "@/lib/api"
import { cpuOk, hostNameOk, memOk, parseEnvLines, pathOk, portOk } from "@/lib/format"
import { useProjectId } from "@/lib/project"
import { FileEditor, filesBad, readDropped, type FileDraft } from "@/features/workloads/SpecFields"
import { Stepper } from "@/features/workloads/Stepper"
import { githubApi, type GithubSource } from "./api"

/** 質問の見出し */
const TITLES = [
  "動かすリポジトリはどれですか?",
  "どこで組み立てますか?",
  "どうやって組み立てますか?",
  ".env はありますか?",
  "設定ファイルはありますか?",
  "外に公開する必要はありますか?",
  "同じプロジェクトのほかのワークロードから通信する必要はありますか?",
  "データを残す必要はありますか?",
  "この設定で大丈夫ですか?",
]

/** 流れの段の短い名前 */
const SHORT = ["リポジトリ", "フォルダ", "組み立て方", ".env", "設定ファイル", "外への公開", "内部の通信", "データ", "確認"]

/** 「はい / いいえ」のような、1 つ選ぶ選択肢 */
function Choices<T extends string>({ value, options, onPick }: { value: T; options: { value: T; label: string; help?: string }[]; onPick: (value: T) => void }) {
  return (
    <div className="two">
      {options.map((option) => (
        <button key={option.value} className="choice" aria-pressed={option.value === value} onClick={() => onPick(option.value)}>
          <span aria-hidden="true" className="dot" />
          <span>
            <strong>{option.label}</strong>
            <br />
            <span className="sub">{option.help ?? ""}</span>
          </span>
        </button>
      ))}
    </div>
  )
}

/** ボリュームの行 */
interface MountDraft {
  kind: "new" | "old"
  size: string
  volume: string
  path: string
}

/** GitHub のリポジトリから追加する画面 */
export function CodeWizard() {
  const router = useRouter()
  const projectId = useProjectId()
  const base = "/projects/" + projectId
  const config = useAppConfig()
  const ready = githubApi.available
  const [step, setStep] = useState(1)
  const [repo, setRepo] = useState("")
  const [folder, setFolder] = useState("/")
  const [build, setBuild] = useState<"dockerfile" | "railpack" | null>(null)
  const [hasEnv, setHasEnv] = useState<"yes" | "no">("no")
  const [env, setEnv] = useState("")
  const [hasFiles, setHasFiles] = useState<"yes" | "no">("no")
  const [files, setFiles] = useState<FileDraft[]>([{ path: "", content: "" }])
  const [publish, setPublish] = useState<"yes" | "no">("yes")
  const [port, setPort] = useState("8000")
  const [host, setHost] = useState("")
  const [internal, setInternal] = useState<"yes" | "no">("no")
  const [protocol, setProtocol] = useState<"tcp" | "udp">("tcp")
  const [internalPort, setInternalPort] = useState("")
  const [keep, setKeep] = useState<"yes" | "no">("no")
  const [mounts, setMounts] = useState<MountDraft[]>([{ kind: "new", size: "1024", volume: "", path: "" }])
  const [cpu, setCpu] = useState("0.25")
  const [memory, setMemory] = useState("256")
  const [failure, setFailure] = useState("")
  const { data: repos, error: reposError } = useSWR(ready ? "github-repos" : null, () => githubApi.listRepos(), { refreshInterval: 0 })
  const { data: folders } = useSWR(ready && repo ? ["github-folders", repo] : null, () => githubApi.listFolders(repo), { refreshInterval: 0 })
  const hasDockerfile = folders?.find((item) => item.path === folder)?.dockerfile ?? false
  const buildKind = hasDockerfile ? (build ?? "dockerfile") : "railpack"
  const hostName = host
  const envBad = hasEnv === "yes" && parseEnvLines(env) === null
  const mountsBad = mounts.some((mount, index) => !mount.path.trim() || mounts.findIndex((other) => other.path.trim() === mount.path.trim()) !== index || (mount.kind === "new" ? !/^[0-9]{1,4}$/.test(mount.size) : !mount.volume))
  const blocked =
    !ready ||
    (step === 1 && !repo) ||
    (step === 5 && hasFiles === "yes" && filesBad(files)) ||
    (step === 6 && publish === "yes" && (!portOk(port) || !hostNameOk(hostName))) ||
    (step === 7 && internal === "yes" && !portOk(internalPort)) ||
    (step === 4 && envBad) ||
    (step === 8 && keep === "yes" && mountsBad) ||
    (step === 9 && (!cpuOk(cpu) || !memOk(memory)))

  const submit = async () => {
    setFailure("")
    const source: GithubSource = {
      repo,
      folder,
      build: buildKind,
      env: hasEnv === "yes" ? env : "",
      files: hasFiles === "yes" ? files : [],
      publicName: publish === "yes" ? hostName : null,
      port,
      internal: internal === "yes" ? { protocol, port: internalPort } : null,
      volumes: keep === "yes" ? mounts.map((mount) => ({ kind: mount.kind, sizeMb: mount.size, volume: mount.volume, path: mount.path.trim() })) : [],
      cpu,
      memoryMb: memory,
    }
    try {
      const created = await githubApi.create(projectId, source)
      router.push(base + "/workloads/" + created.workloadId)
    } catch (caught) {
      setFailure(errorText(caught))
    }
  }

  const putMount = (index: number, patch: Partial<MountDraft>) => setMounts(mounts.map((mount, position) => (position === index ? { ...mount, ...patch } : mount)))
  return (
    <>
      <Stepper
        title="ワークロードを追加する"
        steps={SHORT.concat(["準備中", "追加完了"]).map((title, index) => ({ title, answer: index === 0 ? repo : "", go: index < 9 && index + 1 < step ? () => setStep(index + 1) : undefined }))}
        current={step}
      />
      {!ready && (
        <ComingSoon title="GitHub との連携">
          使えるようになったら、リポジトリを選んで、質問に答えるだけで公開できます。いまは、イメージの名前かテンプレートから追加してください。
        </ComingSoon>
      )}
      <div className="wizard">
        <fieldset disabled={!ready} style={{ border: 0, padding: 0, margin: 0, minWidth: 0 }}>
          <section className="card pad question">
            <div className="lbl">質問 {step} / 9</div>
            <h2 className="qtitle">{TITLES[step - 1]}</h2>
            {step === 1 && (
              <>
                <Terms items={[{ term: "repo" }]} />
                <p className="sub">GitHub のあなたのリポジトリです。</p>
                {ready && !repos && !reposError && <Loading />}
                {reposError && <ErrorLine>{errorText(reposError)}</ErrorLine>}
                <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                  {(repos ?? []).map((item) => (
                    <button key={item.fullName} className="choice" aria-pressed={repo === item.fullName} onClick={() => { setRepo(item.fullName); setFolder("/"); setBuild(null) }}>
                      <span aria-hidden="true" className="dot" />
                      <strong>{item.fullName}</strong>
                    </button>
                  ))}
                </div>
              </>
            )}
            {step === 2 && (
              <>
                <p className="sub">アプリのコードがあるフォルダを選びます。</p>
                <div className="tree">
                  <div className="treehead">{repo}</div>
                  {(folders ?? []).map((item) => (
                    <button key={item.path} className="row" aria-pressed={folder === item.path} onClick={() => { setFolder(item.path); setBuild(null) }}>
                      <span aria-hidden="true" className="dot" />
                      <span>{item.path === "/" ? "一番上(/)" : item.path}</span>
                      {item.dockerfile && <span className="found">Dockerfile あり</span>}
                    </button>
                  ))}
                </div>
              </>
            )}
            {step === 3 && (
              <>
                <Terms items={[{ term: "container" }, { term: "dockerfile" }, { term: "railpack" }]} />
                {hasDockerfile ? (
                  <p className="found-line" role="status">✓ {folder === "/" ? "一番上(/)" : folder} に Dockerfile が見つかりました</p>
                ) : (
                  <p className="notice" role="status">{folder === "/" ? "一番上(/)" : folder} に Dockerfile はありません。おまかせ(Railpack)で組み立てます。</p>
                )}
                <Choices
                  value={buildKind}
                  onPick={(value) => setBuild(value)}
                  options={[
                    ...(hasDockerfile ? [{ value: "dockerfile" as const, label: "Dockerfile を使う", help: "このフォルダの Dockerfile のとおりに組み立てます。" }] : []),
                    { value: "railpack" as const, label: "おまかせ(Railpack)", help: "コードを見て、組み立て方を自動で決めます。" },
                  ]}
                />
              </>
            )}
            {step === 4 && (
              <>
                <Terms items={[{ term: "env", label: ".env と環境変数とは" }]} />
                <p className="sub">.env は、秘密の値を書いておくファイルです。</p>
                <Choices value={hasEnv} onPick={setHasEnv} options={[{ value: "no", label: "ありません", help: "このまま進めます" }, { value: "yes", label: "あります", help: "API の鍵などの秘密の値を読み込みます" }]} />
                {hasEnv === "yes" && (
                  <label>
                    .env の中身
                    <textarea rows={5} value={env} onChange={(event) => setEnv(event.target.value)} onDrop={(event) => readDropped(event, setEnv)} onDragOver={(event) => event.preventDefault()} placeholder="ここにドロップするか、貼り付けます" />
                  </label>
                )}
                {envBad && <ErrorLine>「名前=値」の形になっていない行があります。</ErrorLine>}
              </>
            )}
            {step === 5 && (
              <>
                <Terms items={[{ term: "config" }]} />
                <p className="sub">コードを変えずに差し替えたいファイルです。指定した場所に置きます。秘密の値は .env に入れてください。</p>
                <Choices value={hasFiles} onPick={setHasFiles} options={[{ value: "no", label: "ありません", help: "このまま進めます" }, { value: "yes", label: "あります", help: "config.yaml などを置きます" }]} />
                {hasFiles === "yes" && <FileEditor files={files} onChange={setFiles} />}
              </>
            )}
            {step === 6 && (
              <>
                <Terms items={[{ term: "url" }, { term: "http" }, { term: "port" }]} />
                <Choices value={publish} onPick={setPublish} options={[{ value: "yes", label: "はい、公開します", help: "URL を知っている人が開けるように、ルートを作ります。" }, { value: "no", label: "いいえ", help: "公開 URL は作りません。" }]} />
                {publish === "yes" && (
                  <div className="panel">
                    <p className="http">
                      <span className="tag">HTTP</span>公開できるのは HTTP だけです。
                    </p>
                    <label>
                      どのポートで待ち受けていますか?
                      <input className="short" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value.trim())} />
                    </label>
                    {!portOk(port) && <ErrorLine>1 〜 65535 の数字を入れてください。</ErrorLine>}
                    <label>
                      公開 URL
                      <span className="domain">
                        <span>{config.scheme}://</span>
                        <input aria-label="ドメインの前の部分" value={host} onChange={(event) => setHost(event.target.value.trim().toLowerCase())} />
                        <span>{"-run." + config.appDomain}</span>
                      </span>
                    </label>
                    {host && !hostNameOk(host) && <ErrorLine>小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)</ErrorLine>}
                    {hostNameOk(host) && <p className="sub">{publicUrl(config, host)}</p>}
                  </div>
                )}
              </>
            )}
            {step === 7 && (
              <>
                <Terms items={[{ term: "service" }, { term: "proto" }, { term: "port" }, { term: "dns", label: "内部の名前と IPとは" }]} />
                <Choices value={internal} onPick={setInternal} options={[{ value: "no", label: "いいえ", help: "ほかのワークロードからは呼びません" }, { value: "yes", label: "はい", help: "ほかのワークロードから呼べるように、サービスを作ります" }]} />
                {internal === "yes" && (
                  <div className="panel">
                    <div className="lbl">通信の種類</div>
                    <div style={{ display: "flex", gap: 8 }}>
                      {(["tcp", "udp"] as const).map((value) => (
                        <button key={value} className="btn chip" aria-pressed={protocol === value} onClick={() => setProtocol(value)}>
                          {value.toUpperCase()}
                        </button>
                      ))}
                    </div>
                    <label>
                      ポート
                      <input className="short" inputMode="numeric" value={internalPort} onChange={(event) => setInternalPort(event.target.value.trim())} />
                    </label>
                    {internalPort && !portOk(internalPort) && <ErrorLine>1 〜 65535 の数字を入れてください。</ErrorLine>}
                  </div>
                )}
              </>
            )}
            {step === 8 && (
              <>
                <Terms items={[{ term: "container" }, { term: "volume" }, { term: "mount" }, { term: "size" }]} />
                <Choices value={keep} onPick={setKeep} options={[{ value: "no", label: "いいえ", help: "起動し直すと、アプリの中に書いたファイルは消えます。" }, { value: "yes", label: "はい、残します", help: "投稿や画像などを、消えないようにします。" }]} />
                {keep === "yes" && (
                  <div className="panel">
                    <p className="sub">アプリがデータを保存するフォルダパスを入れてください。絶対パス(/ で始まるパス)をおすすめします。</p>
                    {mounts.map((mount, index) => (
                      <div className="mount" key={index}>
                        <div className="mrow">
                          <label className="mv">
                            容量(MB)
                            <input inputMode="numeric" value={mount.size} onChange={(event) => putMount(index, { size: event.target.value.trim() })} />
                          </label>
                          <span className="arrow" aria-hidden="true">→</span>
                          <label className="mp">
                            マウントするパス
                            <input value={mount.path} onChange={(event) => putMount(index, { path: event.target.value })} placeholder="/app/data" />
                          </label>
                          {mounts.length > 1 && (
                            <button className="link mx" aria-label="この行を外す" onClick={() => setMounts(mounts.filter((_, position) => position !== index))}>
                              外す
                            </button>
                          )}
                        </div>
                        {mount.path.trim() && !pathOk(mount.path.trim()) && <ErrorLine>/ で始まるフォルダの場所を入れてください。</ErrorLine>}
                      </div>
                    ))}
                    <div>
                      <button className="btn" onClick={() => setMounts([...mounts, { kind: "new", size: "1024", volume: "", path: "" }])}>
                        + 行を追加する
                      </button>
                    </div>
                  </div>
                )}
                <div className="notice">データベースは、別のワークロードとして、あとからテンプレートで追加します。</div>
              </>
            )}
            {step === 9 && (
              <>
                <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => { setCpu(nextCpu); setMemory(nextMemory) }} />
                <div style={{ overflowX: "auto" }}>
                  <table>
                    <thead>
                      <tr>
                        <th scope="col">項目</th>
                        <th scope="col">内容</th>
                        <th scope="col">直す</th>
                      </tr>
                    </thead>
                    <tbody>
                      {[
                        ["リポジトリ", repo],
                        ["フォルダ", folder === "/" ? "一番上(/)" : folder],
                        ["組み立て方", buildKind === "railpack" ? "おまかせ(Railpack)" : "Dockerfile"],
                        [".env", hasEnv === "yes" ? (parseEnvLines(env)?.length ?? 0) + " 件" : "なし"],
                        ["設定ファイル", hasFiles === "yes" ? files.map((file) => file.path).join("、") : "なし"],
                        ["外への公開", publish === "yes" ? publicUrl(config, hostName) + "(HTTP・ポート " + port + ")" : "公開しない"],
                        ["内部の通信", internal === "yes" ? protocol.toUpperCase() + " " + internalPort : "なし"],
                        ["データ", keep === "yes" ? mounts.map((mount) => mount.size + " MB → " + mount.path).join("、") : "残さない"],
                      ].map(([key, value], index) => (
                        <tr key={key}>
                          <th scope="row">{key}</th>
                          <td style={{ overflowWrap: "anywhere" }}>{value}</td>
                          <td>
                            <button className="link" aria-label={key + "を直す"} onClick={() => setStep(index + 1)}>
                              直す
                            </button>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
                <div className="notice">この内容で、スペックの最初の版(v1)を作ります。GitHub のリポジトリには自動更新用のファイルを 1 つ追加します。</div>
              </>
            )}
            {failure && <ErrorLine>{failure}</ErrorLine>}
            <div className="actions">
              {step > 1 && (
                <button className="btn" onClick={() => setStep(step - 1)}>
                  戻る
                </button>
              )}
              {step === 1 && (
                <Link className="btn" href={base + "/add"}>
                  戻る
                </Link>
              )}
              <span style={{ flex: 1 }} />
              {step < 9 ? (
                <button className="btn primary" disabled={blocked} onClick={() => setStep(step + 1)}>
                  次へ
                </button>
              ) : (
                <button className="btn primary" disabled={blocked} onClick={submit}>
                  この内容で追加する
                </button>
              )}
            </div>
          </section>
        </fieldset>
      </div>
    </>
  )
}
