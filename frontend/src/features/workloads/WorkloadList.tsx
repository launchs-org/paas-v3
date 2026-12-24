"use client"

// プロジェクトの中のワークロードの一覧

import Link from "next/link"
import { Terms } from "@/components/Dialog"
import { LoadFailed, Loading, StatusBadge } from "@/components/ui"
import { errorText } from "@/lib/api"
import { ago, originText } from "@/lib/format"
import { useProject, useWorkloads } from "@/lib/project"

/** ワークロードの一覧の画面 */
export function WorkloadList() {
  const { projectId, data: project } = useProject()
  const { data, error, mutate } = useWorkloads()
  const items = data?.items ?? []
  return (
    <>
      <div className="titlerow">
        <h1>ワークロード</h1>
        <span style={{ flex: 1 }} />
        <Link className="btn primary" href={"/projects/" + projectId + "/add"}>
          ＋ ワークロードを追加する
        </Link>
      </div>
      <Terms items={[{ term: "workload" }, { term: "spec" }]} />
      {project?.status === "creating" && (
        <div className="notice" role="status">
          プロジェクトを準備しています。終わるまで、ワークロードは作れません。
        </div>
      )}
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      {data && items.length === 0 && (
        <section className="card pad">
          <h2>まだ何も動いていません</h2>
          <p className="sub">自分のコードか、テンプレートから追加します。</p>
        </section>
      )}
      {data && items.length > 0 && (
        <section className="card">
          <div style={{ overflowX: "auto" }}>
            <table className="wide">
              <thead>
                <tr>
                  <th scope="col">名前</th>
                  <th scope="col">状態</th>
                  <th scope="col">公開 URL</th>
                  <th scope="col">中身</th>
                  <th scope="col">最後の反映</th>
                </tr>
              </thead>
              <tbody>
                {items.map((workload) => (
                  <tr key={workload.id}>
                    <th scope="row">
                      <Link className="link" href={"/projects/" + projectId + "/workloads/" + workload.id}>
                        {workload.name}
                      </Link>
                    </th>
                    <td>
                      <StatusBadge status={workload.status} />
                    </td>
                    <td style={{ overflowWrap: "anywhere" }}>
                      {workload.urls.length > 0 ? (
                        workload.urls.map((url) => (
                          <div key={url}>
                            <a href={url} target="_blank" rel="noopener noreferrer">
                              {url}
                            </a>
                          </div>
                        ))
                      ) : (
                        "外には公開していません"
                      )}
                    </td>
                    <td style={{ overflowWrap: "anywhere" }}>{originText(workload)}</td>
                    <td>{workload.reflected ? ago(workload.last_reflected_at) || "-" : "反映しています"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
    </>
  )
}
