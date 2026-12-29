// 無いページ。構成図と同じ見た目で、「そのアドレスの行き先が無い」ことを描く。

import { ArrowLeft, Globe, Route as RouteIcon, Unplug } from 'lucide-react'
import { buttonClass } from '@/components/ui/button'
import { Link } from '@/lib/router'
import { cn } from '@/lib/utils'

const CARD = 'flex w-[14.375rem] items-start gap-2.5 rounded-[0.875rem] border bg-surface px-3 py-3 text-left shadow-card'

/** 図の中のカード 1 枚 */
function Node({ icon, tone, title, detail, className }: { icon: React.ReactNode; tone: string; title: string; detail: string; className?: string }) {
  return (
    <div className={cn(CARD, 'border-line', className)}>
      <span className={cn('grid size-8 shrink-0 place-items-center rounded-lg', tone)}>{icon}</span>
      <span className="min-w-0 flex-1">
        <span className="block text-[0.8125rem] font-semibold text-foreground">{title}</span>
        <span className="mt-0.5 block truncate font-mono text-[0.71875rem] text-muted-foreground" title={detail}>
          {detail}
        </span>
      </span>
    </div>
  )
}

/** カードの間の線。狭い画面では、カードが縦に並ぶので 90 度回す */
function Wire({ broken }: { broken?: boolean }) {
  return (
    <span className="grid h-14 w-14 shrink-0 place-items-center md:w-24" aria-hidden>
      <svg viewBox="0 0 96 24" className="h-6 w-14 rotate-90 overflow-visible md:w-24 md:rotate-0">
        {broken ? (
          <>
            {/* 途中で切れた線 */}
            <path d="M0,12 H36" stroke="var(--border-strong)" strokeWidth="1.5" fill="none" />
            <path d="M60,12 H96" stroke="var(--border-strong)" strokeWidth="1.5" strokeDasharray="4 5" fill="none" />
            <path d="M42,6 L54,18 M54,6 L42,18" stroke="var(--danger)" strokeWidth="2" strokeLinecap="round" fill="none" />
          </>
        ) : (
          <>
            <path d="M0,12 H96" stroke="var(--kind-route)" strokeWidth="1.5" fill="none" />
            <path d="M-4.6,-3.1 L3.4,0 L-4.6,3.1 Z" fill="var(--kind-route)" className="motion-reduce:hidden">
              <animateMotion dur="1.9s" repeatCount="indefinite" path="M4,12 H92" />
            </path>
          </>
        )}
      </svg>
    </span>
  )
}

export function NotFound() {
  const path = window.location.pathname
  return (
    <div
      className="grid min-h-[calc(100dvh-3rem)] place-items-center px-4 py-10 text-center"
      style={{ backgroundImage: 'radial-gradient(var(--border-strong) 1px, transparent 1px)', backgroundSize: '20px 20px' }}
    >
      <div className="flex flex-col items-center">
        <div className="flex flex-col items-center md:flex-row">
          <Node icon={<Globe className="size-4" aria-hidden />} tone="bg-subtle text-muted-foreground" title="インターネット" detail="あなたのアクセス" />
          <Wire />
          <Node icon={<RouteIcon className="size-4" aria-hidden />} tone="bg-kroute-soft text-kroute" title="開いたアドレス" detail={path} />
          <Wire broken />
          <Node
            icon={<Unplug className="size-4" aria-hidden />}
            tone="bg-danger-soft text-danger"
            title="行き先がありません"
            detail="404 Not Found"
            className="border-dashed border-danger"
          />
        </div>
        <h1 className="mt-10 text-[1.375rem] font-semibold text-foreground">ページが見つかりません</h1>
        <p className="mt-2 max-w-[34em] text-[0.875rem] leading-relaxed text-muted-foreground">
          アドレスが間違っているか、ページが削除された可能性があります。
        </p>
        <div className="mt-6 flex flex-wrap justify-center gap-2.5">
          <Link href="/" className={buttonClass('primary', 'md')}>
            プロジェクト一覧へ
          </Link>
          {/* 直接開いたときは戻る先が無いので、出さない */}
          {window.history.length > 1 && (
            <button type="button" className={buttonClass('outline', 'md')} onClick={() => window.history.back()}>
              <ArrowLeft className="size-4" aria-hidden />
              前の画面へ戻る
            </button>
          )}
        </div>
      </div>
    </div>
  )
}
