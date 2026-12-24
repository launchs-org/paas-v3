import { GithubProgress } from "@/features/github/GithubProgress"

/** GitHub から追加したあとの、ビルド中、失敗、完了の画面 */
export default async function CodeProgressPage({ params }: { params: Promise<{ linkId: string }> }) {
  const { linkId } = await params
  return <GithubProgress linkId={linkId} />
}
