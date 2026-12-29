// 日時の出し方

/** 時刻(時:分:秒) */
export function clock(value: string): string {
  return new Date(value).toLocaleTimeString('ja-JP', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

/** 月日と時刻 */
export function dateTime(value: string): string {
  return new Date(value).toLocaleString('ja-JP', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** ポートの番号として使えるか */
export function portOk(value: string): boolean {
  return /^\d+$/.test(value) && Number(value) >= 1 && Number(value) <= 65535
}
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
export function envToText(env: { name: string; value: string }[]): string {
  return env.map((item) => item.name + "=" + item.value).join("\n")
}
export function workloadNameOk(value: string): boolean {
  return /^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$/.test(value)
}

/** かかった時間(ミリ秒)を、読みやすい長さにする */
export function duration(milliseconds: number): string {
  if (milliseconds >= 1000) return `${(milliseconds / 1000).toFixed(2)} 秒`
  if (milliseconds >= 10) return `${Math.round(milliseconds)} ms`
  return `${milliseconds.toFixed(1)} ms`
}
