<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NInput, NSelect, NButton, NInputNumber } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useApp } from '../store'
import { ui } from '../ui'

const app = useApp()
const { t } = useI18n()

const path = ref('')
const enc = ref('auto')
const delim = ref('auto')
const header = ref('auto')
const strategy = ref('auto')
const keyCol = ref<number | null>(null)
const textCol = ref<number | null>(null)
const ctxCol = ref<number | null>(null)
const busy = ref(false)

const profile = computed(() => app.csv[ui.csvWhich])

const encOptions = [
  { label: '自动', value: 'auto' },
  { label: 'UTF-8', value: 'utf-8' },
  { label: 'UTF-8 BOM', value: 'utf-8-bom' },
  { label: 'GBK', value: 'gbk' },
  { label: 'UTF-16 LE', value: 'utf-16-le' },
  { label: 'UTF-16 BE', value: 'utf-16-be' }
]
const delimOptions = [
  { label: '自动', value: 'auto' },
  { label: '逗号 ,', value: ',' },
  { label: '分号 ;', value: ';' },
  { label: '制表符 Tab', value: '\t' },
  { label: '竖线 |', value: '|' }
]
const headerOptions = [
  { label: '自动', value: 'auto' },
  { label: '有表头', value: 'yes' },
  { label: '无表头', value: 'no' }
]
const strategyOptions = [
  { label: '自动', value: 'auto' },
  { label: '标准 CSV', value: 'quote' },
  { label: '逐行切分', value: 'line' },
  { label: '首尾拼接', value: 'middle' }
]

watch(
  () => ui.csv,
  (open) => {
    if (!open) return
    const p = profile.value
    path.value = (p?.override?.path as string) || ''
    enc.value = (p?.override?.encoding as string) || 'auto'
    delim.value = (p?.override?.delimiter as string) || 'auto'
    const hh = p?.override?.hasHeader
    header.value = hh === true ? 'yes' : hh === false ? 'no' : 'auto'
    strategy.value = (p?.override?.strategy as string) || 'auto'
    keyCol.value = p?.map?.key ?? null
    textCol.value = p?.map?.text ?? null
    ctxCol.value = p?.map?.ctx ?? null
  }
)

async function apply(reset = false) {
  busy.value = true
  try {
    const map =
      reset || keyCol.value === null
        ? null
        : { key: keyCol.value, text: textCol.value ?? 1, ...(ctxCol.value !== null ? { ctx: ctxCol.value } : {}) }
    await api.setCsv({
      which: ui.csvWhich,
      path: reset ? null : path.value || null,
      encoding: reset ? 'auto' : enc.value,
      delimiter: reset ? 'auto' : delim.value,
      hasHeader: reset ? null : header.value === 'yes' ? true : header.value === 'no' ? false : null,
      strategy: reset ? 'auto' : strategy.value,
      map
    })
    await app.load()
    if (!reset) ui.csv = false
  } catch (e) {
    app.notify((e as Error).message, 'error')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="ui.csv" preset="card" style="width: 560px" :title="t('csv.adjust')">
    <div style="display: flex; flex-direction: column; gap: 10px">
      <div>
        <div class="muted" style="font-size: 11px; margin-bottom: 4px">文件路径（留空用默认 sub_zh/sub_en）</div>
        <n-input v-model:value="path" size="small" :placeholder="profile?.path || ''" />
      </div>

      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">编码</div>
          <n-select v-model:value="enc" :options="encOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">分隔符</div>
          <n-select v-model:value="delim" :options="delimOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">表头</div>
          <n-select v-model:value="header" :options="headerOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">读法</div>
          <n-select v-model:value="strategy" :options="strategyOptions" size="small" @update:value="apply(false)" />
        </div>
      </div>

      <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 10px">
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">Key 列</div>
          <n-input-number v-model:value="keyCol" size="small" :min="0" :max="20" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">台词列</div>
          <n-input-number v-model:value="textCol" size="small" :min="0" :max="20" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">备注列</div>
          <n-input-number v-model:value="ctxCol" size="small" :min="0" :max="20" />
        </div>
      </div>

      <div v-if="profile?.ok" class="muted" style="font-size: 11px">
        {{ profile.encoding }} · {{ profile.eolStyle }} · {{ profile.delimiterLabel }} ·
        {{ profile.records }} 行 / {{ profile.keys }} key · {{ profile.strategyLabel }}
        <div v-if="profile.reason" style="margin-top: 2px">{{ profile.reason }}</div>
      </div>
      <div v-if="profile?.sample?.length" class="mono muted" style="font-size: 10.5px">
        <div v-for="s in profile.sample" :key="s.key">{{ s.key }} → {{ s.text }}</div>
      </div>
    </div>

    <template #footer>
      <div class="row">
        <n-button size="small" quaternary @click="apply(true)">恢复自动</n-button>
        <div class="grow" />
        <n-button size="small" @click="ui.csv = false">{{ t('common.cancel') }}</n-button>
        <n-button size="small" type="primary" :loading="busy" @click="apply(false)">{{ t('common.apply') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
