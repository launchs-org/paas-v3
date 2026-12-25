import {
  Activity,
  ArrowLeft,
  ChartLine,
  Database,
  FileText,
  Gauge,
  GitBranch,
  Lock,
  Newspaper,
  NotebookPen,
  PenLine,
  Search,
  SquareTerminal,
  Workflow,
  Zap,
} from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import { Segmented, TermLink } from '@/components/launchs/controls'
import { Card, PageHeader, inputClass } from '@/components/launchs/ui'
import { buttonClass } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, TEMPLATE_CATEGORIES, templates } from '@/lib/mock'
import { cn } from '@/lib/utils'

const ICONS: Record<string, React.ComponentType<{ className?: string }>> = {
  PenLine,
  Newspaper,
  FileText,
  Workflow,
  NotebookPen,
  Lock,
  Database,
  Zap,
  Activity,
  ChartLine,
  Gauge,
  GitBranch,
  SquareTerminal,
}

export default function AddPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const [category, setCategory] = useState('すべて')
  const [query, setQuery] = useState('')

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return templates.filter((t) => {
      if (category !== 'すべて' && t.category !== category) return false
      if (q && !`${t.name} ${t.description} ${t.category}`.toLowerCase().includes(q)) return false
      return true
    })
  }, [category, query])

  return (
    <div className="mx-auto w-full max-w-[1400px] px-4 py-6 lg:px-6">
      <Link
        href={`/projects/${projectId}/workloads`}
        className="mb-3 inline-flex items-center gap-1 text-[12.5px] font-medium text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-3.5" aria-hidden />
        ワークロードの一覧
      </Link>

      <PageHeader
        title="ワークロードを追加する"
        description="自分のコードから、イメージの名前から、またはテンプレートから追加できます。どれを選んでも、あとから設定は変えられます。"
      />

      <div className="mb-6 grid gap-3 md:grid-cols-2">
        <Card className="flex flex-col p-4">
          <h2 className="text-[14px] font-semibold tracking-tight">自分のコード</h2>
          <p className="mt-1 flex-1 text-[12.5px] leading-relaxed text-muted-foreground">
            GitHub のリポジトリを選びます。Dockerfile があればそのまま使え、無くてもおまかせ（Railpack）で組み立てます。push のたびに新しい版にできます。
          </p>
          <div className="mt-3">
            <Link href={`/projects/${projectId}/add/code`} className={buttonClass('primary', 'md')}>
              リポジトリを選ぶ
            </Link>
          </div>
        </Card>
        <Card className="flex flex-col p-4">
          <h2 className="text-[14px] font-semibold tracking-tight">イメージの名前から</h2>
          <p className="mt-1 flex-1 text-[12.5px] leading-relaxed text-muted-foreground">
            Docker Hub などに置いてあるイメージの名前を入れて、そのまま起動します。ビルドはしません。
          </p>
          <div className="mt-3">
            <Link href={`/projects/${projectId}/add/image`} className={buttonClass('outline', 'md')}>
              イメージを入れる
            </Link>
          </div>
        </Card>
      </div>

      <div className="mb-3">
        <h2 className="text-[16px] font-semibold tracking-tight">テンプレート</h2>
        <p className="mt-1 max-w-2xl text-[13px] leading-relaxed text-muted-foreground">
          よく使う道具やデータベースを、すぐ使える形で作ります。ワークロード・ボリューム・公開 URL を、まとめて用意します。
        </p>
        <div className="mt-1.5">
          <TermLink term="ワークロード" />
        </div>
      </div>

      <div className="mb-4 flex flex-wrap items-center gap-2">
        <div className="no-scrollbar flex items-center gap-1.5 overflow-x-auto">
          {TEMPLATE_CATEGORIES.map((item) => (
            <button
              key={item}
              type="button"
              aria-pressed={category === item}
              onClick={() => setCategory(item)}
              className={cn(
                'h-7 shrink-0 rounded-full border px-3 text-[12.5px] font-medium whitespace-nowrap transition-colors',
                category === item ? 'border-foreground bg-foreground text-background' : 'border-line bg-surface text-muted-foreground hover:text-foreground',
              )}
            >
              {item}
            </button>
          ))}
        </div>
      </div>

      <div className="relative mb-4 sm:max-w-sm">
        <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
        <input
          type="search"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="名前や、やりたいことで探す"
          aria-label="テンプレートを名前ややりたいことで探す"
          className={cn(inputClass, 'pl-8')}
        />
      </div>

      {filtered.length === 0 ? (
        <p className="rounded-card border border-dashed border-line bg-inset px-4 py-10 text-center text-[13px] text-muted-foreground">
          見つかりませんでした。言葉を短くするか、「すべて」を選んでください。
        </p>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {filtered.map((template) => {
            const Icon = ICONS[template.icon] ?? FileText
            return (
              <li key={template.id}>
                <Link
                  href={`/projects/${projectId}/add/template/${template.id}`}
                  className="group flex h-full flex-col rounded-card border border-line bg-surface p-4 shadow-card transition-colors hover:border-line-strong"
                >
                  <span className="flex items-start gap-3">
                    <span className="grid size-9 shrink-0 place-items-center rounded-[10px] bg-kwork-soft text-kwork">
                      <Icon className="size-4" aria-hidden />
                    </span>
                    <span className="min-w-0">
                      <span className="block text-[13.5px] font-semibold tracking-tight">{template.name}</span>
                      <span className="mt-0.5 block text-[11.5px] text-muted-foreground">
                        {template.category} · v{template.version}
                      </span>
                    </span>
                  </span>
                  <span className="mt-2.5 flex-1 text-[12.5px] leading-relaxed text-muted-foreground text-pretty">{template.description}</span>
                  <span className="mt-3 flex items-center gap-2 text-[11.5px] text-muted-foreground tnum">
                    ワークロード {template.summary.workloads} ・ ボリューム {template.summary.volumes} ・ 公開 URL {template.summary.routes}
                  </span>
                </Link>
              </li>
            )
          })}
        </ul>
      )}
    </div>
  )
}
