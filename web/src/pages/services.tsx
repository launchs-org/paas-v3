import { Plus } from 'lucide-react'
import { Link } from '@/lib/router'
import { useParams } from '@/lib/router'
import { useState } from 'react'
import { CopyButton, Field, Select, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog, Dialog, NoticeDialog } from '@/components/launchs/dialog'
import { Callout, EmptyState, Mono, PageHeader, TableWrap, Td, Th, inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { CURRENT_PROJECT_ID, routes, services as seedServices, workloads } from '@/lib/mock'
import type { Service } from '@/lib/types'
import { cn } from '@/lib/utils'

export default function ServicesPage() {
  const params = useParams<{ id: string }>()
  const projectId = params?.id ?? CURRENT_PROJECT_ID
  const [items, setItems] = useState<Service[]>(seedServices)
  const [createOpen, setCreateOpen] = useState(false)
  const [removeTarget, setRemoveTarget] = useState<Service | null>(null)
  const [blocked, setBlocked] = useState<Service | null>(null)
  const [notice, setNotice] = useState<{ title: string; body: string } | null>(null)

  const remaining = workloads.filter((w) => w.ports.length > 0 && !items.some((s) => s.workload_id === w.id))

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
            disabled={remaining.length === 0}
            title={remaining.length === 0 ? 'サービスを作れるワークロードがありません。先にワークロードを追加してください。' : undefined}
            onClick={() => setCreateOpen(true)}
          >
            <Plus className="size-4" aria-hidden />
            サービスを作る
          </Button>
        }
      />

      {items.length === 0 ? (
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
                <Th>呼び出しているワークロード</Th>
                <Th>公開 URL</Th>
                <Th className="w-[92px]">操作</Th>
              </tr>
            </thead>
            <tbody>
              {items.map((service) => (
                <tr key={service.name} className="border-t border-line transition-colors hover:bg-inset/70">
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
                    {service.used_by_workloads.length === 0 ? (
                      <span className="text-muted-foreground">まだ使っていません</span>
                    ) : (
                      <span className="flex flex-wrap gap-1.5">
                        {service.used_by_workloads.map((use) => (
                          <Link
                            key={use.workload_id}
                            href={`/projects/${projectId}/workloads/${use.workload_id}`}
                            className="inline-flex items-center rounded-md border border-line bg-inset px-2 py-0.5 font-mono text-[12px] hover:border-line-strong"
                          >
                            {use.workload_name}
                          </Link>
                        ))}
                      </span>
                    )}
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
                        service.used_by_routes.length > 0 || service.used_by_workloads.length > 0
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

      <CreateServiceDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        workloads={remaining}
        existingNames={items.map((s) => s.name)}
        onCreate={(service) => {
          setItems((prev) => [...prev, service])
          setNotice({ title: 'サービスを作りました', body: `${service.address} で、同じプロジェクトの中から届くようになります。` })
        }}
      />

      <ConfirmDialog
        open={Boolean(removeTarget)}
        onOpenChange={(open) => !open && setRemoveTarget(null)}
        title={removeTarget ? `${removeTarget.name} のサービスを削除しますか？` : ''}
        confirmLabel="削除する"
        onConfirm={() => {
          if (!removeTarget) return
          setItems((prev) => prev.filter((s) => s.name !== removeTarget.name))
          setNotice({ title: '削除しました', body: '同じプロジェクトの中から、この名前では届かなくなります。' })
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
            {blocked.used_by_workloads.length > 0 && (
              <>
                <p>次のワークロードが、このサービスを名前で呼んでいます。先につなぎ先を変えてください。</p>
                <ul className="list-disc pl-5 text-[12.5px]">
                  {blocked.used_by_workloads.map((use) => (
                    <li key={use.workload_id}>
                      <Mono>{use.workload_name}</Mono>
                    </li>
                  ))}
                </ul>
              </>
            )}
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

function CreateServiceDialog({
  open,
  onOpenChange,
  workloads: candidates,
  existingNames,
  onCreate,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  workloads: typeof workloads
  existingNames: string[]
  onCreate: (service: Service) => void
}) {
  const [workloadId, setWorkloadId] = useState(candidates[0]?.id ?? '')
  const [port, setPort] = useState(String(candidates[0]?.ports[0]?.port ?? ''))
  const [protocol, setProtocol] = useState<'HTTP' | 'TCP' | 'UDP'>('HTTP')
  const [touched, setTouched] = useState(false)
  const selected = candidates.find((w) => w.id === workloadId)
  const portNum = Number(port)
  const portError =
    port.trim() === '' || !Number.isInteger(portNum)
      ? 'ポートは数字で入れてください。'
      : portNum < 1 || portNum > 65535
        ? '1〜65535 の間で入れてください。'
        : ''
  const nameError = selected && existingNames.includes(selected.name) ? 'このワークロードには、もうサービスがあります。' : ''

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
              if (portError || nameError || !selected) return
              onCreate({
                workload_id: selected.id,
                workload_name: selected.name,
                name: selected.name,
                port: portNum,
                protocol,
                address: `${selected.name}.attendance.cluster.local:${portNum}`,
                used_by_workloads: [],
                used_by_routes: [],
              })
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
        <Field label="ワークロード" htmlFor="svc-workload" error={touched ? nameError : ''}>
          <Select
            id="svc-workload"
            value={workloadId}
            onChange={(e) => {
              setWorkloadId(e.target.value)
              const next = candidates.find((w) => w.id === e.target.value)
              if (next?.ports[0]) setPort(String(next.ports[0].port))
            }}
          >
            {candidates.map((w) => (
              <option key={w.id} value={w.id}>
                {w.name}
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
              onChange={(e) => setPort(e.target.value)}
              className={cn(inputClass, 'tnum')}
            />
          </Field>
          <Field label="通信の種類" htmlFor="svc-protocol">
            <Select id="svc-protocol" value={protocol} onChange={(e) => setProtocol(e.target.value as 'HTTP' | 'TCP' | 'UDP')}>
              <option value="HTTP">HTTP</option>
              <option value="TCP">TCP</option>
              <option value="UDP">UDP</option>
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
