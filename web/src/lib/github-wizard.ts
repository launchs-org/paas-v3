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
