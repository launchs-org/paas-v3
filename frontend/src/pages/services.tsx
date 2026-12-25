import { Plus } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { api, errorText } from '@/api/client'
import { useApi, useRefresh } from '@/api/hooks'
import type { Service, Workload } from '@/api/types'
import { portOk } from '@/lib/format'
import { CopyButton, Field, Select, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import { Callout, EmptyState, Mono, PageHeader, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

export default function ServicesPage() {
  const projectId = useParams<{ id: string }>().id as string
  const base = `/projects/${projectId}`
  const refresh = useRefresh(projectId)
  const { data, error } = useApi<{ items: Service[] }>(base + '/services')
  const { data: workloadList } = useApi<{ items: Workload[] }>(base + '/workloads')
  const items = data?.items ?? []
  const [createOpen, setCreateOpen] = useState(false)
  const [removeTarget, setRemoveTarget] = useState<Service | null>(null)
  const [blocked, setBlocked] = useState<Service | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const candidates = workloadList?.items ?? []

  async function create(body: ServiceRequest) {
    try {
      await api.post(base + '/services', body)
      await refresh()
      setNotice({ title: 'サービスを作りました', body: '同じプロジェクトの中から届くようになります。反映のために、ワークロードが起動し直します。' })
    } catch (caught) {
      setNotice({ title: '作れませんでした', body: errorText(caught) })
    }
  }

  async function remove(service: Service) {
    try {
      await api.del(`${base}/services/${service.workload_id}/${encodeURIComponent(service.name)}`)
      await refresh()
      setNotice({ title: '削除しました', body: '同じプロジェクトの中から、この名前では届かなくなります。' })
    } catch (caught) {
      setNotice({ title: '削除できませんでした', body: errorText(caught) })
    }
  }

  return (
    <div className="mx-auto w-full max-w-[1600px] px-4 py-6 lg:px-6">
      <PageHeader
        title="サービス"
        description="同じプロジェクトの中から、そのワークロードを名前で呼ぶための入り口です。外には公開しません。"
        terms={
          <>
            <TermLink term="サービス" />
            <TermLink term="内部の接続先" />
            <TermLink term="ポート" />
          </>
        }
        actions={
          <Button
            variant="primary"
            size="md"
            disabled={candidates.length === 0}
            title={candidates.length === 0 ? 'サービスを作れるワークロードがありません。先にワークロードを追加してください。' : undefined}
            onClick={() => setCreateOpen(true)}
          >
            <Plus className="size-4" aria-hidden />
            サービスを作る
          </Button>
        }
      />

      {!data ? (
        <p role="status" className="py-10 text-center text-[13px] text-muted-foreground">{error ? errorText(error) : '読み込んでいます...'}</p>
      ) : items.length === 0 ? (
        <EmptyState
          title="サービスはまだありません。"
          description="ワークロードにサービスを作ると、同じプロジェクトの仲間から名前で届くようになります。"
        />
      ) : (
        <TableWrap>
          <table>
            <thead>
              <tr>
                <Th>ワークロード</Th>
                <Th>内部の接続先</Th>
                <Th className="w-[92px]">種類</Th>
                <Th>公開 URL</Th>
                <Th className="w-[92px]">操作</Th>
              </tr>
            </thead>
            <tbody>
              {items.map((service) => (
                <tr key={service.workload_id + service.name} className="border-t border-line transition-colors hover:bg-inset/70">
                  <Td>
                    <Link
                      href={`/projects/${projectId}/workloads/${service.workload_id}`}
                      className="font-mono text-[12.5px] font-medium text-foreground underline-offset-4 hover:underline"
                    >
                      {service.workload_name}
                    </Link>
                  </Td>
                  <Td>
                    <span className="flex items-center gap-1.5">
                      <Mono className="min-w-0 truncate">{service.address}</Mono>
                      <CopyButton value={service.address} />
                    </span>
                  </Td>
                  <Td>
                    <span className="rounded-md border border-line bg-inset px-1.5 py-0.5 font-mono text-[11px] uppercase">
                      {service.protocol}
                    </span>
                  </Td>
                  <Td className="text-[12.5px]">
                    {service.used_by_routes.length === 0 ? (
                      <span className="text-muted-foreground">なし</span>
                    ) : (
                      <span className="flex flex-wrap gap-1.5">
                        {service.used_by_routes.map((use) => (
                          <Mono key={`${use.host}${use.path}`} className="rounded-md border border-line bg-inset px-1.5 py-0.5">
                            {use.host}
                            {use.path === '/' ? '' : use.path}
                          </Mono>
                        ))}
                      </span>
                    )}
                  </Td>
                  <Td>
                    <Button
                      variant="ghost"
                      size="xs"
                      className="text-muted-foreground hover:text-danger"
                      onClick={() =>
                        service.used_by_routes.length > 0
                          ? setBlocked(service)
                          : setRemoveTarget(service)
                      }
                    >
                      削除
                    </Button>
                  </Td>
                </tr>
              ))}
            </tbody>
          </table>
        </TableWrap>
      )}

      {createOpen && (
        <CreateServiceDialog open onOpenChange={setCreateOpen} workloads={candidates} services={items} onCreate={(body) => void create(body)} />
      )}

      <ConfirmDialog
        open={Boolean(removeTarget)}
        onOpenChange={(open) => !open && setRemoveTarget(null)}
        title={removeTarget ? `${removeTarget.name} のサービスを削除しますか？` : ''}
        confirmLabel="削除する"
        onConfirm={() => {
          if (removeTarget) void remove(removeTarget)
        }}
      >
        {removeTarget && (
          <p>
            <Mono>{removeTarget.address}</Mono> では届かなくなります。呼んでいたワークロードがあれば、つなぎ先を直す必要があります。
          </p>
        )}
      </ConfirmDialog>

      <NoticeDialog
        open={Boolean(blocked)}
        onOpenChange={(open) => !open && setBlocked(null)}
        title="このサービスは削除できません"
      >
        {blocked && (
          <div className="space-y-2">
            {blocked.used_by_routes.length > 0 && (
              <>
                <p>
                  公開 URL のルートがこのサービスを使っています。先に
                  <Link href={`/projects/${projectId}/routes`} className="mx-1 text-accent underline-offset-2 hover:underline">
                    ルート
                  </Link>
                  の届け先を変えるか、パスを削除してください。
                </p>
                <ul className="list-disc pl-5 text-[12.5px]">
                  {blocked.used_by_routes.map((use) => (
                    <li key={`${use.host}${use.path}`}>
                      <Mono>{use.host}</Mono> の <Mono>{use.path}</Mono>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </div>
        )}
      </NoticeDialog>

      <NoticeDialog open={Boolean(notice)} onOpenChange={(open) => !open && setNotice(null)} title={notice?.title ?? ''}>
        {notice?.body}
      </NoticeDialog>
    </div>
  )
}

interface ServiceRequest {
  workload_id: string
  name: string
  port: number
  protocol: string
}

function CreateServiceDialog({
  open,
  onOpenChange,
  workloads: candidates,
  services,
  onCreate,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  workloads: Workload[]
  services: Service[]
  onCreate: (body: ServiceRequest) => void
}) {
  const [workloadId, setWorkloadId] = useState(candidates[0]?.id ?? '')
  const [port, setPort] = useState('')
  const [protocol, setProtocol] = useState<'http' | 'tcp' | 'udp'>('http')
  const [touched, setTouched] = useState(false)
  const selected = candidates.find((workload) => workload.id === workloadId)
  const portNum = Number(port)
  const portError = !portOk(port)
    ? '1〜65535 の数字で入れてください。'
    : services.some((service) => service.workload_id === workloadId && service.port === portNum)
      ? 'このポートのサービスがもうあります。'
      : ''

  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      title="新しいサービス"
      description="ワークロードを、同じプロジェクトの中から名前で呼べるようにします。"
      width="md"
      footer={
        <>
          <Button variant="ghost" size="md" onClick={() => onOpenChange(false)}>
            やめる
          </Button>
          <Button
            variant="primary"
            size="md"
            onClick={() => {
              setTouched(true)
              if (portError || !selected) return
              onCreate({ workload_id: selected.id, name: `${protocol}-${portNum}`, port: portNum, protocol })
              onOpenChange(false)
              setTouched(false)
            }}
          >
            作る
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <Field label="ワークロード" htmlFor="svc-workload">
          <Select
            id="svc-workload"
            value={workloadId}
            onChange={(event) => {
              setWorkloadId(event.target.value)
            }}
          >
            {candidates.map((workload) => (
              <option key={workload.id} value={workload.id}>
                {workload.name}
              </option>
            ))}
          </Select>
        </Field>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="ポート" htmlFor="svc-port" error={touched ? portError : ''} hint="アプリが待ち受けているポートです。">
            <input
              id="svc-port"
              type="number"
              inputMode="numeric"
              value={port}
              onChange={(event) => setPort(event.target.value)}
              className={cn(inputClass, 'tnum')}
            />
          </Field>
          <Field label="通信の種類" htmlFor="svc-protocol">
            <Select id="svc-protocol" value={protocol} onChange={(event) => setProtocol(event.target.value as 'http' | 'tcp' | 'udp')}>
              <option value="http">HTTP</option>
              <option value="tcp">TCP</option>
              <option value="udp">UDP</option>
            </Select>
          </Field>
        </div>
        <Callout tone="info">
          サービスはプロジェクトの中だけの入り口です。外に公開するには、別に「ルート」を作ります。
        </Callout>
      </div>
    </Dialog>
  )
}
