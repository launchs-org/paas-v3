// 初めて使う人への案内。このブラウザで一度だけ自動で開き、ユーザーのメニューから何度でも開ける。

import { Boxes, ChefHat, FolderGit2, GitBranch, Globe, HardDrive, LayoutTemplate, Package, Route as RouteIcon } from 'lucide-react'
import { useState } from 'react'
import { Dialog } from '@/components/launchs/dialog'
import { IntroFlow, type FlowNode } from '@/components/launchs/intro-flow'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

export const ONBOARDING_KEY = 'launchs-onboarding-seen'

const STEPS: { title: string; body: string; nodes: FlowNode[] }[] = [
  {
    title: 'まず、プロジェクトを作ります',
    body: 'プロジェクトは、アプリと、そのデータや公開 URL をまとめる箱です。作りたいもの 1 つにつき、1 つ作るのがおすすめです。',
    nodes: [{ icon: FolderGit2, tone: 'bg-subtle text-foreground', title: 'プロジェクト', note: '例: サークルの出欠アプリ' }],
  },
  {
    title: 'アプリを追加して、動かします',
    body: '動いているアプリを「ワークロード」と呼びます。作り方は 3 つから選べます。',
    nodes: [
      { icon: GitBranch, tone: 'bg-kinet-soft text-kinet', title: 'GitHub', note: '自分のコード' },
      { icon: LayoutTemplate, tone: 'bg-kvol-soft text-kvol', title: 'テンプレート', note: 'できあいのアプリ' },
      { icon: Package, tone: 'bg-kwork-soft text-kwork', title: 'イメージ', note: '公開されているもの' },
    ],
  },
  {
    title: '公開して、データを残します',
    body: '公開 URL を作ると、ブラウザから開けるようになります。消えると困るデータは、ボリュームに置きます。',
    nodes: [
      { icon: Globe, tone: 'bg-kinet-soft text-kinet', title: 'インターネット', note: '使う人' },
      { icon: RouteIcon, tone: 'bg-kroute-soft text-kroute', title: '公開 URL', note: '入り口' },
      { icon: Boxes, tone: 'bg-kwork-soft text-kwork', title: 'ワークロード', note: 'アプリ' },
      { icon: HardDrive, tone: 'bg-kvol-soft text-kvol', title: 'ボリューム', note: 'データ' },
    ],
  },
  {
    title: 'spec は、起動レシピです',
    body: 'アプリの起動のしかたは spec に保存されます。GitHub に push すると spec の新しい版ができて、アプリが入れ替わります(自動更新はオフにもできます)。',
    nodes: [
      { icon: GitBranch, tone: 'bg-kinet-soft text-kinet', title: 'push', note: 'コードを直す' },
      { icon: ChefHat, tone: 'bg-kvol-soft text-kvol', title: 'spec v2', note: '新しいレシピ' },
      { icon: Boxes, tone: 'bg-kwork-soft text-kwork', title: 'ワークロード', note: '入れ替わる' },
    ],
  },
]

export function Onboarding({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const [index, setIndex] = useState(0)
  const step = STEPS[index]
  const last = index === STEPS.length - 1

  function close(next: boolean) {
    if (next) return
    localStorage.setItem(ONBOARDING_KEY, '1')
    setIndex(0)
    onOpenChange(false)
  }

  return (
    <Dialog
      open={open}
      onOpenChange={close}
      title={step.title}
      footer={
        <div className="flex w-full items-center gap-2">
          <span className="flex gap-1.5" role="img" aria-label={`${STEPS.length} 枚中の ${index + 1} 枚目`}>
            {STEPS.map((item, position) => (
              <span key={item.title} className={cn('h-1.5 rounded-full transition-all', position === index ? 'w-5 bg-accent' : 'w-1.5 bg-line-strong')} />
            ))}
          </span>
          <span className="flex-1" />
          {index > 0 ? (
            <Button variant="ghost" onClick={() => setIndex(index - 1)}>
              戻る
            </Button>
          ) : (
            <Button variant="ghost" onClick={() => close(false)}>
              とばす
            </Button>
          )}
          <Button variant="primary" data-autofocus onClick={() => (last ? close(false) : setIndex(index + 1))}>
            {last ? 'はじめる' : '次へ'}
          </Button>
        </div>
      }
    >
      <IntroFlow nodes={step.nodes} />
      {/* 枚ごとに長さが違っても、ボタンの位置が動かないように高さをそろえる */}
      <p className="mt-4 min-h-[4.125rem] text-[0.875rem] leading-relaxed text-muted-foreground">{step.body}</p>
    </Dialog>
  )
}
