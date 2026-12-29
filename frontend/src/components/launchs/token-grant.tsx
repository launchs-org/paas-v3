// API トークンの中身(権限、対象、期限)の入力。画面の発行と、CLI の認可ページで同じものを使う。

import { useState } from 'react'
import { useProjects } from '@/api/session'
import type { TokenGrant, TokenScope } from '@/api/tokens'
import { Field, Segmented } from '@/components/launchs/controls'

export const EXPIRY_OPTIONS = [
  { value: '30', label: '30 日' },
  { value: '90', label: '90 日' },
  { value: '365', label: '1 年' },
  { value: '0', label: '無期限' },
] as const

export const SCOPE_LABEL: Record<TokenScope, string> = { write: '全ての操作', read: '読み取り専用' }

/** 入力の途中の状態を持ち、送る形(grant)と、送れるか(ready)を返す */
export function useTokenGrant() {
  const [scope, setScope] = useState<TokenScope>('write')
  const [days, setDays] = useState<(typeof EXPIRY_OPTIONS)[number]['value']>('90')
  const [limited, setLimited] = useState(false)
  const [projectIds, setProjectIds] = useState<string[]>([])
  const grant: TokenGrant = { scope, project_ids: limited ? projectIds : [], expires_in_days: Number(days) }
  // 「選んだものだけ」で何も選ばないと、全部が対象になってしまうので、送らせない。
  const ready = !limited || projectIds.length > 0
  return { grant, ready, scope, setScope, days, setDays, limited, setLimited, projectIds, setProjectIds }
}

export function TokenGrantFields({ state }: { state: ReturnType<typeof useTokenGrant> }) {
  const { data: projects } = useProjects()
  const toggle = (id: string) =>
    state.setProjectIds(state.projectIds.includes(id) ? state.projectIds.filter((item) => item !== id) : [...state.projectIds, id])
  return (
    <div className="space-y-4">
      <Field
        label="権限"
        hint={
          state.scope === 'write'
            ? '作成、変更、削除まで、画面と同じ操作ができます(トークンの発行、パスワード、管理者の操作は除きます)。'
            : '一覧、状態、ログを見るだけです。環境変数などの秘密の値は見られません。'
        }
      >
        <Segmented
          ariaLabel="権限"
          value={state.scope}
          onChange={state.setScope}
          options={[
            { value: 'write', label: SCOPE_LABEL.write },
            { value: 'read', label: SCOPE_LABEL.read },
          ]}
        />
      </Field>
      <Field label="対象のプロジェクト" error={state.ready ? undefined : '1 つ以上選んでください。'}>
        <Segmented
          ariaLabel="対象のプロジェクト"
          value={state.limited ? 'some' : 'all'}
          onChange={(value) => state.setLimited(value === 'some')}
          options={[
            { value: 'all', label: 'すべて' },
            { value: 'some', label: '選んだものだけ' },
          ]}
        />
        {state.limited && (
          <div className="mt-2 max-h-40 space-y-1 overflow-y-auto rounded-lg border border-line px-3 py-2">
            {(projects?.items ?? []).map((project) => (
              <label key={project.id} className="flex items-center gap-2 text-[0.84375rem]">
                <input type="checkbox" checked={state.projectIds.includes(project.id)} onChange={() => toggle(project.id)} />
                <span className="truncate">{project.name}</span>
              </label>
            ))}
          </div>
        )}
      </Field>
      <Field label="有効期限" hint={state.days === '0' ? '失効させるまで使えます。使わなくなったら、失効させてください。' : undefined}>
        <Segmented ariaLabel="有効期限" value={state.days} onChange={state.setDays} options={[...EXPIRY_OPTIONS]} />
      </Field>
    </div>
  )
}
