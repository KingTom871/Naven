<script setup lang="ts">
import { ref } from 'vue'
import { NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { buildReport, copyText, type ErrorInfo } from '../errors'
import { ui } from '../ui'

const props = defineProps<{ info: ErrorInfo }>()
const info = props.info
const { t } = useI18n()

const copied = ref(false)

async function copy() {
  const ok = await copyText(buildReport(props.info))
  copied.value = ok
  if (ok) window.setTimeout(() => (copied.value = false), 2000)
}

function openDoc() {
  ui.docAnchor = info.code.toLowerCase()
  ui.docOpen = true
}
</script>

<template>
  <div class="errbox">
    <div class="errmsg">{{ info.message }}</div>

    <div v-if="info.hint" class="errhint">
      <span class="errhint-label">{{ t('error.hint') }}</span>
      {{ info.hint }}
    </div>

    <div v-if="info.technical" class="errtech mono">{{ info.technical }}</div>

    <div class="errops">
      <n-button size="tiny" type="primary" @click="copy">
        {{ copied ? t('error.copied') : t('error.copy') }}
      </n-button>
      <n-button size="tiny" quaternary @click="openDoc">{{ t('error.doc') }}</n-button>
      <span class="errmeta">{{ info.time }}</span>
    </div>
  </div>
</template>
