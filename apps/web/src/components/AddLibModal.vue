<script setup lang="ts">
import { ref, watch } from 'vue'
import { NModal, NInput, NButton, NCheckbox } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import { useApp } from '../store'
import { ui } from '../ui'

const app = useApp()
const { t } = useI18n()

const path = ref('')
const roots = ref<{ name: string; path: string }[]>([])
const dirs = ref<{ name: string; path: string }[]>([])
const parent = ref('')
const ogg = ref(0)
const hint = ref('')
const busy = ref(false)

async function loadRoots() {
  try {
    roots.value = (await api.roots()).roots
  } catch {
    roots.value = []
  }
}

async function go(p: string) {
  try {
    const r = await api.listDir(p)
    path.value = r.path
    parent.value = r.parent
    dirs.value = r.dirs
    ogg.value = r.ogg
    const parts = [t('addLib.ogg', { n: r.ogg })]
    if (r.zh) parts.push(t('addLib.withZh'))
    if (r.en) parts.push(t('addLib.withEn'))
    hint.value = r.ogg ? parts.join(' · ') : t('addLib.noOgg')
  } catch (e) {
    hint.value = (e as Error).message
  }
}

watch(
  () => ui.addLib,
  (open) => {
    if (!open) return
    loadRoots()
    go(app.data?.lib?.path || '.')
  }
)

async function add() {
  busy.value = true
  try {
    await app.addLib(path.value)
    ui.addLib = false
  } catch (e) {
    hint.value = (e as Error).message
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="ui.addLib" preset="card" style="width: 620px" :title="t('addLib.title')">
    <div class="row" style="margin-bottom: 8px">
      <n-input v-model:value="path" size="small" :placeholder="t('addLib.pathPlaceholder')" @keyup.enter="go(path)" />
      <n-button size="small" @click="go(path)">{{ t('addLib.go') }}</n-button>
    </div>

    <div class="chips" style="margin-bottom: 8px">
      <button v-for="r in roots" :key="r.path" class="chip" @click="go(r.path)">{{ r.name }}</button>
    </div>

    <div class="mono muted" style="font-size: 11px; margin-bottom: 6px">{{ path }}</div>

    <div style="max-height: 240px; overflow-y: auto; border: 1px solid var(--nv-border); border-radius: 8px">
      <div v-if="parent" class="row" style="padding: 5px 9px; cursor: pointer" @click="go(parent)">↑ {{ t('addLib.up') }}</div>
      <div
        v-for="d in dirs"
        :key="d.path"
        class="row"
        style="padding: 5px 9px; cursor: pointer"
        @click="go(d.path)"
      >
        ▸ {{ d.name }}
      </div>
    </div>

    <div class="muted" style="font-size: 11px; margin-top: 8px">{{ hint }}</div>

    <template #footer>
      <div class="row">
        <div class="grow" />
        <n-button @click="ui.addLib = false">{{ t('common.cancel') }}</n-button>
        <n-button type="primary" :loading="busy" :disabled="!ogg" @click="add">{{ t('common.ok') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
