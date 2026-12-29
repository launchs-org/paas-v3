import { Plus, X } from 'lucide-react'
import { Select } from '@/components/launchs/controls'
import { inputClass } from '@/components/launchs/ui'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

/** サービス(ポート)1 つ */
export interface PortInput {
  name: string
  port: number
  protocol: 'http' | 'tcp' | 'udp'
}

const PORT_NAME = /^[a-z]([-a-z0-9]{0,61}[a-z0-9])?$/

/** 入力の誤り(なければ空) */
export function portsError(ports: PortInput[]): string {
  if (ports.some((item) => !PORT_NAME.test(item.name))) return 'サービスの名前は、英小文字で始めて、英小文字・数字・ハイフンで入れてください。'
  if (ports.some((item) => !Number.isInteger(item.port) || item.port < 1 || item.port > 65535)) return 'ポートは 1〜65535 で入れてください。'
  if (new Set(ports.map((item) => item.name)).size !== ports.length) return 'サービスの名前が重なっています。'
  return ''
}

/** サービスの一覧を足し引きする。種類が http のものは、外に公開できる */
export function PortsEditor({ ports, onChange }: { ports: PortInput[]; onChange: (ports: PortInput[]) => void }) {
  const change = (index: number, next: Partial<PortInput>) => onChange(ports.map((item, at) => (at === index ? { ...item, ...next } : item)))
  const add = () => {
    let number = 1
    while (ports.some((item) => item.name === (number === 1 ? 'http' : `http-${number}`))) number += 1
    onChange([...ports, { name: number === 1 ? 'http' : `http-${number}`, port: 8080, protocol: 'http' }])
  }
  return (
    <div className="space-y-2">
      {ports.length > 0 && (
        <div className="grid grid-cols-[minmax(0,1fr)_7rem_7rem_2.5rem] gap-2 text-[12.5px] text-muted-foreground" aria-hidden>
          <span>名前</span>
          <span>ポート番号</span>
          <span>種類</span>
          <span />
        </div>
      )}
      {ports.map((item, index) => (
        <div key={index} className="grid grid-cols-[minmax(0,1fr)_7rem_7rem_2.5rem] items-center gap-2">
          <input
            aria-label={`サービス ${index + 1} の名前`}
            value={item.name}
            spellCheck={false}
            onChange={(event) => change(index, { name: event.target.value.toLowerCase() })}
            className={cn(inputClass, 'min-w-0 font-mono text-[13.5px]')}
          />
          <input
            aria-label={`サービス ${index + 1} のポート`}
            value={item.port || ''}
            inputMode="numeric"
            onChange={(event) => change(index, { port: Number(event.target.value.replace(/\D/g, '')) })}
            className={cn(inputClass, 'font-mono text-[13.5px]')}
          />
          <Select aria-label={`サービス ${index + 1} の種類`} value={item.protocol} onChange={(event) => change(index, { protocol: event.target.value as PortInput['protocol'] })}>
            <option value="http">http</option>
            <option value="tcp">tcp</option>
            <option value="udp">udp</option>
          </Select>
          <Button variant="ghost" size="xs" aria-label={`サービス ${index + 1} を消す`} onClick={() => onChange(ports.filter((_, at) => at !== index))}>
            <X className="size-3.5" aria-hidden />
          </Button>
        </div>
      ))}
      <Button variant="outline" size="xs" onClick={add} disabled={ports.length >= 10}>
        <Plus className="size-3.5" aria-hidden />
        サービスを足す
      </Button>
    </div>
  )
}
