<script setup lang="ts">
import { ref, watch } from 'vue'
import { NModal, NInput, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'
import type { UnpackResult } from '../api'
import { reportError } from '../errors'

const app = useApp()
const { t } = useI18n()

const path = ref('')
const busy = ref(false)
const result = ref<UnpackResult | null>(null)
const copied = ref(false)

watch(
  () => ui.unpack,
  (open) => {
    if (!open) return
    result.value = null
    copied.value = false
    // 刚导出过就默认解它，省得再找路径
    path.value = app.lastPak || ''
  }
)

async function run() {
  if (!path.value.trim()) return
  busy.value = true
  result.value = null
  try {
    result.value = await app.runUnpack(path.value.trim())
    app.notify(t('unpack.notify'))
  } catch (e) {
    reportError(e)
  } finally {
    busy.value = false
  }
}

async function copyPath() {
  if (!result.value) return
  try {
    await navigator.clipboard.writeText(result.value.dir)
    copied.value = true
    window.setTimeout(() => (copied.value = false), 1600)
  } catch {
    // 剪贴板不可用时忽略，路径本身能选中复制
  }
}
</script>

<template>
  <n-modal v-model:show="ui.unpack" preset="card" style="width: 560px" :title="t('unpack.title')">
    <div style="display: flex; flex-direction: column; gap: 10px">
      <div>
        <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('unpack.pathLabel') }}</div>
        <n-input
          v-model:value="path"
          size="small"
          :placeholder="t('unpack.pathPlaceholder')"
          @keydown.enter="run"
        />
        <div class="muted" style="font-size: 10.5px; margin-top: 4px">{{ t('unpack.hint') }}</div>
      </div>

      <div v-if="result" class="csvcard">
        <div style="font-size: 12.5px">{{ t('unpack.ok') }}</div>
        <div class="mono" style="font-size: 10.5px; word-break: break-all">{{ result.dir }}</div>
        <div class="muted" style="font-size: 10.5px">
          <template v-if="result.files">{{ t('unpack.files', { n: result.files }) }} · </template>
          {{ result.elapsed.toFixed(1) }}s
        </div>
        <div style="text-align: right; margin-top: 4px">
          <n-button size="tiny" quaternary @click="copyPath">
            {{ copied ? t('unpack.copied') : t('unpack.copy') }}
          </n-button>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="row">
        <div class="grow" />
        <n-button size="small" @click="ui.unpack = false">{{ t('common.close') }}</n-button>
        <n-button
          size="small"
          type="primary"
          :loading="busy"
          :disabled="!path.trim()"
          @click="run"
        >
          {{ busy ? t('unpack.running') : t('unpack.action') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>
