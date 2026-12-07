<script setup lang="ts">
import { ref, watch } from 'vue'
import { NModal, NButton, NSpin } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { api, type WritebackResult } from '../api'
import { useApp } from '../store'
import { useConfirm } from '../useConfirm'
import { ui } from '../ui'

const app = useApp()
const { t } = useI18n()
const confirmDialog = useConfirm()

const plan = ref<WritebackResult | null>(null)
const backups = ref<string[]>([])
const busy = ref(false)
const done = ref<{ written: number; backup?: string } | null>(null)

watch(
  () => ui.writeback,
  async (open) => {
    if (!open) return
    plan.value = null
    done.value = null
    await preview()
    try {
      backups.value = (await api.backups()).items
    } catch {
      backups.value = []
    }
  }
)

async function preview() {
  busy.value = true
  try {
    plan.value = await api.writeback(ui.writebackWhich, true)
  } catch (e) {
    app.notify((e as Error).message, 'error')
    ui.writeback = false
  } finally {
    busy.value = false
  }
}

async function write() {
  busy.value = true
  try {
    const res = await api.writeback(ui.writebackWhich, false)
    done.value = { written: res.written ?? 0, backup: res.backup }
    await app.load()
    backups.value = (await api.backups()).items
    app.notify(t('wb.done', { n: res.written ?? 0, backup: res.backup ?? '' }))
  } catch (e) {
    app.notify((e as Error).message, 'error')
  } finally {
    busy.value = false
  }
}

async function restore(name: string) {
  const ok = await confirmDialog({
    title: t('wb.restore'),
    content: t('wb.confirmRestore', { name }),
    positive: t('wb.restore'),
    negative: t('common.cancel'),
    danger: true
  })
  if (!ok) return
  busy.value = true
  try {
    await api.restoreCsv(ui.writebackWhich, name)
    await app.load()
    await preview()
    app.notify('restored')
  } catch (e) {
    app.notify((e as Error).message, 'error')
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal v-model:show="ui.writeback" preset="card" style="width: 620px"
           :title="t('wb.title', { file: plan?.file || '' })">
    <n-spin :show="busy">
      <template v-if="done">
        <div style="color: var(--nv-ok); font-weight: 600">
          {{ t('wb.done', { n: done.written }) }}
          <div v-if="done.backup" class="muted" style="font-weight: 400; font-size: 11px">
            {{ t('wb.backup', { name: done.backup }) }}
          </div>
        </div>
      </template>

      <template v-else-if="plan">
        <div style="font-size: 12px; margin-bottom: 8px">
          {{ t('wb.preview', { n: plan.changes.length, lines: plan.linesChanged }) }}
        </div>

        <div style="max-height: 300px; overflow-y: auto; display: flex; flex-direction: column; gap: 6px">
          <div
            v-for="c in plan.changes"
            :key="c.key"
            style="border-left: 2px solid var(--nv-primary); padding-left: 8px; font-size: 11.5px"
          >
            <div class="mono muted" style="font-size: 10.5px">{{ c.key }} · {{ t('wb.line', { n: c.line }) }}</div>
            <div style="color: #8b97a8; text-decoration: line-through">{{ c.before || t('wb.emptyValue') }}</div>
            <div style="color: #9ff0c8">{{ c.after }}</div>
          </div>
        </div>

        <div v-if="plan.locked.length" style="color: var(--nv-warn); font-size: 11.5px; margin-top: 8px">
          {{ t('wb.locked', { n: plan.locked.length }) }}
          <div v-for="l in plan.locked" :key="l.key" class="mono" style="font-size: 10.5px">
            {{ l.key }} — {{ l.reason }}
          </div>
        </div>

        <div v-if="backups.length" style="margin-top: 12px; border-top: 1px solid var(--nv-border); padding-top: 8px">
          <div class="muted" style="font-size: 11px; margin-bottom: 4px">{{ t('wb.restore') }}</div>
          <div v-for="b in backups.slice(0, 6)" :key="b" class="row" style="font-size: 11px">
            <span class="mono muted grow">{{ b }}</span>
            <n-button size="tiny" quaternary @click="restore(b)">↺</n-button>
          </div>
        </div>
      </template>
    </n-spin>

    <template #footer>
      <div class="row">
        <div class="grow" />
        <n-button size="small" @click="ui.writeback = false">{{ t('common.close') }}</n-button>
        <n-button v-if="plan && !done" size="small" type="primary" :loading="busy" @click="write">
          {{ t('wb.write') }}
        </n-button>
      </div>
    </template>
  </n-modal>
</template>
