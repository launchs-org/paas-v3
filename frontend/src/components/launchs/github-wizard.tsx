import {
  ArrowRight,
  Check,
  Folder,
  GitBranch,
  LoaderCircle,
  Plus,
  RefreshCw,
  RotateCw,
  Search,
  Unlink,
  X,
} from 'lucide-react'
import { Link, useRouter, useSearchParams } from '@/lib/router'
import { useMemo, useState } from 'react'
import useSWR from 'swr'
import { errorText } from '@/api/client'
import { useDraft } from '@/api/drafts'
import { githubApi, rememberReturn, type GithubRepo } from '@/api/github'
import { useRefresh } from '@/api/hooks'
import { useAuthConfig, useHostSuffix, useQuota } from '@/api/session'
import { Field, ReplicaPicker, Segmented, Select, SizePicker, TermLink } from '@/components/launchs/controls'
import { ConfirmDialog } from '@/components/launchs/dialog'
import {
  Callout,
  FieldError,
  FieldHint,
  LoadingBlock,
  Mono,
  textareaClass,
  inputClass,
} from '@/components/launchs/ui'
import { Button, buttonClass } from '@/components/ui/button'
import { ago, parseEnvLines, workloadNameOk } from '@/lib/format'
import { emptyDraft, type WizardDraft } from '@/lib/github-wizard'
import { cn, formatCpu, randomSuffix } from '@/lib/utils'

type GithubWizardState = 'loading' | 'error' | 'unconfigured' | 'disconnected' | 'connected'

const STEP_LABELS = [
  'リポジトリ',
  'フォルダ',
  '組み立て方',
  '.env',
  '設定ファイル',
  '外への公開',
  '内部の通信',
  'データ',
  '起動',
  '確認',
  '準備中',
  '追加完了',
]

// GitHub から戻ってきたときの知らせ(?github=...)の文。
const NOTICE_TEXT: Record<string, string> = {
  connected: 'GitHub につながりました。リポジトリを選んでください。',
  denied: 'GitHub で許可されませんでした。つなぐには、GitHub の画面で「許可」を押してください。',
  error: 'GitHub につなげませんでした。もう一度試してください。直らないときは、時間をおいてからやり直してください。',
}

const HOST_RULE = /^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$/
const ENV_LINE = /^[^=#\s][^=]*=.*$/
const CAPACITY_OPTIONS = [1024, 2048, 3072, 4096, 5120]

function folderLabel(path: string | null) {
  if (path === null) return ''
  return path === '' ? '一番上(/)' : path
}

function validPort(text: string) {
  const num = Number(text)
  return text.trim() !== '' && Number.isInteger(num) && num >= 1 && num <= 65535
}

function slugify(text: string) {
  return text
    .toLowerCase()
    .replace(/[^a-z0-9-]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 28)
}

function RepoRow({
  repo,
  checked,
  onSelect,
}: {
  repo: GithubRepo
  checked: boolean
  onSelect: () => void
}) {
  const [owner, name] = repo.full_name.split('/')
  return (
    <button
      type="button"
      role="radio"
      aria-checked={checked}
      disabled={repo.archived}
      onClick={onSelect}
      className={cn(
        'flex w-full items-start gap-2.5 rounded-xl border px-3 py-2 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-60',
        checked ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
      )}
    >
      <span
        className={cn(
          'mt-0.5 grid size-4 shrink-0 place-items-center rounded-full border',
          checked ? 'border-accent bg-accent' : 'border-line-strong bg-surface',
        )}
        aria-hidden
      >
        {checked && <Check className="size-3 text-primary-foreground" />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
          <span className="font-mono text-[0.84375rem] text-muted-foreground">
            {owner}/<span className="font-semibold text-foreground">{name}</span>
          </span>
          {repo.archived && (
            <span className="rounded bg-subtle px-1.5 py-px text-[0.71875rem] font-medium text-muted-foreground">
              アーカイブされているので選べません
            </span>
          )}
        </span>
        {repo.description && (
          <span className="mt-0.5 block text-[0.8125rem] leading-snug text-muted-foreground">{repo.description}</span>
        )}
        <span className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[0.75rem] text-muted-foreground">
          {repo.language && <span>{repo.language}</span>}
          <span>ブランチ {repo.default_branch}</span>
          {repo.pushed_at && <span>{ago(repo.pushed_at)}に更新</span>}
        </span>
      </span>
    </button>
  )
}

function RadioCard({
  checked,
  onSelect,
  title,
  description,
  disabled,
}: {
  checked: boolean
  onSelect: () => void
  title: string
  description: string
  disabled?: boolean
}) {
  return (
    <button
      type="button"
      role="radio"
      aria-checked={checked}
      disabled={disabled}
      onClick={onSelect}
      className={cn(
        'flex w-full items-start gap-2.5 rounded-xl border px-3 py-2.5 text-left transition-colors disabled:pointer-events-none disabled:opacity-45',
        checked ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
      )}
    >
      <span
        className={cn(
          'mt-0.5 grid size-4 shrink-0 place-items-center rounded-full border',
          checked ? 'border-accent bg-accent' : 'border-line-strong bg-surface',
        )}
        aria-hidden
      >
        {checked && <Check className="size-3 text-primary-foreground" />}
      </span>
      <span className="min-w-0 flex-1">
        <span className="block text-[0.875rem] font-medium text-foreground">{title}</span>
        <span className="mt-0.5 block text-[0.8125rem] leading-relaxed text-muted-foreground">{description}</span>
      </span>
    </button>
  )
}

const QUESTION_TERMS: string[][] = [
  ['リポジトリ'],
  [],
  ['コンテナ', 'Dockerfile', 'Railpack'],
  ['.env と環境変数'],
  ['設定ファイル'],
  ['公開 URL', 'HTTP', 'ポート'],
  ['サービス', 'TCP と UDP', 'ポート', '内部の名前と IP'],
  ['コンテナ', 'ボリューム', 'マウント', '容量'],
  [],
  [],
]

const QUESTION_TITLES = [
  '動かすリポジトリはどれですか?',
  'どこで組み立てますか?',
  'どうやって組み立てますか?',
  '.env はありますか?',
  '設定ファイルはありますか?',
  '外に公開する必要はありますか?',
  '同じプロジェクトのほかのワークロードから通信する必要はありますか?',
  'データを残す必要はありますか?',
  'どう動かしますか?',
  'この設定で大丈夫ですか?',
]

export function GithubWizard({ projectId }: { projectId: string }) {
  const router = useRouter()
  const search = useSearchParams()
  const base = `/projects/${projectId}`
  const refresh = useRefresh(projectId)
  const suffix = useHostSuffix()
  const scheme = useAuthConfig().data?.url_scheme ?? 'https'
  const quota = useQuota().data

  const [draft, setDraft] = useState<WizardDraft>(() => ({ ...emptyDraft(), hostName: `app-${randomSuffix(6)}` }))
  const [returnNotice, setReturnNotice] = useState(search.get('github') ?? '')
  const [query, setQuery] = useState('')
  const [ownerFilter, setOwnerFilter] = useState('すべて')
  const [languageFilter, setLanguageFilter] = useState('すべて')
  const [disconnectOpen, setDisconnectOpen] = useState(false)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  const questionStep = Math.min(9, Math.max(0, draft.step))
  const setStep = (step: number) => setDraft((current) => ({ ...current, step }))

  // 途中の内容は backend に自動で保存する。閉じても、spec の一覧の「作成中」から続きを開ける。
  const discardDraft = useDraft({
    projectId,
    draftId: search.get('draft') ?? '',
    active: draft.repoName !== '',
    title: draft.workloadName || draft.repoName,
    state: draft,
    restore: (saved: WizardDraft) => setDraft({ ...emptyDraft(), ...saved, step: saved.repoName ? saved.step : 0 }),
  })

  const connection = useSWR('github-status', () => githubApi.status(), { refreshInterval: 0 })
  const connected = Boolean(connection.data?.available && connection.data.connected)
  const repoList = useSWR(connected ? 'github-repos' : null, () => githubApi.repos(), { refreshInterval: 0 })
  const githubRepos = useMemo(() => repoList.data ?? [], [repoList.data])
  const githubState: GithubWizardState =
    connection.error || repoList.error
      ? 'error'
      : !connection.data
        ? 'loading'
        : !connection.data.available
          ? 'unconfigured'
          : !connection.data.connected
            ? 'disconnected'
            : repoList.data
              ? 'connected'
              : 'loading'
  const sourceResult = useSWR(
    connected && draft.repoName ? ['github-source', draft.repoName, draft.branch] : null,
    () => githubApi.source(draft.repoName, draft.branch || undefined),
    { refreshInterval: 0 },
  )
  const source = sourceResult.data
  const readingRepo = draft.repoName !== '' && connected && !source && !sourceResult.error

  const repo = githubRepos.find((item) => item.full_name === draft.repoName)
  const branches = source?.branches ?? (draft.branch ? [draft.branch] : [])
  // backend の「一番上」は "."。画面では空文字で持つ。
  const folders = (source?.folders ?? []).map((item) => ({ path: item.path === '.' ? '' : item.path, kinds: item.kinds }))
  const backendFolder = draft.folderPath || '.'
  const dockerfilePath =
    (source?.dockerfiles ?? []).find((path) => (path.includes('/') ? path.slice(0, path.lastIndexOf('/')) : '.') === backendFolder) ?? ''
  const hasDockerfile = draft.folderPath !== null && dockerfilePath !== ''
  const exposePort = String(source?.ports[dockerfilePath] ?? 8000)
  const maxVolumeMb = quota?.limits.volume_mb ?? 1024
  const capacityOptions = CAPACITY_OPTIONS.filter((size) => size <= maxVolumeMb)

  const owners = useMemo(() => {
    const set = new Set(githubRepos.map((item) => item.full_name.split('/')[0]))
    return ['すべて', ...Array.from(set)]
  }, [githubRepos])
  const languages = useMemo(() => {
    const set = new Set(githubRepos.map((item) => item.language).filter((value): value is string => Boolean(value)))
    return Array.from(set)
  }, [githubRepos])

  const matchingRepos = useMemo(() => {
    const keyword = query.trim().toLowerCase()
    return githubRepos.filter((item) => {
      const [owner] = item.full_name.split('/')
      if (ownerFilter !== 'すべて' && owner !== ownerFilter) return false
      if (languageFilter !== 'すべて' && item.language !== languageFilter) return false
      if (keyword && !`${item.full_name} ${item.description ?? ''}`.toLowerCase().includes(keyword)) return false
      return true
    })
  }, [githubRepos, query, ownerFilter, languageFilter])

  const shownRepos = useMemo(() => {
    if (!repo) return matchingRepos
    if (matchingRepos.some((item) => item.full_name === repo.full_name)) return matchingRepos
    return [repo, ...matchingRepos]
  }, [matchingRepos, repo])

  /* -------------------------- 入力の誤り -------------------------- */

  const envInvalidLines = useMemo(
    () =>
      draft.envText
        .split('\n')
        .map((line) => line.trim())
        .filter((line) => line !== '' && !ENV_LINE.test(line)),
    [draft.envText],
  )
  const envError = draft.envChoice === 'yes' && envInvalidLines.length > 0 ? '「名前=値」の形になっていない行があります。' : ''

  const fileError = (file: { path: string; content: string }, index: number) => {
    const path = file.path.trim()
    if (path === '') return '置き場所を入れてください。'
    if (!path.startsWith('/')) return '/ で始まるファイルの場所を入れてください。'
    if (draft.configFiles.some((other, indexItem) => indexItem !== index && other.path.trim() === path)) return '同じ場所のファイルがあります。'
    return ''
  }

  const portError =
    draft.publish !== true
      ? ''
      : !validPort(draft.port)
        ? '1 〜 65535 の数字を入れてください。'
        : ''
  const hostName = draft.hostName.trim()
  const hostError =
    draft.publish !== true
      ? ''
      : hostName === '' || !HOST_RULE.test(hostName) || hostName.startsWith('-') || hostName.endsWith('-')
        ? '小文字の英数字とハイフンだけ使えます(先頭と末尾はハイフン以外)'
        : ''
  const servicePortError =
    draft.exposeService !== true
      ? ''
      : !validPort(draft.servicePort)
        ? '1 〜 65535 の数字を入れてください。'
        : ''

  const mountError = (mount: { size_mb: string; path: string }) => {
    const size = Number(mount.size_mb)
    if (mount.size_mb.trim() === '' || !Number.isInteger(size) || size % 1024 !== 0 || size < 1024 || size > maxVolumeMb) {
      return `1024 〜 ${maxVolumeMb} の、1024 の倍数で入れてください。`
    }
    if (!mount.path.trim().startsWith('/')) return '/ で始まるフォルダの場所を入れてください。'
    return ''
  }

  const replicas = draft.runMode === 'workload' ? (draft.persistData ? 1 : draft.count) : 1
  const requestCpu = draft.cpu * replicas
  const requestMem = draft.memoryMb * replicas
  const remainingCpuBefore = quota ? (quota.limits.cpu_millis - quota.usage.cpu_millis) / 1000 : 0
  const remainingMemBefore = quota ? quota.limits.memory_mb - quota.usage.memory_mb : 0
  // ジョブと spec は、今は何も動かさないので、残りを見ない。
  const overLimit = Boolean(quota) && draft.runMode === 'workload' && (requestCpu > remainingCpuBefore + 0.0001 || requestMem > remainingMemBefore)

  const trimmedName = draft.workloadName.trim()
  const nameError =
    trimmedName === ''
      ? '名前を入れてください。'
      : !workloadNameOk(trimmedName)
        ? '小文字の英字で始めて、英数字とハイフンで入れてください。'
        : ''

  const canNext = (() => {
    switch (questionStep) {
      case 0:
        return githubState === 'connected' && Boolean(repo) && Boolean(source)
      case 1:
        return draft.folderPath !== null
      case 2:
        return draft.method !== null && (draft.method === 'railpack' || hasDockerfile)
      case 3:
        return (
          draft.envChoice === 'none' ||
          (draft.envChoice === 'yes' && draft.envText.trim() !== '' && envInvalidLines.length === 0)
        )
      case 4:
        return (
          draft.configChoice === 'none' ||
          (draft.configChoice === 'yes' &&
            draft.configFiles.length > 0 &&
            draft.configFiles.every((file, index) => fileError(file, index) === '' && file.content.trim() !== ''))
        )
      case 5:
        return draft.publish === false || (draft.publish === true && !portError && !hostError)
      case 6:
        return draft.exposeService === false || (draft.exposeService === true && !servicePortError)
      case 7:
        return (
          draft.persistData === false ||
          (draft.persistData === true && draft.mounts.length > 0 && draft.mounts.every((mount) => mountError(mount) === ''))
        )
      case 8:
        return draft.runMode !== null && (draft.runMode !== 'job' || draft.jobCommand.trim() !== '') && !overLimit
      case 9:
        return nameError === ''
      default:
        return false
    }
  })()

  function update(patch: Partial<WizardDraft>) {
    setDraft((current) => ({ ...current, ...patch }))
  }

  function selectRepo(item: GithubRepo) {
    setQuery('')
    const named = !draft.workloadName || draft.workloadName === slugify(draft.repoName.split('/')[1] ?? '')
    update({
      repoName: item.full_name,
      branch: item.default_branch,
      folderPath: null,
      method: null,
      ...(named ? { workloadName: slugify(item.full_name.split('/')[1] ?? '') } : {}),
    })
  }

  /** GitHub の許可の画面へ移る。戻ったときにこの画面へ戻れるように、戻り先を覚えておく */
  async function connectGithub() {
    setReturnNotice('')
    setSubmitError(null)
    try {
      const url = await githubApi.authorize()
      rememberReturn(base + '/add/code')
      window.location.assign(url)
    } catch (caught) {
      setSubmitError(errorText(caught))
    }
  }

  async function submit() {
    if (nameError || submitting || !source) return
    setSubmitError(null)
    setSubmitting(true)
    const runMode = draft.runMode ?? 'workload'
    const method = hasDockerfile && draft.method === 'dockerfile' ? 'dockerfile' : 'railpack'
    try {
      const link = await githubApi.create(projectId, {
        repository: draft.repoName,
        branch: source.branch || draft.branch,
        name: trimmedName,
        folder: backendFolder,
        method,
        ...(method === 'dockerfile' ? { dockerfile: dockerfilePath } : {}),
        env: draft.envChoice === 'yes' ? (parseEnvLines(draft.envText) ?? []) : [],
        files: draft.configChoice === 'yes' ? draft.configFiles.filter((file) => file.path.trim()) : [],
        public: draft.publish ? { port: Number(draft.port), host: hostName } : null,
        internal: draft.exposeService ? { port: Number(draft.servicePort), protocol: draft.serviceProtocol } : null,
        data: draft.persistData ? draft.mounts.map((mount) => ({ path: mount.path.trim(), size_mb: Number(mount.size_mb) })) : [],
        cpu: draft.cpu,
        memory_mb: draft.memoryMb,
        count: replicas,
        launch: runMode,
        command: runMode === 'job' ? draft.jobCommand.trim() : '',
        auto_update: true,
      })
      await discardDraft()
      await refresh()
      router.push(`${base}/add/code/${link.id}`)
    } catch (caught) {
      setSubmitError(errorText(caught))
      setSubmitting(false)
    }
  }

  function goNext() {
    if (!canNext) return
    if (questionStep === 9) {
      void submit()
      return
    }
    const next = questionStep + 1
    if (next === 2) {
      setDraft((current) => ({ ...current, method: hasDockerfile ? (current.method ?? 'dockerfile') : 'railpack', step: next }))
    } else if (next === 6 && draft.servicePort === '8000' && draft.publish === true && draft.port) {
      setDraft((current) => ({ ...current, servicePort: current.port, step: next }))
    } else {
      setStep(next)
    }
  }

  function goTo(index: number) {
    if (index >= questionStep) return
    setSubmitError(null)
    setStep(index)
  }

  /* -------------------------- 共通の枠 -------------------------- */

  const rail = (
    <nav aria-label="追加の段">
      <ol className="no-scrollbar -mx-1 flex items-center gap-0.5 overflow-x-auto px-1 pt-1 pb-1.5">
        {STEP_LABELS.map((label, index) => {
          const done = index < questionStep
          const current = index === questionStep
          return (
            <li key={label} className="flex shrink-0 items-center gap-0.5">
              <button
                type="button"
                disabled={!done}
                onClick={() => goTo(index)}
                aria-current={current ? 'step' : undefined}
                className={cn(
                  'inline-flex h-7 items-center gap-0.5 rounded-full border px-1.5 text-[0.71875rem] font-medium whitespace-nowrap transition-colors disabled:cursor-default',
                  done
                    ? 'border-success/30 bg-success-soft text-success hover:border-success'
                    : current
                      ? 'border-foreground bg-foreground text-background'
                      : 'border-line bg-surface text-muted-foreground',
                )}
              >
                {done && <Check className="size-2.5 shrink-0" aria-hidden />}
                {label}
              </button>
              {index < STEP_LABELS.length - 1 && <span className="h-px w-1 bg-line" aria-hidden />}
            </li>
          )
        })}
      </ol>
      {draft.repoName && (
        <p className="mt-0.5 flex items-center gap-1.5 text-[0.78125rem] text-muted-foreground">
          <GitBranch className="size-3" aria-hidden />
          <Mono className="text-foreground">{draft.repoName}</Mono>
          {draft.branch && <span>({draft.branch})</span>}
        </p>
      )}
    </nav>
  )

  const noticeText = NOTICE_TEXT[returnNotice] && (returnNotice !== 'connected' || connected) ? NOTICE_TEXT[returnNotice] : null

  /* -------------------------- 質問の中身 -------------------------- */

  function renderGithubStates() {
    if (githubState === 'loading') {
      return <LoadingBlock label="読み込んでいます..." className="py-8" />
    }
    if (githubState === 'error') {
      return (
        <div role="alert" className="rounded-xl border border-danger-border bg-danger-soft/60 px-3.5 py-3">
          <p className="text-[0.875rem] font-medium text-foreground">GitHub の情報を読み込めませんでした。</p>
          <p className="mt-1 text-[0.84375rem] leading-relaxed text-muted-foreground">
            {errorText(connection.error ?? repoList.error)}
          </p>
          <Button variant="outline" size="xs" className="mt-2" onClick={() => {
            void connection.mutate()
            void repoList.mutate()
          }}>
            <RotateCw className="size-3.5" aria-hidden />
            再読み込み
          </Button>
        </div>
      )
    }
    if (githubState === 'unconfigured') {
      return (
        <Callout tone="warn" title="この PaaS では、GitHub との連携が設定されていません。">
          管理する人が、GitHub の OAuth の設定(GITHUB_CLIENT_ID など)を入れると使えるようになります。それまでは、イメージの名前かテンプレートから追加してください。
        </Callout>
      )
    }
    if (githubState === 'disconnected') {
      return (
        <div className="rounded-xl border border-line bg-inset/60 px-4 py-4">
          <p className="text-[0.875rem] leading-relaxed text-foreground">
            GitHub のリポジトリを選ぶには、まず GitHub とつなぎます。GitHub の画面で、このサービスに許可を出してください。
          </p>
          <p className="mt-1.5 text-[0.84375rem] leading-relaxed text-muted-foreground">
            許可すると、公開のリポジトリの一覧を読み、自動更新用のファイルを 1 つ追加できます。許可は、あとから GitHub の設定で取り消せます。
          </p>
          <Button variant="primary" size="md" className="mt-3" onClick={() => void connectGithub()}>
            GitHub につなぐ
          </Button>
          {submitError && (
            <p role="alert" className="mt-2 text-[0.84375rem] text-danger">
              {submitError}
            </p>
          )}
        </div>
      )
    }

    return (
      <div className="space-y-3">
        <p className="text-[0.84375rem] text-muted-foreground">
          GitHub の <span className="font-medium text-foreground">{connection.data?.login}</span> さんのリポジトリです。(公開のリポジトリだけ選べます)
        </p>

        <div className="flex flex-wrap items-center gap-1.5">
          <div className="relative min-w-[12.5rem] flex-1">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-faint" aria-hidden />
            <label htmlFor="wizard-repo-search" className="sr-only">
              リポジトリを探す
            </label>
            <input
              id="wizard-repo-search"
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="名前か説明"
              className={cn(inputClass, 'pl-8')}
            />
          </div>
          <Select
            aria-label="所有者で絞り込む"
            value={ownerFilter}
            onChange={(event) => setOwnerFilter(event.target.value)}
            className="w-[8.25rem]"
          >
            {owners.map((owner) => (
              <option key={owner} value={owner}>
                所有者: {owner}
              </option>
            ))}
          </Select>
          {languages.length > 1 && (
            <Select
              aria-label="言語で絞り込む"
              value={languageFilter}
              onChange={(event) => setLanguageFilter(event.target.value)}
              className="w-[8rem]"
            >
              {['すべて', ...languages].map((language) => (
                <option key={language} value={language}>
                  言語: {language}
                </option>
              ))}
            </Select>
          )}
        </div>

        <p className="text-[0.78125rem] text-muted-foreground tnum" aria-live="polite">
          {githubRepos.length} 件のうち {matchingRepos.length} 件
        </p>

        {shownRepos.length === 0 ? (
          <p className="rounded-xl border border-dashed border-line bg-inset px-4 py-6 text-center text-[0.84375rem] text-muted-foreground">
            {githubRepos.length === 0 ? '書き込める公開のリポジトリが見つかりませんでした。' : '当てはまるリポジトリはありません。'}
          </p>
        ) : (
          <div
            role="radiogroup"
            aria-label="リポジトリ"
            className="scroll-thin max-h-[16.25rem] space-y-1.5 overflow-y-auto rounded-xl border border-line bg-inset/50 p-1.5"
          >
            {shownRepos.map((item) => (
              <RepoRow
                key={item.id}
                repo={item}
                checked={draft.repoName === item.full_name}
                onSelect={() => selectRepo(item)}
              />
            ))}
          </div>
        )}

        {readingRepo && (
          <p role="status" className="inline-flex items-center gap-2 text-[0.84375rem] text-muted-foreground">
            <LoaderCircle className="size-3.5 ls-spin text-accent" aria-hidden />
            リポジトリの中を読んでいます...
          </p>
        )}
        {sourceResult.error && (
          <p role="alert" className="text-[0.84375rem] text-danger">
            {errorText(sourceResult.error)}
          </p>
        )}

        {repo && branches.length > 1 && (
          <div className="rounded-xl border border-accent-border bg-accent-soft/40 px-3.5 py-3">
            <Field
              label="どのブランチを動かしますか?"
              htmlFor="wizard-branch"
              hint="このブランチへ push するたびに、自動で入れ替わります。"
            >
              <Select id="wizard-branch" value={draft.branch} onChange={(event) => update({ branch: event.target.value, folderPath: null, method: null })} className="max-w-xs">
                {branches.map((branch) => (
                  <option key={branch} value={branch}>
                    {branch}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
        )}

        <div className="border-t border-line pt-3">
          <Button
            variant="ghost"
            size="xs"
            className="text-muted-foreground hover:text-foreground"
            onClick={() => setDisconnectOpen(true)}
          >
            <Unlink className="size-3.5" aria-hidden />
            GitHub との接続を解除する
          </Button>
        </div>
      </div>
    )
  }

  function renderQuestion() {
    /* 1. リポジトリ */
    if (questionStep === 0) return renderGithubStates()

    /* 2. フォルダ */
    if (questionStep === 1) {
      return (
        <div className="space-y-3">
          <p className="text-[0.875rem] leading-relaxed text-muted-foreground">アプリのコードがあるフォルダを選びます。</p>
          <p className="flex flex-wrap items-center gap-x-1.5 text-[0.8125rem]">
            <Mono className="font-medium text-foreground">{draft.repoName}</Mono>
            <span className="text-muted-foreground">
              {draft.branch && <>ブランチ <Mono>{draft.branch}</Mono></>}
            </span>
          </p>
          <div role="radiogroup" aria-label="フォルダ" className="space-y-1.5">
            {folders.map((folder) => {
              const path = folder.path || ''
              const checked = draft.folderPath === path
              const dockerfile = folder.kinds.includes('Dockerfile')
              return (
                <button
                  key={path || 'root'}
                  type="button"
                  role="radio"
                  aria-checked={checked}
                  onClick={() =>
                    update({
                      folderPath: path,
                      method: dockerfile ? (draft.method === 'railpack' ? 'railpack' : 'dockerfile') : 'railpack',
                    })
                  }
                  className={cn(
                    'flex w-full items-center gap-2.5 rounded-xl border px-3 py-2.5 text-left transition-colors',
                    checked ? 'border-accent bg-accent-soft' : 'border-line bg-surface hover:border-line-strong',
                  )}
                >
                  <span
                    className={cn(
                      'grid size-4 shrink-0 place-items-center rounded-full border',
                      checked ? 'border-accent bg-accent' : 'border-line-strong bg-surface',
                    )}
                    aria-hidden
                  >
                    {checked && <Check className="size-3 text-primary-foreground" />}
                  </span>
                  <Folder className="size-3.5 shrink-0 text-faint" aria-hidden />
                  <Mono className="min-w-0 flex-1 truncate font-medium text-foreground">
                    {path === '' ? '一番上(/)' : path}
                  </Mono>
                  {dockerfile && (
                    <span className="shrink-0 rounded-md bg-accent-soft px-1.5 py-px text-[0.71875rem] font-medium text-accent">
                      Dockerfile あり
                    </span>
                  )}
                </button>
              )
            })}
          </div>
        </div>
      )
    }

    /* 3. 組み立て方 */
    if (questionStep === 2) {
      const label = folderLabel(draft.folderPath)
      return (
        <div className="space-y-3">
          <p
            className={cn(
              'flex items-start gap-1.5 text-[0.84375rem] leading-relaxed',
              hasDockerfile ? 'text-success' : 'text-muted-foreground',
            )}
          >
            {hasDockerfile && <Check className="mt-0.5 size-3.5 shrink-0" aria-hidden />}
            {hasDockerfile
              ? `${label} に Dockerfile が見つかりました`
              : `${label} に Dockerfile はありません。おまかせ(Railpack)で組み立てます。`}
          </p>
          <div role="radiogroup" aria-label="組み立て方" className="space-y-1.5">
            {hasDockerfile && (
              <RadioCard
                checked={draft.method === 'dockerfile'}
                onSelect={() => update({ method: 'dockerfile' })}
                title="Dockerfile を使う"
                description="このフォルダの Dockerfile のとおりに組み立てます。"
              />
            )}
            <RadioCard
              checked={draft.method === 'railpack'}
              onSelect={() => update({ method: 'railpack' })}
              title="おまかせ(Railpack)"
              description="コードを見て、組み立て方を自動で決めます。"
            />
          </div>
        </div>
      )
    }

    /* 4. .env */
    if (questionStep === 3) {
      return (
        <div className="space-y-3">
          <p className="text-[0.875rem] leading-relaxed text-muted-foreground">
            .env は、秘密の値を書いておくファイルです。
          </p>
          <div role="radiogroup" aria-label=".env はあるか" className="space-y-1.5">
            <RadioCard
              checked={draft.envChoice === 'none'}
              onSelect={() => update({ envChoice: 'none' })}
              title="ありません"
              description="このまま進めます。"
            />
            <RadioCard
              checked={draft.envChoice === 'yes'}
              onSelect={() => update({ envChoice: 'yes' })}
              title="あります"
              description="API の鍵などの秘密の値を読み込みます。"
            />
          </div>
          {draft.envChoice === 'yes' && (
            <div>
              <label htmlFor="wizard-env" className="mb-1.5 block text-[0.84375rem] font-medium text-foreground">
                .env の中身
              </label>
              <textarea
                id="wizard-env"
                value={draft.envText}
                rows={6}
                spellCheck={false}
                placeholder="ここにドロップするか、貼り付けます"
                aria-invalid={Boolean(envError) || undefined}
                onDragOver={(event) => event.preventDefault()}
                onDrop={(event) => {
                  event.preventDefault()
                  const file = event.dataTransfer.files[0]
                  if (file) file.text().then((text) => update({ envText: text })).catch(() => undefined)
                }}
                onChange={(event) => update({ envText: event.target.value })}
                className={cn(textareaClass, envError && 'border-danger focus:border-danger')}
              />
              {envError ? (
                <FieldError>{envError}</FieldError>
              ) : (
                <FieldHint>「名前=値」の形で、1 行に 1 つ書きます。</FieldHint>
              )}
            </div>
          )}
        </div>
      )
    }

    /* 5. 設定ファイル */
    if (questionStep === 4) {
      return (
        <div className="space-y-3">
          <p className="text-[0.875rem] leading-relaxed text-muted-foreground">
            コードを変えずに差し替えたいファイルです。指定した場所に置きます。秘密の値は .env に入れてください。
          </p>
          <div role="radiogroup" aria-label="設定ファイルはあるか" className="space-y-1.5">
            <RadioCard
              checked={draft.configChoice === 'none'}
              onSelect={() => update({ configChoice: 'none' })}
              title="ありません"
              description="このまま進めます。"
            />
            <RadioCard
              checked={draft.configChoice === 'yes'}
              onSelect={() =>
                update({
                  configChoice: 'yes',
                  configFiles: draft.configFiles.length > 0 ? draft.configFiles : [{ path: '', content: '' }],
                })
              }
              title="あります"
              description="config.yaml などを置きます。"
            />
          </div>
          {draft.configChoice === 'yes' && (
            <div className="space-y-2.5">
              {draft.configFiles.map((file, index) => {
                const error = fileError(file, index)
                return (
                  <div key={index} className="rounded-xl border border-line bg-inset/60 p-2.5">
                    <div className="mb-1.5 flex items-center justify-between gap-2">
                      <p className="text-[0.78125rem] font-medium text-muted-foreground">{index + 1} つ目のファイル</p>
                      <Button
                        variant="ghost"
                        size="xs"
                        className="text-danger hover:bg-danger-soft hover:text-danger"
                        onClick={() => update({ configFiles: draft.configFiles.filter((_, indexItem) => indexItem !== index) })}
                      >
                        <X className="size-3.5" aria-hidden />
                        このファイルを外す
                      </Button>
                    </div>
                    <div className="space-y-2">
                      <div>
                        <label htmlFor={`wizard-file-path-${index}`} className="mb-1 block text-[0.8125rem] font-medium text-foreground">
                          置き場所(アプリの中のパス)
                        </label>
                        <input
                          id={`wizard-file-path-${index}`}
                          value={file.path}
                          spellCheck={false}
                          placeholder="/app/config.yaml"
                          aria-invalid={Boolean(error) || undefined}
                          onChange={(event) =>
                            update({
                              configFiles: draft.configFiles.map((item, indexItem) =>
                                indexItem === index ? { ...item, path: event.target.value } : item,
                              ),
                            })
                          }
                          className={cn(inputClass, 'font-mono text-[0.8125rem]', error && 'border-danger focus:border-danger')}
                        />
                        {error && <FieldError>{error}</FieldError>}
                      </div>
                      <div>
                        <label htmlFor={`wizard-file-content-${index}`} className="mb-1 block text-[0.8125rem] font-medium text-foreground">
                          中身
                        </label>
                        <textarea
                          id={`wizard-file-content-${index}`}
                          value={file.content}
                          rows={4}
                          spellCheck={false}
                          placeholder="貼り付けるか、ファイルをドロップします"
                          onDragOver={(event) => event.preventDefault()}
                          onDrop={(event) => {
                            event.preventDefault()
                            const dropped = event.dataTransfer.files[0]
                            if (!dropped) return
                            dropped
                              .text()
                              .then((text) =>
                                update({
                                  configFiles: draft.configFiles.map((item, indexItem) =>
                                    indexItem === index ? { ...item, content: text } : item,
                                  ),
                                }),
                              )
                              .catch(() => undefined)
                          }}
                          onChange={(event) =>
                            update({
                              configFiles: draft.configFiles.map((item, indexItem) =>
                                indexItem === index ? { ...item, content: event.target.value } : item,
                              ),
                            })
                          }
                          className={cn(textareaClass, 'resize-y')}
                        />
                      </div>
                    </div>
                  </div>
                )
              })}
              <Button
                variant="outline"
                size="xs"
                onClick={() => update({ configFiles: [...draft.configFiles, { path: '', content: '' }] })}
              >
                <Plus className="size-3.5" aria-hidden />
                ファイルを追加する
              </Button>
            </div>
          )}
        </div>
      )
    }

    /* 6. 外への公開 */
    if (questionStep === 5) {
      return (
        <div className="space-y-3">
          <div role="radiogroup" aria-label="外に公開するか" className="space-y-1.5">
            <RadioCard
              checked={draft.publish === true}
              onSelect={() =>
                update({
                  publish: true,
                  port: draft.portTouched ? draft.port : draft.method === 'dockerfile' ? exposePort : draft.port || '8000',
                })
              }
              title="はい、公開します"
              description="URL を知っている人が開けるように、ルートを作ります。"
            />
            <RadioCard
              checked={draft.publish === false}
              onSelect={() => update({ publish: false })}
              title="いいえ"
              description="公開 URL は作りません。"
            />
          </div>

          {draft.publish === true && (
            <div className="space-y-3 rounded-xl border border-line bg-inset/50 p-3.5">
              <div className="flex flex-wrap items-center gap-2">
                <span className="inline-flex h-5 items-center rounded-md bg-kroute-soft px-1.5 font-mono text-[0.71875rem] font-semibold text-kroute">
                  HTTP
                </span>
                <span className="text-[0.8125rem] text-muted-foreground">公開できるのは HTTP だけです。</span>
              </div>

              <div>
                <label htmlFor="wizard-port" className="mb-1.5 block text-[0.84375rem] font-medium text-foreground">
                  どのポートで待ち受けていますか?
                </label>
                <input
                  id="wizard-port"
                  value={draft.port}
                  inputMode="numeric"
                  aria-invalid={Boolean(portError) || undefined}
                  onChange={(event) => update({ port: event.target.value, portTouched: true })}
                  className={cn(
                    inputClass,
                    'w-[8.75rem] font-mono text-[0.84375rem] tnum',
                    portError && 'border-danger focus:border-danger',
                  )}
                />
                {portError ? (
                  <FieldError>{portError}</FieldError>
                ) : (
                  <FieldHint>
                    {draft.method === 'dockerfile'
                      ? 'Dockerfile の EXPOSE から入れています。'
                      : '待ち受けている HTTP のポートです。分からなければ 8000 のままで大丈夫です。'}
                  </FieldHint>
                )}
              </div>

              <div>
                <p className="mb-1.5 text-[0.84375rem] font-medium text-foreground">公開 URL</p>
                <div
                  className={cn(
                    'flex h-[2.125rem] items-center rounded-lg border bg-surface px-2.5 text-[0.84375rem] focus-within:ring-2 focus-within:ring-accent/15',
                    hostError ? 'border-danger' : 'border-line hover:border-line-strong focus-within:border-accent',
                  )}
                >
                  <span className="shrink-0 font-mono text-muted-foreground select-none">{scheme}://</span>
                  <input
                    value={draft.hostName}
                    onChange={(event) => update({ hostName: event.target.value })}
                    aria-label="公開 URL の名前"
                    aria-invalid={Boolean(hostError) || undefined}
                    spellCheck={false}
                    autoComplete="off"
                    className="min-w-0 flex-1 bg-transparent px-0.5 font-mono text-[0.84375rem] text-foreground outline-none"
                  />
                  <span className="shrink-0 font-mono text-muted-foreground select-none">{suffix}</span>
                </div>
                <div className="mt-1.5 flex flex-wrap items-center justify-between gap-1.5">
                  <p className="text-[0.8125rem] text-muted-foreground">
                    できあがる URL:{' '}
                    <Mono className="text-foreground">{`${scheme}://${hostName || '…'}${suffix}`}</Mono>
                  </p>
                  <button
                    type="button"
                    onClick={() => update({ hostName: `app-${randomSuffix(6)}` })}
                    className="inline-flex shrink-0 items-center gap-1 text-[0.78125rem] font-medium text-accent hover:underline"
                  >
                    <RefreshCw className="size-3" aria-hidden />
                    別のランダムな名前にする
                  </button>
                </div>
                {hostError && <FieldError>{hostError}</FieldError>}
              </div>
            </div>
          )}
        </div>
      )
    }

    /* 7. 内部の通信 */
    if (questionStep === 6) {
      return (
        <div className="space-y-3">
          <div role="radiogroup" aria-label="同じプロジェクトのワークロードから通信するか" className="space-y-1.5">
            <RadioCard
              checked={draft.exposeService === false}
              onSelect={() => update({ exposeService: false })}
              title="いいえ"
              description="ほかのワークロードからは呼びません。"
            />
            <RadioCard
              checked={draft.exposeService === true}
              onSelect={() => update({ exposeService: true })}
              title="はい"
              description="ほかのワークロードから呼べるように、サービスを作ります。"
            />
          </div>

          {draft.exposeService === true && (
            <div className="grid gap-3 rounded-xl border border-line bg-inset/50 p-3.5 sm:grid-cols-2">
              <div>
                <p className="mb-1.5 text-[0.84375rem] font-medium text-foreground">通信の種類</p>
                <Segmented
                  ariaLabel="通信の種類"
                  value={draft.serviceProtocol}
                  onChange={(value) => update({ serviceProtocol: value })}
                  options={[
                    { value: 'tcp', label: 'TCP' },
                    { value: 'udp', label: 'UDP' },
                  ]}
                />
              </div>
              <div>
                <label htmlFor="wizard-service-port" className="mb-1.5 block text-[0.84375rem] font-medium text-foreground">
                  ポート
                </label>
                <input
                  id="wizard-service-port"
                  value={draft.servicePort}
                  inputMode="numeric"
                  aria-invalid={Boolean(servicePortError) || undefined}
                  onChange={(event) => update({ servicePort: event.target.value })}
                  className={cn(
                    inputClass,
                    'w-[8.75rem] font-mono text-[0.84375rem] tnum',
                    servicePortError && 'border-danger focus:border-danger',
                  )}
                />
                {servicePortError && <FieldError>{servicePortError}</FieldError>}
              </div>
            </div>
          )}
        </div>
      )
    }

    /* 8. データ */
    if (questionStep === 7) {
      return (
        <div className="space-y-3">
          <div role="radiogroup" aria-label="データを残すか" className="space-y-1.5">
            <RadioCard
              checked={draft.persistData === false}
              onSelect={() => update({ persistData: false })}
              title="いいえ"
              description="起動し直すと、アプリの中に書いたファイルは消えます。"
            />
            <RadioCard
              checked={draft.persistData === true}
              onSelect={() => update({ persistData: true, count: 1 })}
              title="はい、残します"
              description="投稿や画像などを、消えないようにします。"
            />
          </div>

          {draft.persistData === true && (
            <div className="space-y-2.5 rounded-xl border border-line bg-inset/50 p-3.5">
              <p className="text-[0.84375rem] leading-relaxed text-muted-foreground">
                アプリがデータを保存するフォルダパスを入れてください。絶対パス(/ で始まるパス)をおすすめします。
              </p>
              {draft.mounts.map((mount, index) => {
                const error = mountError(mount)
                return (
                  <div key={index} className="rounded-lg border border-line bg-surface px-2.5 py-2">
                    <div className="flex flex-wrap items-end gap-2">
                      <div>
                        <label htmlFor={`wizard-mount-size-${index}`} className="mb-1 block text-[0.78125rem] text-muted-foreground">
                          容量(MB)
                        </label>
                        <input
                          id={`wizard-mount-size-${index}`}
                          value={mount.size_mb}
                          inputMode="numeric"
                          onChange={(event) =>
                            update({
                              mounts: draft.mounts.map((item, indexItem) =>
                                indexItem === index ? { ...item, size_mb: event.target.value } : item,
                              ),
                            })
                          }
                          className={cn(inputClass, 'h-8 w-[6.5rem] font-mono text-[0.8125rem] tnum')}
                        />
                      </div>
                      <ArrowRight className="mb-2 size-3.5 shrink-0 text-faint" aria-hidden />
                      <div className="min-w-[10rem] flex-1">
                        <label htmlFor={`wizard-mount-path-${index}`} className="mb-1 block text-[0.78125rem] text-muted-foreground">
                          マウントするパス
                        </label>
                        <input
                          id={`wizard-mount-path-${index}`}
                          value={mount.path}
                          spellCheck={false}
                          placeholder="/app/data"
                          onChange={(event) =>
                            update({
                              mounts: draft.mounts.map((item, indexItem) =>
                                indexItem === index ? { ...item, path: event.target.value } : item,
                              ),
                            })
                          }
                          className={cn(inputClass, 'h-8 font-mono text-[0.8125rem]')}
                        />
                      </div>
                      {draft.mounts.length >= 2 && (
                        <button
                          type="button"
                          aria-label={`${index + 1} 行目のマウントを外す`}
                          onClick={() => update({ mounts: draft.mounts.filter((_, indexItem) => indexItem !== index) })}
                          className="mb-0.5 grid size-7 shrink-0 place-items-center rounded-lg text-faint hover:bg-danger-soft hover:text-danger"
                        >
                          <X className="size-3.5" aria-hidden />
                        </button>
                      )}
                    </div>
                    {error && <FieldError>{error}</FieldError>}
                  </div>
                )
              })}
              <div className="flex flex-wrap items-center gap-1.5">
                <Button
                  variant="outline"
                  size="xs"
                  onClick={() => update({ mounts: [...draft.mounts, { size_mb: '1024', path: '' }] })}
                >
                  <Plus className="size-3.5" aria-hidden />
                  行を追加する
                </Button>
                <Select
                  aria-label="よく使う容量から選ぶ"
                  value=""
                  onChange={(event) => {
                    if (!event.target.value) return
                    const lastIndex = draft.mounts.length - 1
                    update({
                      mounts: draft.mounts.map((item, index) =>
                        index === lastIndex ? { ...item, size_mb: event.target.value } : item,
                      ),
                    })
                  }}
                  className="w-[15rem] [&>select]:h-7 [&>select]:text-[0.8125rem]"
                >
                  <option value="">よく使う容量を入れる…</option>
                  {capacityOptions.map((size) => (
                    <option key={size} value={String(size)}>
                      {size.toLocaleString('ja-JP')} MB
                    </option>
                  ))}
                </Select>
              </div>
            </div>
          )}

          <p className="text-[0.8125rem] leading-relaxed text-muted-foreground">
            データベースは、別のワークロードとして、あとからテンプレートで追加します。
          </p>
        </div>
      )
    }

    /* 9. どう動かすか */
    if (questionStep === 8) {
      return (
        <div className="space-y-4">
          <div>
            <p className="mb-1.5 text-[0.84375rem] font-medium text-foreground">ビルドの後、どうしますか?</p>
            <div role="radiogroup" aria-label="ビルドの後どうするか" className="space-y-1.5">
              <RadioCard
                checked={draft.runMode === 'workload'}
                onSelect={() => update({ runMode: 'workload', count: draft.persistData ? 1 : draft.count || 1 })}
                title="ワークロードとして起動する"
                description="動かし続けます。"
              />
              <RadioCard
                checked={draft.runMode === 'job'}
                onSelect={() => update({ runMode: 'job' })}
                title="ジョブにする"
                description="押したときに 1 回動かします(1 時間で打ち切り)。予定は、ジョブの画面で決められます。"
              />
              <RadioCard
                checked={draft.runMode === 'spec'}
                onSelect={() => update({ runMode: 'spec' })}
                title="spec を保存するだけ"
                description="あとで、spec の画面から起動します。"
              />
            </div>
            <p className="mt-1.5 text-[0.78125rem] text-muted-foreground">どれを選んでも、中で spec(起動の設定)が作られます。</p>
          </div>

          {draft.runMode === 'job' && (
            <div>
              <label htmlFor="wizard-job-command" className="mb-1.5 block text-[0.84375rem] font-medium text-foreground">
                実行するコマンド
              </label>
              <input
                id="wizard-job-command"
                value={draft.jobCommand}
                spellCheck={false}
                placeholder="python send_digest.py"
                onChange={(event) => update({ jobCommand: event.target.value })}
                className={cn(inputClass, 'font-mono text-[0.84375rem]')}
              />
            </div>
          )}

          {draft.runMode !== null && (
            <>
              <div>
                <p className="mb-2 text-[0.84375rem] font-medium text-foreground">1 台の CPU とメモリ</p>
                <SizePicker
                  value={{ cpu: draft.cpu, memory_mb: draft.memoryMb }}
                  onChange={(size) => update({ cpu: size.cpu, memoryMb: size.memory_mb })}
                />
              </div>

              {draft.runMode === 'workload' && (
                <div>
                  <p className="mb-1.5 text-[0.84375rem] font-medium text-foreground">台数</p>
                  <ReplicaPicker
                    value={replicas}
                    onChange={(count) => update({ count })}
                    min={1}
                    max={draft.persistData ? 1 : 5}
                    disabled={Boolean(draft.persistData)}
                  />
                  <p className="mt-1.5 text-[0.8125rem] leading-relaxed text-muted-foreground">
                    {draft.persistData
                      ? 'データを残すワークロードは、1 台で動かします。'
                      : '2 台以上にすると、1 台が止まっても開けます。同じものが並んで動くので、台数の分だけ CPU とメモリを使います。'}
                  </p>
                </div>
              )}

              <div
                className={cn(
                  'rounded-xl border px-3 py-2.5 text-[0.8125rem]',
                  overLimit ? 'border-danger-border bg-danger-soft/50' : 'border-line bg-inset',
                )}
              >
                <p className={overLimit ? 'text-danger' : 'text-muted-foreground'}>
                  合わせて <span className="font-medium text-foreground tnum">{formatCpu(Math.round(requestCpu * 100) / 100)} コア</span>・
                  <span className="font-medium text-foreground tnum">{requestMem.toLocaleString('ja-JP')} MB</span> を使います。
                  使える残りは{' '}
                  <span className="tnum">
                    {formatCpu(Math.max(0, Math.round((remainingCpuBefore - requestCpu) * 100) / 100))} コア
                  </span>
                  ・
                  <span className="tnum">{Math.max(0, remainingMemBefore - requestMem).toLocaleString('ja-JP')} MB</span> です。
                </p>
                {overLimit && (
                  <p role="alert" className="mt-1.5 font-medium text-danger">
                    CPU(とメモリ)が、使える残りを超えます。小さくするか、使っていないワークロードを止めてください。
                  </p>
                )}
              </div>
            </>
          )}
        </div>
      )
    }

    /* 10. 確認 */
    const rows: { label: string; value: React.ReactNode; step: number }[] = [
      { label: 'リポジトリ', value: `${draft.repoName}(${draft.branch})`, step: 0 },
      { label: 'フォルダ', value: folderLabel(draft.folderPath), step: 1 },
      { label: '組み立て方', value: draft.method === 'dockerfile' ? 'Dockerfile を使う' : 'おまかせ(Railpack)', step: 2 },
      {
        label: '.env',
        value: draft.envChoice === 'yes' ? `${draft.envText.split('\n').filter((line) => line.trim() !== '').length} 件` : 'なし',
        step: 3,
      },
      {
        label: '設定ファイル',
        value: draft.configChoice === 'yes' ? `${draft.configFiles.length} 件` : 'なし',
        step: 4,
      },
      {
        label: '外への公開',
        value:
          draft.publish === true
            ? `${scheme}://${hostName}${suffix}(HTTP・ポート ${draft.port})`
            : '公開しない',
        step: 5,
      },
      {
        label: '内部の通信',
        value: draft.exposeService === true ? `${draft.serviceProtocol.toUpperCase()}・ポート ${draft.servicePort}` : 'なし',
        step: 6,
      },
      {
        label: 'データ',
        value:
          draft.persistData === true
            ? draft.mounts.map((mount) => `${mount.size_mb} MB → ${mount.path}`).join('、')
            : 'なし',
        step: 7,
      },
      {
        label: 'ビルドの後',
        value:
          draft.runMode === 'job'
            ? `ジョブにする(${draft.jobCommand})`
            : draft.runMode === 'spec'
              ? 'spec を保存するだけ'
              : `ワークロードとして起動する(${replicas} 台)`,
        step: 8,
      },
    ]

    return (
      <div className="space-y-3">
        <div>
          <label htmlFor="wizard-name" className="mb-1.5 block text-[0.84375rem] font-medium text-foreground">
            ワークロードの名前
          </label>
          <input
            id="wizard-name"
            value={draft.workloadName}
            spellCheck={false}
            autoComplete="off"
            placeholder="attendance-web"
            aria-invalid={Boolean(trimmedName !== '' && nameError) || undefined}
            onChange={(event) => update({ workloadName: event.target.value })}
            className={cn(
              inputClass,
              'max-w-sm font-mono text-[0.84375rem]',
              trimmedName !== '' && nameError && 'border-danger focus:border-danger',
            )}
          />
          {trimmedName !== '' && nameError ? (
            <FieldError>{nameError}</FieldError>
          ) : (
            <FieldHint>小文字の英字で始めて、英数字とハイフンで入れてください。</FieldHint>
          )}
        </div>

        <div className="relative scroll-thin overflow-x-auto rounded-card border border-line">
          <table className="w-full min-w-[32.5rem] text-left text-[0.84375rem]">
            <thead className="bg-inset/70 text-[0.78125rem] text-muted-foreground">
              <tr>
                <th scope="col" className="w-[6.75rem] px-3 py-2 font-medium">項目</th>
                <th scope="col" className="px-3 py-2 font-medium">内容</th>
                <th scope="col" className="w-[4rem] px-3 py-2 font-medium">
                  <span className="sr-only">直す</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {rows.map((row) => (
                <tr key={row.label}>
                  <th scope="row" className="px-3 py-2 text-left font-medium text-muted-foreground">
                    {row.label}
                  </th>
                  <td className="px-3 py-2 break-words text-foreground">{row.value}</td>
                  <td className="px-3 py-2 text-right">
                    <button
                      type="button"
                      onClick={() => goTo(row.step)}
                      aria-label={`${row.label} を直す`}
                      className="text-[0.8125rem] font-medium text-accent underline-offset-4 hover:underline"
                    >
                      直す
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <Callout tone="info">
          この内容で、スペックの最初の版(v1)を作ります。GitHub のリポジトリには自動更新用のファイルを 1 つ追加します。
        </Callout>

        {submitError && (
          <p role="alert" className="rounded-lg border border-danger-border bg-danger-soft/60 px-3 py-2 text-[0.84375rem] font-medium text-danger">
            {submitError}
          </p>
        )}
      </div>
    )
  }

  /* -------------------------- 画面 -------------------------- */

  return (
    <div className="mx-auto max-w-[61.25rem] px-4 py-5 lg:px-6">
      <h1 className="mb-2 text-[1.25rem] leading-tight font-semibold text-foreground">ワークロードを追加する</h1>
      {rail}

      {noticeText && (
        <div
          role="status"
          className={cn(
            'mt-3 flex items-start gap-2 rounded-xl border px-3 py-2.5 text-[0.84375rem] leading-relaxed',
            returnNotice === 'connected'
              ? 'border-success/25 bg-success-soft/70 text-foreground'
              : 'border-danger-border bg-danger-soft/70 text-foreground',
          )}
        >
          {returnNotice === 'connected' ? (
            <Check className="mt-0.5 size-3.5 shrink-0 text-success" aria-hidden />
          ) : (
            <X className="mt-0.5 size-3.5 shrink-0 text-danger" aria-hidden />
          )}
          <span>{noticeText}</span>
        </div>
      )}

      <section className="mt-3 rounded-card border border-line bg-surface shadow-card">
        <div className="px-4 pt-4 pb-5 sm:px-6">
          <p className="text-[0.78125rem] font-medium text-muted-foreground tnum">質問 {questionStep + 1} / 10</p>
          <h2 className="mt-1 text-[1.125rem] leading-snug font-semibold text-balance">
            {QUESTION_TITLES[questionStep]}
            {QUESTION_TERMS[questionStep].length > 0 && (
              <span className="ml-2 inline-flex flex-wrap items-center gap-x-2 gap-y-1 align-middle text-[0.8125rem] font-normal">
                {QUESTION_TERMS[questionStep].map((term) => (
                  <TermLink key={term} term={term} />
                ))}
              </span>
            )}
          </h2>

          <div className="mt-4">{renderQuestion()}</div>
        </div>

        <div className="sticky bottom-0 z-10 flex flex-wrap items-center justify-between gap-2 rounded-b-card border-t border-line bg-surface/96 px-4 py-3 backdrop-blur sm:px-5">
          {questionStep === 0 ? (
            <Link href={`/projects/${projectId}/add`} className={buttonClass('outline', 'md')}>
              戻る
            </Link>
          ) : (
            <Button variant="outline" size="md" onClick={() => goTo(questionStep - 1)}>
              戻る
            </Button>
          )}
          <div className="flex items-center gap-2">
            {!canNext && (
              <span className="hidden text-[0.78125rem] text-muted-foreground sm:inline" aria-live="polite">
                答えを入れると次へ進めます
              </span>
            )}
            <Button variant="primary" size="md" onClick={goNext} disabled={!canNext || submitting}>
              {questionStep === 9 ? 'この内容で追加する' : '次へ'}
            </Button>
          </div>
        </div>
      </section>

      <p className="mt-3 text-[0.78125rem] text-muted-foreground">
        入力は自動で下書きに保存されます。閉じても「続きから」で、同じ問いに戻れます。
      </p>

      <ConfirmDialog
        open={disconnectOpen}
        onOpenChange={setDisconnectOpen}
        title="GitHub との接続を解除しますか?"
        confirmLabel="解除する"
        onConfirm={() => {
          setReturnNotice('')
          update({ repoName: '', branch: '', folderPath: null, method: null })
          void githubApi
            .disconnect()
            .then(() => connection.mutate())
            .catch((caught) => setSubmitError(errorText(caught)))
        }}
      >
        作ったワークロードは、そのまま動き続けます。自動更新は、つなぎ直すまで止まります。
      </ConfirmDialog>
    </div>
  )
}
