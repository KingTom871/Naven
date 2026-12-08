<script setup lang="ts">
import { computed, ref } from 'vue'
import { NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { useConfirm } from '../useConfirm'
import { ui } from '../ui'
import type { Anomaly, CsvProfile, Upload } from '../api'
import type { Mode } from '../plan'
import { reportError } from '../errors'

const props = withDefaults(
  defineProps<{
    parts?: string[]
    tabbed?: boolean
    docked?: boolean
  }>(),
  { parts: () => ['mode', 'materials', 'summary', 'csv', 'history', 'build'], tabbed: false, docked: false }
)

const app = useApp()
const { t, te } = useI18n()
const confirmDialog = useConfirm()

const has = (k: string) => props.parts.includes(k)

const modes = computed<{ key: Mode; title: string; desc: string }[]>(() => [
  { key: 'custom', title: t('mode.custom'), desc: t('mode.customDesc') },
  { key: 'all', title: t('mode.all'), desc: t('mode.allDesc') },
  { key: 'blank', title: t('mode.blank'), desc: t('mode.blankDesc') },
  { key: 'keep', title: t('mode.keep'), desc: t('mode.keepDesc') }
])

const plan = computed(() => app.plan)

/* 标签分页（底部 Dock 用） */
const tabs = computed(() => props.parts.filter((p) => p !== 'build'))
const active = ref('mode')
const currentTab = computed(() => (tabs.value.includes(active.value) ? active.value : tabs.value[0]))

/* 文案映射 */
function anomLabel(a: Anomaly) {
  const key = 'anom.' + a.type
  return te(key) ? t(key) : a.label
}
const DELIMS: Record<string, string> = { ',': 'comma', ';': 'semicolon', '\t': 'tab', '|': 'pipe' }
function delimiterName(p: CsvProfile) {
  const key = DELIMS[p.delimiter || '']
  return key ? t('delim.' + key) : p.delimiterLabel || ''
}
function strategyName(p: CsvProfile) {
  const key = 'csv.' + (p.strategy || '')
  return p.strategy && te(key) ? t(key) : p.strategyLabel || t('csv.missing')
}

/* 素材 */
const over = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

function onDrop(e: DragEvent) {
  over.value = false
  const files = Array.from(e.dataTransfer?.files ?? [])
  if (files.length) app.uploadFiles(files)
}

async function pickFiles(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files ?? [])
  if (files.length) await app.uploadFiles(files)
  input.value = ''
}

const audio = new Audio()
const playing = ref<string | null>(null)
function playMat(m: Upload) {
  if (playing.value === m.id) {
    audio.pause()
    playing.value = null
    return
  }
  audio.src = `/material/${m.id}`
  audio.play().then(() => (playing.value = m.id)).catch(() => (playing.value = null))
}
audio.addEventListener('ended', () => (playing.value = null))

/* 生成 */
const busy = ref(false)
const result = ref('')

async function runBuild() {
  if (!plan.value.total) return
  const n = plan.value.entries.filter((e) => e.action !== 'keep').length
  const ok = await confirmDialog({
    title: t('build.confirmTitle'),
    content: t('build.confirmBody', { n }),
    positive: t('build.action'),
    negative: t('common.cancel'),
    danger: true
  })
  if (!ok) return
  busy.value = true
  result.value = ''
  try {
    const res = await app.runBuild()
    if (res) {
      result.value =
        t('build.ok', { n: res.replaced }) +
        (res.freshBackups ? ' · ' + t('build.backups', { n: res.freshBackups }) : '')
      app.notify(t('build.ok', { n: res.replaced }))
    }
  } catch (e) {
    reportError(e)
  } finally {
    busy.value = false
  }
}

/* 历史 */
async function revert(id: number, restore: boolean) {
  const ok = await confirmDialog({
    title: restore ? t('hist.revert') : t('hist.remove'),
    content: restore ? t('hist.confirmRevert') : t('hist.confirmRemove'),
    positive: restore ? t('hist.revert') : t('common.ok'),
    negative: t('common.cancel'),
    danger: !restore
  })
  if (!ok) return
  try {
    const res = await app.revertBuild(id, restore)
    if (restore) app.notify(t('notify.restored', { n: res.restored }))
  } catch (e) {
    reportError(e)
  }
}

const whichWithEdits = computed(() => {
  const s = app.editStats
  if (s.zh && !s.en) return 'zh'
  if (s.en && !s.zh) return 'en'
  return 'zh'
})

function openWriteback() {
  ui.writebackWhich = whichWithEdits.value
  ui.writeback = true
}
</script>

<template>
  <aside class="side" :class="{ docked, tabbed }" data-tour="panel">
    <div v-if="tabbed" class="dock-tabs">
      <button
        v-for="tab in tabs"
        :key="tab"
        :class="{ on: currentTab === tab }"
        @click="active = tab"
      >
        {{ t('parts.' + tab) }}
      </button>
      <div class="grow" />
      <n-button
        size="small"
        type="primary"
        :loading="busy"
        :disabled="!plan.total || !!plan.error"
        @click="runBuild"
      >
        {{ busy ? t('build.running') : `${t('build.action')} (${plan.total})` }}
      </n-button>
    </div>

    <div class="side-scroll" v-show="!tabbed">
      <div v-if="has('mode')" class="card" data-tour="mode">
        <h3>{{ t('mode.title') }} <span class="muted">{{ app.selected.size || '' }}</span></h3>
        <div class="mode-grid">
          <button
            v-for="m in modes"
            :key="m.key"
            type="button"
            class="mode-tile"
            :class="{ on: app.mode === m.key, idle: m.key === 'custom' }"
            @click="m.key !== 'custom' && app.setMode(m.key)"
          >
            <span class="swatch" :class="m.key" />
            <span class="mtx">
              <b>{{ m.title }}</b>
              <em>{{ m.desc }}</em>
            </span>
            <span v-if="app.mode === m.key" class="tick">✓</span>
          </button>
        </div>
      </div>

      <div v-if="has('materials')" class="card" data-tour="materials">
        <h3>{{ t('mat.title') }} <span class="muted">{{ app.materials.length || '' }}</span></h3>
        <div
          class="drop"
          :class="{ over }"
          @click="fileInput?.click()"
          @dragover.prevent="over = true"
          @dragleave.prevent="over = false"
          @drop.prevent="onDrop"
        >
          {{ app.materials.length ? '＋' : t('mat.empty') }}
        </div>
        <input ref="fileInput" type="file" accept=".ogg" multiple hidden @change="pickFiles" />

        <ul v-if="app.materials.length" class="mats">
          <li v-for="(m, i) in app.materials" :key="m.id" class="mat">
            <span class="no">{{ i + 1 }}</span>
            <span class="nm" :title="m.name">{{ m.name }}</span>
            <span class="du">{{ m.seconds.toFixed(2) }}s</span>
            <span class="ops">
              <button @click="playMat(m)">{{ playing === m.id ? '■' : '▶' }}</button>
              <button :disabled="i === 0" @click="app.moveMaterial(i, -1)">↑</button>
              <button :disabled="i === app.materials.length - 1" @click="app.moveMaterial(i, 1)">↓</button>
              <button @click="app.removeMaterial(m.id)">✕</button>
            </span>
          </li>
        </ul>
        <div v-if="app.materials.length" style="text-align: right; margin-top: 6px">
          <n-button size="tiny" quaternary @click="app.clearMaterials()">{{ t('mat.clear') }}</n-button>
        </div>
      </div>

      <div v-if="has('summary')" class="card" data-tour="summary">
        <h3>{{ t('sum.title') }}</h3>
        <div v-if="!plan.total" class="muted" style="font-size: 11px">{{ t('sum.none') }}</div>
        <div v-else class="chips">
          <span class="chip">{{ t('sum.files') }} <b>{{ plan.total }}</b></span>
          <span class="chip">{{ t('sum.families') }} <b>{{ plan.families }}</b></span>
          <span class="chip">{{ t('sum.replace') }} <b>{{ plan.counts.material }}</b></span>
          <span class="chip">{{ t('sum.blank') }} <b>{{ plan.counts.blank }}</b></span>
          <span class="chip">{{ t('sum.keep') }} <b>{{ plan.counts.keep }}</b></span>
        </div>
      </div>

      <div v-if="has('csv')" class="card" data-tour="csv">
        <h3>{{ t('csv.title') }}</h3>
        <div v-for="which in (['zh', 'en'] as const)" :key="which">
          <div v-if="app.csv[which]" class="csvcard" :class="{ bad: !app.csv[which].ok }">
            <div class="csvhead">
              <span class="csvname">{{ t('csv.' + which) }} {{ app.csv[which].name }}</span>
              <span class="csvstrat">{{ strategyName(app.csv[which]) }}</span>
              <div class="grow" />
              <n-button size="tiny" quaternary @click="ui.csvWhich = which; ui.csv = true">
                {{ t('csv.adjust') }}
              </n-button>
            </div>
            <div class="csvmeta">
              <template v-if="app.csv[which].ok">
                {{ app.csv[which].encoding }} · {{ app.csv[which].eolStyle }} ·
                {{ delimiterName(app.csv[which]) }} · {{ app.csv[which].records }} {{ t('csv.rows') }} /
                {{ app.csv[which].keys }} {{ t('csv.keyCount') }}
              </template>
              <template v-else>{{ t('csv.notFound') }}</template>
            </div>
            <div v-if="app.csv[which].anomalies?.length" class="csvanom">
              <span
                v-for="a in app.csv[which].anomalies"
                :key="a.type"
                class="anom"
                :class="{ warn: ['unbalanced_quote', 'swallowed', 'ambiguous_split'].includes(a.type) }"
                :title="a.detail || ''"
              >
                {{ a.count ? `${anomLabel(a)} ${a.count}` : anomLabel(a) }}
              </span>
            </div>
          </div>
        </div>

        <div v-if="app.editStats.total" class="csvfoot">
          <span>{{ t('edit.unsaved', { n: app.editStats.total }) }}</span>
          <n-button size="tiny" type="primary" @click="openWriteback">{{ t('edit.sync') }}</n-button>
          <n-button size="tiny" quaternary @click="app.clearEdits()">{{ t('edit.undoAll') }}</n-button>
        </div>
      </div>

      <div v-if="has('history')" class="card" data-tour="history">
        <h3>{{ t('hist.title') }} <span class="muted">{{ app.history.count || '' }}</span></h3>
        <div v-if="!app.history.builds?.length" class="muted" style="font-size: 11px">
          {{ t('hist.empty') }}
        </div>
        <div v-else class="hist">
          <div v-for="b in app.history.builds" :key="b.id" class="hitem">
            <div class="hmain">
              <span class="hts">{{ b.ts.slice(5, 16) }}</span>
              <span class="hct">
                +{{ b.counts.material || 0 }} / ∅{{ b.counts.blank || 0 }} / ={{ b.counts.keep || 0 }}
                （{{ b.total }}）
              </span>
            </div>
            <div class="hops">
              <button :title="t('hist.revert')" @click="revert(b.id, true)">↺</button>
              <button :title="t('hist.remove')" @click="revert(b.id, false)">✕</button>
            </div>
          </div>
        </div>
      </div>
      <div v-if="has('pak')" class="card" data-tour="pak">
        <h3>{{ t('pak.title') }}</h3>
        <div class="muted" style="font-size: 11px">{{ t('pak.hint') }}</div>
        <div style="margin-top: 8px; display: flex; gap: 6px">
          <n-button size="small" type="primary" style="flex: 1" :disabled="!app.data?.lib" @click="ui.pak = true">
            {{ t('pak.action') }}
          </n-button>
          <n-button size="small" style="flex: 1" @click="ui.unpack = true">
            {{ t('unpack.title') }}
          </n-button>
        </div>
      </div>
    </div>

    <div v-if="tabbed" class="dock-body">
      <div v-if="currentTab === 'mode'" class="card flat">
        <div class="mode-grid">
          <button
            v-for="m in modes"
            :key="m.key"
            type="button"
            class="mode-tile"
            :class="{ on: app.mode === m.key, idle: m.key === 'custom' }"
            @click="m.key !== 'custom' && app.setMode(m.key)"
          >
            <span class="swatch" :class="m.key" />
            <span class="mtx">
              <b>{{ m.title }}</b>
              <em>{{ m.desc }}</em>
            </span>
            <span v-if="app.mode === m.key" class="tick">✓</span>
          </button>
        </div>
      </div>
      <div v-else-if="currentTab === 'summary'" class="card flat">
        <div v-if="!plan.total" class="muted" style="font-size: 11px">{{ t('sum.none') }}</div>
        <div v-else class="chips">
          <span class="chip">{{ t('sum.files') }} <b>{{ plan.total }}</b></span>
          <span class="chip">{{ t('sum.replace') }} <b>{{ plan.counts.material }}</b></span>
          <span class="chip">{{ t('sum.blank') }} <b>{{ plan.counts.blank }}</b></span>
          <span class="chip">{{ t('sum.keep') }} <b>{{ plan.counts.keep }}</b></span>
        </div>
      </div>
      <div v-else-if="currentTab === 'materials'" class="card flat">
        <div class="drop small" :class="{ over }" @click="fileInput?.click()">
          {{ app.materials.length ? '＋' : t('mat.empty') }}
        </div>
        <ul v-if="app.materials.length" class="mats row-mats">
          <li v-for="(m, i) in app.materials" :key="m.id" class="mat">
            <span class="no">{{ i + 1 }}</span>
            <span class="nm" :title="m.name">{{ m.name }}</span>
            <span class="ops">
              <button @click="app.removeMaterial(m.id)">✕</button>
            </span>
          </li>
        </ul>
      </div>
      <div v-else-if="currentTab === 'csv'" class="card flat">
        <div v-for="which in (['zh', 'en'] as const)" :key="which" class="dock-line">
          <span class="mono">{{ t('csv.' + which) }} {{ app.csv[which]?.name }}</span>
          <span class="muted">{{ strategyName(app.csv[which]) }}</span>
          <n-button size="tiny" quaternary @click="ui.csvWhich = which; ui.csv = true">
            {{ t('csv.adjust') }}
          </n-button>
        </div>
        <div v-if="app.editStats.total" class="csvfoot">
          <span>{{ t('edit.unsaved', { n: app.editStats.total }) }}</span>
          <n-button size="tiny" type="primary" @click="openWriteback">{{ t('edit.sync') }}</n-button>
        </div>
      </div>
      <div v-else-if="currentTab === 'history'" class="card flat">
        <div v-if="!app.history.builds?.length" class="muted" style="font-size: 11px">
          {{ t('hist.empty') }}
        </div>
        <div v-else class="dock-line" v-for="b in app.history.builds.slice(0, 6)" :key="b.id">
          <span class="mono">{{ b.ts.slice(5, 16) }}</span>
          <span class="muted">+{{ b.counts.material || 0 }} / ∅{{ b.counts.blank || 0 }}</span>
          <button class="link" @click="revert(b.id, true)">↺</button>
        </div>
      </div>
      <div v-else-if="currentTab === 'pak'" class="card flat">
        <div class="dock-line">
          <span class="mono">{{ app.pak?.dir || '' }}</span>
          <div class="grow" />
          <n-button size="tiny" type="primary" :disabled="!app.data?.lib" @click="ui.pak = true">
            {{ t('pak.action') }}
          </n-button>
          <n-button size="tiny" @click="ui.unpack = true">{{ t('unpack.action') }}</n-button>
        </div>
      </div>
    </div>

    <div v-if="!tabbed && has('build')" class="buildbar" data-tour="build">
      <n-button
        type="primary"
        block
        size="large"
        :loading="busy"
        :disabled="!plan.total || !!plan.error"
        @click="runBuild"
      >
        {{ busy ? t('build.running') : `${t('build.action')} (${plan.total})` }}
      </n-button>
      <div class="result">
        <div v-if="plan.error" style="color: var(--nv-warn)">{{ t('build.noMaterial') }}</div>
        <div v-else-if="result" class="ok">{{ result }}</div>
      </div>
    </div>
  </aside>
</template>
