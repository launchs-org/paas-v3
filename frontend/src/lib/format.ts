// 画面に出す文字の整え方

/** ISO の日時を「3 分前」のような文にする */
export function ago(iso: string | null | undefined, now: number = Date.now()): string {
  if (!iso) return ""
  const seconds = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000))
  if (seconds < 20) return "たった今"
  if (seconds < 90) return "1 分前"
  const minutes = Math.round(seconds / 60)
  if (minutes < 60) return minutes + " 分前"
  const hours = Math.round(minutes / 60)
  if (hours < 24) return hours + " 時間前"
  const days = Math.round(hours / 24)
  if (days < 30) return days + " 日前"
  return new Date(iso).toLocaleDateString("ja-JP")
}

/** 日時を「12:31:08」のような時刻にする */
export function clock(iso: string): string {
  return new Date(iso).toLocaleTimeString("ja-JP", { hour12: false })
}

/** CPU とメモリを「0.25 コア・256 MB」のような文にする */
export function sizeText(cpu: number, memoryMb: number): string {
  return cpu + " コア・" + memoryMb + " MB"
}

/** 容量(MB)を「1024 MB」のような文にする */
export function mbText(sizeMb: number): string {
  return sizeMb + " MB"
}

/** 画面に出す状態の文と、見た目の種類 */
export const STATUS_VIEW: Record<string, { label: string; kind: "running" | "progressing" | "degraded" | "stopped" }> = {
  running: { label: "稼働中", kind: "running" },
  preparing: { label: "準備中", kind: "progressing" },
  problem: { label: "問題あり", kind: "degraded" },
  stopped: { label: "停止中", kind: "stopped" },
  deleting: { label: "削除中", kind: "stopped" },
}

/** 「名前=値」の行を、環境変数の並びに直す。形の違う行があれば null */
export function parseEnvLines(text: string): { name: string; value: string }[] | null {
  const result: { name: string; value: string }[] = []
  for (const raw of text.split("\n")) {
    const line = raw.trim()
    if (!line || line.startsWith("#")) continue
    const match = /^([A-Za-z_][A-Za-z0-9_]*)=(.*)$/.exec(line)
    if (!match) return null
    result.push({ name: match[1], value: match[2] })
  }
  return result
}

/** 環境変数の並びを「名前=値」の行にする */
export function envToText(env: { name: string; value: string }[]): string {
  return env.map((item) => item.name + "=" + item.value).join("\n")
}

/** CPU が 0.05 〜 4 の数字か */
export function cpuOk(value: string): boolean {
  return /^[0-9]([.][0-9]{1,3})?$/.test(value) && Number(value) >= 0.05 && Number(value) <= 4
}

/** メモリが 64 〜 8192 の数字か */
export function memOk(value: string): boolean {
  return /^[0-9]{1,4}$/.test(value) && Number(value) >= 64 && Number(value) <= 8192
}

/** ポートが 1 〜 65535 の数字か */
export function portOk(value: string): boolean {
  return /^[0-9]{1,5}$/.test(value) && Number(value) >= 1 && Number(value) <= 65535
}

/** 絶対パス(/ で始まり、空白と : を含まない)か */
export function pathOk(value: string): boolean {
  return /^[/][^ :]+$/.test(value)
}

/** ワークロードの名前の決まりに合うか */
export function workloadNameOk(value: string): boolean {
  return /^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$/.test(value)
}

/** 公開 URL の名前の決まりに合うか */
export function hostNameOk(value: string): boolean {
  return /^[a-z0-9]([a-z0-9-]{0,57}[a-z0-9])?$/.test(value)
}

/** ワークロードの「中身」(どこから来たか)を文にする。イメージの名前から推測せず、作ったときの記録で決まる */
export function originText(workload: { image: string; database: boolean; origin: { kind: string; repository: string; template_name: string } }): string {
  if (workload.origin.kind === "template" && workload.database) return "データベース(" + workload.origin.template_name + " 用)"
  if (workload.origin.kind === "github") return "GitHub " + workload.origin.repository
  if (workload.origin.kind === "template") return "テンプレート " + workload.origin.template_name
  return workload.image
}

/** 公開 URL の名前の後ろに付ける、ランダムな 6 文字(読み間違えやすい 0 o 1 l は使わない) */
export function randomSuffix(): string {
  const letters = "abcdefghijkmnpqrstuvwxyz23456789"
  return Array.from(crypto.getRandomValues(new Uint8Array(6)), (value) => letters[value % letters.length]).join("")
}

/** 元の名前にランダムな文字を足した、公開 URL の名前。名前の上限に収まるように、元の名前は切る */
export function randomHostName(base: string, suffix: string = randomSuffix()): string {
  const head = base.toLowerCase().replace(/[^a-z0-9-]/g, "-").replace(/^-+/, "").slice(0, 32).replace(/-+$/, "")
  return (head || "app") + "-" + suffix
}
