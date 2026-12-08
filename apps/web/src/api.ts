// 与后端交互的薄封装，顺带定义接口返回的结构。

export interface Mark {
  action: 'material' | 'blank' | 'keep'
  material: string
  build: number
  ts: string
}

export interface Slot {
  key: string
  file: string
  tag: string
  family: string
  idx: number | null
  bytes: number
  seconds: number
  channels: number
  rate: number
  mtime: number
  zh: string
  en: string
  ctx: string
  hasZh: boolean
  hasEn: boolean
  zhEdited?: boolean
  enEdited?: boolean
  zhOrig?: string
  enOrig?: string
  mark: Mark | null
}

export interface Family {
  tag: string
  family: string
  label: string
  count: number
  done: number
  slots: Slot[]
}

export interface Anomaly {
  type: string
  label: string
  count: number
  detail?: string
  keys?: string[]
  lines?: number[]
}

export interface CsvProfile {
  ok: boolean
  name: string
  path: string
  error?: string
  encoding?: string
  bom?: string
  eolStyle?: string
  delimiter?: string
  delimiterLabel?: string
  hasHeader: boolean
  columns?: string[]
  map: { key: number; text: number; ctx: number | null }
  strategy?: string
  strategyLabel?: string
  reason?: string
  records: number
  keys: number
  dupes: number
  fileKeys: number
  swallowed: number
  ambiguity: number
  anomalies: Anomaly[]
  sample?: { key: string; text: string; ctx?: string }[]
  sampleAmbiguous?: { key: string; asColumn: string; asJoined: string }[]
  override?: Record<string, unknown>
}

export interface Build {
  id: number
  ts: string
  mode: string
  total: number
  counts: Record<string, number>
  manifest: string
  elapsed: number
  items: number
}

export interface Library {
  id: string
  name: string
  path: string
  addedAt?: string
}

export interface Totals {
  files: number
  families: number
  missingZh: number
  missingEn: number
  done: number
  zhRows: number
  enRows: number
}

export interface Data {
  ok: boolean
  empty?: boolean
  lib: Library | null
  libs: Library[]
  current: string
  totals: Totals
  tags: string[]
  families: Family[]
  csv: Record<string, CsvProfile>
  history: { count: number; builds: Build[]; db?: Record<string, number> }
  editStats: { total: number; zh: number; en: number; keys?: string[] }
}

export interface UpdatePrefs {
  autoCheck: boolean
  autoDownload: boolean
  proxy: string
}

export interface Prefs {
  theme: 'dark' | 'light'
  layout: 'classic' | 'threeCol' | 'dock'
  primary: string
  lang: 'zh' | 'en'
  update: UpdatePrefs
  tourSeen: boolean
}

export interface UpdateAsset {
  name: string
  url: string
  size: number
  sha256?: string
}

export interface UpdateRelease {
  version: string
  tag: string
  name: string
  notes: string
  url: string
  publishedAt: string
  asset: UpdateAsset
}

export interface UpdateCheck {
  at?: string
  latest?: string
  available: boolean
  skipped: boolean
  release?: UpdateRelease
  stale?: boolean
  code?: string
  error?: string
  hint?: string
}

export interface UpdateDownload {
  state: 'idle' | 'downloading' | 'ready' | 'error'
  bytes: number
  total: number
  code?: string
  error?: string
  hint?: string
}

export interface UpdatePending {
  version: string
  sha256: string
  at: string
}

export interface UpdateApplied {
  from: string
  to: string
  at: string
}

export interface UpdateNotice {
  kind: 'updated' | 'update-failed'
  version?: string
  at: string
  message?: string
}

/** /api/update/* 的统一状态。 */
export interface UpdateState {
  ok: boolean
  current: string
  commit: string
  built: string
  updatable: boolean
  prefs: UpdatePrefs
  mirror: string
  check: UpdateCheck
  download: UpdateDownload
  pending: UpdatePending | null
  lastApplied: UpdateApplied | null
  notice: UpdateNotice | null
}

export interface Upload {
  id: string
  name: string
  bytes: number
  seconds: number
  channels: number
  rate: number
  order: number
}

/** 打包工具的可用性与固定参数，由 /api/state 带回来。 */
export interface PakInfo {
  tool: boolean
  dir: string
  prefix: string
  mount: string
  version: string
  compression: string
}

export interface PackOptions {
  name: string
  all: boolean
  csv: boolean
}

export interface PackResult {
  pak: string
  path: string
  dir: string
  bytes: number
  files: number
  csv: string[]
  skipped?: string[]
  warnings?: string[]
  elapsed: number
  mount: string
  version: string
  compression: string
  all: boolean
}

export interface UnpackResult {
  pak: string
  dir: string
  files: number
  elapsed: number
}

/** 后端返回的失败，带错误码与排查建议。 */
export class ApiError extends Error {
  code?: string
  hint?: string
  technical?: string
  status?: number
  url?: string

  constructor(message: string, extra: Partial<ApiError> = {}) {
    super(message)
    this.name = 'ApiError'
    Object.assign(this, extra)
  }
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  let res: Response
  try {
    res = await fetch(url, init)
  } catch (e) {
    throw new ApiError('无法连接本地服务', {
      code: 'NAV-0001',
      url,
      technical: String(e),
      hint: '确认程序窗口还开着，或者重启 naven.exe'
    })
  }

  const body = await res.json().catch(() => ({}))
  if (!res.ok || body.ok === false) {
    throw new ApiError(body.error || `HTTP ${res.status}`, {
      code: body.code,
      hint: body.hint,
      technical: body.technical,
      status: res.status,
      url
    })
  }
  return body as T
}

export const api = {
  health: () => request<{ version: string; commit: string; built: string; updatable: boolean; root: string }>('/api/health'),
  data: () => request<Data>('/api/data'),
  prefs: () => request<{ prefs: Prefs }>('/api/prefs'),
  savePrefs: (patch: Partial<Prefs>) => request<{ prefs: Prefs }>('/api/prefs', json(patch)),
  state: () =>
    request<{ libs: Library[]; current: string; uploads: Upload[]; blank: boolean; pak: PakInfo }>('/api/state'),

  addLib: (path: string) =>
    request<{ lib: Library; ogg: number }>('/api/lib/add', json({ path })),
  selectLib: (id: string) => request('/api/lib/select', json({ id })),
  removeLib: (id: string, purge: boolean) => request('/api/lib/remove', json({ id, purge })),

  roots: () => request<{ roots: { name: string; path: string }[] }>('/api/fs/roots'),
  listDir: (path: string) =>
    request<{ path: string; parent: string; dirs: { name: string; path: string }[]; ogg: number; zh: boolean; en: boolean }>(
      '/api/fs/list?path=' + encodeURIComponent(path)
    ),

  upload: (file: File) =>
    request<{ items: Upload[] }>('/api/upload', {
      method: 'POST',
      headers: { 'X-Filename': encodeURIComponent(file.name) },
      body: file
    }),
  deleteUpload: (id: string) => request<{ items: Upload[] }>('/api/upload/delete', json({ id })),
  clearUploads: () => request<{ items: Upload[] }>('/api/upload/clear', json({})),
  reorder: (ids: string[]) => request<{ items: Upload[] }>('/api/upload/reorder', json({ ids })),

  build: (mode: string, entries: unknown[]) =>
    request<{ replaced: number; counts: Record<string, number>; freshBackups: number; backupDir: string; manifest: string }>(
      '/api/build',
      json({ mode, entries, confirm: true })
    ),
  history: (limit = 120) => request<{ items: Build[]; count: number }>(`/api/history?limit=${limit}`),
  deleteBuild: (id: number, restore: boolean) =>
    request<{ restored: number }>('/api/history/delete', json({ id, restore })),

  setEdit: (key: string, field: 'zh' | 'en', text: string) =>
    request('/api/edit/set', json({ key, field, text })),
  revertEdit: (key: string, field: 'zh' | 'en') => request('/api/edit/revert', json({ key, field })),
  clearEdits: () => request('/api/edit/clear', json({})),

  writeback: (which: 'zh' | 'en', dryRun: boolean) =>
    request<WritebackResult>('/api/csv/writeback', json({ which, dryRun })),
  restoreCsv: (which: 'zh' | 'en', backup: string) =>
    request('/api/csv/restore', json({ which, backup })),
  backups: () => request<{ items: string[] }>('/api/backups'),
  setCsv: (payload: Record<string, unknown>) => request('/api/csv/set', json(payload)),

  pack: (opts: PackOptions) => request<PackResult>('/api/pak', json(opts)),
  unpackPak: (path: string) => request<UnpackResult>('/api/pak/unpack', json({ path })),

  updateState: () => request<UpdateState>('/api/update/state'),
  checkUpdate: (opts: { force?: boolean; proxy?: string } = {}) =>
    request<UpdateState>('/api/update/check', json(opts)),
  downloadUpdate: () => request<UpdateState>('/api/update/download', json({})),
  cancelUpdate: () => request<UpdateState>('/api/update/cancel', json({})),
  applyUpdate: () => request<UpdateState>('/api/update/apply', json({})),
  skipUpdate: (version: string) => request<UpdateState>('/api/update/skip', json({ version })),
  dismissUpdateNotice: () => request<UpdateState>('/api/update/notice/dismiss', json({}))
}

export interface WritebackResult {
  dryRun: boolean
  which: string
  file: string
  changes: { key: string; line: number; before: string; after: string; quoted: boolean }[]
  locked: { key: string; reason: string }[]
  missing: string[]
  linesChanged: number
  written?: number
  backup?: string
}

function json(body: unknown): RequestInit {
  return { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
}
