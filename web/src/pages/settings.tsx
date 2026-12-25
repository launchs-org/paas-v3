import { useParams, useRouter } from '@/lib/router'
import { useState } from 'react'
import { Field } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import { Callout, Card, CardHeader, FieldError, PageHeader, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, getProject } from '@/lib/mock'
import { cn } from '@/lib/utils'

export default function ProjectSettingsPage() {
  const params = useParams<{ id: string }>()
  const router = useRouter()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const project = getProject(projectId)

  const [name, setName] = useState(project.name)
  const [savedName, setSavedName] = useState(project.name)
  const [touched, setTouched] = useState(false)
  const [saved, setSaved] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [deleting, setDeleting] = useState(project.status === 'deleting')

  const trimmed = name.trim()
  const error = trimmed === '' ? '名前を入れてください。' : trimmed.length > 40 ? '名前は 40 文字までにしてください。' : ''

  function rename() {
    setTouched(true)
    if (error) return
    setSavedName(trimmed)
    setSaved(false)
  }

  return (
    <div className="mx-auto w-full max-w-[1100px] px-4 py-6 lg:px-6">
      <PageHeader title="設定" description="このプロジェクトの名前や、削除についての設定です。" />

      <div className="space-y-4">
        <Card>
          <CardHeader title="プロジェクト" description="構成図や一覧の見出しに出る名前です。" />
          <form
            className="px-4 pb-4 sm:px-5"
            onSubmit={(e) => {
              e.preventDefault()
              rename()
            }}
          >
            <Field
              label="名前"
              htmlFor="project-rename"
              error={touched ? error : ''}
              hint="名前を変えても、ワークロードや公開 URL はそのままです。"
            >
              <div className="flex flex-wrap items-start gap-2">
                <input
                  id="project-rename"
                  value={name}
                  onChange={(e) => {
                    setName(e.target.value)
                    setSaved(false)
                  }}
                  aria-invalid={Boolean(touched && error) || undefined}
                  className={cn(inputClass, 'min-w-[220px] flex-1')}
                />
                <Button type="submit" variant="primary" size="md" disabled={trimmed === savedName}>
                  名前を変える
                </Button>
              </div>
            </Field>
            {saved && (
              <p className="mt-2 flex items-center gap-1.5 text-[12.5px] text-success" role="status">
                名前を変えました。（{savedName}）
              </p>
            )}
          </form>
        </Card>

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
              <span className="text-[12.5px] text-muted-foreground">削除が終わると、プロジェクトの一覧へ戻ります。</span>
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
        onConfirm={() => {
          setDeleting(true)
          window.setTimeout(() => router.push('/'), 2200)
        }}
      >
        このプロジェクトの中の、ワークロード・ボリューム・公開 URL・ルート・ジョブが、ぜんぶなくなります。元には戻せません。
      </ConfirmDialog>
    </div>
  )
}
