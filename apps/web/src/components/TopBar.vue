<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { NSelect, NButton, NColorPicker, NPopover } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { useConfirm } from '../useConfirm'
import { ui } from '../ui'
import { presets, applyCssVars, themeTransition, type Mode } from '../theme'
import { reportError } from '../errors'

const app = useApp()
const { t } = useI18n()
const confirmDialog = useConfirm()

const libOptions = computed(() =>
  (app.data?.libs ?? []).map((l) => ({ label: l.name, value: l.id }))
)

// 有新版或已排好安装时，版本按钮上点一个圆点
const updateBadge = computed(() => {
  const u = app.update
  if (!u) return false
  if (u.pending) return true
  return u.check.available && !u.check.skipped
})
const currentId = computed({
  get: () => app.data?.current ?? '',
  set: (v: string) => {
    if (v && v !== app.data?.current) app.selectLib(v)
  }
})

const pickerOpen = ref(false)
function onPick(v: string) {
  // 取色器初始化时也会冒一次 update:value，弹层没开就不采纳
  if (!pickerOpen.value) return
  app.setPrimary(v)
}

const layouts = [
  { key: 'classic', label: 'layout.classic' },
  { key: 'threeCol', label: 'layout.threeCol' },
  { key: 'dock', label: 'layout.dock' }
] as const

function toggleTheme(e: MouseEvent) {
  const next: Mode = app.prefs.theme === 'dark' ? 'light' : 'dark'
  themeTransition(e.clientX, e.clientY, async () => {
    app.setTheme(next)
    await nextTick()
    applyCssVars(next, app.prefs.primary)
  })
}

async function removeLib() {
  const lib = app.data?.lib
  if (!lib) return
  const ok = await confirmDialog({
    title: `${t('lib.remove')} ${lib.name}`,
    content: t('lib.removeBody'),
    positive: t('lib.remove'),
    negative: t('common.cancel')
  })
  if (!ok) return
  try {
    await app.removeLib()
  } catch (e) {
    reportError(e)
  }
}
</script>

<template>
  <header class="topbar">
    <div class="brand">
      <div class="logo">N</div>
      <div class="brand-text">
        <h1>{{ t('app.name') }}</h1>
        <div class="sub">{{ t('app.sub') }}</div>
      </div>
    </div>

    <div class="libbar" data-tour="lib">
      <span class="muted" style="font-size: 11px">{{ t('lib.label') }}</span>
      <n-select
        v-model:value="currentId"
        :options="libOptions"
        size="small"
        class="libselect"
        :placeholder="t('lib.none')"
      />
      <n-button size="small" @click="ui.addLib = true">{{ t('lib.add') }}</n-button>
      <n-button size="small" quaternary :disabled="!app.data?.lib" @click="removeLib">✕</n-button>
    </div>

    <div class="grow" />

    <div class="chips" data-tour="stats">
      <span class="chip">{{ t('sum.files') }} <b>{{ app.totals?.files ?? 0 }}</b></span>
      <span class="chip">{{ t('sum.families') }} <b>{{ app.totals?.families ?? 0 }}</b></span>
      <span class="chip">{{ t('stats.done') }} <b>{{ app.totals?.done ?? 0 }}</b></span>
    </div>

    <div class="seg layouts" data-tour="layout" :title="t('layout.label')">
      <button
        v-for="l in layouts"
        :key="l.key"
        :class="{ on: app.prefs.layout === l.key }"
        @click="app.setLayout(l.key)"
      >
        {{ t(l.label) }}
      </button>
    </div>

    <button class="icon-btn" @click="app.setLang(app.prefs.lang === 'zh' ? 'en' : 'zh')">
      {{ app.prefs.lang === 'zh' ? 'EN' : '中' }}
    </button>

    <button class="icon-btn sun" data-tour="theme" :title="app.prefs.theme" @click="toggleTheme">
      <span v-if="app.prefs.theme === 'dark'">☾</span>
      <span v-else>☀</span>
    </button>

    <button class="icon-btn" data-tour="help" :title="t('help.title')" @click="ui.docAnchor = ''; ui.docOpen = true">
      ?
    </button>

    <button
      class="icon-btn verbtn"
      data-tour="version"
      :class="{ 'has-update': updateBadge }"
      :title="t('update.title')"
      @click="ui.update = true"
    >
      <span class="ver">{{ app.version ? 'v' + app.version : 'v?' }}</span>
      <i v-if="updateBadge" class="badge" />
    </button>

    <n-popover v-if="app.loaded" v-model:show="pickerOpen" trigger="click" placement="bottom-end" :show-arrow="false">
      <template #trigger>
        <button class="color-dot" :style="{ background: app.prefs.primary }" title="primary" />
      </template>
      <div style="padding: 2px">
        <n-color-picker
          :value="app.prefs.primary"
          :show-alpha="false"
          :swatches="presets.map((p) => p.color)"
          :modes="['hex']"
          style="width: 232px"
          @update:value="onPick"
        />
      </div>
    </n-popover>

    <button
      v-if="app.prefs.layout === 'classic' || app.narrow"
      class="icon-btn"
      :class="{ 'panel-on': app.panel }"
      :title="app.panel ? 'hide panel' : 'show panel'"
      @click="app.panel = !app.panel"
    >
      ☰
    </button>
  </header>
</template>
