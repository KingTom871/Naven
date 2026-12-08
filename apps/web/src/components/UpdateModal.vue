<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal, NButton, NInput, NProgress, NCheckbox } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import { ui } from '../ui'
import { ApiError, type UpdateCheck, type UpdateDownload } from '../api'
import { copyText } from '../errors'

const app = useApp()
const { t } = useI18n()

const proxy = ref('')
const busy = ref(false)
const copied = ref(false)
const localError = ref<{ code?: string; message: string; hint?: string } | null>(null)

const state = computed(() => app.update)
const current = computed(() => state.value?.current ?? app.version)
const check = computed<UpdateCheck>(
  () => state.value?.check ?? { available: false, skipped: false }
)
const download = computed<UpdateDownload>(
  () => state.value?.download ?? { state: 'idle', bytes: 0, total: 0 }
)
const pending = computed(() => state.value?.pending ?? null)
const latest = computed(() => check.value.release ?? null)
const available = computed(() => check.value.available && !check.value.skipped)
const mirror = computed(() => state.value?.mirror ?? '')
const notes = computed(() => latest.value?.notes?.trim() ?? '')
const releaseUrl = computed(
  () => latest.value?.url || 'https://github.com/KingTom871/Naven/releases'
)

const autoCheck = computed({
  get: () => state.value?.prefs.autoCheck ?? true,
  set: (v: boolean) => {
    void app.saveUpdatePrefs({ autoCheck: v }).catch((e) => (localError.value = errOf(e)))
  }
})
const autoDownload = computed({
  get: () => state.value?.prefs.autoDownload ?? true,
  set: (v: boolean) => {
    void app.saveUpdatePrefs({ autoDownload: v }).catch((e) => (localError.value = errOf(e)))
  }
})

const errorBox = computed(() => {
  if (localError.value) return localError.value
  if (check.value.error) {
    return { code: check.value.code, message: check.value.error, hint: check.value.hint }
  }
  if (download.value.state === 'error') {
    return { code: download.value.code, message: download.value.error ?? '', hint: download.value.hint }
  }
  return null
})

const pct = computed(() => {
  const d = download.value
  if (!d.total) return 0
  return Math.min(100, Math.round((d.bytes / d.total) * 100))
})

function errOf(e: unknown): { code?: string; message: string; hint?: string } {
  if (e instanceof ApiError) return { code: e.code, message: e.message, hint: e.hint }
  if (e instanceof Error) return { message: e.message }
  return { message: String(e) }
}

watch(
  () => ui.update,
  async (open) => {
    if (!open) return
    copied.value = false
    localError.value = null
    proxy.value = state.value?.prefs.proxy ?? ''
    if (!state.value) {
      try {
        await app.refreshUpdate()
      } catch (e) {
        localError.value = errOf(e)
      }
    }
    // 第一次打开且还没检查过，用缓存或网络查一次
    if (!check.value.at) await checkNow(false)
  }
)

async function checkNow(force: boolean, useProxy?: string) {
  busy.value = true
  localError.value = null
  try {
    await app.checkUpdates(force, useProxy)
  } catch (e) {
    localError.value = errOf(e)
  } finally {
    busy.value = false
  }
}

// 「开启代理重试」：填了代理就用它；没填就先按系统代理/直连再试一次
async function retryProxy() {
  const p = proxy.value.trim()
  if (p) {
    await checkNow(true, p)
    return
  }
  await checkNow(true)
  if (localError.value) {
    localError.value = { ...localError.value, hint: t('update.proxyHint') }
  }
}

async function downloadNow() {
  busy.value = true
  localError.value = null
  try {
    await app.startUpdateDownload()
  } catch (e) {
    localError.value = errOf(e)
  } finally {
    busy.value = false
  }
}

async function cancelNow() {
  try {
    await app.cancelUpdate()
  } catch (e) {
    localError.value = errOf(e)
  }
}

async function applyNow() {
  busy.value = true
  localError.value = null
  try {
    await app.applyUpdate()
  } catch (e) {
    localError.value = errOf(e)
  } finally {
    busy.value = false
  }
}

async function skipNow() {
  const v = latest.value?.version
  if (!v) return
  try {
    await app.skipUpdate(v)
  } catch (e) {
    localError.value = errOf(e)
  }
}

async function copyDetails() {
  const e = errorBox.value
  if (!e) return
  const text = [
    e.code ? `[${e.code}]` : '',
    e.message,
    e.hint ? `可能原因：${e.hint}` : '',
    `版本：${current.value}`,
    `时间：${new Date().toLocaleString('zh-CN', { hour12: false })}`
  ]
    .filter(Boolean)
    .join('\n')
  copied.value = await copyText(text)
  if (copied.value) window.setTimeout(() => (copied.value = false), 1600)
}

function openRelease() {
  window.open(releaseUrl.value, '_blank', 'noopener')
}

function formatSize(n: number): string {
  if (!n) return '0 MB'
  const mb = n / (1024 * 1024)
  return mb >= 1 ? `${mb.toFixed(1)} MB` : `${Math.max(1, Math.round(n / 1024))} KB`
}

function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  })
}
</script>

<template>
  <n-modal
    v-model:show="ui.update"
    preset="card"
    style="width: min(700px, 94vw)"
    :title="t('update.title')"
    :bordered="false"
  >
    <div class="upd">
      <div class="upd-head">
        <div class="upd-vers">
          <div class="upd-line">
            <span class="muted">{{ t('update.current') }}</span>
            <b>v{{ current }}</b>
          </div>
          <div v-if="latest" class="upd-line">
            <span class="muted">{{ t('update.latest') }}</span>
            <b>v{{ latest.version }}</b>
          </div>
        </div>
        <n-button size="small" :loading="busy" @click="checkNow(true)">
          {{ t('update.check') }}
        </n-button>
      </div>

      <div v-if="pending" class="upd-box ok">
        <div class="upd-title">{{ t('update.pending', { v: pending.version }) }}</div>
        <div class="upd-note">{{ t('update.installHint') }}</div>
      </div>

      <div v-else-if="errorBox" class="upd-box err">
        <div class="upd-title">{{ t('update.errorTitle') }}</div>
        <div class="upd-msg">{{ errorBox.message }}</div>
        <div v-if="errorBox.hint" class="upd-note">{{ errorBox.hint }}</div>
        <div class="upd-actions">
          <n-button size="small" type="primary" @click="retryProxy">
            {{ t('update.retryProxy') }}
          </n-button>
          <n-button
            v-if="mirror"
            size="small"
            tag="a"
            :href="mirror"
            target="_blank"
            rel="noreferrer"
          >
            {{ t('update.mirror') }}
          </n-button>
          <n-button size="small" quaternary @click="openRelease">
            {{ t('update.openRelease') }}
          </n-button>
          <n-button size="small" quaternary @click="copyDetails">
            {{ copied ? t('update.copied') : t('update.copy') }}
          </n-button>
        </div>
        <n-input
          v-model:value="proxy"
          size="small"
          :placeholder="t('update.proxyHint')"
          class="upd-proxy"
        >
          <template #prefix>{{ t('update.proxyLabel') }}</template>
        </n-input>
      </div>

      <div v-else-if="download.state === 'downloading'" class="upd-box">
        <div class="upd-title">{{ t('update.downloading', { n: pct }) }}</div>
        <n-progress type="line" :percentage="pct" :show-indicator="false" :height="8" />
        <div class="upd-note">{{ formatSize(download.bytes) }} / {{ formatSize(download.total) }}</div>
        <div class="upd-actions">
          <n-button size="small" @click="cancelNow">{{ t('update.cancel') }}</n-button>
        </div>
      </div>

      <div v-else-if="download.state === 'ready'" class="upd-box ok">
        <div class="upd-title">{{ t('update.ready') }}</div>
        <div class="upd-note">{{ t('update.installHint') }}</div>
        <div v-if="notes" class="upd-notes"><pre>{{ notes }}</pre></div>
        <div v-if="state && !state.updatable" class="upd-note">{{ t('update.notUpdatable') }}</div>
        <div class="upd-actions">
          <n-button
            type="primary"
            size="small"
            :loading="busy"
            :disabled="!state?.updatable"
            @click="applyNow"
          >
            {{ t('update.apply') }}
          </n-button>
          <n-button size="small" quaternary @click="openRelease">
            {{ t('update.openRelease') }}
          </n-button>
        </div>
      </div>

      <div v-else-if="available && latest" class="upd-box">
        <div class="upd-title">{{ t('update.available', { v: latest.version }) }}</div>
        <div v-if="latest.publishedAt" class="upd-note">{{ formatTime(latest.publishedAt) }}</div>
        <div class="upd-notes">
          <div v-if="!notes" class="upd-note">{{ t('update.noNotes') }}</div>
          <pre v-else>{{ notes }}</pre>
        </div>
        <div v-if="state && !state.updatable" class="upd-note">{{ t('update.notUpdatable') }}</div>
        <div class="upd-actions">
          <n-button
            type="primary"
            size="small"
            :loading="busy"
            :disabled="!state?.updatable"
            @click="downloadNow"
          >
            {{ t('update.download') }}
          </n-button>
          <n-button size="small" quaternary @click="skipNow">{{ t('update.skip') }}</n-button>
          <n-button size="small" quaternary @click="openRelease">
            {{ t('update.openRelease') }}
          </n-button>
        </div>
      </div>

      <div v-else-if="check.skipped && latest" class="upd-box">
        <div class="upd-title">{{ t('update.skipped', { v: latest.version }) }}</div>
        <div class="upd-actions">
          <n-button size="small" @click="checkNow(true)">{{ t('update.check') }}</n-button>
        </div>
      </div>

      <div v-else class="upd-box ok">
        <div class="upd-title">{{ busy ? t('update.checking') : t('update.upToDate') }}</div>
        <div v-if="state && !state.updatable" class="upd-note">{{ t('update.notUpdatable') }}</div>
      </div>
    </div>

    <template #footer>
      <div class="row" style="width: 100%">
        <n-checkbox v-model:checked="autoCheck">{{ t('update.autoCheck') }}</n-checkbox>
        <n-checkbox v-model:checked="autoDownload">{{ t('update.autoDownload') }}</n-checkbox>
        <div class="grow" />
        <n-button size="small" @click="ui.update = false">{{ t('common.close') }}</n-button>
      </div>
    </template>
  </n-modal>
</template>
