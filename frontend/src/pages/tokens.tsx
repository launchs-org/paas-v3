// API トークンの画面。CLI や AI から操作するための鍵を、まとめて管理する。

import { ApiTokensCard } from '@/components/launchs/api-tokens'
import { CliGuideCard } from '@/components/launchs/cli-guide'
import { PageHeader } from '@/components/launchs/ui'

export default function TokensPage() {
  return (
    <div className="mx-auto w-full max-w-[1200px] px-4 py-6 lg:px-6">
      <PageHeader title="API トークン" description="コマンドラインや AI から操作するための鍵です。使わなくなったものは、失効させてください。" />
      <div className="space-y-4">
        <ApiTokensCard />
        <CliGuideCard />
      </div>
    </div>
  )
}
