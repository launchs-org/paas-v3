import { TemplateForm } from "@/features/workloads/TemplateForm"

/** テンプレートを確かめて追加する画面 */
export default async function TemplatePage({ params }: { params: Promise<{ templateId: string }> }) {
  const { templateId } = await params
  return <TemplateForm templateId={templateId} />
}
