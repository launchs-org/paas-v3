// spec の画面の上に出す「spec とは」。閉じた人には、次から出さない。

import { BookOpenText, Boxes, ChefHat, GitBranch, HelpCircle, X } from 'lucide-react'
import { useState } from 'react'
import { IntroFlow } from '@/components/launchs/intro-flow'
import { Button } from '@/components/ui/button'

const CLOSED_KEY = 'launchs-spec-intro-closed'

export function SpecIntro() {
  const [closed, setClosed] = useState(() => localStorage.getItem(CLOSED_KEY) === '1')

  function change(next: boolean) {
    localStorage.setItem(CLOSED_KEY, next ? '1' : '0')
    setClosed(next)
  }

  if (closed) {
    return (
      <Button variant="ghost" size="sm" className="mb-3" onClick={() => change(false)}>
        <HelpCircle className="size-4" aria-hidden />
        spec とは?
      </Button>
    )
  }

  return (
    <section aria-label="spec とは" className="relative mb-4 rounded-card border border-accent-border bg-accent-soft/40 p-4 sm:p-5">
      <button type="button" onClick={() => change(true)} aria-label="説明を閉じる" className="absolute top-3 right-3 grid size-7 place-items-center rounded-lg text-muted-foreground hover:bg-surface">
        <X className="size-4" aria-hidden />
      </button>
      <h2 className="pr-8 text-[1rem] font-semibold">spec は、アプリの「起動レシピ」です</h2>
      <p className="mt-1 text-[0.84375rem] text-muted-foreground">どのイメージを、どう起動するかを保存したものです。レシピそのものは動きません。起動すると、ワークロードになります。</p>

      <IntroFlow
        className="mt-3"
        nodes={[
          { icon: GitBranch, tone: 'bg-kinet-soft text-kinet', title: 'コードかイメージ', note: 'GitHub の push、テンプレート、公開イメージ' },
          { icon: ChefHat, tone: 'bg-kvol-soft text-kvol', title: 'spec(レシピ)', note: '中身が変わると、版が v1、v2 と増える' },
          { icon: Boxes, tone: 'bg-kwork-soft text-kwork', title: 'ワークロード', note: '1 つの spec から、いくつでも起動できる' },
        ]}
      />

      <dl className="mt-3 grid gap-2 text-[0.8125rem] sm:grid-cols-2">
        <div className="rounded-xl border border-line bg-surface px-3 py-2.5">
          <dt className="font-semibold">spec に書くこと</dt>
          <dd className="text-muted-foreground">イメージ、起動コマンド、ポート、環境変数、設定ファイル</dd>
        </div>
        <div className="rounded-xl border border-line bg-surface px-3 py-2.5">
          <dt className="font-semibold">起動するときに決めること</dt>
          <dd className="text-muted-foreground">名前、大きさ、台数、ボリューム、公開 URL</dd>
        </div>
      </dl>
      <p className="mt-3 flex items-start gap-2 text-[0.8125rem] text-muted-foreground">
        <BookOpenText className="mt-0.5 size-4 shrink-0 text-accent" aria-hidden />
        <span>GitHub とつないだ spec は、push すると新しい版ができます。自動更新がオン(最初はオン)のワークロードは、その版に入れ替わります。</span>
      </p>
    </section>
  )
}
