<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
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
import { themeOverrides, applyCssVars } from './theme'
import TopBar from './components/TopBar.vue'
import ListPane from './components/ListPane.vue'
import SidePanel from './components/SidePanel.vue'
import AddLibModal from './components/AddLibModal.vue'
import CsvModal from './components/CsvModal.vue'
import WritebackModal from './components/WritebackModal.vue'

const app = useApp()
const { locale } = useI18n()

const overrides = computed(() => themeOverrides(app.primary))
const nLocale = computed(() => (locale.value === 'zh' ? zhCN : enUS))
const nDateLocale = computed(() => (locale.value === 'zh' ? dateZhCN : dateEnUS))

onMounted(async () => {
  applyCssVars(app.primary)
  try {
    await app.load()
  } catch (e) {
    app.notify((e as Error).message, 'error')
  }
})

watch(
  () => app.primary,
  (v) => applyCssVars(v)
)
</script>

<template>
  <n-config-provider
    :theme="darkTheme"
    :theme-overrides="overrides"
    :locale="nLocale"
    :date-locale="nDateLocale"
  >
    <n-message-provider>
      <div class="shell">
        <TopBar />
        <main class="main">
          <ListPane />
          <SidePanel />
        </main>
        <AddLibModal />
        <CsvModal />
        <WritebackModal />
        <div class="toast" :class="{ show: !!app.toast, error: app.toastKind === 'error' }">
          {{ app.toast }}
        </div>
      </div>
    </n-message-provider>
  </n-config-provider>
</template>
