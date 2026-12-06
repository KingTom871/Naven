import { createI18n } from 'vue-i18n'

const zh = {
  app: { name: 'Naven', sub: 'Ready or Not 语音替换台' },
  lib: { label: '素材库', add: '添加目录', remove: '移除', none: '还没有素材库，先添加一个语音目录' },
  search: '搜索族名、文件名、台词',
  filter: { all: '全部', todo: '未处理', done: '已处理', onlySel: '只看已选' },
  mode: {
    title: '处理模式',
    all: '全部替换',
    allDesc: '选中的族里每个变体都用素材填满，不够就循环',
    partial: '部分替换 · 其余留白',
    partialDesc: '只替换勾选的变体，同族其余变静音',
    blankAll: '所选全部留白',
    blankAllDesc: '把勾选的变体换成静音，同族其余不动'
  },
  mat: { title: '素材池', empty: '把 .ogg 拖进来，顺序就是分配顺序', pick: '选择文件', clear: '清空' },
  sum: { title: '选择概览', none: '还没有勾选', files: '文件', families: '族', replace: '替换', blank: '留白', keep: '原音' },
  csv: { title: '台词表', adjust: '调整', missing: '读不到' },
  hist: { title: '修改历史', empty: '还没有替换过', all: '查看全部', revert: '还原', remove: '只删记录', manifest: '清单' },
  build: {
    action: '替换并写入',
    confirmTitle: '确认覆盖源文件',
    confirmBody: '将直接覆盖 {n} 个文件。第一次替换某个文件前会把原始音频备份到 work/backups，可在历史里还原。',
    ok: '已替换 {n} 个文件',
    backups: '新增备份 {n}',
    running: '正在写入…'
  },
  edit: { unsaved: '未同步的改动 {n} 处', sync: '同步到 CSV', undoAll: '撤销全部', hint: '点台词就能改' },
  wb: {
    title: '同步到 {file}',
    preview: '将改动 {n} 处 / {lines} 行，只替换被改的字段',
    write: '写入并备份',
    locked: '{n} 条被跳过（结构异常）',
    done: '已写入 {n} 处，备份 {backup}',
    restore: '恢复备份'
  },
  common: { cancel: '取消', ok: '确定', close: '关闭', apply: '应用', empty: '空' },
  bar: { clear: '清空选择', collapse: '收起全部', expand: '展开全部' }
}

const en: typeof zh = {
  app: { name: 'Naven', sub: 'Voice replacement for Ready or Not' },
  lib: { label: 'Library', add: 'Add folder', remove: 'Remove', none: 'No library yet — add a voice folder first' },
  search: 'Search family, file or line',
  filter: { all: 'All', todo: 'Todo', done: 'Done', onlySel: 'Selected only' },
  mode: {
    title: 'Mode',
    all: 'Replace all',
    allDesc: 'Every variant in the selected families gets a material, looping',
    partial: 'Partial, blank the rest',
    partialDesc: 'Only checked variants are replaced; the rest of the family goes silent',
    blankAll: 'Blank selected',
    blankAllDesc: 'Checked variants become silent, the rest untouched'
  },
  mat: { title: 'Materials', empty: 'Drop .ogg files here — order is assignment order', pick: 'Choose files', clear: 'Clear' },
  sum: { title: 'Selection', none: 'Nothing selected', files: 'files', families: 'families', replace: 'replace', blank: 'blank', keep: 'keep' },
  csv: { title: 'Subtitles', adjust: 'Adjust', missing: 'unreadable' },
  hist: { title: 'History', empty: 'Nothing replaced yet', all: 'Show all', revert: 'Revert', remove: 'Remove record', manifest: 'Manifest' },
  build: {
    action: 'Replace & write',
    confirmTitle: 'Overwrite source files?',
    confirmBody: '{n} files will be overwritten in place. Originals are backed up on first replacement and can be restored from history.',
    ok: 'Replaced {n} files',
    backups: '{n} new backups',
    running: 'Writing…'
  },
  edit: { unsaved: '{n} unsaved changes', sync: 'Sync to CSV', undoAll: 'Undo all', hint: 'Click a line to edit' },
  wb: {
    title: 'Sync to {file}',
    preview: '{n} changes across {lines} lines, only the edited fields are touched',
    write: 'Write & backup',
    locked: '{n} skipped (broken structure)',
    done: 'Wrote {n} changes, backup {backup}',
    restore: 'Restore backup'
  },
  common: { cancel: 'Cancel', ok: 'OK', close: 'Close', apply: 'Apply', empty: 'empty' },
  bar: { clear: 'Clear selection', collapse: 'Collapse all', expand: 'Expand all' }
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
