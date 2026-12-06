<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  NConfigProvider,
  NMessageProvider,
  darkTheme,
  zhCN,
  enUS,
  dateZhCN,
  dateEnUS
} from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from './store'
import { applyCssVars, themeOverrides } from './theme'
import TopBar from './components/TopBar.vue'
import ListPane from './components/ListPane.vue'
import BoardPane from './components/BoardPane.vue'
import SidePanel from './components/SidePanel.vue'
import AddLibModal from './components/AddLibModal.vue'
import CsvModal from './components/CsvModal.vue'
import WritebackModal from './components/WritebackModal.vue'

const app = useApp()
const { locale } = useI18n()

const narrow = ref(false)
const mq = window.matchMedia('(max-width: 1180px)')
const syncNarrow = () => (narrow.value = mq.matches)

const theme = computed(() => (app.prefs.theme === 'dark' ? darkTheme : null))
const overrides = computed(() => themeOverrides(app.prefs.theme, app.prefs.primary))
const nLocale = computed(() => (app.prefs.lang === 'zh' ? zhCN : enUS))
const nDateLocale = computed(() => (app.prefs.lang === 'zh' ? dateZhCN : dateEnUS))

const pane = computed(() => (app.prefs.layout === 'board' ? BoardPane : ListPane))
const drawerMode = computed(() => app.prefs.layout === 'focus' || narrow.value)

onMounted(async () => {
  syncNarrow()
  mq.addEventListener('change', syncNarrow)
  try {
    await app.init()
  } catch (e) {
    app.notify((e as Error).message, 'error')
  }
  locale.value = app.prefs.lang
  applyCssVars(app.prefs.theme, app.prefs.primary)
})

onUnmounted(() => mq.removeEventListener('change', syncNarrow))

watch(
  () => app.prefs.lang,
  (v) => (locale.value = v)
)
watch(
  () => [app.prefs.theme, app.prefs.primary] as const,
  ([t, p]) => applyCssVars(t, p)
)
</script>

<template>
  <n-config-provider
    :theme="theme"
    :theme-overrides="overrides"
    :locale="nLocale"
    :date-locale="nDateLocale"
  >
    <n-message-provider>
      <div
        class="shell"
        :data-theme="app.prefs.theme"
        :data-layout="app.prefs.layout"
        :data-drawer="app.drawer && drawerMode ? 'open' : 'closed'"
      >
        <TopBar />
        <main class="main">
          <component :is="pane" />
          <div v-if="drawerMode" class="scrim" @click="app.drawer = false" />
          <SidePanel />
        </main>
        <AddLibModal />
        <CsvModal />
        <WritebackModal />
        <Transition name="toast">
          <div v-if="app.toast" class="toast" :class="app.toastKind">{{ app.toast }}</div>
        </Transition>
      </div>
    </n-message-provider>
  </n-config-provider>
</template>
