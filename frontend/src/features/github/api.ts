// GitHub 連携の API を呼ぶ所は、このファイルだけ。
// 段階 3 の backend の API ができるまでは、`available` を false にして、画面は「準備中」と書いて押せないようにする。
// つなぐときは、このファイルの中身だけを本物の呼び出しに変える(画面の部品は変えない)。

/** GitHub のリポジトリ */
export interface GithubRepo {
  fullName: string
}

/** リポジトリの中のフォルダ。dockerfile は、そのフォルダに Dockerfile があるか */
export interface GithubFolder {
  path: string
  dockerfile: boolean
}

/** 質問に答えて作る、ワークロードの元 */
export interface GithubSource {
  repo: string
  folder: string
  build: "dockerfile" | "railpack"
  env: string
  files: { path: string; content: string }[]
  publicName: string | null
  port: string
  internal: { protocol: "tcp" | "udp"; port: string } | null
  volumes: { kind: "new" | "old"; sizeMb: string; volume: string; path: string }[]
  cpu: string
  memoryMb: string
}

/** GitHub 連携の呼び出し */
export interface GithubApi {
  /** 連携の API があるか。false の間、画面は押せない */
  available: boolean
  /** 使えるリポジトリの一覧 */
  listRepos: () => Promise<GithubRepo[]>
  /** リポジトリのフォルダの一覧 */
  listFolders: (repo: string) => Promise<GithubFolder[]>
  /** 答えから、ワークロードを作る。作ったワークロードの ID を返す */
  create: (projectId: string, source: GithubSource) => Promise<{ workloadId: string }>
}

/** まだ API が無いことを知らせるエラー */
const NOT_READY = "GitHub との連携は準備中です。"

/** 段階 3 の API ができるまでの、何もしない実装 */
export const githubApi: GithubApi = {
  available: false,
  listRepos: () => Promise.reject(new Error(NOT_READY)),
  listFolders: () => Promise.reject(new Error(NOT_READY)),
  create: () => Promise.reject(new Error(NOT_READY)),
}
