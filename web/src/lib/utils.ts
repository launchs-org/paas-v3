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
  let s = seed % 2147483647
  if (s <= 0) s += 2147483646
  return () => {
    s = (s * 16807) % 2147483647
    return (s - 1) / 2147483646
  }
}

export function randomSuffix(length = 6) {
  const chars = 'abcdefghjkmnpqrstuvwxyz23456789'
  let out = ''
  for (let i = 0; i < length; i++) out += chars[Math.floor(Math.random() * chars.length)]
  return out
}
