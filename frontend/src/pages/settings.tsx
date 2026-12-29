import { useParams, useRouter } from '@/lib/router'
import { useState } from 'react'
import { api, errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import type { Project } from '@/api/types'
import { Field } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import { ImageUsageCard } from '@/components/launchs/image-usage'
import { Callout, Card, CardHeader, PageHeader, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

export default function ProjectSettingsPage() {
  const projectId = useParams<{ id: string }>().id as string
  const router = useRouter()
  const refresh = useRefresh(projectId)
  const { data: project, error: loadError } = useApi<Project>(`/projects/${projectId}`)

  const [input, setInput] = useState<string | null>(null)
  const [touched, setTouched] = useState(false)
  const [saved, setSaved] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [failure, setFailure] = useState('')

  if (!project) {
    return (
      <p role="status" className="py-16 text-center text-[0.875rem] text-muted-foreground">
        {loadError ? errorText(loadError) : '読み込んでいます...'}
      </p>
    )
  }
  const name = input ?? project.name
  const savedName = project.name
  const deleting = project.status === 'deleting'
  const trimmed = name.trim()
  const error = trimmed === '' ? '名前を入れてください。' : trimmed.length > 40 ? '名前は 40 文字までにしてください。' : ''

  async function rename() {
    setTouched(true)
    setFailure('')
    if (error) return
    try {
      await api.patch(`/projects/${projectId}`, { name: trimmed })
      await refresh()
      setInput(null)
      setSaved(true)
    } catch (caught) {
      setFailure(errorText(caught))
    }
  }

  async function remove() {
    setFailure('')
    try {
      await api.del(`/projects/${projectId}`)
      await refresh()
      router.push('/')
    } catch (caught) {
      setFailure(errorText(caught))
    }
  }

  return (
    <div className="mx-auto w-full max-w-[68.75rem] px-4 py-6 lg:px-6">
      <PageHeader title="設定" description="このプロジェクトの名前や、削除についての設定です。" />

      <div className="space-y-4">
        <Card>
          <CardHeader title="プロジェクト" description="構成図や一覧の見出しに出る名前です。" />
          <form
            className="px-4 pb-4 sm:px-5"
            onSubmit={(event) => {
              event.preventDefault()
              rename()
            }}
          >
            <Field
              label="名前"
              htmlFor="project-rename"
              error={(touched ? error : '') || failure}
              hint="名前を変えても、ワークロードや公開 URL はそのままです。"
            >
              <div className="flex flex-wrap items-start gap-2">
                <input
                  id="project-rename"
                  value={name}
                  onChange={(event) => {
                    setInput(event.target.value)
                    setSaved(false)
                  }}
                  aria-invalid={Boolean(touched && error) || undefined}
                  className={cn(inputClass, 'min-w-[13.75rem] flex-1')}
                />
                <Button type="submit" variant="primary" size="md" disabled={trimmed === savedName}>
                  名前を変える
                </Button>
              </div>
            </Field>
            {saved && (
              <p className="mt-2 flex items-center gap-1.5 text-[0.84375rem] text-success" role="status">
                名前を変更しました。（{savedName}）
              </p>
            )}
          </form>
        </Card>

        <ImageUsageCard projectId={projectId} />

        <Card className="border-danger-border">
          <CardHeader
            title="プロジェクトを削除する"
            description="プロジェクトの中の、ワークロード・ボリューム・公開 URL・ルート・ジョブが、ぜんぶなくなります。元には戻せません。"
          />
          <div className="flex flex-wrap items-center gap-2 px-4 pb-4 sm:px-5">
            <Button
              variant="danger"
              size="md"
              disabled={deleting}
              onClick={() => setDeleteOpen(true)}
            >
              {deleting ? '削除しています' : 'プロジェクトを削除する'}
            </Button>
            {deleting && (
              <span className="text-[0.84375rem] text-muted-foreground">削除が完了すると、プロジェクトの一覧へ戻ります。</span>
            )}
          </div>
        </Card>

        <Callout tone="neutral">
          公開 URL だけを消したいときは、ルートの画面から消せます。プロジェクト全体は残ります。
        </Callout>
      </div>

      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title={`「${savedName}」を削除しますか？`}
        confirmLabel="削除する"
        onConfirm={() => void remove()}
      >
        このプロジェクトの中の、ワークロード・ボリューム・公開 URL・ルート・ジョブが、ぜんぶなくなります。元には戻せません。
      </ConfirmDialog>
    </div>
  )
}
