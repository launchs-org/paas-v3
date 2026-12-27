// パイプラインの step は 1 つずつがジョブの実行なので、ジョブの画面と構成図にもジョブとして出すための読み取り。

import { useEffect, useMemo, useState } from 'react'
import useSWR from 'swr'
import { POLL_MS, useApi } from '@/api/hooks'
import { pipelineActive, pipelinesApi, type Pipeline, type PipelineRun, type PipelineRunStep } from '@/api/pipelines'

/** いま動いている実行 1 つ */
export interface RunningPipeline {
  pipelineId: string
  name: string
  run: PipelineRun
}

/**
 * プロジェクトの、実行中(順番待ち、起動中を含む)のパイプラインを返す。
 * 定義の一覧に最新の実行が付いてくるので、それだけを見る(同じ定義は同時に 1 回しか動かない)。
 */
export function useRunningPipelines(projectId: string): RunningPipeline[] {
  const { data } = useApi<{ items: Pipeline[] }>(`/projects/${projectId}/pipelines`)
  // 毎回新しい配列を返すと、構成図が描画のたびに並べ直すので、読み取りが変わったときだけ作る。
  return useMemo(
    () =>
      (data?.items ?? []).flatMap((pipeline) =>
        pipeline.last_run && pipelineActive(pipeline.last_run.state)
          ? [{ pipelineId: pipeline.id, name: pipeline.name, run: pipeline.last_run }]
          : [],
      ),
    [data],
  )
}

/** いま動いている step の位置。起動中や切り替わりの間は、次に動くものにする */
function currentStepIndex(run: PipelineRun): number {
  const running = run.steps.findIndex((step) => step.state === 'running')
  return running >= 0 ? running : Math.max(0, run.steps.findIndex((step) => step.state === 'pending'))
}

/** いま動いているジョブの名前を「パイプライン / step」の形で返す */
export function runningStepName(item: RunningPipeline): string {
  const step = item.run.steps[currentStepIndex(item.run)]
  return step ? `${item.name} / ${step.name}` : item.name
}

/** 何番目の実行の、何番目の step か */
export function pipelineProgress(run: PipelineRun): string {
  if (run.steps.length === 0) return `パイプライン #${run.number}`
  return `パイプライン #${run.number}・${currentStepIndex(run) + 1} / ${run.steps.length}`
}

export const runningPipelineHref = (projectId: string, item: RunningPipeline) =>
  `/projects/${projectId}/pipelines/${item.pipelineId}/runs/${item.run.id}`

/** かかった時間。動いている間は、今までの時間 */
export function elapsed(step: PipelineRunStep): string {
  if (!step.started_at) return ''
  const end = step.finished_at ? new Date(step.finished_at).getTime() : Date.now()
  const total = Math.max(0, Math.round((end - new Date(step.started_at).getTime()) / 1000))
  if (total < 60) return `${total} 秒`
  const minutes = Math.floor(total / 60)
  return minutes < 60 ? `${minutes} 分 ${total % 60} 秒` : `${Math.floor(minutes / 60)} 時間 ${minutes % 60} 分`
}

/** step のかかった時間。動いている間は、1 秒ごとに進める(読み取りの間隔より細かく見せるため) */
export function StepElapsed({ step, className }: { step: PipelineRunStep; className?: string }) {
  const [, setTick] = useState(0)
  const running = step.state === 'running'
  useEffect(() => {
    if (!running) return
    const timer = setInterval(() => setTick((tick) => tick + 1), 1000)
    return () => clearInterval(timer)
  }, [running])
  return <span className={className}>{elapsed(step)}</span>
}

/** step の実行 1 つ(ジョブの実行の記録に並べる) */
export interface StepJob {
  key: string
  href: string
  name: string
  number: number
  createdAt: string
  step: PipelineRunStep
}

/** プロジェクトの、始まった step をすべて返す。パイプラインごとに実行の一覧を読む */
export function useStepJobs(projectId: string): StepJob[] {
  const { data } = useSWR<StepJob[]>(
    `/api/v1/projects/${projectId}/step-jobs`,
    async () => {
      const pipelines = (await pipelinesApi.list(projectId)).items
      const lists = await Promise.all(
        pipelines.map(async (pipeline) => {
          const runs = (await pipelinesApi.runs(projectId, pipeline.id)).items
          return runs.flatMap((run) =>
            run.steps
              // まだ始まっていない step と、実行しなかった step は、ジョブになっていない。
              .filter((step) => step.state !== 'pending' && step.state !== 'skipped')
              .map((step) => ({
                key: `${run.id}/${step.name}`,
                href: runningPipelineHref(projectId, { pipelineId: pipeline.id, name: pipeline.name, run }),
                name: `${pipeline.name} / ${step.name}`,
                number: run.number,
                createdAt: step.started_at ?? run.created_at,
                step,
              })),
          )
        }),
      )
      return lists.flat()
    },
    { refreshInterval: POLL_MS },
  )
  return data ?? []
}
