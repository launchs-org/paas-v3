// 日時の出し方

/** 時刻(時:分:秒) */
export function clock(value: string): string {
  return new Date(value).toLocaleTimeString('ja-JP', { hour12: false })
}

/** 月日と時刻 */
export function dateTime(value: string): string {
  return new Date(value).toLocaleString('ja-JP', { month: 'numeric', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** ポートの番号として使えるか */
export function portOk(value: string): boolean {
  return /^\d+$/.test(value) && Number(value) >= 1 && Number(value) <= 65535
}
