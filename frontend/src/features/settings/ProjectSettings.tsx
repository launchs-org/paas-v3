"use client"

// プロジェクトの設定(見本の settings)。名前を変える API は、まだ無い

import { useRouter } from "next/navigation"
import { useDialogs } from "@/components/Dialog"
import { LoadFailed, Loading } from "@/components/ui"
import { api, errorText } from "@/lib/api"
import { useRefresh } from "@/lib/hooks"
import { useProject } from "@/lib/project"

/** 設定の画面 */
export function ProjectSettings() {
  const router = useRouter()
  const dialogs = useDialogs()
  const { projectId, data: project, error, mutate } = useProject()
  const refresh = useRefresh(projectId)
  if (error && !project) return <LoadFailed message={errorText(error)} retry={() => mutate()} />
  if (!project) return <Loading />
  return (
    <>
      <h1>設定</h1>
      <section className="card">
        <div className="cardhead">
          <h2>プロジェクト</h2>
        </div>
        <div className="cardbody">
          <label>
            プロジェクトの名前
            <input value={project.name} readOnly aria-describedby="rename-note" />
          </label>
          <p className="sub" id="rename-note">
            名前を変えることは、まだできません。ワークロードごとの CPU とメモリや環境変数は、ワークロードの画面で変えます。
          </p>
        </div>
      </section>
      <section className="card">
        <div className="cardhead">
          <h2>プロジェクトを削除する</h2>
        </div>
        <div className="cardbody">
          <p className="sub">中のワークロード、ボリューム(データも)、サービス、ルートが、すべて消えます。元には戻せません。</p>
          <div>
            <button
              className="btn danger"
              disabled={project.status === "deleting"}
              onClick={async () => {
                const ok = await dialogs.confirm({
                  title: "「" + project.name + "」を削除しますか?",
                  body: "中のワークロード、ボリューム(データも)、サービス、ルートが、すべて消えます。元には戻せません。",
                  label: "削除する",
                })
                if (!ok) return
                try {
                  await api.del("/projects/" + projectId)
                  await refresh()
                  router.push("/")
                } catch (caught) {
                  await dialogs.alert("削除できませんでした", errorText(caught))
                }
              }}
            >
              {project.status === "deleting" ? "削除しています" : "プロジェクトを削除する"}
            </button>
          </div>
        </div>
      </section>
    </>
  )
}
