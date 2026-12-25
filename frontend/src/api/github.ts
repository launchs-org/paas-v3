// GitHub 連携の API を呼ぶ所は、このファイルだけ(backend の /github/* と、プロジェクトの github/links)。

import { api } from "@/api/client"

/** GitHub の接続の状態。available が false なら、この PaaS に GitHub 連携の設定が無い */
export interface GithubStatus {
  available: boolean
  connected: boolean
  login: string
  permissions_url: string
}

/** 選べるリポジトリ */
export interface GithubRepo {
  id: number
  full_name: string
  default_branch: string
  /** 説明、主な言語、最後に push された時刻(無ければ null) */
  description: string | null
  language: string | null
  pushed_at: string | null
  private: boolean
  archived: boolean
}

/** リポジトリの中のフォルダ。kinds に「Dockerfile」があれば、そのフォルダに Dockerfile がある */
export interface GithubFolder {
  path: string
  kinds: string[]
}

/** リポジトリの構成(質問 2、3、6 の選択肢と初期値) */
export interface GithubSource {
  folders: GithubFolder[]
  dockerfiles: string[]
  image: string
  /** Dockerfile のパスごとの、EXPOSE のポート(分かるものだけ) */
  ports: Record<string, number>
  branch: string
  default_branch: string
  branches: string[]
}

/** ビルドの手順 1 つ */
export interface GithubBuildStep {
  name: string
  status: string
  conclusion: string
}

/** リポジトリとワークロードの結び付け */
export interface GithubLink {
  id: string
  project_id: string
  repository: string
  branch: string
  folder: string
  method: "dockerfile" | "railpack"
  dockerfile: string
  workload_name: string
  workload_id: string | null
  spec_id: string | null
  auto_update: boolean
  status: "building" | "deploying" | "live" | "failed"
  failed_stage: "" | "build" | "deploy"
  message: string
  build_status: "" | "running" | "success" | "failure"
  build_url: string
  build_steps: GithubBuildStep[]
  failed_step: string
  commit: string
  created_at: string
}

/** 質問の答え(結び付けを作る要求) */
export interface CreateLinkRequest {
  repository: string
  branch: string
  name: string
  folder: string
  method: "dockerfile" | "railpack"
  dockerfile?: string
  env: { name: string; value: string }[]
  files: { path: string; content: string }[]
  public: { port: number; host: string } | null
  internal: { port: number; protocol: "tcp" | "udp" } | null
  data: { path: string; size_mb: number }[]
  cpu: number
  memory_mb: number
  /** 最初に動かす台数 */
  count: number
  /** ビルドの後にすること。command は job のとき */
  launch: "workload" | "job" | "spec"
  command: string
  auto_update: boolean
}

/** 許可の画面へ移る前の、戻り先を覚える場所(戻ってきたとき、今のプロジェクトの今の画面へ戻すため) */
const RETURN_KEY = "launchs-github-return"

/** GitHub の許可の画面へ行く前に、戻り先の URL(パス)を覚える */
export function rememberReturn(path: string): void {
  try {
    sessionStorage.setItem(RETURN_KEY, path)
  } catch {
    // 覚えられなくても、許可はできる(戻ったあと、プロジェクト一覧に着く)
  }
}

/** 覚えていた戻り先を取り出して、忘れる */
export function takeReturn(): string | null {
  try {
    const path = sessionStorage.getItem(RETURN_KEY)
    sessionStorage.removeItem(RETURN_KEY)
    return path && path.startsWith("/projects/") ? path : null
  } catch {
    return null
  }
}

/** GitHub 連携の呼び出し */
export const githubApi = {
  /** 接続の状態(設定が無いときも 200 で、available が false) */
  status: () => api.get<GithubStatus>("/github/connection"),
  /** 許可の画面の URL を作る */
  authorize: () => api.post<{ authorize_url: string }>("/github/connection/authorize").then((result) => result.authorize_url),
  /** 接続を解除する(結び付けとワークロードは残る) */
  disconnect: () => api.del("/github/connection"),
  /** 書き込める公開リポジトリの一覧 */
  repos: () => api.get<{ items: GithubRepo[] }>("/github/repositories").then((result) => result.items),
  /** リポジトリの構成 */
  source: (repository: string, branch?: string) =>
    api.get<GithubSource>("/github/repositories/source?repository=" + encodeURIComponent(repository) + (branch ? "&branch=" + encodeURIComponent(branch) : "")),
  /** 結び付けを作る(workflow を commit する。ワークロードは最初のビルドが終わってから) */
  create: (projectId: string, request: CreateLinkRequest) => api.post<GithubLink>("/projects/" + projectId + "/github/links", request),
  /** プロジェクトの結び付けの一覧 */
  list: (projectId: string) => api.get<{ items: GithubLink[] }>("/projects/" + projectId + "/github/links").then((result) => result.items),
  /** 結び付け 1 つ */
  get: (projectId: string, linkId: string) => api.get<GithubLink>("/projects/" + projectId + "/github/links/" + linkId),
  /** 自動更新を切り替える */
  setAutoUpdate: (projectId: string, linkId: string, autoUpdate: boolean) => api.patch<GithubLink>("/projects/" + projectId + "/github/links/" + linkId, { auto_update: autoUpdate }),
  /** 失敗した結び付けをやり直す */
  retry: (projectId: string, linkId: string) => api.post<GithubLink>("/projects/" + projectId + "/github/links/" + linkId + "/retry"),
  /** 結び付けを解除する(ワークロードと、リポジトリの workflow は残る) */
  unlink: (projectId: string, linkId: string) => api.del("/projects/" + projectId + "/github/links/" + linkId),
}
