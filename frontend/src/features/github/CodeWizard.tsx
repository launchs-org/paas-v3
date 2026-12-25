"use client"

// 自分のコード(GitHub)から追加する、質問の画面(見本の wizard)。
// GitHub につながっていなければ、つなぐ操作を出す。設定が無いときは、理由を書いて押せなくする(API の呼び出しは ./api.ts だけ)。

import Link from "next/link"
import { useRouter, useSearchParams } from "next/navigation"
import { useState } from "react"
import useSWR from "swr"
import { Terms, useDialogs } from "@/components/Dialog"
import { publicUrl, useAppConfig } from "@/components/Providers"
import { SizeBox } from "@/components/SizeBox"
import { ErrorLine, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { cpuOk, hostNameOk, memOk, parseEnvLines, pathOk, portOk, randomHostName, randomSuffix, workloadNameOk } from "@/lib/format"
import { useProjectId } from "@/lib/project"
import { FileEditor, filesBad, readDropped, type FileDraft } from "@/features/workloads/SpecFields"
import { useApi } from "@/lib/hooks"
import type { Quota } from "@/lib/types"
import { Stepper } from "@/features/workloads/Stepper"
import { githubApi, rememberReturn, type CreateLinkRequest } from "./api"
import { RepoList } from "./RepoList"
import { useDraft } from "@/features/specs/drafts"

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
  "どう動かしますか?",
  "この設定で大丈夫ですか?",
]

/** 流れの段の短い名前 */
const SHORT = ["リポジトリ", "フォルダ", "組み立て方", ".env", "設定ファイル", "外への公開", "内部の通信", "データ", "起動", "確認"]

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

/** ワークロードの名前に使える形にする(リポジトリの名前から作る初期値) */
function nameFromRepo(repo: string): string {
  const base = (repo.split("/")[1] ?? "").toLowerCase().replace(/[^a-z0-9-]/g, "-").replace(/^[^a-z]+/, "").replace(/-+$/, "")
  return base.slice(0, 40) || "app"
}

/** 新しいボリュームの容量が、1024 の倍数で 1024 〜 5120 か */
function mountSizeOk(value: string): boolean {
  return /^[0-9]{1,4}$/.test(value) && Number(value) % 1024 === 0 && Number(value) >= 1024 && Number(value) <= 5120
}

/** GitHub から戻ってきたときの知らせ(?github=...)の文 */
const RETURN_NOTES: Record<string, { text: string; good: boolean }> = {
  connected: { text: "GitHub につながりました。リポジトリを選んでください。", good: true },
  denied: { text: "GitHub で許可されませんでした。つなぐには、GitHub の画面で「許可」を押してください。", good: false },
  error: { text: "GitHub につなげませんでした。もう一度試してください。直らないときは、時間をおいてからやり直してください。", good: false },
}

/** 上限に足りないときの文。足りていれば空 */
function shortage(quota: Quota, cpu: number, memory: number): string {
  const over = [
    ...(quota.usage.cpu_millis + Math.round(cpu * 1000) > quota.limits.cpu_millis ? ["CPU"] : []),
    ...(quota.usage.memory_mb + memory > quota.limits.memory_mb ? ["メモリ"] : []),
  ]
  return over.length > 0 ? over.join("と") + "が、使える残りを超えます。小さくするか、使っていないワークロードを止めてください。" : ""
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
  const dialogs = useDialogs()
  const returned = useSearchParams().get("github")
  const { data: status, error: statusError, mutate: reloadStatus } = useSWR("github-status", () => githubApi.status(), { refreshInterval: 0 })
  const ready = !!status?.available && status.connected
  const [step, setStep] = useState(1)
  const [repo, setRepo] = useState("")
  const [branch, setBranch] = useState("")
  const [workloadName, setWorkloadName] = useState<string | null>(null)
  const [connecting, setConnecting] = useState(false)
  const [folder, setFolder] = useState("/")
  const [build, setBuild] = useState<"dockerfile" | "railpack" | null>(null)
  const [hasEnv, setHasEnv] = useState<"yes" | "no">("no")
  const [env, setEnv] = useState("")
  const [hasFiles, setHasFiles] = useState<"yes" | "no">("no")
  const [files, setFiles] = useState<FileDraft[]>([{ path: "", content: "" }])
  const [publish, setPublish] = useState<"yes" | "no">("yes")
  const [portInput, setPortInput] = useState<string | null>(null)
  const [host, setHost] = useState<string | null>(null)
  const [internal, setInternal] = useState<"yes" | "no">("no")
  const [protocol, setProtocol] = useState<"tcp" | "udp">("tcp")
  const [internalPort, setInternalPort] = useState("")
  const [keep, setKeep] = useState<"yes" | "no">("no")
  const [mounts, setMounts] = useState<MountDraft[]>([{ kind: "new", size: "1024", volume: "", path: "" }])
  const [cpu, setCpu] = useState("0.25")
  const [memory, setMemory] = useState("256")
  const [count, setCount] = useState(1)
  const { data: quota } = useApi<Quota>("/quota", { refreshInterval: 0 })
  const [failure, setFailure] = useState("")
  const [launch, setLaunch] = useState<"workload" | "job" | "spec">("workload")
  const [command, setCommand] = useState("")
  // 公開 URL の名前は、ほかの人と重ならないように、ランダムな文字を足して払い出す(自分で書きかえてもよい)。
  const [suffix, setSuffix] = useState(randomSuffix)
  // 途中の内容は自動で保存する。閉じても、spec の一覧の「作成中」から続きを開ける。
  const draftId = useSearchParams().get("draft") ?? ""
  const answers = { step, repo, branch, workloadName, folder, build, hasEnv, env, hasFiles, files, publish, portInput, host, internal, protocol, internalPort, keep, mounts, cpu, memory, count, launch, command, suffix }
  const discardDraft = useDraft({
    projectId,
    draftId,
    active: repo !== "",
    title: workloadName ?? nameFromRepo(repo),
    state: answers,
    restore: (saved: typeof answers) => {
      setStep(saved.step); setRepo(saved.repo); setBranch(saved.branch); setWorkloadName(saved.workloadName); setFolder(saved.folder); setBuild(saved.build)
      setHasEnv(saved.hasEnv); setEnv(saved.env); setHasFiles(saved.hasFiles); setFiles(saved.files); setPublish(saved.publish); setPortInput(saved.portInput); setHost(saved.host)
      setInternal(saved.internal); setProtocol(saved.protocol); setInternalPort(saved.internalPort); setKeep(saved.keep); setMounts(saved.mounts)
      setCpu(saved.cpu); setMemory(saved.memory); setCount(saved.count); setLaunch(saved.launch); setCommand(saved.command)
      if (saved.suffix) setSuffix(saved.suffix)
    },
  })
  const { data: repos, error: reposError } = useSWR(ready ? "github-repos" : null, () => githubApi.repos(), { refreshInterval: 0 })
  const { data: source, error: sourceError } = useSWR(ready && repo ? ["github-source", repo, branch] : null, () => githubApi.source(repo, branch || undefined), { refreshInterval: 0 })
  // 画面の「一番上(/)」は、backend では "."
  const folders = (source?.folders ?? []).map((item) => ({ path: item.path === "." ? "/" : item.path, dockerfile: item.kinds.includes("Dockerfile") }))
  const backendFolder = folder === "/" ? "." : folder
  const dockerfilePath = (source?.dockerfiles ?? []).find((path) => (path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : ".") === backendFolder) ?? ""
  const hasDockerfile = dockerfilePath !== ""
  const exposedPort = dockerfilePath ? source?.ports[dockerfilePath] : undefined
  const effectiveName = workloadName ?? nameFromRepo(repo)
  const port = portInput ?? String(exposedPort ?? 8000)
  const buildKind = hasDockerfile ? (build ?? "dockerfile") : "railpack"
  const hostName = host ?? randomHostName(effectiveName, suffix)
  const envBad = hasEnv === "yes" && parseEnvLines(env) === null
  const mountsBad = mounts.some((mount, index) => !mount.path.trim() || !pathOk(mount.path.trim()) || mounts.findIndex((other) => other.path.trim() === mount.path.trim()) !== index || !mountSizeOk(mount.size))
  // 新しく作るボリュームは 1 台だけが使えるものなので、データを残すときは 1 台で動かす。
  const replicas = keep === "yes" ? 1 : count
  const lacking = launch === "workload" && quota && cpuOk(cpu) && memOk(memory) ? shortage(quota, Number(cpu) * replicas, Number(memory) * replicas) : ""
  const blocked =
    !ready ||
    (step === 1 && (!repo || !source)) ||
    (step === 5 && hasFiles === "yes" && filesBad(files)) ||
    (step === 6 && publish === "yes" && (!portOk(port) || !hostNameOk(hostName))) ||
    (step === 7 && internal === "yes" && !portOk(internalPort)) ||
    (step === 4 && envBad) ||
    (step === 8 && keep === "yes" && mountsBad) ||
    (step === 9 && (!cpuOk(cpu) || !memOk(memory) || lacking !== "" || (launch === "job" && !command.trim()))) ||
    (step === 10 && !workloadNameOk(effectiveName))

  const submit = async () => {
    setFailure("")
    const request: CreateLinkRequest = {
      repository: repo,
      branch: source?.branch ?? branch,
      name: effectiveName,
      folder: backendFolder,
      method: buildKind,
      ...(buildKind === "dockerfile" ? { dockerfile: dockerfilePath } : {}),
      env: hasEnv === "yes" ? (parseEnvLines(env) ?? []) : [],
      files: hasFiles === "yes" ? files.filter((file) => file.path) : [],
      public: publish === "yes" ? { port: Number(port), host: hostName } : null,
      internal: internal === "yes" ? { port: Number(internalPort), protocol } : null,
      data: keep === "yes" ? mounts.map((mount) => ({ path: mount.path.trim(), size_mb: Number(mount.size) })) : [],
      cpu: Number(cpu),
      memory_mb: Number(memory),
      count: replicas,
      launch,
      command: launch === "job" ? command.trim() : "",
      auto_update: true,
    }
    try {
      const link = await githubApi.create(projectId, request)
      await discardDraft()
      router.push(base + "/add/code/" + link.id)
    } catch (caught) {
      setFailure(errorText(caught))
    }
  }

  /** GitHub の許可の画面へ移る。戻ってきたとき、この画面に戻れるように、戻り先を覚えておく */
  const connect = async () => {
    setConnecting(true)
    setFailure("")
    try {
      const url = await githubApi.authorize()
      rememberReturn(base + "/add/code")
      window.location.assign(url)
    } catch (caught) {
      setFailure(errorText(caught))
      setConnecting(false)
    }
  }

  const putMount = (index: number, patch: Partial<MountDraft>) => setMounts(mounts.map((mount, position) => (position === index ? { ...mount, ...patch } : mount)))
  return (
    <>
      <Stepper
        title="ワークロードを追加する"
        steps={SHORT.concat(["準備中", "追加完了"]).map((title, index) => ({ title, answer: index === 0 ? repo : "", go: index < SHORT.length && index + 1 < step ? () => setStep(index + 1) : undefined }))}
        current={step}
      />
      {returned && RETURN_NOTES[returned] && (
        <div className={RETURN_NOTES[returned].good ? "notice" : "fail"} role={RETURN_NOTES[returned].good ? "status" : "alert"}>
          {RETURN_NOTES[returned].text}
        </div>
      )}
      <div className="wizard">
        <fieldset disabled={!ready && step > 1} style={{ border: 0, padding: 0, margin: 0, minWidth: 0 }}>
          <section className="card pad question">
            <div className="lbl">質問 {step} / {SHORT.length}</div>
            <h2 className="qtitle">{TITLES[step - 1]}</h2>
            {step === 1 && (
              <>
                <Terms items={[{ term: "repo" }]} />
                {!status && !statusError && <Loading />}
                {statusError && <ErrorLine>{errorText(statusError)}</ErrorLine>}
                {status && !status.available && (
                  <div className="notice" role="status">
                    <strong>この PaaS では、GitHub との連携が設定されていません。</strong>
                    <p className="sub">管理する人が、GitHub の OAuth の設定(GITHUB_CLIENT_ID など)を入れると使えるようになります。それまでは、イメージの名前かテンプレートから追加してください。</p>
                  </div>
                )}
                {status?.available && !status.connected && (
                  <div className="panel">
                    <p>GitHub のリポジトリを選ぶには、まず GitHub とつなぎます。GitHub の画面で、このサービスに許可を出してください。</p>
                    <p className="sub">許可すると、公開のリポジトリの一覧を読み、自動更新用のファイルを 1 つ追加できます。許可は、あとから GitHub の設定で取り消せます。</p>
                    <div>
                      <button className="btn primary" disabled={connecting} onClick={connect}>
                        GitHub につなぐ
                      </button>
                    </div>
                  </div>
                )}
                {ready && (
                  <>
                    <p className="sub">GitHub の {status?.login} さんのリポジトリです。(公開のリポジトリだけ選べます)</p>
                    {!repos && !reposError && <Loading />}
                    {reposError && <ErrorLine>{errorText(reposError)}</ErrorLine>}
                    {repos && repos.length === 0 && <p className="notice">書き込める公開のリポジトリが見つかりませんでした。</p>}
                    {repos && repos.length > 0 && (
                      <RepoList repos={repos} chosen={repo} onChoose={(name) => { setRepo(name); setBranch(""); setFolder("/"); setBuild(null); setWorkloadName(null) }} />
                    )}
                    {repo && !source && !sourceError && <Loading text="リポジトリの中を読んでいます..." />}
                    {sourceError && <ErrorLine>{errorText(sourceError)}</ErrorLine>}
                    {source && source.branches.length > 1 && (
                      <div>
                        <div className="lbl">どのブランチを動かしますか?</div>
                        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                          {source.branches.map((name) => (
                            <button key={name} className="btn chip" aria-pressed={source.branch === name} onClick={() => { setBranch(name); setFolder("/"); setBuild(null) }}>
                              {name}
                            </button>
                          ))}
                        </div>
                        <p className="sub">このブランチへ push するたびに、自動で入れ替わります。</p>
                      </div>
                    )}
                    <div>
                      <button
                        className="link"
                        onClick={async () => {
                          const ok = await dialogs.confirm({ title: "GitHub との接続を解除しますか?", body: "作ったワークロードは、そのまま動き続けます。自動更新は、つなぎ直すまで止まります。", label: "解除する" })
                          if (!ok) return
                          try {
                            await githubApi.disconnect()
                            setRepo("")
                            await reloadStatus()
                          } catch (caught) {
                            await dialogs.alert("解除できませんでした", errorText(caught))
                          }
                        }}
                      >
                        GitHub との接続を解除する
                      </button>
                    </div>
                  </>
                )}
              </>
            )}
            {step === 2 && (
              <>
                <p className="sub">アプリのコードがあるフォルダを選びます。</p>
                <div className="tree">
                  <div className="treehead">{repo}</div>
                  {folders.map((item) => (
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
                      <input className="short" inputMode="numeric" value={port} onChange={(event) => setPortInput(event.target.value.trim())} />
                    </label>
                    {!portOk(port) && <ErrorLine>1 〜 65535 の数字を入れてください。</ErrorLine>}
                    <label>
                      公開 URL
                      <span className="domain">
                        <span>{config.scheme}://</span>
                        <input aria-label="ドメインの前の部分" value={hostName} onChange={(event) => setHost(event.target.value.trim().toLowerCase())} />
                        <span>{"-run." + config.appDomain}</span>
                      </span>
                    </label>
                    <div>
                      <button className="btn" onClick={() => { setSuffix(randomSuffix()); setHost(null) }}>
                        別のランダムな名前にする
                      </button>
                    </div>
                    {!hostNameOk(hostName) && <ErrorLine>小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)</ErrorLine>}
                    {hostNameOk(hostName) && <p className="sub">{publicUrl(config, hostName)}</p>}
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
                <div className="lbl">ビルドの後、どうしますか?</div>
                <Choices
                  value={launch}
                  onPick={setLaunch}
                  options={[
                    { value: "workload", label: "起動する", help: "ワークロードとして、動かし続けます。" },
                    { value: "job", label: "ジョブにする", help: "押したときに 1 回動かします。予定は、ジョブの画面で決められます。" },
                    { value: "spec", label: "spec を保存するだけ", help: "あとで、spec の画面から起動します。" },
                  ]}
                />
                {launch === "job" && (
                  <label>
                    実行するコマンド
                    <input className="mono" value={command} onChange={(event) => setCommand(event.target.value)} placeholder="python send_digest.py" />
                  </label>
                )}
                {launch !== "spec" && (
                <>
                <SizeBox cpu={cpu} memory={memory} onChange={(nextCpu, nextMemory) => { setCpu(nextCpu); setMemory(nextMemory) }} />
                </>
                )}
                {launch === "workload" && (
                <>
                <div>
                  <div className="lbl">台数</div>
                  <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }} role="group" aria-label="台数">
                    {[1, 2, 3, 4, 5].map((value) => (
                      <button key={value} className="btn chip" aria-pressed={replicas === value} disabled={keep === "yes" && value > 1} onClick={() => setCount(value)}>
                        {value + " 台"}
                      </button>
                    ))}
                  </div>
                  <p className="sub">{keep === "yes" ? "データを残すワークロードは、1 台で動かします。" : "2 台以上にすると、1 台が止まっても開けます。同じものが並んで動くので、台数の分だけ CPU とメモリを使います。"}</p>
                </div>
                {cpuOk(cpu) && memOk(memory) && (
                  <p className="notice" role="status">
                    合わせて {Number((Number(cpu) * replicas).toFixed(3))} コア・{Number(memory) * replicas} MB を使います。
                    {quota && "使える残りは " + Math.max(0, quota.limits.cpu_millis - quota.usage.cpu_millis) / 1000 + " コア・" + Math.max(0, quota.limits.memory_mb - quota.usage.memory_mb) + " MB です。"}
                  </p>
                )}
                {lacking && <ErrorLine>{lacking}</ErrorLine>}
                </>
                )}
              </>
            )}
            {step === 10 && (
              <>
                <label>
                  ワークロードの名前
                  <input value={effectiveName} onChange={(event) => setWorkloadName(event.target.value.trim().toLowerCase())} />
                </label>
                {!workloadNameOk(effectiveName) && <ErrorLine>小文字の英字で始めて、英数字とハイフンで入れてください。</ErrorLine>}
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
                        ["リポジトリ", repo + "(ブランチ " + (source?.branch ?? branch) + ")"],
                        ["フォルダ", folder === "/" ? "一番上(/)" : folder],
                        ["組み立て方", buildKind === "railpack" ? "おまかせ(Railpack)" : "Dockerfile"],
                        [".env", hasEnv === "yes" ? (parseEnvLines(env)?.length ?? 0) + " 件" : "なし"],
                        ["設定ファイル", hasFiles === "yes" ? files.map((file) => file.path).join("、") : "なし"],
                        ["外への公開", publish === "yes" ? publicUrl(config, hostName) + "(HTTP・ポート " + port + ")" : "公開しない"],
                        ["内部の通信", internal === "yes" ? protocol.toUpperCase() + " " + internalPort : "なし"],
                        ["データ", keep === "yes" ? mounts.map((mount) => mount.size + " MB → " + mount.path).join("、") : "残さない"],
                        ["ビルドの後", launch === "workload" ? "起動する(" + cpu + " コア・" + memory + " MB × " + replicas + " 台)" : launch === "job" ? "ジョブにする(" + command + ")" : "spec を保存するだけ"],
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
            <div className="actions stick">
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
              {step < SHORT.length ? (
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
