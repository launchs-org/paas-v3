// spec の版の表示。ワークロード側(適用、自動更新、上書き)と、spec 側(版の一覧)。
import { protocolLabel, shortImage } from '@/lib/utils'
import { useState } from 'react'
import { api, errorText } from '@/api/client'
import { useApi } from '@/api/hooks'
import type { SpecTemplate, SpecVersion, WorkloadSpecState } from '@/api/specs'
import { ago } from '@/lib/format'
import { Link } from '@/lib/router'
import { Toggle } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog } from '@/components/launchs/dialog'
import { Callout, LoadingBlock, Mono } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'

/** 版の中身を 1 行ずつにする(差分の表示用) */
function lines(version: SpecVersion): string[] {
  return [
    `イメージ ${shortImage(version.image)}`,
    ...(version.command.length + version.args.length > 0 ? [`コマンド ${[...version.command, ...version.args].join(' ')}`] : []),
    ...version.ports.map((port) => `ポート ${port.name} ${port.port}/${protocolLabel(port.protocol)}`),
    ...version.env_names.map((name) => `環境変数 ${name}`),
    ...version.file_paths.map((path) => `設定ファイル ${path}`),
  ]
}

/** 適用している版から、最新の版で変わるもの。環境変数と設定ファイルの値の変更は、名前だけでは分からない */
function Difference({ before, after }: { before: SpecVersion; after: SpecVersion }) {
  const old = lines(before)
  const next = lines(after)
  const removed = old.filter((line) => !next.includes(line))
  const added = next.filter((line) => !old.includes(line))
  if (removed.length + added.length === 0) return <p className="text-muted-foreground">環境変数か設定ファイルの値が変わっています。</p>
  return (
    <ul className="space-y-0.5 font-mono text-[0.75rem] break-all">
      {removed.map((line) => (
        <li key={`-${line}`} className="text-danger">- {line}</li>
      ))}
      {added.map((line) => (
        <li key={`+${line}`} className="text-success">+ {line}</li>
      ))}
    </ul>
  )
}

/** ワークロードの画面の「spec の版」 */
export function WorkloadSpecCard({ projectId, workloadId, onChanged }: { projectId: string; workloadId: string; onChanged: () => void }) {
  const path = `/projects/${projectId}/workloads/${workloadId}/spec`
  const { data: state, error, mutate } = useApi<WorkloadSpecState>(path)
  const { data: versions } = useApi<{ items: SpecVersion[] }>(state ? `/projects/${projectId}/specs/${state.spec_id}/versions` : null)
  const [confirm, setConfirm] = useState<'apply' | 'reset' | null>(null)
  const [busy, setBusy] = useState(false)
  const [failure, setFailure] = useState('')

  if (error) return <p className="text-[0.84375rem] text-muted-foreground">spec を使っていません。</p>
  if (!state) return <LoadingBlock />

  const behind = state.latest_version > state.applied_version
  const applied = versions?.items.find((version) => version.version === state.applied_version)
  const latest = versions?.items.find((version) => version.version === state.latest_version)
  const overridden = [
    ...state.overrides.env.map((name) => `環境変数 ${name}`),
    ...state.overrides.files.map((file) => `設定ファイル ${file}`),
    ...state.overrides.ports.map((port) => `ポート ${port}`),
    ...(state.overrides.command ? ['コマンド'] : []),
    ...(state.overrides.health_check ? ['ヘルスチェック'] : []),
  ]

  async function run(action: () => Promise<unknown>) {
    setBusy(true)
    setFailure('')
    try {
      await action()
    } catch (problem) {
      setFailure(errorText(problem))
    } finally {
      setBusy(false)
      void mutate()
      onChanged()
    }
  }

  const apply = (reset: boolean) =>
    run(() => api.post(`/projects/${projectId}/specs/${state.spec_id}/apply`, { workload_id: workloadId, version: reset ? state.applied_version : 0, reset }))

  return (
    <div className="space-y-2.5 rounded-xl border border-line bg-surface px-3 py-3 text-[0.84375rem]">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p>
          <Link href={`/projects/${projectId}/specs`} className="font-mono text-accent underline-offset-4 hover:underline">
            {state.spec_name}
          </Link>{' '}
          <span className="font-semibold tnum">v{state.applied_version}</span>
          <span className="ml-1.5 text-muted-foreground tnum">(最新 v{state.latest_version})</span>
        </p>
        <label className="flex items-center gap-2 text-[0.78125rem]">
          自動更新
          <Toggle
            checked={state.auto_update}
            disabled={busy}
            label="自動更新"
            onChange={(enabled: boolean) => void run(() => api.put(`${path}/auto-update`, { enabled }))}
          />
        </label>
      </div>

      {state.failed_version > 0 && (
        <Callout tone="danger">v{state.failed_version} は起動に失敗したので、前の版に戻しました。次の版ができると、もう一度更新します。</Callout>
      )}

      {behind && (
        <div className="space-y-2 rounded-lg border border-accent-border bg-accent-soft/50 px-3 py-2.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="font-medium">新しい版があります(v{state.latest_version})</p>
            <Button size="xs" disabled={busy} onClick={() => setConfirm('apply')}>
              この版を適用
            </Button>
          </div>
          {applied && latest && <Difference before={applied} after={latest} />}
        </div>
      )}

      {overridden.length > 0 && (
        <div>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-muted-foreground">このワークロードで上書き中(版を替えても残ります)</p>
            <Button size="xs" variant="outline" disabled={busy} onClick={() => setConfirm('reset')}>
              spec の値に戻す
            </Button>
          </div>
          <p className="mt-1 font-mono text-[0.75rem] break-all">{overridden.join('、')}</p>
        </div>
      )}

      {busy && <p className="text-muted-foreground">適用しています。この操作には時間がかかります。</p>}
      {failure && <p className="text-danger">{failure}</p>}

      <ConfirmDialog
        open={confirm !== null}
        onOpenChange={(open) => !open && setConfirm(null)}
        title={confirm === 'reset' ? 'spec の値に戻しますか?' : `v${state.latest_version} を適用しますか?`}
        confirmLabel={confirm === 'reset' ? '戻す' : '適用する'}
        tone="primary"
        onConfirm={() => void apply(confirm === 'reset')}
      >
        {confirm === 'reset'
          ? `上書きを捨てて、v${state.applied_version} のとおりにします。大きさ、台数、ボリュームは変わりません。`
          : 'コンテナが新しい版に入れ替わります。このワークロードの上書きは残ります。'}
      </ConfirmDialog>
    </div>
  )
}

/** spec の画面の版の一覧。版は書き換えず、古い版を使うときは、その内容で新しい版を作る */
export function SpecVersionsDialog({ projectId, spec, onClose, onRestored }: { projectId: string; spec: SpecTemplate; onClose: () => void; onRestored: () => void }) {
  const { data } = useApi<{ items: SpecVersion[] }>(`/projects/${projectId}/specs/${spec.id}/versions`)
  const [busy, setBusy] = useState(false)
  const [failure, setFailure] = useState('')

  async function restore(version: number) {
    setBusy(true)
    setFailure('')
    try {
      await api.post(`/projects/${projectId}/specs/${spec.id}/versions/${version}/restore`)
      onRestored()
      onClose()
    } catch (problem) {
      setFailure(errorText(problem))
      setBusy(false)
    }
  }

  const [started, setStarted] = useState(0)

  async function rebuild(version: number) {
    setBusy(true)
    setFailure('')
    try {
      await api.post(`/projects/${projectId}/specs/${spec.id}/versions/${version}/rebuild`)
      setStarted(version)
    } catch (problem) {
      setFailure(errorText(problem))
    }
    setBusy(false)
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()} title={`${spec.name} の変更の履歴`} description="spec を変えるたびに版が増えます。前の版は消えずに残るので、いつでも戻せます。新しい順です。" width="lg">
      {failure && <p className="mb-2 text-[0.84375rem] text-danger">{failure}</p>}
      {started > 0 && <p className="mb-2 text-[0.84375rem]">v{started} をもう一度ビルドしています。この操作には時間がかかります。進み具合はパイプラインの画面で見られます。</p>}
      {!data ? (
        <LoadingBlock />
      ) : (
        <ol className="space-y-2">
          {data.items.map((version) => (
            <li key={version.version} className="rounded-xl border border-line px-3 py-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-[0.84375rem]">
                  <span className="font-mono font-semibold tnum">v{version.version}</span>
                  <span className="ml-2 text-muted-foreground">
                    {version.source === 'build' ? `ビルド${version.commit ? ` ${version.commit.slice(0, 7)}` : ''}` : '手動'}
                    {version.from_version > 0 && `、v${version.from_version} を元に作成`}
                    {`、${ago(version.created_at)}`}
                  </span>
                </p>
                {version.image_deleted ? (
                  version.commit ? (
                    <Button size="xs" disabled={busy} onClick={() => void rebuild(version.version)}>
                      もう一度ビルド
                    </Button>
                  ) : (
                    <span className="text-[0.78125rem] text-muted-foreground">もう一度ビルドできません</span>
                  )
                ) : version.version !== spec.version && (
                  <Button size="xs" variant="outline" disabled={busy} onClick={() => void restore(version.version)}>
                    この版に戻す
                  </Button>
                )}
              </div>
              <span title={version.image}>
                <Mono className="mt-1 block text-[0.78125rem] break-all text-muted-foreground">{shortImage(version.image)}</Mono>
              </span>
              {version.image_deleted && <p className="mt-1 text-[0.78125rem] text-warning">イメージは容量のために削除されています。</p>}
              <p className="mt-1 text-[0.78125rem] text-muted-foreground">
                {version.size_bytes > 0 && `大きさ ${Math.round(version.size_bytes / 1048576)} MB、`}ポート {version.ports.map((port) => `${port.name} ${port.port}`).join('、') || 'なし'}、環境変数 {version.env_names.length} 件、設定ファイル {version.file_paths.length} 件
              </p>
            </li>
          ))}
        </ol>
      )}
    </Dialog>
  )
}
