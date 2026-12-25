export interface WizardConfigFile {
  path: string
  content: string
}

export interface WizardMount {
  size_mb: string
  path: string
}

export interface WizardDraft {
  step: number
  repoName: string
  branch: string
  folderPath: string | null
  method: 'dockerfile' | 'railpack' | null
  envChoice: 'none' | 'yes' | null
  envText: string
  configChoice: 'none' | 'yes' | null
  configFiles: WizardConfigFile[]
  publish: boolean | null
  port: string
  portTouched: boolean
  hostName: string
  exposeService: boolean | null
  serviceProtocol: 'tcp' | 'udp'
  servicePort: string
  persistData: boolean | null
  mounts: WizardMount[]
  runMode: 'workload' | 'job' | 'spec' | null
  jobCommand: string
  cpu: number
  memoryMb: number
  count: number
  workloadName: string
}

export function emptyDraft(): WizardDraft {
  return {
    step: 0,
    repoName: '',
    branch: '',
    folderPath: null,
    method: null,
    envChoice: null,
    envText: '',
    configChoice: null,
    configFiles: [{ path: '', content: '' }],
    publish: null,
    port: '8000',
    portTouched: false,
    hostName: '',
    exposeService: null,
    serviceProtocol: 'tcp',
    servicePort: '8000',
    persistData: null,
    mounts: [{ size_mb: '1024', path: '' }],
    runMode: null,
    jobCommand: '',
    cpu: 0.25,
    memoryMb: 256,
    count: 1,
    workloadName: '',
  }
}

/** 「作成中」の下書きから続きを始めるときの内容(モック) */
export function presetDraft(id: string): WizardDraft | null {
  if (id !== 'draft-notion') return null
  return {
    ...emptyDraft(),
    step: 9,
    repoName: 'yui/attendance-app',
    branch: 'main',
    folderPath: '',
    method: 'railpack',
    envChoice: 'yes',
    envText: 'NOTION_TOKEN=secret_demo_token\nNOTION_DATABASE_ID=9f2c1ab',
    configChoice: 'none',
    publish: true,
    port: '3000',
    portTouched: true,
    hostName: 'notion-sync',
    exposeService: false,
    persistData: false,
    runMode: 'workload',
    cpu: 0.25,
    memoryMb: 256,
    count: 1,
    workloadName: 'notion-sync',
  }
}

/*
 * 入力の途中は、この画面を開いている間ずっと覚えておく。
 * 別の画面へ移って戻ってきても、同じ問いから続けられる。
 */
let stored: WizardDraft | null = null

export function loadWizardDraft() {
  return stored
}

export function saveWizardDraft(draft: WizardDraft) {
  stored = draft
}

export function clearWizardDraft() {
  stored = null
}

/* 追加を始めたあとの、ビルドの結び付き(モック) */
export interface WizardLink {
  id: string
  name: string
  repository: string
  branch: string
  publish: boolean
  hostName: string
  runMode: 'workload' | 'job' | 'spec'
}

let activeLink: WizardLink | null = null

export function setActiveLink(link: WizardLink) {
  activeLink = link
}

export function getActiveLink(linkId: string): WizardLink | null {
  if (activeLink?.id === linkId) return activeLink
  return null
}
