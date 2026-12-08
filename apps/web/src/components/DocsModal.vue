<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { NModal, NButton, NInput } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'

const app = useApp()
const { t } = useI18n()

const frame = ref<HTMLIFrameElement | null>(null)
const query = ref('')
const feedback = ref<{ ok: boolean; text: string } | null>(null)
const headings = ref<{ id: string; text: string }[]>([])
// 从通知跳过来时暂存要定位的错误码，等 iframe 加载完再滚
let pendingAnchor = ''

// 文档有中英两份，默认跟随界面语言，也可以在弹窗里手动切
const docLang = ref<'zh' | 'en'>(app.prefs.lang === 'en' ? 'en' : 'zh')
watch(
  () => app.prefs.lang,
  (v) => (docLang.value = v === 'en' ? 'en' : 'zh')
)

const src = computed(() => {
  const file = docLang.value === 'en' ? 'troubleshooting.en.html' : 'troubleshooting.html'
  return `/docs/${file}?theme=${app.prefs.theme}`
})

function doc() {
  return frame.value?.contentWindow?.document ?? null
}

function indexDoc() {
  const d = doc()
  if (!d) return
  headings.value = Array.from(d.querySelectorAll('h2[id], h3[id]')).map((el) => ({
    id: el.id,
    text: (el.textContent || '').trim()
  }))
}

function jump(id: string) {
  const d = doc()
  const el = d?.getElementById(id)
  if (!el) return false
  el.scrollIntoView({ behavior: 'smooth', block: 'start' })
  return true
}

/** 取标题到下一个标题之间的文字，用于正文搜索后定位小节 */
function sectionText(d: Document, head: Element) {
  let text = (head.textContent || '').toLowerCase()
  let node = head.nextElementSibling
  while (node && !/^H[123]$/.test(node.tagName)) {
    text += ' ' + (node.textContent || '').toLowerCase()
    node = node.nextElementSibling
  }
  return text
}

function search() {
  const raw = query.value.trim()
  const d = doc()
  if (!raw || !d) {
    feedback.value = null
    return
  }

  // 1) 错误码：NAV-2001 / nav2001 / 2001 都能认
  const code = raw.match(/(?:nav)?[\s\-_]*(\d{4})/i)
  if (code) {
    const id = `nav-${code[1]}`
    if (jump(id)) {
      const hit = headings.value.find((h) => h.id === id)
      feedback.value = { ok: true, text: t('help.jumped', { name: hit?.text || id }) }
      return
    }
  }

  // 2) 标题里有关键词
  const lower = raw.toLowerCase()
  const byTitle = headings.value.find((h) => h.text.toLowerCase().includes(lower))
  if (byTitle) {
    jump(byTitle.id)
    feedback.value = { ok: true, text: t('help.jumped', { name: byTitle.text }) }
    return
  }

  // 3) 正文里有关键词，跳到它所在的小节
  for (const h of headings.value) {
    const el = d.getElementById(h.id)
    if (el && sectionText(d, el).includes(lower)) {
      jump(h.id)
      feedback.value = { ok: true, text: t('help.jumped', { name: h.text }) }
      return
    }
  }

  feedback.value = { ok: false, text: t('help.notFound', { q: raw }) }
}

function onLoad() {
  indexDoc()
  const next = pendingAnchor || (query.value.trim() ? query.value.trim() : '')
  if (!next) return
  pendingAnchor = ''
  query.value = next
  nextTick(() => search())
}

function switchLang(lang: 'zh' | 'en') {
  if (docLang.value === lang) return
  docLang.value = lang
  feedback.value = null
}

// 打开时接住错误码；iframe 每次因主题变化重载后也能重新定位
watch(
  () => [ui.docOpen, ui.docAnchor] as const,
  ([open, anchor]) => {
    if (!open) return
    pendingAnchor = anchor || ''
    feedback.value = null
    query.value = anchor ? anchor.toUpperCase() : query.value
    ui.docAnchor = ''
  },
  { immediate: true }
)

function openExternal() {
  window.open(src.value, '_blank')
}

function replayTour() {
  ui.docOpen = false
  app.startTour()
}
</script>

<template>
  <n-modal
    v-model:show="ui.docOpen"
    preset="card"
    style="width: min(900px, 94vw)"
    :title="t('help.title')"
    :bordered="false"
  >
    <div class="docbar">
      <div class="seg doclang">
        <button :class="{ on: docLang === 'zh' }" @click="switchLang('zh')">中文</button>
        <button :class="{ on: docLang === 'en' }" @click="switchLang('en')">EN</button>
      </div>
      <n-input
        v-model:value="query"
        :placeholder="t('help.searchPlaceholder')"
        size="small"
        clearable
        @keyup.enter="search"
      />
      <n-button size="small" type="primary" @click="search">{{ t('help.search') }}</n-button>
    </div>

    <div v-if="feedback" class="docfb" :class="{ miss: !feedback.ok }">
      {{ feedback.text }}
      <span v-if="!feedback.ok" class="docfb-tip">{{ t('help.missTip') }}</span>
    </div>

    <iframe ref="frame" :key="src" :src="src" class="docframe" @load="onLoad" />

    <template #footer>
      <div class="row">
        <span class="muted" style="font-size: 11px">{{ t('help.count', { n: headings.length }) }}</span>
        <div class="grow" />
        <n-button size="small" quaternary @click="openExternal">{{ t('error.docNewTab') }}</n-button>
        <n-button size="small" quaternary @click="replayTour">{{ t('help.replayTour') }}</n-button>
        <n-button size="small" @click="ui.docOpen = false">{{ t('common.close') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
