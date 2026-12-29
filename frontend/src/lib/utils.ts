import { clsx, type ClassValue } from 'clsx'
import { twMerge } from 'tailwind-merge'

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

/** 0.25 → "0.25"、0.5 → "0.5"、1 → "1" */
export function formatCpu(cpu: number) {
  return Number.isInteger(cpu) ? String(cpu) : String(Math.round(cpu * 100) / 100)
}

/** 1024 → "1024 MB" */
export function formatMb(mb: number) {
  return `${mb.toLocaleString('ja-JP')} MB`
}

/** "0.25 コア・256 MB" */
export function formatSize(cpu: number, memoryMb: number) {
  return `${formatCpu(cpu)} コア・${memoryMb.toLocaleString('ja-JP')} MB`
}

/** 1536 → "1.5 GB"（グラフの軸用） */
export function formatGb(mb: number) {
  const gb = mb / 1024
  return `${Number.isInteger(gb) ? gb : gb.toFixed(1)} GB`
}

export function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export function percent(used: number, limit: number) {
  if (limit <= 0) return 100
  return Math.min(100, Math.round((used / limit) * 100))
}

/** 再現性のある疑似乱数（モックのグラフ用） */
export function seeded(seed: number) {
  let text = seed % 2147483647
  if (text <= 0) text += 2147483646
  return () => {
    text = (text * 16807) % 2147483647
    return (text - 1) / 2147483646
  }
}

export function randomSuffix(length = 6) {
  const chars = 'abcdefghjkmnpqrstuvwxyz23456789'
  let out = ''
  for (let index = 0; index < length; index++) out += chars[Math.floor(Math.random() * chars.length)]
  return out
}

/**
 * サービスの通信の種類の表示。クラスタの中の実体は TCP か UDP。
 * http は「ルートで公開できる TCP のポート」の印なので、表示は TCP にする。
 */
export function protocolLabel(protocol: string) {
  return protocol === 'udp' ? 'UDP' : 'TCP'
}

/**
 * 画面に出すイメージの名前。このサービスでビルドしたものは、置き場の中の ID ではなく版の頭だけを出す。
 * 全体の名前は、title 属性で見られるようにする。
 */
export function shortImage(image: string) {
  const [name, digest] = image.split('@sha256:')
  const version = digest ? digest.slice(0, 12) : ''
  if (/^[^/]+\/[0-9a-f]{8}-[0-9a-f-]{27}\//.test(name)) return version ? `ビルドしたイメージ ${version}` : 'ビルドしたイメージ'
  return version ? `${name}@${version}` : name
}
