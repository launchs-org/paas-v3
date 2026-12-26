// リポジトリからのビルドの API を呼ぶ所は、このファイルだけ(backend の /projects/{id}/builds)。

import { api } from "@/api/client"
import type { PortInput } from "@/components/launchs/ports-editor"
import type { PipelineRun } from "@/api/pipelines"

/** 組み立て方 */
export type BuildMethod = "dockerfile" | "railpack"

/** ビルドの登録。id は、組み込みのパイプラインの id と同じ */
export interface Build {
  id: string
  name: string
  repository: string
  branch: string
  context: string
  method: BuildMethod
  dockerfile: string
  ports: PortInput[]
  publish: boolean
  alias: string
  spec_id: string
  publish_error: string
}

/** 一覧。available は、この PaaS でビルドが使えるか */
export interface BuildList {
  available: boolean
  items: Build[]
}

/** 登録の入力 */
export interface BuildInput {
  name: string
  url: string
  branch: string
  context: string
  method: BuildMethod
  dockerfile: string
  ports: PortInput[]
  publish: boolean
  alias: string
}

/** ビルドの呼び出し */
export const buildsApi = {
  /** 登録して、すぐ 1 回ビルドする */
  create: (projectId: string, input: BuildInput) => api.post<{ build: Build; run: PipelineRun }>("/projects/" + projectId + "/builds", input),
  /** 登録を解除する(作った spec と、動いているものは残る) */
  remove: (projectId: string, buildId: string) => api.del("/projects/" + projectId + "/builds/" + buildId),
}
