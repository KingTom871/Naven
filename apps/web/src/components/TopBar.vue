<script setup lang="ts">
import { computed } from 'vue'
import { NSelect, NButton, NColorPicker, NTooltip, useMessage } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'
import { presets } from '../theme'

const app = useApp()
const { t, locale } = useI18n()
const message = useMessage()

const libOptions = computed(() =>
  (app.data?.libs ?? []).map((l) => ({ label: l.name, value: l.id, path: l.path }))
)

const currentId = computed({
  get: () => app.data?.current ?? '',
  set: (v: string) => {
    if (v && v !== app.data?.current) app.selectLib(v)
  }
})

async function removeLib() {
  if (!app.data?.lib) return
  if (!confirm(t('lib.remove') + ' ' + app.data.lib.name + '?')) return
  try {
    await app.removeLib()
    message.success('ok')
  } catch (e) {
    message.error((e as Error).message)
  }
}

function switchLang() {
  const next = locale.value === 'zh' ? 'en' : 'zh'
  locale.value = next
  localStorage.setItem('naven.lang', next)
}

const swatches = presets.map((p) => p.color)
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <div class="logo">N</div>
      <div>
        <h1>{{ t('app.name') }}</h1>
        <div class="sub">{{ t('app.sub') }}</div>
      </div>
    </div>

    <div class="row" style="margin-left: 10px; gap: 6px">
      <span class="muted" style="font-size: 11px">{{ t('lib.label') }}</span>
      <n-select
        v-model:value="currentId"
        :options="libOptions"
        size="small"
        style="width: 170px"
        :placeholder="t('lib.none')"
        :consistent-menu-width="false"
      />
      <n-button size="small" @click="ui.addLib = true">{{ t('lib.add') }}</n-button>
      <n-button size="small" quaternary :disabled="!app.data?.lib" @click="removeLib">✕</n-button>
    </div>

    <div class="grow" />

    <div class="chips" v-if="app.totals">
      <span class="chip">{{ t('sum.files') }} <b>{{ app.totals.files }}</b></span>
      <span class="chip">{{ t('sum.families') }} <b>{{ app.totals.families }}</b></span>
      <span class="chip">{{ t('filter.done') }} <b>{{ app.totals.done }}</b></span>
      <span class="chip">ZH <b>{{ app.totals.zhRows }}</b></span>
      <span class="chip">EN <b>{{ app.totals.enRows }}</b></span>
    </div>

    <n-button size="small" quaternary @click="switchLang">
      {{ locale === 'zh' ? 'EN' : '中文' }}
    </n-button>

    <n-tooltip trigger="hover">
      <template #trigger>
        <n-color-picker
          :value="app.primary"
          :show-alpha="false"
          :swatches="swatches"
          size="small"
          style="width: 62px"
          @update:value="(v: string) => app.setPrimary(v)"
        />
      </template>
      primary color
    </n-tooltip>
  </header>
</template>
