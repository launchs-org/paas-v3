"use client"

// いま開いているプロジェクトを知るための読み取り

import { useParams } from "next/navigation"
import { useApi } from "./hooks"
import type { Project, Workload } from "./types"

/** URL の中のプロジェクトの ID を返す */
export function useProjectId(): string {
  const params = useParams<{ projectId: string }>()
  return params.projectId
}

/** 開いているプロジェクト 1 つを読む */
export function useProject() {
  const projectId = useProjectId()
  return { projectId, ...useApi<Project>("/projects/" + projectId, { refreshInterval: 5000 }) }
}

/** 開いているプロジェクトのワークロードの一覧を読む */
export function useWorkloads() {
  const projectId = useProjectId()
  return { projectId, ...useApi<{ items: Workload[] }>("/projects/" + projectId + "/workloads") }
}
