<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  NConfigProvider,
  NDialogProvider,
  NMessageProvider,
  NNotificationProvider,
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
import SidePanel from './components/SidePanel.vue'
import AddLibModal from './components/AddLibModal.vue'
import CsvModal from './components/CsvModal.vue'
import WritebackModal from './components/WritebackModal.vue'
import PakModal from './components/PakModal.vue'
import UnpackModal from './components/UnpackModal.vue'
import UpdateModal from './components/UpdateModal.vue'
import TourOverlay from './components/TourOverlay.vue'
import ErrorHost from './components/ErrorHost.vue'
import DocsModal from './components/DocsModal.vue'
import { reportError } from './errors'

const app = useApp()
const { locale } = useI18n()

const narrow = ref(false)
const mq = window.matchMedia('(max-width: 1100px)')
const syncNarrow = () => {
  narrow.value = mq.matches
  app.narrow = mq.matches
}

const theme = computed(() => (app.prefs.theme === 'dark' ? darkTheme : null))
const overrides = computed(() => themeOverrides(app.prefs.theme, app.prefs.primary))
const nLocale = computed(() => (app.prefs.lang === 'zh' ? zhCN : enUS))
const nDateLocale = computed(() => (app.prefs.lang === 'zh' ? dateZhCN : dateEnUS))

// 窄屏一律退回经典布局，右侧面板走抽屉，避免多栏挤在一起
const layout = computed(() => (narrow.value ? 'classic' : app.prefs.layout))
// 窄屏时面板以抽屉形式浮在上面，宽屏时占一列
const overlay = computed(() => narrow.value)

const ALL = ['mode', 'materials', 'summary', 'csv', 'history', 'pak', 'build']

onMounted(async () => {
  syncNarrow()
  mq.addEventListener('change', syncNarrow)
  try {
    await app.init()
  } catch (e) {
    reportError(e)
  }
  locale.value = app.prefs.lang
  applyCssVars(app.prefs.theme, app.prefs.primary)
  // 第一次打开（或配置里还没记过）时自动走一遍新手引导
  if (!app.prefs.tourSeen) {
    window.setTimeout(() => app.startTour(), 600)
  }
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
      <n-dialog-provider>
        <n-notification-provider placement="bottom-right" :max="4">
          <ErrorHost />
      <div
        class="shell"
        :data-theme="app.prefs.theme"
        :data-layout="layout"
        :data-narrow="narrow ? 'true' : 'false'"
        :data-panel="app.panel ? 'open' : 'closed'"
      >
        <TopBar />

        <main v-if="layout === 'classic'" class="main">
          <ListPane />
          <div v-if="overlay && app.panel" class="scrim" @click="app.panel = false" />
          <SidePanel :parts="ALL" />
        </main>

        <main v-else-if="layout === 'threeCol'" class="main three">
          <SidePanel class="col-left" :parts="['materials', 'summary']" />
          <ListPane />
          <SidePanel class="col-right" :parts="['mode', 'csv', 'history', 'pak', 'build']" />
        </main>

        <template v-else>
          <main class="main docked">
            <ListPane />
          </main>
          <SidePanel
            class="dock"
            docked
            tabbed
            :parts="['mode', 'materials', 'summary', 'csv', 'history', 'pak']"
          />
        </template>

        <DocsModal />
        <AddLibModal />
        <CsvModal />
        <WritebackModal />
        <PakModal />
        <UnpackModal />
        <UpdateModal />
        <TourOverlay />
        <Transition name="toast">
          <div v-if="app.toast" class="toast" :class="app.toastKind">{{ app.toast }}</div>
        </Transition>
      </div>
        </n-notification-provider>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>
