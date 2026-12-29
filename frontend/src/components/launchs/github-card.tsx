// GitHub との結び付きの中身。リポジトリ、ブランチ、commit はそれぞれ GitHub を開けるようにする。
import { ExternalLink, GitBranch, GitCommitHorizontal, Hammer } from 'lucide-react'
import type { GithubLink } from '@/api/github'
import { Button } from '@/components/ui/button'

function OutLink({ href, children }: { href: string; children: React.ReactNode }) {
  return (
    <a href={href} target="_blank" rel="noreferrer" className="inline-flex min-w-0 items-center gap-1.5 font-mono text-accent hover:underline">
      <span className="truncate">{children}</span>
      <ExternalLink className="size-3.5 shrink-0" aria-hidden />
    </a>
  )
}

function Row({ icon, label, children }: { icon?: React.ReactNode; label: string; children: React.ReactNode }) {
  return (
    <div className="grid grid-cols-[7.5rem_minmax(0,1fr)] items-center gap-3 py-2.5">
      <dt className="flex items-center gap-1.5 text-muted-foreground">
        {icon}
        {label}
      </dt>
      <dd className="min-w-0">{children}</dd>
    </div>
  )
}

export function GithubCard({ link, autoUpdate, busy, onToggle, onUnlink }: {
  link: GithubLink
  autoUpdate: boolean
  busy?: boolean
  onToggle: () => void
  onUnlink: () => void
}) {
  const repositoryUrl = `https://github.com/${link.repository}`
  return (
    <div className="text-[0.875rem] leading-relaxed">
      <dl className="divide-y divide-line border-y border-line">
        <Row label="リポジトリ">
          <OutLink href={repositoryUrl}>{link.repository}</OutLink>
        </Row>
        <Row label="ブランチ" icon={<GitBranch className="size-3.5" aria-hidden />}>
          <OutLink href={`${repositoryUrl}/tree/${encodeURI(link.branch)}`}>{link.branch}</OutLink>
        </Row>
        <Row label="反映した commit" icon={<GitCommitHorizontal className="size-3.5" aria-hidden />}>
          {link.commit ? <OutLink href={`${repositoryUrl}/commit/${link.commit}`}>{link.commit.slice(0, 7)}</OutLink> : <span className="text-muted-foreground">まだありません</span>}
        </Row>
        <Row label="ビルド方法" icon={<Hammer className="size-3.5" aria-hidden />}>
          {link.method === 'dockerfile' ? (
            <>
              Dockerfile <span className="font-mono text-muted-foreground">{link.dockerfile || 'Dockerfile'}</span>
            </>
          ) : (
            'おまかせ(Railpack)'
          )}
        </Row>
        {link.folder && link.folder !== '.' && link.folder !== '/' && (
          <Row label="フォルダ">
            <span className="font-mono">{link.folder}</span>
          </Row>
        )}
        {link.build_url && (
          <Row label="ビルドの記録">
            <OutLink href={link.build_url}>GitHub Actions</OutLink>
          </Row>
        )}
        <Row label="自動更新">{autoUpdate ? `オン(${link.branch} に push すると入れ替わります)` : 'オフ(push しても入れ替わりません)'}</Row>
      </dl>
      <div className="mt-3 flex flex-wrap gap-2">
        <Button variant="outline" size="sm" disabled={busy} onClick={onToggle}>
          {autoUpdate ? '自動更新を停止' : '自動更新を開始'}
        </Button>
        <Button variant="ghost" size="sm" disabled={busy} className="text-danger hover:bg-danger-soft hover:text-danger" onClick={onUnlink}>
          結び付けを解除する
        </Button>
      </div>
    </div>
  )
}
