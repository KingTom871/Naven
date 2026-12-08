import { createI18n } from 'vue-i18n'

const zh = {
  app: { name: 'Naven', sub: 'Ready or Not Mod制作器' },

  lib: {
    label: '素材库',
    add: '添加目录',
    remove: '移除',
    none: '还没有素材库',
    removeBody: '只从列表里取消登记，不会删除任何文件，历史记录会保留。'
  },

  bar: { clear: '清空选择', allVisible: '全选当前' },

  search: '搜索族名、文件名、台词',

  filter: { all: '全部', onlySel: '只看已选', hideDone: '隐藏已处理' },

  fam: { selectAll: '全选', clear: '清空', selected: '已选 {n}/{total}' },

  layout: {
    label: '排版',
    classic: '经典',
    threeCol: '三栏',
    dock: '底部'
  },

  theme: { dark: '深色', light: '浅色' },
  stats: { done: '已处理' },
  lang: { label: '语言' },

  mode: {
    title: '处理模式',
    custom: '自定义',
    customDesc: '每个文件单独设置，出现不一致时自动切到这儿',
    all: '全部替换',
    allDesc: '选中的都用素材替换，素材循环使用',
    blank: '全部留白',
    blankDesc: '选中的都换成静音',
    keep: '全部保留',
    keepDesc: '选中的保持原版音频不动'
  },

  mat: { title: '素材池', empty: '把 .ogg 拖进来，顺序就是分配顺序', pick: '选择文件', clear: '清空' },

  sum: {
    title: '选择概览',
    none: '还没有勾选',
    files: '文件',
    families: '族',
    replace: '替换',
    blank: '留白',
    keep: '原音'
  },

  csv: {
    zh: '中',
    en: '英',
    title: '台词表',
    adjust: '调整',
    missing: '读不到',
    notFound: '文件不存在',
    rows: '行',
    keyCount: 'key',
    pathLabel: '文件路径（留空用默认 sub_zh / sub_en）',
    encoding: '编码',
    delimiter: '分隔符',
    header: '表头',
    strategy: '读法',
    keyCol: 'Key 列',
    textCol: '台词列',
    ctxCol: '备注列',
    resetAuto: '恢复自动',
    auto: '自动',
    yes: '有表头',
    no: '无表头',
    quote: '标准 CSV',
    line: '逐行切分',
    middle: '首尾拼接'
  },

  delim: { comma: '逗号', semicolon: '分号', tab: '制表符', pipe: '竖线' },

  parts: { mode: '模式', materials: '素材', summary: '概览', csv: '台词表', history: '历史', pak: '打包' },

  anom: {
    unbalanced_quote: '引号不闭合',
    multiline: '跨行记录',
    duplicate_key: '重复 Key',
    blank_line: '空行',
    column_variance: '列数不一致',
    swallowed: '有条目读不到',
    ambiguous_split: '边界不明确'
  },

  hist: {
    title: '修改历史',
    empty: '还没有替换过',
    revert: '还原这批',
    remove: '只删记录',
    confirmRevert: '把这一批替换过的音频还原成原始文件？已被后续批次覆盖的不会回滚。',
    confirmRemove: '只删除这条记录？音频保持现状。'
  },

  build: {
    action: '替换并写入',
    confirmTitle: '确认覆盖源文件',
    confirmBody: '将直接覆盖 {n} 个文件。第一次替换某个文件前会把原始音频备份到数据目录的 work/backups，可在历史里还原。',
    ok: '已替换 {n} 个文件',
    backups: '新增备份 {n}',
    running: '正在写入…',
    noMaterial: '素材池是空的'
  },

  pak: {
    title: '导出 .pak',
    action: '导出 .pak',
    hint: '默认只打改动过的文件，产物在数据目录的 work\\paks',
    nameLabel: '名称',
    nameHint: '产物：{name}',
    all: '整库打包',
    allDesc: '把目录里的全部音频都打进去，不只是改动过的',
    csv: '带上台词表',
    csvDesc: '暂按「和音频同目录」塞进 pak 的同一层，不对就关掉',
    csvNone: '这个目录里没找到台词表',
    summary: '将打包 {n} 个音频文件',
    noTool: '找不到 repak.exe，发布包的 tools 目录可能被删了',
    output: '输出目录：{dir}',
    ok: '已生成 {name}',
    files: '个音频',
    copy: '复制路径',
    copied: '已复制'
  },

  unpack: {
    title: '解包 .pak',
    pathLabel: '.pak 路径',
    pathPlaceholder: 'D:\\Mods\\pakchunk999-xxx.pak',
    hint: '解到 pak 旁边的同名目录；已有同名目录会加 -unpacked 后缀，不覆盖任何文件',
    action: '解包',
    running: '正在解包…',
    ok: '已解包到',
    notify: '解包完成',
    files: '{n} 个文件',
    copy: '复制路径',
    copied: '已复制'
  },

  edit: { unsaved: '未同步的改动 {n} 处', sync: '同步到 CSV', undoAll: '撤销全部', hint: '点击修改', revert: '还原成原表值' },

  wb: {
    title: '同步到 {file}',
    preview: '将改动 {n} 处 / {lines} 行，只替换被改的字段',
    write: '写入并备份',
    locked: '{n} 条被跳过（结构异常）',
    done: '已写入 {n} 处',
    backup: '备份 {name}',
    restore: '恢复备份',
    confirmRestore: '用备份 {name} 覆盖当前台词表？',
    line: '第 {n} 行',
    emptyValue: '（空）'
  },

  addLib: {
    title: '添加语音目录',
    pathPlaceholder: 'C:\\...\\SWAT',
    go: '前往',
    up: '上一级',
    noOgg: '这个目录没有 .ogg',
    ogg: '{n} 个 .ogg',
    withZh: '有中文表',
    withEn: '有英文表'
  },

  notify: {
    libAdded: '已添加 {name}（{n} 个文件）',
    libRemoved: '已移除 {name}',
    onlyOgg: '只接受 .ogg 文件',
    restored: '已还原 {n} 个文件',
    selected: '{n} 个已选'
  },

  help: {
    title: '帮助与排查',
    search: '查找',
    searchPlaceholder: '输入错误码或关键词，例如 NAV-2001、权限、CSV',
    notFound: '没找到「{q}」相关的内容',
    missTip: '试试错误码（NAV-2001）或更短的关键词（权限 / 台词表 / pak）',
    jumped: '已定位到 {name}',
    count: '共 {n} 个条目'
  },

  error: {
    hint: '可能原因',
    copy: '复制详情',
    copied: '已复制',
    doc: '排查文档',
    docNewTab: '在新窗口打开'
  },

  update: {
    title: '检查更新',
    current: '当前版本',
    latest: '最新版本',
    check: '检查更新',
    checking: '正在检查…',
    upToDate: '已是最新版本',
    available: '发现新版本 {v}',
    skipped: '已跳过 {v}',
    noNotes: '这个版本没有写发行说明',
    download: '下载更新',
    downloading: '正在下载 {n}%',
    cancel: '取消下载',
    ready: '更新已下载完成',
    apply: '安排安装（下次启动生效）',
    pending: '已安排安装 {v}，重启程序后生效',
    skip: '跳过这个版本',
    openRelease: '在浏览器打开',
    errorTitle: '更新出错',
    retryProxy: '开启代理重试',
    proxyLabel: '代理',
    proxyHint: '例如 http://127.0.0.1:7890；留空用系统代理或直连',
    mirror: '网盘下载',
    autoCheck: '自动检查更新',
    autoDownload: '自动下载更新',
    failed: '更新失败',
    installed: '已更新到 {v}',
    installHint: '安装只替换程序文件，数据目录不受影响',
    copy: '复制详情',
    copied: '已复制',
    notUpdatable: '当前是开发/绿色运行方式，自动安装被禁用；请手动下载覆盖'
  },

  common: { cancel: '取消', ok: '确定', close: '关闭', apply: '应用', none: '—' }
}

const en: typeof zh = {
  app: { name: 'Naven', sub: 'Mod Maker for Ready or Not' },

  lib: {
    label: 'Library',
    add: 'Add folder',
    remove: 'Remove',
    none: 'No library yet',
    removeBody: 'Only unregisters it — no files are deleted and history stays.'
  },

  bar: { clear: 'Clear selection', allVisible: 'Select shown' },

  search: 'Search family, file or line',

  filter: { all: 'All', onlySel: 'Selected only', hideDone: 'Hide done' },

  fam: { selectAll: 'Select all', clear: 'Clear', selected: '{n}/{total} selected' },

  layout: {
    label: 'Layout',
    classic: 'Classic',
    threeCol: 'Three',
    dock: 'Dock'
  },

  theme: { dark: 'Dark', light: 'Light' },
  stats: { done: 'Done' },
  lang: { label: 'Language' },

  mode: {
    title: 'Mode',
    custom: 'Custom',
    customDesc: 'Per-file choices; switches here whenever they differ',
    all: 'Replace all',
    allDesc: 'Every selected file gets a material, looping',
    blank: 'Blank all',
    blankDesc: 'Every selected file becomes silent',
    keep: 'Keep all',
    keepDesc: 'Every selected file keeps its original audio'
  },

  mat: { title: 'Materials', empty: 'Drop .ogg files here — order is assignment order', pick: 'Choose files', clear: 'Clear' },

  sum: {
    title: 'Selection',
    none: 'Nothing selected',
    files: 'files',
    families: 'families',
    replace: 'replace',
    blank: 'blank',
    keep: 'keep'
  },

  csv: {
    zh: 'ZH',
    en: 'EN',
    title: 'Subtitles',
    adjust: 'Adjust',
    missing: 'unreadable',
    notFound: 'file not found',
    rows: 'rows',
    keyCount: 'keys',
    pathLabel: 'File path (leave empty for sub_zh / sub_en)',
    encoding: 'Encoding',
    delimiter: 'Delimiter',
    header: 'Header',
    strategy: 'Reading',
    keyCol: 'Key column',
    textCol: 'Text column',
    ctxCol: 'Context column',
    resetAuto: 'Reset to auto',
    auto: 'Auto',
    yes: 'Has header',
    no: 'No header',
    quote: 'Standard CSV',
    line: 'Line split',
    middle: 'First / last'
  },

  delim: { comma: 'comma', semicolon: 'semicolon', tab: 'tab', pipe: 'pipe' },

  parts: { mode: 'Mode', materials: 'Materials', summary: 'Selection', csv: 'Subtitles', history: 'History', pak: 'Pak' },

  anom: {
    unbalanced_quote: 'Unclosed quote',
    multiline: 'Multi-line record',
    duplicate_key: 'Duplicate key',
    blank_line: 'Blank line',
    column_variance: 'Column mismatch',
    swallowed: 'Unreadable rows',
    ambiguous_split: 'Ambiguous split'
  },

  hist: {
    title: 'History',
    empty: 'Nothing replaced yet',
    revert: 'Revert batch',
    remove: 'Remove record',
    confirmRevert: 'Restore the audio replaced by this batch? Files overwritten by a later batch stay as they are.',
    confirmRemove: 'Remove this record only? Files stay as they are.'
  },

  build: {
    action: 'Replace & write',
    confirmTitle: 'Overwrite source files?',
    confirmBody: '{n} files will be overwritten in place. Originals are backed up on first replacement and can be restored from history.',
    ok: 'Replaced {n} files',
    backups: '{n} new backups',
    running: 'Writing…',
    noMaterial: 'No materials yet'
  },

  pak: {
    title: 'Export .pak',
    action: 'Export .pak',
    hint: 'Only changed files by default; output goes to the data folder (work\\paks)',
    nameLabel: 'Name',
    nameHint: 'Output: {name}',
    all: 'Whole library',
    allDesc: 'Pack every audio file in the folder, not just the changed ones',
    csv: 'Include subtitles',
    csvDesc: 'Assumes the tables sit next to the audio and puts them in the same pak folder',
    csvNone: 'No subtitle table found in this folder',
    summary: '{n} audio files will be packed',
    noTool: 'repak.exe not found — the tools folder in the release may be missing',
    output: 'Output folder: {dir}',
    ok: 'Created {name}',
    files: 'audio files',
    copy: 'Copy path',
    copied: 'Copied'
  },

  unpack: {
    title: 'Unpack .pak',
    pathLabel: 'Path to .pak',
    pathPlaceholder: 'D:\\Mods\\pakchunk999-xxx.pak',
    hint: 'Unpacks next to the pak into a same-named folder; if it exists a -unpacked suffix is added, nothing is overwritten',
    action: 'Unpack',
    running: 'Unpacking…',
    ok: 'Unpacked to',
    notify: 'Unpack done',
    files: '{n} files',
    copy: 'Copy path',
    copied: 'Copied'
  },

  edit: { unsaved: '{n} unsaved changes', sync: 'Sync to CSV', undoAll: 'Undo all', hint: 'Click to edit', revert: 'Revert to original' },

  wb: {
    title: 'Sync to {file}',
    preview: '{n} changes across {lines} lines, only the edited fields are touched',
    write: 'Write & backup',
    locked: '{n} skipped (broken structure)',
    done: 'Wrote {n} changes',
    backup: 'Backup {name}',
    restore: 'Restore backup',
    confirmRestore: 'Overwrite the current table with {name}?',
    line: 'line {n}',
    emptyValue: '(empty)'
  },

  addLib: {
    title: 'Add voice folder',
    pathPlaceholder: 'C:\\...\\SWAT',
    go: 'Go',
    up: 'Parent',
    noOgg: 'No .ogg in this folder',
    ogg: '{n} .ogg files',
    withZh: 'has zh table',
    withEn: 'has en table'
  },

  notify: {
    libAdded: 'Added {name} ({n} files)',
    libRemoved: 'Removed {name}',
    onlyOgg: 'Only .ogg files are accepted',
    restored: 'Restored {n} files',
    selected: '{n} selected'
  },

  help: {
    title: 'Help',
    search: 'Find',
    searchPlaceholder: 'Error code or keyword, e.g. NAV-2001, permission, CSV',
    notFound: 'Nothing found for "{q}"',
    missTip: 'Try an error code (NAV-2001) or a shorter keyword (permission / CSV / pak)',
    jumped: 'Jumped to {name}',
    count: '{n} entries'
  },

  error: {
    hint: 'Likely cause',
    copy: 'Copy details',
    copied: 'Copied',
    doc: 'Troubleshooting',
    docNewTab: 'Open in new tab'
  },

  update: {
    title: 'Check for updates',
    current: 'Current',
    latest: 'Latest',
    check: 'Check now',
    checking: 'Checking…',
    upToDate: 'You are up to date',
    available: 'Version {v} is available',
    skipped: 'Version {v} skipped',
    noNotes: 'No release notes for this version',
    download: 'Download',
    downloading: 'Downloading {n}%',
    cancel: 'Cancel download',
    ready: 'Update downloaded',
    apply: 'Install on next launch',
    pending: 'Version {v} will be installed on next launch',
    skip: 'Skip this version',
    openRelease: 'Open in browser',
    errorTitle: 'Update error',
    retryProxy: 'Retry with proxy',
    proxyLabel: 'Proxy',
    proxyHint: 'e.g. http://127.0.0.1:7890; empty uses the system proxy or a direct connection',
    mirror: 'Mirror download',
    autoCheck: 'Check automatically',
    autoDownload: 'Download automatically',
    failed: 'Update failed',
    installed: 'Updated to {v}',
    installHint: 'Only program files are replaced; the work folder and settings are untouched',
    copy: 'Copy details',
    copied: 'Copied',
    notUpdatable: 'Running from a dev/folder layout — auto-install is disabled; download and replace manually'
  },

  common: { cancel: 'Cancel', ok: 'OK', close: 'Close', apply: 'Apply', none: '—' }
}

export const messages = { zh, en }

export function createAppI18n() {
  const saved = localStorage.getItem('naven.lang')
  const fallback = navigator.language.toLowerCase().startsWith('zh') ? 'zh' : 'en'
  return createI18n({
    legacy: false,
    locale: saved || fallback,
    fallbackLocale: 'en',
    messages
  })
}

export const i18n = createAppI18n()
