<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'
import { NCheckbox, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import type { Slot } from '../api'
import { useApp } from '../store'
import { reportError } from '../errors'

const props = withDefaults(defineProps<{ slot: Slot; ctxVaries?: boolean }>(), {
  ctxVaries: false
})
const app = useApp()
const { t } = useI18n()

const selected = computed(() => app.selected.has(props.slot.key))
const tone = computed(() => app.overrides.get(props.slot.key) ?? null)

// mark 里记着上次处理成什么：material/blank 是真动过，keep 只是标记看过
const action = computed(() => props.slot.mark?.action ?? '')
const changed = computed(() => action.value === 'material' || action.value === 'blank')
const blanked = computed(() => action.value === 'blank')
const markTitle = computed(() =>
  action.value === 'material'
    ? t('sum.replace')
    : action.value === 'blank'
      ? t('sum.blank')
      : t('sum.keep')
)

const playing = ref(false)
const audio = new Audio()
audio.addEventListener('ended', () => (playing.value = false))

function play() {
  if (playing.value) {
    audio.pause()
    playing.value = false
    return
  }
  audio.src = `/audio/${encodeURIComponent(props.slot.key)}.ogg?v=${props.slot.mtime}`
  audio.play().then(() => (playing.value = true)).catch(() => (playing.value = false))
}

const editing = ref<'' | 'zh' | 'en'>('')
const draft = ref('')

function start(field: 'zh' | 'en') {
  editing.value = field
  draft.value = field === 'zh' ? props.slot.zh : props.slot.en
  nextTick(() => {
    const el = document.querySelector<HTMLInputElement>('.edit-input')
    el?.focus()
    el?.select()
  })
}

async function commit() {
  if (!editing.value) return
  const field = editing.value
  const value = draft.value
  const before = field === 'zh' ? props.slot.zh : props.slot.en
  editing.value = ''
  if (value === before) return
  try {
    await app.saveEdit(props.slot.key, field, value)
  } catch (e) {
    reportError(e)
  }
}

const cancel = () => (editing.value = '')
</script>

<template>
  <div
    class="slot"
    :class="{ on: selected, changed, blanked }"
    :title="slot.ctx && !ctxVaries ? slot.ctx : ''"
    @click="app.toggleSlot(slot.key)"
  >
    <n-checkbox :checked="selected" @click.stop @update:checked="app.toggleSlot(slot.key)" />
    <span class="idx">#{{ slot.idx ?? '—' }}</span>
    <n-button size="tiny" circle quaternary @click.stop="play()">
      {{ playing ? '■' : '▶' }}
    </n-button>
    <span class="dur">{{ slot.seconds.toFixed(2) }}s</span>
    <span class="markcell">
      <span v-if="slot.mark" class="mark-chip" :class="slot.mark.action" :title="markTitle">
        {{ slot.mark.action === 'material' ? '✓' : slot.mark.action === 'blank' ? '∅' : '=' }}
      </span>
    </span>

    <div class="texts">
      <div class="line zh" :class="{ edited: slot.zhEdited, missing: !slot.hasZh }">
        <input
          v-if="editing === 'zh'"
          v-model="draft"
          class="edit-input"
          @click.stop
          @keydown.enter="commit"
          @keydown.esc="cancel"
          @blur="commit"
        />
        <template v-else>
          <span class="tx" :title="t('edit.hint')" @click.stop="start('zh')">
            {{ slot.hasZh ? slot.zh : '—' }}
          </span>
          <button v-if="slot.zhEdited" class="undo" :title="t('edit.revert')" @click.stop="app.revertEdit(slot.key, 'zh')">↺</button>
        </template>
      </div>

      <div class="line en" :class="{ edited: slot.enEdited, missing: !slot.hasEn }">
        <input
          v-if="editing === 'en'"
          v-model="draft"
          class="edit-input"
          @click.stop
          @keydown.enter="commit"
          @keydown.esc="cancel"
          @blur="commit"
        />
        <template v-else>
          <span class="tx" :title="t('edit.hint')" @click.stop="start('en')">
            {{ slot.hasEn ? slot.en : '—' }}
          </span>
          <button v-if="slot.enEdited" class="undo" :title="t('edit.revert')" @click.stop="app.revertEdit(slot.key, 'en')">↺</button>
        </template>
      </div>

      <div v-if="slot.ctx && ctxVaries" class="line ctx">
        <span class="tx">{{ slot.ctx }}</span>
      </div>
    </div>

    <div class="tone">
      <button :class="{ on: tone === 'material' }" @click.stop="app.setOverride(slot.key, 'material')">
        {{ t('sum.replace') }}
      </button>
      <button class="blank" :class="{ on: tone === 'blank' }" @click.stop="app.setOverride(slot.key, 'blank')">
        {{ t('sum.blank') }}
      </button>
      <button class="keep" :class="{ on: tone === 'keep' }" @click.stop="app.setOverride(slot.key, 'keep')">
        {{ t('sum.keep') }}
      </button>
    </div>
  </div>
</template>
