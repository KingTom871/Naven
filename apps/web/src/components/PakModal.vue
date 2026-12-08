<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NInput, NSwitch, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'
import type { PackResult } from '../api'
import { reportError } from '../errors'

const app = useApp()
const { t } = useI18n()

const name = ref('')
const all = ref(false)
const csv = ref(true)
const busy = ref(false)
const result = ref<PackResult | null>(null)
const copied = ref(false)

const prefix = computed(() => app.pak?.prefix ?? 'pakchunk999-')
const tool = computed(() => app.pak?.tool ?? true)

// 改动过 = 换过素材或留白；keep 只是标记看过，不算改动，和后端默认一致
const changed = computed(() =>
  (app.data?.families ?? []).reduce(
    (n, f) => n + f.slots.filter((s) => s.mark && s.mark.action !== 'keep').length,
    0
  )
)
const total = computed(() => app.totals?.files ?? 0)
const willPack = computed(() => (all.value ? total.value : changed.value))

const csvNames = computed(() =>
  (['zh', 'en'] as const)
    .map((which) => app.csv[which])
    .filter((p) => p?.ok)
    .map((p) => p!.name)
)

const outName = computed(() => `${prefix.value}${name.value || '…'}.pak`)

watch(
  () => ui.pak,
  (open) => {
    if (!open) return
    result.value = null
    copied.value = false
    all.value = false
    csv.value = true
    name.value = app.data?.lib?.name ?? ''
  }
)

async function run() {
  busy.value = true
  result.value = null
  try {
    result.value = await app.runPack({ name: name.value, all: all.value, csv: csv.value })
    app.notify(t('pak.ok', { name: result.value.pak }))
  } catch (e) {
    reportError(e)
  } finally {
    busy.value = false
  }
}

async function copyPath() {
  if (!result.value) return
  try {
    await navigator.clipboard.writeText(result.value.path)
    copied.value = true
    window.setTimeout(() => (copied.value = false), 1600)
  } catch {
    // 剪贴板不可用（非 https / 无权限）时忽略，路径本身在弹窗里可以直接选中
  }
}
</script>

<template>
  <n-modal v-model:show="ui.pak" preset="card" style="width: 560px" :title="t('pak.title')">
    <div style="display: flex; flex-direction: column; gap: 12px">
      <div>
        <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('pak.nameLabel') }}</div>
        <n-input v-model:value="name" size="small" :placeholder="app.data?.lib?.name || 'SWATA_01'">
          <template #prefix>
            <span class="mono muted" style="font-size: 11px">{{ prefix }}</span>
          </template>
        </n-input>
        <div class="muted mono" style="font-size: 10.5px; margin-top: 3px">
          {{ t('pak.nameHint', { name: outName }) }}
        </div>
      </div>

      <div class="row" style="align-items: flex-start; gap: 10px">
        <n-switch v-model:value="all" size="small" />
        <div>
          <div style="font-size: 12.5px">{{ t('pak.all') }}</div>
          <div class="muted" style="font-size: 11px">{{ t('pak.allDesc') }}</div>
        </div>
      </div>

      <div class="row" style="align-items: flex-start; gap: 10px">
        <n-switch v-model:value="csv" size="small" />
        <div>
          <div style="font-size: 12.5px">{{ t('pak.csv') }}</div>
          <div class="muted" style="font-size: 11px">{{ t('pak.csvDesc') }}</div>
          <div class="mono muted" style="font-size: 10.5px">
            {{ csvNames.length ? csvNames.join(' · ') : t('pak.csvNone') }}
          </div>
        </div>
      </div>

      <div class="muted" style="font-size: 11px">{{ t('pak.summary', { n: willPack }) }}</div>
      <div v-if="!tool" style="font-size: 11px; color: var(--nv-warn)">{{ t('pak.noTool') }}</div>

      <div v-if="result" class="csvcard">
        <div style="font-size: 12.5px">{{ t('pak.ok', { name: result.pak }) }}</div>
        <div class="mono" style="font-size: 10.5px; word-break: break-all">{{ result.path }}</div>
        <div class="muted" style="font-size: 10.5px">
          {{ result.files }} {{ t('pak.files') }} · {{ (result.bytes / 1048576).toFixed(1) }} MB ·
          {{ result.elapsed.toFixed(1) }}s
        </div>
        <div
          v-for="w in result.warnings"
          :key="w"
          style="font-size: 10.5px; color: var(--nv-warn)"
        >
          · {{ w }}
        </div>
        <div style="text-align: right; margin-top: 4px">
          <n-button size="tiny" quaternary @click="copyPath">
            {{ copied ? t('pak.copied') : t('pak.copy') }}
          </n-button>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="row">
        <span class="muted" style="font-size: 10.5px">{{ t('pak.output', { dir: app.pak?.dir || '' }) }}</span>
        <div class="grow" />
        <n-button size="small" @click="ui.pak = false">{{ t('common.close') }}</n-button>
        <n-button
          size="small"
          type="primary"
          :loading="busy"
          :disabled="!willPack || !tool"
          @click="run"
        >
          {{ busy ? t('pak.running') : t('pak.action') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>
