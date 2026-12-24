// 管理者の API を呼ぶ所は、このファイルだけ。
// 段階 4 の backend の API ができるまでは、`available` を false にして、画面は「準備中」と書いて押せないようにする。
// つなぐときは、このファイルの中身だけを本物の呼び出しに変える(画面の部品は変えない)。

/** 管理者の画面のタブ */
export interface AdminTab {
  key: string
  label: string
  /** 表の列の見出し */
  columns: string[]
  /** この一覧に出せる操作の名前(ユーザーの BAN など) */
  actions: string[]
}

/** 表の 1 行。id は操作の相手を指し、cells は列の順の文字 */
export interface AdminRow {
  id: string
  cells: string[]
}

/** タブの一覧(v2 の管理者のページのうち、アクセスログ以外) */
export const ADMIN_TABS: AdminTab[] = [
  { key: "overview", label: "概要", columns: ["項目", "数"], actions: [] },
  { key: "users", label: "ユーザー", columns: ["ユーザー名", "役割", "状態", "登録した日"], actions: ["BAN する", "BAN を解く", "パスワードを一時発行する", "管理者にする", "管理者を外す"] },
  { key: "invitations", label: "招待", columns: ["招待コード", "状態", "作った日", "使った人"], actions: ["招待コードを作る", "取り消す"] },
  { key: "logins", label: "ログイン履歴", columns: ["いつ", "ユーザー名", "結果", "IP"], actions: [] },
  { key: "workloads", label: "ワークロード", columns: ["ユーザー", "プロジェクト", "ワークロード", "状態"], actions: [] },
  { key: "limits", label: "上限", columns: ["ユーザー", "プロジェクト", "ワークロード", "ボリューム"], actions: ["上限を変える"] },
  { key: "ips", label: "IP のブロック", columns: ["IP", "理由", "いつから"], actions: ["ブロックする", "解く"] },
  { key: "audit", label: "監査ログ", columns: ["いつ", "操作した人", "操作", "相手"], actions: [] },
]

/** 管理者の呼び出し */
export interface AdminApi {
  /** 管理者の API があるか。false の間、画面は押せない */
  available: boolean
  /** タブごとの一覧 */
  list: (tab: string) => Promise<AdminRow[]>
  /** 一覧の操作(相手の id を渡す) */
  act: (tab: string, action: string, id: string) => Promise<void>
}

/** まだ API が無いことを知らせるエラー */
const NOT_READY = "管理者の画面は準備中です。"

/** 段階 4 の API ができるまでの、何もしない実装 */
export const adminApi: AdminApi = {
  available: false,
  list: () => Promise.reject(new Error(NOT_READY)),
  act: () => Promise.reject(new Error(NOT_READY)),
}
