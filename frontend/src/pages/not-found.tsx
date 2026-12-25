// 無いページ

import { Link } from '@/lib/router'

export function NotFound() {
  return (
    <div className="grid min-h-[50vh] place-items-center p-6 text-center">
      <div>
        <p className="font-semibold">ページが見つかりません。</p>
        <Link href="/" className="text-accent underline">
          プロジェクト一覧へ
        </Link>
      </div>
    </div>
  )
}
