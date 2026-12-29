// API トークンの画面の「コマンドラインと AI」。CLI の入れ方と、AI に任せるときの渡し方。

import { CopyButton } from '@/components/launchs/controls'
import { Card, CardHeader } from '@/components/launchs/ui'

/** コピーできる、コマンドの 1 行 */
function CommandLine({ title, command }: { title: string; command: string }) {
  return (
    <div>
      <p className="text-[0.8125rem] font-medium">{title}</p>
      <div className="mt-1 flex items-start gap-2 rounded-lg border border-line bg-inset px-3 py-2">
        <code className="min-w-0 flex-1 whitespace-pre-wrap break-all font-mono text-[0.78125rem]">{command}</code>
        <CopyButton value={command} />
      </div>
    </div>
  )
}

export function CliGuideCard() {
  const url = window.location.origin
  const instruction = `launchs コマンドで ${url} を操作してください。最初に launchs guide を読んでください。ログインしていなければ launchs login ${url} を実行し、出たリンクを私に見せてください。`
  return (
    <Card>
      <CardHeader title="コマンドラインと AI" description="ターミナルの launchs コマンドで、画面の主な操作ができます。Claude Code などの AI にも任せられます。" />
      <div className="space-y-3 px-4 pb-4 sm:px-5">
        <CommandLine title="1. 入れる(Linux と macOS)" command="curl -fsSL https://github.com/launchs-org/paas-v3/releases/latest/download/install.sh | sh" />
        <CommandLine title="2. ログインする(ブラウザで許可する画面が開くリンクが出ます)" command={`launchs login ${url}`} />
        <CommandLine title="3. AI に任せるときは、この文を渡す" command={instruction} />
        <p className="text-[0.78125rem] text-muted-foreground">
          Claude Code では <code className="font-mono">launchs skills install</code> で、使い方を覚えさせることもできます。Windows は GitHub の Releases から zip を取ってください。
        </p>
      </div>
    </Card>
  )
}
