<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'

const app = useApp()
const { t } = useI18n()
const loading = ref(true)

const src = computed(() => {
  const theme = app.prefs.theme
  const anchor = ui.docAnchor ? `#${ui.docAnchor}` : ''
  // 每次打开换一个 key，避免浏览器复用上一次的滚动位置
  return `/docs/troubleshooting.html?theme=${theme}${anchor}`
})

watch(
  () => ui.docOpen,
  (open) => {
    if (open) loading.value = true
  }
)

function openExternal() {
  window.open(src.value, '_blank')
}
</script>

<template>
  <n-modal
    v-model:show="ui.docOpen"
    preset="card"
    style="width: min(880px, 92vw)"
    :title="t('error.doc')"
    :bordered="false"
  >
    <iframe
      :key="src"
      :src="src"
      class="docframe"
      @load="loading = false"
    />

    <template #footer>
      <div class="row">
        <div class="grow" />
        <n-button size="small" quaternary @click="openExternal">{{ t('error.docNewTab') }}</n-button>
        <n-button size="small" @click="ui.docOpen = false">{{ t('common.close') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
