import type {
  AccessLogEntry,
  AdminAuditLog,
  AdminBlock,
  AdminInvitation,
  AdminLoginEvent,
  AdminOverview,
  AdminUser,
  AdminWorkload,
  GithubFolder,
  GithubLink,
  GithubRepo,
  JobDef,
  JobRun,
  Limits,
  LogEntry,
  LoginEvent,
  Project,
  ResourceSeries,
  Route,
  Service,
  SpecBuild,
  SpecDraft,
  SpecTemplate,
  SuspiciousIp,
  TemplateDetail,
  TemplateItem,
  Usage,
  User,
  Volume,
  WorkloadDetail,
} from './types'
import { seeded } from './utils'

export const CURRENT_PROJECT_ID = 'prj-attendance'
export const DOMAIN_SUFFIX = 'example.com'

export const currentUser: User = {
  id: 'u-yui',
  user_name: 'yui',
  role: 'admin',
  must_change_password: false,
}

export const projects: Project[] = [
  { id: 'prj-attendance', name: 'サークルの出欠アプリ', status: 'active', created_at: '2026年11月2日' },
  { id: 'prj-notes', name: 'yui の技術メモ', status: 'active', created_at: '2026年10月18日' },
  { id: 'prj-hackathon', name: 'ハッカソン 2026 冬', status: 'creating', created_at: '2026年12月25日' },
]

export function getProject(id: string) {
  return projects.find((p) => p.id === id) ?? projects[0]
}

/* ------------------------------------------------------------------ */
/* ワークロード                                                          */
/* ------------------------------------------------------------------ */

export const workloads: WorkloadDetail[] = [
  {
    id: 'wl-web',
    name: 'attendance-web',
    image: 'ghcr.io/launchs/attendance-web:34',
    status: 'running',
    runtime_status: 'running',
    count: 1,
    ready_count: 1,
    spec_version: 34,
    observed_spec_version: 34,
    reflected: true,
    cpu: 0.5,
    memory_mb: 512,
    ports: [{ name: 'web', port: 3000, protocol: 'http' }],
    mounts: [{ volume: 'uploads', path: '/app/public/uploads' }],
    command: [],
    args: [],
    env_names: ['DATABASE_URL', 'API_URL', 'SESSION_SECRET', 'NEXT_PUBLIC_SITE_NAME', 'TZ'],
    file_paths: ['/app/config/site.json'],
    urls: ['https://attendance-run.example.com'],
    internal_address: 'attendance-web.attendance.cluster.local:3000',
    problems: [],
    created_at: '2026年11月2日',
    origin: { kind: 'github', repository: 'yui/attendance-app', template_id: '', template_name: '' },
    database: false,
    last_reflected_at: '2026年12月25日 11:20',
    env: [
      { name: 'DATABASE_URL', value: 'mysql://app:zT4k…@attendance-db.attendance.cluster.local:3306/attendance', secret: true },
      { name: 'API_URL', value: 'http://attendance-api.attendance.cluster.local:8000', secret: false },
      { name: 'SESSION_SECRET', value: 'f3b9c2a7e14d4a0b8c6e9d1f2a7b5c30', secret: true },
      { name: 'NEXT_PUBLIC_SITE_NAME', value: 'サークルの出欠アプリ', secret: false },
      { name: 'TZ', value: 'Asia/Tokyo', secret: false },
    ],
    files: [
      {
        path: '/app/config/site.json',
        content: '{\n  "title": "サークルの出欠アプリ",\n  "defaultEvent": "週次のミーティング"\n}',
        secret: false,
      },
    ],
    versions: [
      {
        version: 34,
        image: 'ghcr.io/launchs/attendance-web:34',
        cpu: 0.5,
        memory_mb: 512,
        current: true,
        created_at: '2026年12月25日 11:20',
        changes: [
          { kind: 'changed', text: '環境変数 NEXT_PUBLIC_SITE_NAME を変更' },
          { kind: 'changed', text: 'イメージを更新' },
        ],
      },
      {
        version: 33,
        image: 'ghcr.io/launchs/attendance-web:33',
        cpu: 0.5,
        memory_mb: 512,
        current: false,
        created_at: '2026年12月20日 09:02',
        changes: [{ kind: 'changed', text: 'イメージを更新' }],
      },
      {
        version: 32,
        image: 'ghcr.io/launchs/attendance-web:32',
        cpu: 0.5,
        memory_mb: 512,
        current: false,
        created_at: '2026年12月14日 21:48',
        changes: [
          { kind: 'added', text: '環境変数 TZ を追加' },
          { kind: 'changed', text: 'イメージを更新' },
        ],
      },
      {
        version: 31,
        image: 'ghcr.io/launchs/attendance-web:31',
        cpu: 0.25,
        memory_mb: 256,
        current: false,
        created_at: '2026年12月8日 18:30',
        changes: [
          { kind: 'changed', text: 'CPU を 0.25 コアから 0.5 コアに変更' },
          { kind: 'changed', text: 'メモリを 256 MB から 512 MB に変更' },
        ],
      },
      {
        version: 30,
        image: 'ghcr.io/launchs/attendance-web:30',
        cpu: 0.25,
        memory_mb: 256,
        current: false,
        created_at: '2026年12月1日 10:12',
        changes: [{ kind: 'added', text: '設定ファイル /app/config/site.json を追加' }],
      },
    ],
    containers: [
      {
        name: 'attendance-web-7c9f4b-x2k',
        state: 'running',
        restarts: 0,
        started_at: '12月25日 11:21',
        spec_version: 34,
      },
    ],
    scaling_events: [
      { time: '12月25日 11:21', state: '稼働中', count: 1, version: 34 },
      { time: '12月14日 21:50', state: '稼働中', count: 1, version: 32 },
      { time: '12月8日 18:32', state: '稼働中', count: 1, version: 31 },
    ],
    terminated: [{ name: 'attendance-web-7c9f4b-h8p', state: 'terminated', restarts: 0, started_at: '12月20日 09:04', spec_version: 33, reason: '更新のため入れ替え', exit_code: 0 }],
    spec_id: 'spec-web',
    github: { repository: 'yui/attendance-app', branch: 'main', auto_update: true, commit: '9f2c1ab' },
    created_label: '2026年11月2日',
    database_links: [],
  },
  {
    id: 'wl-api',
    name: 'attendance-api',
    image: 'ghcr.io/launchs/attendance-api:12',
    status: 'running',
    runtime_status: 'running',
    count: 2,
    ready_count: 2,
    spec_version: 12,
    observed_spec_version: 12,
    reflected: true,
    cpu: 0.25,
    memory_mb: 256,
    ports: [{ name: 'api', port: 8000, protocol: 'http' }],
    mounts: [],
    command: ['uvicorn'],
    args: ['app.main:app', '--host', '0.0.0.0', '--port', '8000'],
    env_names: ['DATABASE_URL', 'ALLOWED_ORIGINS'],
    file_paths: [],
    urls: ['https://attendance-run.example.com/api'],
    internal_address: 'attendance-api.attendance.cluster.local:8000',
    problems: [],
    created_at: '2026年11月2日',
    origin: { kind: 'image', repository: '', template_id: '', template_name: '' },
    database: false,
    last_reflected_at: '2026年12月23日 16:40',
    env: [
      { name: 'DATABASE_URL', value: 'mysql://app:zT4k…@attendance-db.attendance.cluster.local:3306/attendance', secret: true },
      { name: 'ALLOWED_ORIGINS', value: 'https://attendance-run.example.com', secret: false },
    ],
    files: [],
    versions: [
      {
        version: 12,
        image: 'ghcr.io/launchs/attendance-api:12',
        cpu: 0.25,
        memory_mb: 256,
        current: true,
        created_at: '2026年12月23日 16:40',
        changes: [{ kind: 'changed', text: 'イメージを更新' }],
      },
      {
        version: 11,
        image: 'ghcr.io/launchs/attendance-api:11',
        cpu: 0.25,
        memory_mb: 256,
        current: false,
        created_at: '2026年12月16日 13:05',
        changes: [{ kind: 'added', text: '環境変数 ALLOWED_ORIGINS を追加' }],
      },
      {
        version: 10,
        image: 'ghcr.io/launchs/attendance-api:10',
        cpu: 0.25,
        memory_mb: 256,
        current: false,
        created_at: '2026年12月2日 08:44',
        changes: [
          { kind: 'added', text: 'Command を設定' },
          { kind: 'added', text: 'Args を設定' },
        ],
      },
    ],
    containers: [
      { name: 'attendance-api-5d8b7c-m4q', state: 'running', restarts: 0, started_at: '12月23日 16:41', spec_version: 12 },
      { name: 'attendance-api-5d8b7c-r7t', state: 'running', restarts: 1, started_at: '12月24日 03:12', spec_version: 12 },
    ],
    scaling_events: [
      { time: '12月24日 03:12', state: '稼働中', count: 2, version: 12 },
      { time: '12月23日 16:41', state: '稼働中', count: 1, version: 12 },
      { time: '12月16日 13:06', state: '稼働中', count: 1, version: 11 },
    ],
    terminated: [{ name: 'attendance-api-5d8b7c-q1z', state: 'terminated', restarts: 0, started_at: '12月23日 16:41', spec_version: 12, reason: '台数を 1 から 2 に変更', exit_code: 0 }],
    spec_id: 'spec-api',
    github: null,
    created_label: '2026年11月2日',
    database_links: ['attendance-db'],
  },
  {
    id: 'wl-db',
    name: 'attendance-db',
    image: 'mysql:8.4',
    status: 'running',
    runtime_status: 'running',
    count: 1,
    ready_count: 1,
    spec_version: 5,
    observed_spec_version: 5,
    reflected: true,
    cpu: 1,
    memory_mb: 1024,
    ports: [{ name: 'mysql', port: 3306, protocol: 'tcp' }],
    mounts: [{ volume: 'db-data', path: '/var/lib/mysql' }],
    command: [],
    args: [],
    env_names: ['MYSQL_DATABASE', 'MYSQL_USER', 'MYSQL_PASSWORD', 'MYSQL_ROOT_PASSWORD'],
    file_paths: [],
    urls: [],
    internal_address: 'attendance-db.attendance.cluster.local:3306',
    problems: [],
    created_at: '2026年11月2日',
    origin: { kind: 'template', repository: '', template_id: 'mysql', template_name: 'MySQL' },
    database: true,
    last_reflected_at: '2026年12月10日 14:00',
    env: [
      { name: 'MYSQL_DATABASE', value: 'attendance', secret: false },
      { name: 'MYSQL_USER', value: 'app', secret: false },
      { name: 'MYSQL_PASSWORD', value: 'zT4kN8fP2sQx', secret: true },
      { name: 'MYSQL_ROOT_PASSWORD', value: 'Qm9vW3rL7yKd', secret: true },
    ],
    files: [],
    versions: [
      {
        version: 5,
        image: 'mysql:8.4',
        cpu: 1,
        memory_mb: 1024,
        current: true,
        created_at: '2026年12月10日 14:00',
        changes: [{ kind: 'changed', text: 'メモリを 512 MB から 1024 MB に変更' }],
      },
      {
        version: 4,
        image: 'mysql:8.4',
        cpu: 0.5,
        memory_mb: 512,
        current: false,
        created_at: '2026年11月20日 09:30',
        changes: [{ kind: 'changed', text: 'イメージを mysql:8.0 から mysql:8.4 に変更' }],
      },
      {
        version: 1,
        image: 'mysql:8.0',
        cpu: 0.5,
        memory_mb: 512,
        current: false,
        created_at: '2026年11月2日 10:05',
        changes: [],
      },
    ],
    containers: [{ name: 'attendance-db-0', state: 'running', restarts: 0, started_at: '12月10日 14:02', spec_version: 5 }],
    scaling_events: [
      { time: '12月10日 14:02', state: '稼働中', count: 1, version: 5 },
      { time: '11月20日 09:32', state: '稼働中', count: 1, version: 4 },
    ],
    terminated: [],
    spec_id: 'spec-db',
    github: null,
    created_label: '2026年11月2日',
    database_links: [],
  },
  {
    id: 'wl-worker',
    name: 'reminder-worker',
    image: 'ghcr.io/launchs/reminder:8',
    status: 'problem',
    runtime_status: 'crashloop',
    count: 1,
    ready_count: 0,
    spec_version: 8,
    observed_spec_version: 8,
    reflected: true,
    cpu: 0.25,
    memory_mb: 256,
    ports: [],
    mounts: [],
    command: [],
    args: [],
    env_names: ['DATABASE_URL', 'SMTP_URL', 'REMIND_HOUR'],
    file_paths: [],
    urls: [],
    internal_address: 'reminder-worker.attendance.cluster.local:8080',
    problems: [
      {
        code: 'crashloop',
        title: 'コンテナが起動しては止まる、をくり返しています。',
        causes: [
          '起動に必要な環境変数が足りない、または値が違う',
          'メモリが足りずに止まっている',
          '起動するコマンドが、このイメージに無い',
        ],
        next_steps: [
          'ログのタブで、エラーが出ている行を確認する',
          '環境変数 SMTP_URL をもう一度確かめる',
          'メモリを 256 MB から 512 MB に増やしてみる',
        ],
      },
    ],
    created_at: '2026年12月22日',
    origin: { kind: 'image', repository: '', template_id: '', template_name: '' },
    database: false,
    last_reflected_at: '2026年12月25日 09:15',
    env: [
      { name: 'DATABASE_URL', value: 'mysql://app:zT4k…@attendance-db.attendance.cluster.local:3306/attendance', secret: true },
      { name: 'SMTP_URL', value: 'smtp://mail.example.com:587', secret: true },
      { name: 'REMIND_HOUR', value: '7', secret: false },
    ],
    files: [],
    versions: [
      {
        version: 8,
        image: 'ghcr.io/launchs/reminder:8',
        cpu: 0.25,
        memory_mb: 256,
        current: true,
        created_at: '2026年12月25日 09:15',
        changes: [{ kind: 'changed', text: 'イメージを更新' }],
      },
      {
        version: 7,
        image: 'ghcr.io/launchs/reminder:7',
        cpu: 0.25,
        memory_mb: 256,
        current: false,
        created_at: '2026年12月22日 19:40',
        changes: [{ kind: 'added', text: 'ワークロードを作成' }],
      },
    ],
    containers: [{ name: 'reminder-worker-6b4c9d-p3n', state: 'starting', restarts: 7, started_at: '12月25日 13:38', spec_version: 8 }],
    scaling_events: [{ time: '12月25日 09:16', state: '問題あり', count: 1, version: 8 }],
    terminated: [
      {
        name: 'reminder-worker-6b4c9d-k2f',
        state: 'terminated',
        restarts: 6,
        started_at: '12月25日 13:35',
        spec_version: 8,
        reason: '終了コード 1 で終了',
        exit_code: 1,
      },
      {
        name: 'reminder-worker-6b4c9d-w9m',
        state: 'terminated',
        restarts: 6,
        started_at: '12月25日 13:31',
        spec_version: 8,
        reason: '終了コード 1 で終了',
        exit_code: 1,
      },
    ],
    spec_id: 'spec-worker',
    github: null,
    created_label: '2026年12月22日',
    database_links: [],
  },
  {
    id: 'wl-voice',
    name: 'voice-gateway',
    image: 'ghcr.io/launchs/voice-gateway:3',
    status: 'running',
    runtime_status: 'running',
    count: 1,
    ready_count: 1,
    spec_version: 3,
    observed_spec_version: 3,
    reflected: true,
    cpu: 0.25,
    memory_mb: 256,
    ports: [{ name: 'voice', port: 5000, protocol: 'udp' }],
    mounts: [],
    command: [],
    args: [],
    env_names: ['VOICE_TOKEN', 'TZ'],
    file_paths: [],
    urls: [],
    internal_address: 'voice-gateway.attendance.cluster.local:5000',
    problems: [],
    created_at: '2026年12月18日',
    origin: { kind: 'image', repository: '', template_id: '', template_name: '' },
    database: false,
    last_reflected_at: '2026年12月18日 10:30',
    env: [
      { name: 'VOICE_TOKEN', value: 'vT8mN2qP7xLd', secret: true },
      { name: 'TZ', value: 'Asia/Tokyo', secret: false },
    ],
    files: [],
    versions: [
      {
        version: 3,
        image: 'ghcr.io/launchs/voice-gateway:3',
        cpu: 0.25,
        memory_mb: 256,
        current: true,
        created_at: '2026年12月18日 10:30',
        changes: [{ kind: 'changed', text: 'イメージを更新' }],
      },
    ],
    containers: [{ name: 'voice-gateway-7f4c8a-k2m', state: 'running', restarts: 0, started_at: '12月18日 10:31', spec_version: 3 }],
    scaling_events: [{ time: '12月18日 10:31', state: '稼働中', count: 1, version: 3 }],
    terminated: [],
    spec_id: 'spec-voice',
    github: null,
    created_label: '2026年12月18日',
    database_links: [],
  },
]

export function findWorkload(id: string) {
  return workloads.find((w) => w.id === id)
}

/* ------------------------------------------------------------------ */
/* ボリューム / ルート / サービス                                          */
/* ------------------------------------------------------------------ */

export const volumes: Volume[] = [
  {
    id: 'vol-uploads',
    name: 'uploads',
    size_mb: 2048,
    shared: false,
    status: 'ready',
    reason: '',
    mounted_by: [{ workload_id: 'wl-web', workload_name: 'attendance-web', path: '/app/public/uploads', read_only: false }],
    created_at: '2026年11月2日',
  },
  {
    id: 'vol-db',
    name: 'db-data',
    size_mb: 10240,
    shared: false,
    status: 'ready',
    reason: '',
    mounted_by: [{ workload_id: 'wl-db', workload_name: 'attendance-db', path: '/var/lib/mysql', read_only: false }],
    created_at: '2026年11月2日',
  },
  {
    id: 'vol-backups',
    name: 'backups',
    size_mb: 5120,
    shared: true,
    status: 'ready',
    reason: '',
    mounted_by: [],
    created_at: '2026年12月6日',
  },
]

export const routes: Route[] = [
  {
    name: 'quiet-lark-4f2c',
    host: `quiet-lark-4f2c.${DOMAIN_SUFFIX}`,
    url: `https://quiet-lark-4f2c.${DOMAIN_SUFFIX}`,
    alias: `attendance-run.${DOMAIN_SUFFIX}`,
    alias_url: `https://attendance-run.${DOMAIN_SUFFIX}`,
    paths: [
      {
        id: 'rp-1',
        path: '/',
        workload_id: 'wl-web',
        workload_name: 'attendance-web',
        port: 'web(3000)',
        status: 'ready',
        reason: '',
      },
      {
        id: 'rp-2',
        path: '/api',
        workload_id: 'wl-api',
        workload_name: 'attendance-api',
        port: 'api(8000)',
        status: 'ready',
        reason: '',
      },
    ],
  },
]

export const services: Service[] = [
  {
    workload_id: 'wl-web',
    workload_name: 'attendance-web',
    name: 'attendance-web',
    port: 3000,
    protocol: 'HTTP',
    address: 'attendance-web.attendance.cluster.local:3000',
    used_by_workloads: [],
    used_by_routes: [{ host: `attendance-run.${DOMAIN_SUFFIX}`, path: '/' }],
  },
  {
    workload_id: 'wl-api',
    workload_name: 'attendance-api',
    name: 'attendance-api',
    port: 8000,
    protocol: 'HTTP',
    address: 'attendance-api.attendance.cluster.local:8000',
    used_by_workloads: [{ workload_id: 'wl-web', workload_name: 'attendance-web' }],
    used_by_routes: [{ host: `attendance-run.${DOMAIN_SUFFIX}`, path: '/api' }],
  },
  {
    workload_id: 'wl-db',
    workload_name: 'attendance-db',
    name: 'attendance-db',
    port: 3306,
    protocol: 'TCP',
    address: 'attendance-db.attendance.cluster.local:3306',
    used_by_workloads: [
      { workload_id: 'wl-web', workload_name: 'attendance-web' },
      { workload_id: 'wl-api', workload_name: 'attendance-api' },
      { workload_id: 'wl-worker', workload_name: 'reminder-worker' },
    ],
    used_by_routes: [],
  },
]

/* ------------------------------------------------------------------ */
/* アクセスログ                                                          */
/* ------------------------------------------------------------------ */

const ACCESS_ROWS: [string, string, string, string, number, number, number, string][] = [
  ['13:42:08', 'GET', '/', 'wl-web', 200, 42, 18432, '203.0.113.24'],
  ['13:42:07', 'GET', '/api/events', 'wl-api', 200, 31, 2210, '203.0.113.24'],
  ['13:41:55', 'GET', '/api/events', 'wl-api', 200, 28, 2210, '203.0.113.24'],
  ['13:41:52', 'GET', '/_next/static/chunks/app.js', 'wl-web', 200, 8, 91240, '203.0.113.24'],
  ['13:41:51', 'GET', '/attendance', 'wl-web', 200, 38, 19804, '198.51.100.7'],
  ['13:40:33', 'POST', '/api/attendance', 'wl-api', 201, 96, 512, '198.51.100.7'],
  ['13:39:12', 'GET', '/favicon.ico', 'wl-web', 404, 3, 214, '198.51.100.7'],
  ['13:38:40', 'GET', '/api/me', 'wl-api', 401, 12, 96, '192.0.2.55'],
  ['13:36:02', 'GET', '/', 'wl-web', 200, 55, 18560, '192.0.2.55'],
  ['13:34:47', 'GET', '/events/2026-winter', 'wl-web', 200, 61, 20112, '203.0.113.88'],
  ['13:31:19', 'GET', '/api/events', 'wl-api', 500, 214, 182, '203.0.113.88'],
  ['13:30:55', 'POST', '/api/attendance', 'wl-api', 200, 73, 310, '203.0.113.88'],
  ['13:28:10', 'GET', '/old-signup', 'wl-web', 302, 9, 0, '192.0.2.131'],
  ['13:24:36', 'GET', '/', 'wl-web', 200, 47, 18432, '192.0.2.131'],
  ['13:19:22', 'DELETE', '/api/attendance/12', 'wl-api', 405, 11, 120, '198.51.100.7'],
  ['13:12:05', 'GET', '/api/events', 'wl-api', 200, 29, 2204, '203.0.113.24'],
  ['13:02:41', 'GET', '/events/2026-winter', 'wl-web', 200, 58, 20098, '203.0.113.24'],
  ['12:58:13', 'GET', '/api/me', 'wl-api', 200, 33, 864, '203.0.113.24'],
  ['12:51:39', 'GET', '/attendance', 'wl-web', 200, 44, 19790, '203.0.113.24'],
  ['12:44:02', 'GET', '/', 'wl-web', 200, 49, 18432, '192.0.2.201'],
  ['12:33:28', 'GET', '/api/events', 'wl-api', 200, 30, 2210, '192.0.2.201'],
  ['12:20:17', 'GET', '/robots.txt', 'wl-web', 404, 2, 198, '192.0.2.201'],
  ['12:05:44', 'GET', '/', 'wl-web', 200, 51, 18432, '198.51.100.7'],
  ['11:52:31', 'POST', '/api/login', 'wl-api', 200, 118, 440, '198.51.100.7'],
  ['11:40:09', 'GET', '/api/events', 'wl-api', 502, 3012, 0, '203.0.113.88'],
  ['11:22:57', 'GET', '/', 'wl-web', 200, 46, 18432, '192.0.2.131'],
]

export function accessLogsFor(host: string): AccessLogEntry[] {
  return ACCESS_ROWS.map(([time, method, path, workload_id, status, duration_ms, sent_bytes, ip]) => ({
    time,
    method,
    host,
    path,
    workload_id,
    status,
    duration_ms,
    sent_bytes,
    client_ip: ip,
  }))
}

/* ------------------------------------------------------------------ */
/* spec                                                               */
/* ------------------------------------------------------------------ */

export const specs: SpecTemplate[] = [
  {
    id: 'spec-web',
    name: 'attendance-web',
    version: 34,
    image: 'ghcr.io/launchs/attendance-web:34',
    command: [],
    args: [],
    ports: [{ name: 'web', port: 3000, protocol: 'http' }],
    data_paths: ['/app/public/uploads'],
    env_names: ['DATABASE_URL', 'API_URL', 'SESSION_SECRET', 'NEXT_PUBLIC_SITE_NAME', 'TZ'],
    file_paths: ['/app/config/site.json'],
    workloads: [{ id: 'wl-web', name: 'attendance-web', follow: true }],
    updated_at: '2026年12月25日 11:20',
    github: { repository: 'yui/attendance-app', branch: 'main' },
  },
  {
    id: 'spec-api',
    name: 'attendance-api',
    version: 12,
    image: 'ghcr.io/launchs/attendance-api:12',
    command: ['uvicorn'],
    args: ['app.main:app'],
    ports: [{ name: 'api', port: 8000, protocol: 'http' }],
    data_paths: [],
    env_names: ['DATABASE_URL', 'ALLOWED_ORIGINS'],
    file_paths: [],
    workloads: [{ id: 'wl-api', name: 'attendance-api', follow: true }],
    updated_at: '2026年12月23日 16:40',
  },
  {
    id: 'spec-db',
    name: 'attendance-db',
    version: 5,
    image: 'mysql:8.4',
    command: [],
    args: [],
    ports: [{ name: 'mysql', port: 3306, protocol: 'tcp' }],
    data_paths: ['/var/lib/mysql'],
    env_names: ['MYSQL_DATABASE', 'MYSQL_USER', 'MYSQL_PASSWORD', 'MYSQL_ROOT_PASSWORD'],
    file_paths: [],
    workloads: [{ id: 'wl-db', name: 'attendance-db', follow: true }],
    updated_at: '2026年12月10日 14:00',
  },
  {
    id: 'spec-worker',
    name: 'reminder-worker',
    version: 8,
    image: 'ghcr.io/launchs/reminder:8',
    command: [],
    args: [],
    ports: [],
    data_paths: [],
    env_names: ['DATABASE_URL', 'SMTP_URL', 'REMIND_HOUR'],
    file_paths: [],
    workloads: [{ id: 'wl-worker', name: 'reminder-worker', follow: true }],
    updated_at: '2026年12月25日 09:15',
  },
  {
    id: 'spec-voice',
    name: 'voice-gateway',
    version: 3,
    image: 'ghcr.io/launchs/voice-gateway:3',
    command: [],
    args: [],
    ports: [{ name: 'voice', port: 5000, protocol: 'udp' }],
    data_paths: [],
    env_names: ['VOICE_TOKEN', 'TZ'],
    file_paths: [],
    workloads: [{ id: 'wl-voice', name: 'voice-gateway', follow: true }],
    updated_at: '2026年12月18日 10:30',
  },
  {
    id: 'spec-notion',
    name: 'notion-sync',
    version: 1,
    image: 'ghcr.io/launchs/notion-sync:1',
    command: ['node'],
    args: ['sync.mjs'],
    ports: [],
    data_paths: [],
    env_names: ['NOTION_TOKEN', 'TZ'],
    file_paths: [],
    workloads: [],
    updated_at: '2026年12月12日 18:05',
  },
]

export const specDrafts: SpecDraft[] = [{ id: 'draft-notion', name: 'notion-sync', saved_minutes_ago: 12 }]

export const specBuilds: SpecBuild[] = [{ id: 'build-notion', name: 'notion-sync', state: 'ビルド中' }]

/* ------------------------------------------------------------------ */
/* ジョブ                                                              */
/* ------------------------------------------------------------------ */

export const jobs: JobDef[] = [
  {
    id: 'job-digest',
    name: 'daily-digest',
    spec_id: 'spec-api',
    spec_name: 'attendance-api',
    spec_exists: true,
    cpu: 0.25,
    memory_mb: 256,
    command: 'python send_digest.py',
    schedule: { kind: 'daily', text: '毎日 07:00(日本時間)' },
    enabled: true,
    next_run_at: '12月26日 07:00',
    last_run: { id: 'run-5', state: 'succeeded', reason: '', exit_code: 0, created_at: '12月25日 07:00' },
  },
  {
    id: 'job-backup',
    name: 'db-backup',
    spec_id: 'spec-db',
    spec_name: 'attendance-db',
    spec_exists: true,
    cpu: 0.25,
    memory_mb: 512,
    command: 'sh backup.sh',
    schedule: { kind: 'daily', text: '毎日 03:00(日本時間)' },
    enabled: true,
    next_run_at: '12月26日 03:00',
    last_run: { id: 'run-4', state: 'succeeded', reason: '', exit_code: 0, created_at: '12月25日 03:00' },
  },
  {
    id: 'job-cleanup',
    name: 'cleanup-uploads',
    spec_id: 'spec-web',
    spec_name: 'attendance-web',
    spec_exists: true,
    cpu: 0.25,
    memory_mb: 256,
    command: 'node scripts/cleanup.mjs',
    schedule: { kind: 'manual', text: '手で動かす' },
    enabled: true,
    next_run_at: null,
    last_run: { id: 'run-3', state: 'failed', reason: '終了コード 1 で終了', exit_code: 1, created_at: '12月24日 22:10' },
  },
  {
    id: 'job-import',
    name: 'old-import',
    spec_id: 'spec-deleted',
    spec_name: 'import-legacy',
    spec_exists: false,
    cpu: 0.25,
    memory_mb: 256,
    command: 'python import_old.py',
    schedule: { kind: 'weekly', text: '毎週 日曜日 02:00(日本時間)' },
    enabled: false,
    next_run_at: null,
    last_run: null,
  },
]

export const jobRuns: JobRun[] = [
  { id: 'run-5', job_id: 'job-digest', job_name: 'daily-digest', spec_name: 'attendance-api', trigger: 'schedule', state: 'succeeded', reason: '', exit_code: 0, created_at: '12月25日 07:00' },
  { id: 'run-4', job_id: 'job-backup', job_name: 'db-backup', spec_name: 'attendance-db', trigger: 'schedule', state: 'succeeded', reason: '', exit_code: 0, created_at: '12月25日 03:00' },
  { id: 'run-3', job_id: 'job-cleanup', job_name: 'cleanup-uploads', spec_name: 'attendance-web', trigger: 'manual', state: 'failed', reason: '終了コード 1 で終了', exit_code: 1, created_at: '12月24日 22:10' },
  { id: 'run-2', job_id: 'job-digest', job_name: 'daily-digest', spec_name: 'attendance-api', trigger: 'schedule', state: 'skipped', reason: '前の回がまだ動いていたため飛ばしました', exit_code: null, created_at: '12月24日 07:00' },
  { id: 'run-1', job_id: 'job-digest', job_name: 'daily-digest', spec_name: 'attendance-api', trigger: 'manual', state: 'running', reason: '', exit_code: null, created_at: '12月25日 13:41' },
  { id: 'run-0', job_id: 'job-digest', job_name: 'daily-digest', spec_name: 'attendance-api', trigger: 'manual', state: 'cancelled', reason: '手で止めました', exit_code: null, created_at: '12月24日 19:05' },
]

/* ------------------------------------------------------------------ */
/* ログ                                                                */
/* ------------------------------------------------------------------ */

const LOG_ROWS: [string, string, string, 'stdout' | 'stderr', string][] = [
  ['13:42:08', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET / 200 42ms'],
  ['13:42:07', 'wl-api', 'attendance-api-5d8b7c-m4q', 'stdout', 'INFO:     127.0.0.1:51234 - "GET /events HTTP/1.1" 200 OK'],
  ['13:41:52', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET /_next/static/chunks/app.js 200 8ms'],
  ['13:41:51', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET /attendance 200 38ms'],
  ['13:41:40', 'wl-worker', 'reminder-worker-6b4c9d-p3n', 'stdout', 'reminder worker starting…'],
  ['13:41:40', 'wl-worker', 'reminder-worker-6b4c9d-p3n', 'stderr', 'Error: connect ECONNREFUSED 10.42.3.18:587'],
  ['13:41:40', 'wl-worker', 'reminder-worker-6b4c9d-p3n', 'stderr', '    at TCPConnectWrap.afterConnect [as oncomplete] (node:net:1611:16)'],
  ['13:41:40', 'wl-worker', 'reminder-worker-6b4c9d-p3n', 'stderr', 'Error: 起動に失敗しました (終了コード 1)'],
  ['13:40:33', 'wl-api', 'attendance-api-5d8b7c-r7t', 'stdout', 'INFO:     127.0.0.1:51240 - "POST /attendance HTTP/1.1" 201 Created'],
  ['13:40:12', 'wl-db', 'attendance-db-0', 'stdout', '[Note] [Entrypoint]: MySQL ready for connections. port: 3306'],
  ['13:39:31', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stderr', 'warn: slow query on /attendance (612ms)'],
  ['13:36:02', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET / 200 55ms'],
  ['13:34:47', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET /events/2026-winter 200 61ms'],
  ['13:31:19', 'wl-api', 'attendance-api-5d8b7c-m4q', 'stderr', 'ERROR:    Exception in ASGI application: KeyError: \'member_id\''],
  ['13:31:19', 'wl-api', 'attendance-api-5d8b7c-m4q', 'stderr', 'Traceback (most recent call last):'],
  ['13:31:19', 'wl-api', 'attendance-api-5d8b7c-m4q', 'stderr', '  File "/app/app/routes/events.py", line 84, in list_events'],
  ['13:28:10', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET /old-signup 302 9ms'],
  ['13:24:36', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'GET / 200 47ms'],
  ['13:11:02', 'wl-db', 'attendance-db-0', 'stdout', '[Note] [Entrypoint]: ready for connections. port: 3306'],
  ['13:11:00', 'wl-api', 'attendance-api-5d8b7c-r7t', 'stdout', 'INFO:     Uvicorn running on http://0.0.0.0:8000 (Press CTRL+C to quit)'],
  ['13:11:00', 'wl-api', 'attendance-api-5d8b7c-r7t', 'stdout', 'INFO:     Started server process [1]'],
  ['11:21:04', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', '▲ Next.js 16.4.6 — listening on http://0.0.0.0:3000'],
  ['11:21:02', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', '> attendance-web@1.4.0 start'],
  ['11:20:58', 'wl-web', 'attendance-web-7c9f4b-x2k', 'stdout', 'container started: spec v34'],
]

export const logs: LogEntry[] = LOG_ROWS.map(([time, workload_id, instance, stream, message]) => ({
  partial: false,
  time,
  workload_id,
  workload_name: workloads.find((w) => w.id === workload_id)?.name,
  instance,
  spec_version: workloads.find((w) => w.id === workload_id)?.spec_version ?? 1,
  stream,
  message,
}))

/* ------------------------------------------------------------------ */
/* メトリクス                                                            */
/* ------------------------------------------------------------------ */

export type Period = '1h' | '6h' | '24h' | '7d'

export const PERIODS: { value: Period; label: string }[] = [
  { value: '1h', label: '1 時間' },
  { value: '6h', label: '6 時間' },
  { value: '24h', label: '24 時間' },
  { value: '7d', label: '7 日' },
]

const PERIOD_STEPS: Record<Period, { count: number; stepMinutes: number }> = {
  '1h': { count: 30, stepMinutes: 2 },
  '6h': { count: 36, stepMinutes: 10 },
  '24h': { count: 48, stepMinutes: 30 },
  '7d': { count: 56, stepMinutes: 180 },
}

export function metricsFor(workloadId: string, period: Period): ResourceSeries | null {
  const w = findWorkload(workloadId)
  if (!w) return null
  if (w.status === 'preparing' && w.ready_count === 0) return null
  const { count, stepMinutes } = PERIOD_STEPS[period]
  const rand = seeded(workloadId.length * 977 + period.length * 131 + w.spec_version * 17)
  const end = new Date(2026, 11, 25, 13, 40)
  const cpuCap = w.cpu * 1000
  const memCap = w.memory_mb * 1024 * 1024
  const points = Array.from({ length: count }, (_, i) => {
    const at = new Date(end.getTime() - (count - 1 - i) * stepMinutes * 60000)
    const time =
      period === '7d'
        ? `${at.getMonth() + 1}/${at.getDate()} ${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`
        : `${String(at.getHours()).padStart(2, '0')}:${String(at.getMinutes()).padStart(2, '0')}`
    const wave = 0.42 + 0.16 * Math.sin(i / 3.2) + rand() * 0.18
    const spike = w.status === 'problem' ? (rand() > 0.72 ? 0.32 : 0) : 0
    const cpuAvg = Math.round(cpuCap * Math.min(0.96, wave + spike * 0.6))
    const memAvg = Math.round(memCap * Math.min(0.98, 0.5 + 0.14 * Math.cos(i / 4) + rand() * 0.16 + spike))
    return {
      time,
      instances: w.ready_count || w.count,
      cpu_millis_avg: cpuAvg,
      cpu_millis_max: Math.round(cpuAvg * (1.08 + rand() * 0.14)),
      memory_bytes_avg: memAvg,
      memory_bytes_max: Math.round(memAvg * (1.04 + rand() * 0.08)),
    }
  })
  return { resources: { cpu_millis: cpuCap, memory_mib: w.memory_mb }, points }
}

/* ------------------------------------------------------------------ */
/* テンプレート                                                          */
/* ------------------------------------------------------------------ */

export const TEMPLATE_CATEGORIES = ['すべて', 'サイト', '道具', 'データベース', '監視とグラフ', '開発']

export const templates: TemplateItem[] = [
  {
    id: 'wordpress',
    name: 'WordPress',
    description: ' WordPress のサイトをすぐ公開。サイト本体・MySQL・画像の保存場所をまとめて作ります。',
    icon: 'PenLine',
    category: 'サイト',
    version: '6.7',
    summary: { workloads: 2, volumes: 1, routes: 1 },
  },
  {
    id: 'ghost',
    name: 'Ghost',
    description: '文章を書くためのブログ。テーマを入れるだけで、投稿サイトを公開できます。',
    icon: 'Newspaper',
    category: 'サイト',
    version: '5.109',
    summary: { workloads: 2, volumes: 1, routes: 1 },
  },
  {
    id: 'static-site',
    name: '静的サイト',
    description: 'HTML と画像を置くだけの、軽くてかんたんなサイト。ビルドは要りません。',
    icon: 'FileText',
    category: 'サイト',
    version: '1.0',
    summary: { workloads: 1, volumes: 0, routes: 1 },
  },
  {
    id: 'n8n',
    name: 'n8n',
    description: 'アプリ同士をつないで、作業を自動で動かすワークフローの道具です。',
    icon: 'Workflow',
    category: '道具',
    version: '1.71',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
  {
    id: 'memos',
    name: 'Memos',
    description: '思いついたことを 1 行ずつ残せる、自分だけのメモ帳です。',
    icon: 'NotebookPen',
    category: '道具',
    version: '0.24',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
  {
    id: 'vaultwarden',
    name: 'Vaultwarden',
    description: 'パスワードを暗号化して預ける、自前のパスワード管理です。',
    icon: 'Lock',
    category: '道具',
    version: '1.32',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
  {
    id: 'postgres',
    name: 'PostgreSQL',
    description: '信頼できる定番のデータベース。パスワードは自動で作って、画面で見られます。',
    icon: 'Database',
    category: 'データベース',
    version: '17',
    summary: { workloads: 1, volumes: 1, routes: 0 },
  },
  {
    id: 'mysql',
    name: 'MySQL',
    description: '多くのアプリが使える定番のデータベース。WordPress などの相棒にも。',
    icon: 'Database',
    category: 'データベース',
    version: '8.4',
    summary: { workloads: 1, volumes: 1, routes: 0 },
  },
  {
    id: 'redis',
    name: 'Redis',
    description: '読み書きが速い、データを一時的に置く場所。キャッシュによく使います。',
    icon: 'Zap',
    category: 'データベース',
    version: '7.4',
    summary: { workloads: 1, volumes: 1, routes: 0 },
  },
  {
    id: 'uptime-kuma',
    name: 'Uptime Kuma',
    description: '自分のサイトが開けるかどうかを、決まった間隔で見張る道具です。',
    icon: 'Activity',
    category: '監視とグラフ',
    version: '1.23',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
  {
    id: 'grafana',
    name: 'Grafana',
    description: '数字をきれいなグラフにして見る道具。データの置き場所も一緒に作ります。',
    icon: 'ChartLine',
    category: '監視とグラフ',
    version: '11.4',
    summary: { workloads: 2, volumes: 1, routes: 1 },
  },
  {
    id: 'prometheus',
    name: 'Prometheus',
    description: 'いろいろな場所から数字を集めて、あとから見られるように貯めます。',
    icon: 'Gauge',
    category: '監視とグラフ',
    version: '2.55',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
  {
    id: 'gitea',
    name: 'Gitea',
    description: '自分の Git の置き場所。コードと変更の記録を、自分で持てます。',
    icon: 'GitBranch',
    category: '開発',
    version: '1.22',
    summary: { workloads: 2, volumes: 1, routes: 1 },
  },
  {
    id: 'code-server',
    name: 'code-server',
    description: 'ブラウザの中で動くエディタ。どこからでもコードを書きかえられます。',
    icon: 'SquareTerminal',
    category: '開発',
    version: '4.96',
    summary: { workloads: 1, volumes: 1, routes: 1 },
  },
]

const TEMPLATE_DETAILS: Record<string, Partial<TemplateDetail>> = {
  wordpress: {
    variables: [
      { name: 'site_title', label: 'サイトの名前', type: 'string', default: 'サークル活動記録', generate: false, max_length: 60 },
      { name: 'admin_user', label: '管理画面のユーザー名', type: 'string', default: 'admin', generate: false, max_length: 32 },
      { name: 'admin_password', label: '管理画面のパスワード', type: 'password', default: null, generate: true, length: 20, min_length: 12 },
      {
        name: 'language',
        label: 'サイトの言語',
        type: 'choice',
        default: 'ja',
        generate: false,
        options: [
          { value: 'ja', label: '日本語' },
          { value: 'en', label: 'English' },
        ],
      },
      { name: 'sample_posts', label: 'サンプルの記事を入れる', type: 'boolean', default: 'true', generate: false },
    ],
    notes: '管理画面は、追加が終わったあと https://(公開 URL)/wp-admin から開けます。',
    readme: 'WordPress のサイト本体、記事を入れる MySQL、アップロードした画像を置くボリュームをまとめて作ります。',
    workloads: [
      {
        name: 'wordpress',
        cpu: 0.5,
        memory_mb: 512,
        env_names: ['WORDPRESS_DB_HOST', 'WORDPRESS_DB_NAME', 'WORDPRESS_DB_USER', 'WORDPRESS_DB_PASSWORD', 'WORDPRESS_SITE_TITLE'],
        file_paths: [],
        ports: [{ name: 'http', port: 8080, protocol: 'http' }],
        database: false,
      },
      {
        name: 'wordpress-db',
        cpu: 0.25,
        memory_mb: 512,
        env_names: ['MYSQL_DATABASE', 'MYSQL_USER', 'MYSQL_PASSWORD', 'MYSQL_ROOT_PASSWORD'],
        file_paths: [],
        ports: [{ name: 'mysql', port: 3306, protocol: 'tcp' }],
        database: true,
      },
    ],
    volumes: [
      { name: 'db-data', size_mb: 5120 },
      { name: 'uploads', size_mb: 2048 },
    ],
  },
  postgres: {
    variables: [
      { name: 'database', label: 'データベースの名前', type: 'string', default: 'app', generate: false, max_length: 32 },
      { name: 'password', label: 'パスワード', type: 'password', default: null, generate: true, length: 24, min_length: 12 },
    ],
    notes: 'つなぐ先の名前は、追加が終わったあと「内部の接続先」に出ます。呼ぶ側の .env に書いてください。',
    readme: 'PostgreSQL のデータベースと、データを置くボリュームを作ります。',
    workloads: [
      {
        name: 'postgres',
        cpu: 0.25,
        memory_mb: 512,
        env_names: ['POSTGRES_DB', 'POSTGRES_USER', 'POSTGRES_PASSWORD'],
        file_paths: [],
        ports: [{ name: 'postgres', port: 5432, protocol: 'tcp' }],
        database: true,
      },
    ],
    volumes: [{ name: 'pg-data', size_mb: 5120 }],
  },
  n8n: {
    variables: [
      { name: 'host_name', label: '公開 URL の名前', type: 'string', default: 'n8n-run', generate: false, max_length: 24 },
      { name: 'encryption_key', label: '自動で作る鍵', type: 'password', default: null, generate: true, length: 24, min_length: 12 },
      { name: 'allow_signup', label: 'だれでも登録できるようにする', type: 'boolean', default: 'false', generate: false },
    ],
    notes: '最初に開いたときに、管理画面のアカウントを作ります。',
    readme: 'n8n の本体と、データを置くボリュームを作ります。',
    workloads: [
      {
        name: 'n8n',
        cpu: 0.5,
        memory_mb: 512,
        env_names: ['N8N_ENCRYPTION_KEY', 'N8N_HOST', 'WEBHOOK_URL'],
        file_paths: [],
        ports: [{ name: 'http', port: 5678, protocol: 'http' }],
        database: false,
      },
    ],
    volumes: [{ name: 'n8n-data', size_mb: 2048 }],
  },
  'uptime-kuma': {
    variables: [
      { name: 'site_name', label: '画面に出す名前', type: 'string', default: '見張り番', generate: false, max_length: 32 },
      { name: 'check_interval', label: '確認する間隔(秒)', type: 'integer', default: '60', generate: false, min: 20, max: 3600 },
    ],
    notes: '最初に開いたときに、管理者のユーザー名とパスワードを決めます。',
    readme: 'Uptime Kuma の本体と、記録を置くボリュームを作ります。',
    workloads: [
      {
        name: 'uptime-kuma',
        cpu: 0.25,
        memory_mb: 256,
        env_names: ['UPTIME_KUMA_PORT', 'UPTIME_KUMA_DISABLE_FRAME_SAMEORIGIN'],
        file_paths: [],
        ports: [{ name: 'http', port: 3001, protocol: 'http' }],
        database: false,
      },
    ],
    volumes: [{ name: 'kuma-data', size_mb: 1024 }],
  },
}

export function templateDetail(id: string): TemplateDetail | null {
  const item = templates.find((t) => t.id === id)
  if (!item) return null
  const extra = TEMPLATE_DETAILS[id]
  const fallback: Partial<TemplateDetail> = {
    variables: [
      { name: 'site_name', label: 'サイトの名前', type: 'string', default: item.name, generate: false, max_length: 40 },
      { name: 'admin_password', label: '管理画面のパスワード', type: 'password', default: null, generate: true, length: 20, min_length: 12 },
    ],
    notes: '追加が終わったあと、公開 URL から開けます。',
    readme: `${item.name} を、すぐ使える形で作ります。`,
    workloads: [
      {
        name: item.id,
        cpu: 0.25,
        memory_mb: 512,
        env_names: ['APP_NAME', 'ADMIN_PASSWORD'],
        file_paths: [],
        ports: item.category === 'データベース' ? [{ name: 'db', port: 5432, protocol: 'tcp' }] : [{ name: 'http', port: 3000, protocol: 'http' }],
        database: item.category === 'データベース',
      },
    ],
    volumes: item.summary.volumes ? [{ name: `${item.id}-data`, size_mb: 1024 }] : [],
  }
  return { ...item, ...fallback, ...extra } as TemplateDetail
}

/* ------------------------------------------------------------------ */
/* GitHub                                                             */
/* ------------------------------------------------------------------ */

export const githubRepos: GithubRepo[] = [
  {
    id: 1,
    full_name: 'yui/attendance-app',
    default_branch: 'main',
    description: 'サークルの出欠を管理する Web アプリ',
    language: 'TypeScript',
    pushed_at: '2 時間前',
    private: false,
    archived: false,
  },
  {
    id: 2,
    full_name: 'yui/diary-api',
    default_branch: 'main',
    description: '日記アプリの API (FastAPI)',
    language: 'Python',
    pushed_at: '3 日前',
    private: false,
    archived: false,
  },
  {
    id: 3,
    full_name: 'yui/slack-bot',
    default_branch: 'main',
    description: 'サークルの連絡を読み上げる bot',
    language: 'TypeScript',
    pushed_at: '昨日',
    private: true,
    archived: false,
  },
  {
    id: 4,
    full_name: 'yui/hackathon-2026',
    default_branch: 'main',
    description: 'ハッカソンのプロトタイプ',
    language: 'JavaScript',
    pushed_at: '1 か月前',
    private: false,
    archived: false,
  },
  {
    id: 5,
    full_name: 'yui/portfolio',
    default_branch: 'main',
    description: '自分のポートフォリオ (アーカイブ済み)',
    language: 'HTML',
    pushed_at: '1 年前',
    private: false,
    archived: true,
  },
  {
    id: 6,
    full_name: 'yui/bot-scripts',
    default_branch: 'main',
    description: null,
    language: 'Shell',
    pushed_at: '先月',
    private: false,
    archived: false,
  },
]

export const githubFolders: Record<string, GithubFolder[]> = {
  'yui/attendance-app': [
    { path: '', kinds: ['Dockerfile', 'package.json'] },
    { path: 'apps/web', kinds: ['package.json'] },
    { path: 'apps/api', kinds: ['Dockerfile', 'requirements.txt'] },
    { path: 'scripts', kinds: ['cleanup.mjs'] },
    { path: 'docs', kinds: [] },
  ],
  'yui/diary-api': [
    { path: '', kinds: ['Dockerfile', 'requirements.txt'] },
    { path: 'app', kinds: [] },
    { path: 'tests', kinds: [] },
  ],
  'yui/slack-bot': [{ path: '', kinds: ['package.json'] }],
}

export const githubBranches: Record<string, string[]> = {
  'yui/attendance-app': ['main', 'develop', 'feature/export-csv'],
  'yui/diary-api': ['main'],
  'yui/slack-bot': ['main', 'feature/threads'],
}

export const githubLink: GithubLink = {
  id: 'link-1',
  repository: 'yui/attendance-app',
  branch: 'main',
  folder: '',
  method: 'dockerfile',
  workload_name: 'attendance-web',
  auto_update: true,
  status: 'building',
  message: '',
  steps: [
    { name: 'ビルドする場所を用意する', status: 'done' },
    { name: 'コードを取り出す', status: 'done' },
    { name: 'イメージの置き場所にログインする', status: 'done' },
    { name: 'イメージを組み立てる', status: 'running' },
    { name: 'イメージを置く', status: 'pending' },
    { name: '終わったことを知らせる', status: 'pending' },
    { name: '起動する', status: 'pending' },
  ],
  failed_step: '',
  commit: '9f2c1ab',
  created_at: '2026年12月25日 13:40',
}

/* ------------------------------------------------------------------ */
/* アカウント                                                            */
/* ------------------------------------------------------------------ */

export const myLimits: Limits = {
  projects: 5,
  workloads: 10,
  volumes: 6,
  volume_total_mb: 20480,
  volume_mb: 5120,
  cpu_millis: 4000,
  memory_mb: 8192,
}

export const myUsage: Usage = {
  projects: 3,
  workloads: 4,
  volumes: 3,
  volume_total_mb: 17408,
  cpu_millis: 2000,
  memory_mb: 2048,
}

export const myLoginEvents: LoginEvent[] = [
  { kind: 'login', result: 'success', reason: '', ip: '203.0.113.24', user_agent: 'Chrome / macOS', occurred_at: '12月25日 09:02' },
  { kind: 'login', result: 'failure', reason: 'パスワードが違います', ip: '198.51.100.9', user_agent: 'Chrome / Windows', occurred_at: '12月24日 23:41' },
  { kind: 'login', result: 'success', reason: '', ip: '203.0.113.24', user_agent: 'Safari / iPhone', occurred_at: '12月24日 18:20' },
  { kind: 'login', result: 'success', reason: '', ip: '203.0.113.24', user_agent: 'Chrome / macOS', occurred_at: '12月23日 10:15' },
  { kind: 'signup', result: 'success', reason: '', ip: '203.0.113.24', user_agent: 'Chrome / macOS', occurred_at: '2026年10月18日 21:04' },
]

/* ------------------------------------------------------------------ */
/* 管理                                                                */
/* ------------------------------------------------------------------ */

export const adminOverview: AdminOverview = {
  users: 28,
  active_users: 26,
  banned_users: 2,
  admins: 2,
  projects: 41,
  workloads: 96,
  volumes: 63,
  volume_total_mb: 284672,
  job_runs_24h: 312,
  active_invitations: 4,
  blocked_ips: 2,
}

export const adminUsers: AdminUser[] = [
  { id: 'u-yui', user_name: 'yui', role: 'admin', status: 'active', locked: false, must_change_password: false, projects: 3, workloads: 4, created_at: '2026年10月18日' },
  { id: 'u-1', user_name: 'haruka', role: 'admin', status: 'active', locked: false, must_change_password: false, projects: 5, workloads: 12, created_at: '2026年10月19日' },
  { id: 'u-2', user_name: 'sora', role: 'user', status: 'active', locked: false, must_change_password: false, projects: 4, workloads: 9, created_at: '2026年10月21日' },
  { id: 'u-3', user_name: 'rin', role: 'user', status: 'active', locked: true, must_change_password: false, projects: 2, workloads: 5, created_at: '2026年10月24日' },
  { id: 'u-4', user_name: 'kaito', role: 'user', status: 'active', locked: false, must_change_password: true, projects: 1, workloads: 2, created_at: '2026年11月2日' },
  { id: 'u-5', user_name: 'mio', role: 'user', status: 'banned', locked: false, must_change_password: false, projects: 2, workloads: 3, created_at: '2026年11月5日' },
  { id: 'u-6', user_name: 'takumi', role: 'user', status: 'active', locked: false, must_change_password: false, projects: 2, workloads: 6, created_at: '2026年11月11日' },
  { id: 'u-7', user_name: 'anzu', role: 'user', status: 'active', locked: false, must_change_password: false, projects: 1, workloads: 1, created_at: '2026年11月19日' },
  { id: 'u-8', user_name: 'riku', role: 'user', status: 'active', locked: false, must_change_password: false, projects: 3, workloads: 7, created_at: '2026年11月27日' },
  { id: 'u-9', user_name: 'nana', role: 'user', status: 'banned', locked: false, must_change_password: false, projects: 0, workloads: 0, created_at: '2026年12月1日' },
]

export const adminInvitations: AdminInvitation[] = [
  { id: 'inv-1', note: '新入生向け(2027 春)', status: 'active', created_at: '12月24日 10:00', expires_at: '12月31日 10:00', used_by: null },
  { id: 'inv-2', note: 'ハッカソン参加者', status: 'active', created_at: '12月20日 18:30', expires_at: '2027年1月3日 18:30', used_by: null },
  { id: 'inv-3', note: 'OB の yuuki さん', status: 'used', created_at: '12月10日 09:15', expires_at: '12月17日 09:15', used_by: 'yuuki' },
  { id: 'inv-4', note: 'テスト用', status: 'expired', created_at: '11月28日 12:00', expires_at: '12月5日 12:00', used_by: null },
  { id: 'inv-5', note: '誤って発行したもの', status: 'revoked', created_at: '11月20日 14:20', expires_at: '11月27日 14:20', used_by: null },
]

export const adminLoginEvents: AdminLoginEvent[] = [
  { id: 1, user_name: 'yui', kind: 'login', result: 'success', reason: '', ip: '203.0.113.24', occurred_at: '12月25日 09:02' },
  { id: 2, user_name: 'kaito', kind: 'login', result: 'failure', reason: 'パスワードが違います', ip: '198.51.100.9', occurred_at: '12月25日 08:47' },
  { id: 3, user_name: 'kaito', kind: 'login', result: 'failure', reason: 'パスワードが違います', ip: '198.51.100.9', occurred_at: '12月25日 08:46' },
  { id: 4, user_name: 'haruka', kind: 'login', result: 'success', reason: '', ip: '203.0.113.51', occurred_at: '12月25日 08:12' },
  { id: 5, user_name: 'sora', kind: 'login', result: 'success', reason: '', ip: '192.0.2.77', occurred_at: '12月24日 23:58' },
  { id: 6, user_name: 'aml-crew', kind: 'login', result: 'failure', reason: '存在しないユーザーです', ip: '198.51.100.44', occurred_at: '12月24日 23:41' },
  { id: 7, user_name: 'rin', kind: 'login', result: 'failure', reason: 'アカウントがロックされています', ip: '192.0.2.31', occurred_at: '12月24日 21:20' },
  { id: 8, user_name: 'takumi', kind: 'login', result: 'success', reason: '', ip: '203.0.113.90', occurred_at: '12月24日 20:05' },
  { id: 9, user_name: 'nana', kind: 'signup', result: 'success', reason: '', ip: '198.51.100.44', occurred_at: '12月24日 19:50' },
  { id: 10, user_name: 'riku', kind: 'login', result: 'success', reason: '', ip: '203.0.113.13', occurred_at: '12月24日 17:33' },
]

export const adminWorkloads: AdminWorkload[] = [
  { id: 'aw-1', name: 'attendance-web', project_name: 'サークルの出欠アプリ', user_name: 'yui', cpu: 0.5, memory_mb: 512, count: 1, created_at: '2026年11月2日' },
  { id: 'aw-2', name: 'attendance-api', project_name: 'サークルの出欠アプリ', user_name: 'yui', cpu: 0.25, memory_mb: 256, count: 2, created_at: '2026年11月2日' },
  { id: 'aw-3', name: 'attendance-db', project_name: 'サークルの出欠アプリ', user_name: 'yui', cpu: 1, memory_mb: 1024, count: 1, created_at: '2026年11月2日' },
  { id: 'aw-4', name: 'reminder-worker', project_name: 'サークルの出欠アプリ', user_name: 'yui', cpu: 0.25, memory_mb: 256, count: 1, created_at: '2026年12月22日' },
  { id: 'aw-5', name: 'blog-web', project_name: 'haruka のブログ', user_name: 'haruka', cpu: 0.5, memory_mb: 512, count: 2, created_at: '2026年11月8日' },
  { id: 'aw-6', name: 'blog-db', project_name: 'haruka のブログ', user_name: 'haruka', cpu: 0.5, memory_mb: 512, count: 1, created_at: '2026年11月8日' },
  { id: 'aw-7', name: 'notes-api', project_name: 'sora のメモ API', user_name: 'sora', cpu: 0.25, memory_mb: 256, count: 1, created_at: '2026年11月12日' },
  { id: 'aw-8', name: 'game-server', project_name: 'ハッカソン 2026', user_name: 'riku', cpu: 1, memory_mb: 1024, count: 2, created_at: '2026年12月14日' },
]

export const adminBlocks: AdminBlock[] = [
  { id: 'blk-1', network: '198.51.100.44', reason: '短い時間に何度もログインに失敗しました', created_at: '12月24日 23:42', expires_at: '12月31日 23:42' },
  { id: 'blk-2', network: '203.0.113.200', reason: '管理画面への総当たり', created_at: '12月20日 03:10', expires_at: null },
]

export const suspiciousIps: SuspiciousIp[] = [
  { ip: '198.51.100.44', failures: 42, successes: 1, user_names: 17, last_seen: '12月24日 23:42', blocked: true },
  { ip: '203.0.113.200', failures: 18, successes: 0, user_names: 9, last_seen: '12月20日 03:10', blocked: true },
  { ip: '198.51.100.9', failures: 6, successes: 0, user_names: 2, last_seen: '12月25日 08:47', blocked: false },
  { ip: '192.0.2.31', failures: 4, successes: 0, user_names: 1, last_seen: '12月24日 21:20', blocked: false },
]

export const adminAudit: AdminAuditLog[] = [
  { id: 12, time: '12月25日 09:10', actor_name: 'yui', action: 'ユーザーの上限を変えた', target: 'haruka', detail: 'ワークロードの数を 10 から 15 に変更', ip: '203.0.113.24' },
  { id: 11, time: '12月24日 23:43', actor_name: 'yui', action: 'IP をブロックした', target: '198.51.100.44', detail: '7 日間', ip: '203.0.113.24' },
  { id: 10, time: '12月24日 19:50', actor_name: 'システム', action: '招待を作った', target: 'ハッカソン参加者', detail: '有効な時間 336 時間', ip: '—' },
  { id: 9, time: '12月23日 11:02', actor_name: 'yui', action: '一時のパスワードを出した', target: 'kaito', detail: 'パスワードの変更待ち', ip: '203.0.113.24' },
  { id: 8, time: '12月22日 16:20', actor_name: 'yui', action: 'BAN した', target: 'nana', detail: '理由: 規約に反する名前の使用', ip: '203.0.113.24' },
  { id: 7, time: '12月21日 10:44', actor_name: 'haruka', action: '既定の上限を変えた', target: '全員', detail: 'ボリュームの合計を 20480 MB に変更', ip: '203.0.113.51' },
  { id: 6, time: '12月20日 03:12', actor_name: 'yui', action: 'IP をブロックした', target: '203.0.113.200', detail: '期限なし', ip: '203.0.113.24' },
  { id: 5, time: '12月19日 15:30', actor_name: 'yui', action: 'ロックを解いた', target: 'rin', detail: '', ip: '203.0.113.24' },
  { id: 4, time: '12月18日 09:05', actor_name: 'yui', action: '招待を取り消した', target: '誤って発行したもの', detail: '', ip: '203.0.113.24' },
  { id: 3, time: '12月17日 18:11', actor_name: 'haruka', action: '役割を変えた', target: 'yui', detail: 'ふつう → 管理者', ip: '203.0.113.51' },
  { id: 2, time: '12月16日 12:00', actor_name: 'yui', action: 'BAN を解いた', target: 'mio', detail: '', ip: '203.0.113.24' },
  { id: 1, time: '12月15日 08:20', actor_name: 'yui', action: 'IP のブロックを解いた', target: '198.51.100.9', detail: '', ip: '203.0.113.24' },
]

export const quotaDefaults = {
  projects: 5,
  workloads: 10,
  volumes: 6,
  volume_total_mb: 20480,
  volume_mb: 5120,
  cpu_millis: 4000,
  memory_mb: 8192,
}
