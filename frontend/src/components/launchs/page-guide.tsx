// 各画面の見出しの下に出す「これは何か」。閉じた人には、次から小さなボタンだけを出す。

import { HelpCircle, Lightbulb, X } from 'lucide-react'
import { useState } from 'react'
import { Button } from '@/components/ui/button'

const GUIDES = {
  topology: {
    title: '構成図は、アプリのつながりを見る画面です',
    what: 'インターネットからの通信が、どのアプリに届き、どのデータを使うかを線で表します。箱を押すと、中身や設定を開けます。',
    example: '公開 URL → サービス → ワークロード → ボリューム の順に、左から右へ並びます。',
  },
  workloads: {
    title: 'ワークロードは、動いているアプリ 1 つ分です',
    what: '開くと、停止と再起動、台数と大きさの変更、ログの確認ができます。',
    example: 'Web サイト、API、データベースは、それぞれ別のワークロードです。',
  },
  services: {
    title: 'サービスは、アプリ同士が名前で呼び合うための入り口です',
    what: '同じプロジェクトの中からだけ届きます。インターネットから開けるようにするには、ルートを作ります。',
    example: 'API から「db:5432」のように、名前とポートでデータベースにつなぎます。',
  },
  routes: {
    title: 'ルートは、インターネットからアプリを開くための公開 URL です',
    what: 'URL のパスごとに、どのワークロードのどのポートへ届けるかを決めます。',
    example: '「/」は Web へ、「/api」は API へ届ける、といった分け方ができます。',
  },
  volumes: {
    title: 'ボリュームは、消えないデータの置き場所です',
    what: 'アプリは作り直すと中身が消えます。残したいデータはボリュームに置き、ワークロードのパスにつないで(マウントして)使います。',
    example: 'アップロードされた画像や、データベースのデータを置きます。',
  },
  jobs: {
    title: 'ジョブは、終わったら止まる仕事です',
    what: '一度だけ動かすことも、決まった時刻に繰り返すこともできます。常に動かすアプリは、ワークロードにします。',
    example: '「毎朝 7 時に、昨日の分を集計する」「データベースの形を更新する」など。',
  },
  pipelines: {
    title: 'パイプラインは、仕事を順番につなげたものです',
    what: '前の step が成功したら、次の step を始めます。途中で失敗したら、そこで止まります。',
    example: 'テストを動かす → ビルドする → データベースを更新する、といった流れです。',
  },
  metrics: {
    title: 'メトリクスは、アプリが使っている量の記録です',
    what: 'CPU、メモリ、通信の量を、時間の流れで見られます。値は、動いている全部の台の合計です。',
    example: 'メモリが上限の近くに張り付いていたら、大きさを増やすことを考えます。',
  },
  logs: {
    title: 'ログは、アプリが書き出した記録です',
    what: 'ワークロードを選ぶと、その中の Pod(動いている 1 台ずつ)でも絞れます。画面は直近 24 時間、「書き出す」は直近 7 日分です。',
    example: 'アプリが起動しないときは、まずここで最後の数行を見ます。',
  },
}

export type GuideKey = keyof typeof GUIDES

export function PageGuide({ page }: { page: GuideKey }) {
  const storageKey = `launchs-guide-closed-${page}`
  const [closed, setClosed] = useState(() => localStorage.getItem(storageKey) === '1')
  const guide = GUIDES[page]

  function change(next: boolean) {
    localStorage.setItem(storageKey, next ? '1' : '0')
    setClosed(next)
  }

  if (closed) {
    return (
      <Button variant="ghost" size="sm" className="mt-2 self-start" onClick={() => change(false)}>
        <HelpCircle className="size-4" aria-hidden />
        この画面の説明
      </Button>
    )
  }

  return (
    <section aria-label="この画面の説明" className="mt-3 flex items-start gap-3 rounded-card border border-accent-border bg-accent-soft/40 px-4 py-3">
      <Lightbulb className="mt-0.5 size-4.5 shrink-0 text-accent" aria-hidden />
      <div className="min-w-0 flex-1 text-[0.84375rem] leading-relaxed">
        <h2 className="font-semibold text-foreground">{guide.title}</h2>
        <p className="text-muted-foreground">{guide.what}</p>
        <p className="text-muted-foreground">例: {guide.example}</p>
      </div>
      <button type="button" onClick={() => change(true)} aria-label="説明を閉じる" className="grid size-7 shrink-0 place-items-center rounded-lg text-muted-foreground hover:bg-surface">
        <X className="size-4" aria-hidden />
      </button>
    </section>
  )
}
