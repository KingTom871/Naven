<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NInput, NSelect, NButton, NInputNumber } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useApp } from '../store'
import { ui } from '../ui'
import { reportError } from '../errors'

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

const auto = computed(() => ({ label: t('csv.auto'), value: 'auto' }))
const encOptions = computed(() => [
  auto.value,
  { label: 'UTF-8', value: 'utf-8' },
  { label: 'UTF-8 BOM', value: 'utf-8-bom' },
  { label: 'GBK', value: 'gbk' },
  { label: 'UTF-16 LE', value: 'utf-16-le' },
  { label: 'UTF-16 BE', value: 'utf-16-be' }
])
const delimOptions = computed(() => [
  auto.value,
  { label: ',', value: ',' },
  { label: ';', value: ';' },
  { label: 'Tab', value: '\t' },
  { label: '|', value: '|' }
])
const headerOptions = computed(() => [
  auto.value,
  { label: t('csv.yes'), value: 'yes' },
  { label: t('csv.no'), value: 'no' }
])
const strategyOptions = computed(() => [
  auto.value,
  { label: t('csv.quote'), value: 'quote' },
  { label: t('csv.line'), value: 'line' },
  { label: t('csv.middle'), value: 'middle' }
])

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
    reportError(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="ui.csv" preset="card" style="width: 560px" :title="t('csv.adjust')">
    <div style="display: flex; flex-direction: column; gap: 10px">
      <div>
        <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.pathLabel') }}</div>
        <n-input v-model:value="path" size="small" :placeholder="profile?.path || ''" />
      </div>

      <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.encoding') }}</div>
          <n-select v-model:value="enc" :options="encOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.delimiter') }}</div>
          <n-select v-model:value="delim" :options="delimOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.header') }}</div>
          <n-select v-model:value="header" :options="headerOptions" size="small" @update:value="apply(false)" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.strategy') }}</div>
          <n-select v-model:value="strategy" :options="strategyOptions" size="small" @update:value="apply(false)" />
        </div>
      </div>

      <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 10px">
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.keyCol') }}</div>
          <n-input-number v-model:value="keyCol" size="small" :min="0" :max="20" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.textCol') }}</div>
          <n-input-number v-model:value="textCol" size="small" :min="0" :max="20" />
        </div>
        <div>
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('csv.ctxCol') }}</div>
          <n-input-number v-model:value="ctxCol" size="small" :min="0" :max="20" />
        </div>
      </div>

      <div v-if="profile?.ok" class="muted" style="font-size: 11px">
        {{ profile.encoding }} · {{ profile.eolStyle }} · {{ profile.delimiterLabel }} ·
        {{ profile.records }} {{ t('csv.rows') }} / {{ profile.keys }} {{ t('csv.keyCount') }} · {{ profile.strategyLabel }}
        <div v-if="profile.reason" style="margin-top: 2px">{{ profile.reason }}</div>
      </div>
      <div v-if="profile?.sample?.length" class="mono muted" style="font-size: 10.5px">
        <div v-for="s in profile.sample" :key="s.key">{{ s.key }} → {{ s.text }}</div>
      </div>
    </div>

    <template #footer>
      <div class="row">
        <n-button size="small" quaternary @click="apply(true)">{{ t('csv.resetAuto') }}</n-button>
        <div class="grow" />
        <n-button size="small" @click="ui.csv = false">{{ t('common.cancel') }}</n-button>
        <n-button size="small" type="primary" :loading="busy" @click="apply(false)">{{ t('common.apply') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
