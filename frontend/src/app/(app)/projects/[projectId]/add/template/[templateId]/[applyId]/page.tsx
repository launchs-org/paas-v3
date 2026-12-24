import { TemplateProgress } from "@/features/workloads/TemplateProgress"

/** テンプレートの準備の進み具合と、終わった画面 */
export default async function TemplateProgressPage({ params }: { params: Promise<{ templateId: string; applyId: string }> }) {
  const { templateId, applyId } = await params
  return <TemplateProgress templateId={templateId} applyId={applyId} />
}
