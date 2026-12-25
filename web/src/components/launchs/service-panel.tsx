import { Cable, ExternalLink, X } from 'lucide-react'
import { Link } from '@/lib/router'
import { CopyButton } from '@/components/launchs/controls'
import { Mono } from '@/components/launchs/ui'
import { buttonClass } from '@/components/ui/button'
import type { Service } from '@/lib/types'
import { cn } from '@/lib/utils'

export function ServicePanel({
  service,
  projectId,
  onClose,
}: {
  service: Service
  projectId: string
  onClose: () => void
}) {
  return (
    <>
      <header className="flex items-start gap-2.5 border-b border-line px-4 py-3">
        <span className="mt-0.5 grid size-9 shrink-0 place-items-center rounded-[10px] bg-ksvc-soft text-ksvc">
          <Cable className="size-4.5" aria-hidden />
        </span>
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
            <h2 className="truncate font-mono text-[14px] font-semibold tracking-tight">{service.name}</h2>
            <span className="inline-flex h-5 items-center rounded-full bg-success-soft px-2 text-[11px] leading-none font-medium text-success">
              利用可能
            </span>
          </div>
          <p className="mt-0.5 text-[11.5px] text-muted-foreground">同じプロジェクトの中だけの入り口</p>
        </div>
        <button
          type="button"
          onClick={onClose}
          aria-label="この窓を閉じる"
          className="-mt-0.5 -mr-1.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-subtle hover:text-foreground"
        >
          <X className="size-4" aria-hidden />
        </button>
      </header>

      <div className="scroll-thin min-h-0 flex-1 space-y-3 overflow-y-auto px-4 py-3.5">
        <section className="rounded-card border border-line bg-surface">
          <div className="border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">内部の接続先</h3>
          </div>
          <div className="px-3.5 py-2.5">
            <div className="flex items-center gap-1.5">
              <Mono className="min-w-0 flex-1 truncate text-[12.5px] text-accent">{service.address}</Mono>
              <CopyButton value={service.address} />
            </div>
            <p className="mt-1.5 text-[11.5px] text-muted-foreground tnum">
              {service.protocol} ・ ポート {service.port}
            </p>
          </div>
        </section>

        <section className="rounded-card border border-line bg-surface">
          <div className="border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">
              つながっているワークロード
            </h3>
          </div>
          <div className="space-y-2 px-3.5 py-2.5">
            <div className="flex flex-wrap items-center gap-1.5 text-[12px]">
              <span className="rounded-md bg-ksvc-soft px-1.5 py-0.5 text-[10.5px] font-medium text-ksvc">入口</span>
              <Link
                href={`/projects/${projectId}/workloads/${service.workload_id}`}
                className="font-mono text-[12px] font-medium text-foreground underline-offset-4 hover:underline"
              >
                {service.workload_name}
              </Link>
            </div>
            {service.used_by_workloads.length === 0 ? (
              <p className="text-[11.5px] leading-relaxed text-muted-foreground">
                まだ他のワークロードからは呼ばれていません。
              </p>
            ) : (
              <ul className="space-y-1">
                {service.used_by_workloads.map((use) => (
                  <li key={use.workload_id} className="flex flex-wrap items-center gap-1.5 text-[12px]">
                    <Link
                      href={`/projects/${projectId}/workloads/${use.workload_id}`}
                      className="font-mono text-[12px] font-medium text-foreground underline-offset-4 hover:underline"
                    >
                      {use.workload_name}
                    </Link>
                    <span className="text-faint" aria-hidden>
                      →
                    </span>
                    <Mono className="text-muted-foreground">{service.name}</Mono>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>

        <section className="rounded-card border border-line bg-surface">
          <div className="border-b border-line px-3.5 py-2">
            <h3 className="text-[11.5px] font-semibold tracking-wide text-muted-foreground">使っている公開 URL</h3>
          </div>
          <div className="px-3.5 py-2.5">
            {service.used_by_routes.length === 0 ? (
              <p className="text-[11.5px] text-muted-foreground">まだ公開 URL からは使われていません。</p>
            ) : (
              <ul className="space-y-1">
                {service.used_by_routes.map((use) => (
                  <li key={`${use.host}${use.path}`} className="flex items-center gap-1.5 text-[12px]">
                    <Mono className="min-w-0 truncate">{use.host}</Mono>
                    <Mono className="text-muted-foreground">{use.path}</Mono>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </div>

      <footer className="border-t border-line px-4 py-2.5">
        <Link
          href={`/projects/${projectId}/services`}
          className={cn(buttonClass('outline', 'sm'), 'w-full justify-center')}
        >
          サービス画面で開く
          <ExternalLink className="size-3.5" aria-hidden />
        </Link>
      </footer>
    </>
  )
}
