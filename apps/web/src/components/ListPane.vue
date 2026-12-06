<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { NInput, NCheckbox, NButton, NTag } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import type { Family, Slot } from '../api'

const app = useApp()
const { t } = useI18n()

const tagOptions = computed(() => ['ALL', ...(app.data?.tags ?? [])])
const famKey = (f: Family) => f.tag + '|' + f.family

const isOpen = (f: Family) =>
  app.expanded.has(famKey(f)) || app.filter.q.trim() !== '' || app.filter.status !== 'all'

function famState(f: Family) {
  const n = f.slots.filter((s) => app.selected.has(s.key)).length
  return { n, all: n > 0 && n === f.slots.length, some: n > 0 && n < f.slots.length }
}

function toggleFam(f: Family) {
  const st = famState(f)
  app.setFamily(f, !st.all)
}

/* ---------- 试听 ---------- */
const audio = new Audio()
const playing = ref<string | null>(null)

function play(slot: Slot) {
  if (playing.value === slot.key) {
    audio.pause()
    playing.value = null
    return
  }
  audio.src = `/audio/${encodeURIComponent(slot.key)}.ogg?v=${slot.mtime}`
  audio.play().then(() => (playing.value = slot.key)).catch(() => (playing.value = null))
}
audio.addEventListener('ended', () => (playing.value = null))

/* ---------- 行内改台词 ---------- */
const editKey = ref<string | null>(null)
const editField = ref<'zh' | 'en'>('zh')
const editValue = ref('')

function startEdit(slot: Slot, field: 'zh' | 'en') {
  editKey.value = slot.key
  editField.value = field
  editValue.value = field === 'zh' ? slot.zh : slot.en
  nextTick(() => {
    const el = document.querySelector<HTMLInputElement>('.edit-input')
    el?.focus()
    el?.select()
  })
}

function cancelEdit() {
  editKey.value = null
  editValue.value = ''
}

async function commitEdit(slot: Slot) {
  if (editKey.value !== slot.key) return
  const v = editValue.value
  const before = editField.value === 'zh' ? slot.zh : slot.en
  cancelEdit()
  if (v === before) return
  try {
    await app.saveEdit(slot.key, editField.value, v)
  } catch (e) {
    app.notify((e as Error).message, 'error')
  }
}

function toneOf(slot: Slot) {
  return app.overrides.get(slot.key) ?? null
}
function setTone(slot: Slot, tone: 'material' | 'blank' | 'keep') {
  app.setOverride(slot.key, tone)
}

function toggleAll() {
  if (app.expanded.size) {
    app.expanded.clear()
    return
  }
  for (const f of app.families) app.expanded.add(f.tag + '|' + f.family)
}
</script>

<template>
  <section style="display: flex; flex-direction: column; min-height: 0">
    <div class="toolbar">
      <n-input
        v-model:value="app.filter.q"
        :placeholder="t('search')"
        size="small"
        clearable
        style="width: 280px"
      />
      <n-button-group size="small">
        <n-button
          v-for="tag in tagOptions"
          :key="tag"
          :type="app.filter.tag === tag ? 'primary' : 'default'"
          @click="app.filter.tag = tag"
        >
          {{ tag === 'ALL' ? t('filter.all') : tag === 'NONE' ? '—' : tag }}
        </n-button>
      </n-button-group>

      <n-button-group size="small">
        <n-button
          v-for="st in (['all', 'todo', 'done'] as const)"
          :key="st"
          :type="app.filter.status === st ? 'primary' : 'default'"
          @click="app.filter.status = st"
        >
          {{ t('filter.' + st) }}
        </n-button>
      </n-button-group>

      <n-checkbox v-model:checked="app.filter.onlySel">{{ t('filter.onlySel') }}</n-checkbox>

      <div class="grow" />
      <n-button size="small" quaternary @click="app.clearSelection()">{{ t('bar.clear') }}</n-button>
      <n-button size="small" quaternary @click="toggleAll">{{ app.expanded.size ? t('bar.collapse') : t('bar.expand') }}</n-button>
    </div>

    <div class="list">
      <div v-if="!app.families.length" class="empty">
        {{ app.data?.empty ? t('lib.none') : '—' }}
      </div>

      <div
        v-for="item in app.visible"
        :key="famKey(item.fam)"
        class="fam"
        :class="{ open: isOpen(item.fam), touched: famState(item.fam).n > 0 }"
      >
        <div class="fam-head" @click="app.toggleExpand(famKey(item.fam))">
          <span class="caret">▶</span>
          <n-checkbox
            :checked="famState(item.fam).all"
            :indeterminate="famState(item.fam).some"
            @click.stop
            @update:checked="toggleFam(item.fam)"
          />
          <span class="tag" :class="{ none: item.fam.tag === 'NONE' }">
            {{ item.fam.tag === 'NONE' ? '—' : item.fam.tag }}
          </span>
          <span class="fam-name">{{ item.fam.family }}</span>
          <span class="fam-count">{{ item.fam.count }}</span>
          <span v-if="item.fam.done" class="fam-done">{{ t('filter.done') }} {{ item.fam.done }}/{{ item.fam.count }}</span>
          <span class="fam-preview">{{ item.fam.slots[0]?.zh || item.fam.slots[0]?.en || '' }}</span>
        </div>

        <div v-if="isOpen(item.fam)">
          <div
            v-for="slot in item.slots"
            :key="slot.key"
            class="slot"
            :class="{ on: app.selected.has(slot.key) }"
            @click="app.toggleSlot(slot.key)"
          >
            <n-checkbox
              :checked="app.selected.has(slot.key)"
              @click.stop
              @update:checked="app.toggleSlot(slot.key)"
            />
            <span class="idx">#{{ slot.idx ?? '—' }}</span>
            <n-button size="tiny" circle quaternary @click.stop="play(slot)">
              {{ playing === slot.key ? '■' : '▶' }}
            </n-button>
            <span class="dur">{{ slot.seconds.toFixed(2) }}s</span>
            <span v-if="slot.mark" class="mark-chip" :class="slot.mark.action">
              {{ slot.mark.action === 'material' ? '✓' : slot.mark.action === 'blank' ? '∅' : '=' }}
            </span>
            <span v-else />

            <div class="texts">
              <div class="line zh" :class="{ edited: slot.zhEdited, missing: !slot.hasZh }">
                <input
                  v-if="editKey === slot.key && editField === 'zh'"
                  v-model="editValue"
                  class="edit-input"
                  @click.stop
                  @keydown.enter="commitEdit(slot)"
                  @keydown.esc="cancelEdit"
                  @blur="commitEdit(slot)"
                />
                <template v-else>
                  <span class="tx" :title="slot.ctx || ''" @click.stop="startEdit(slot, 'zh')">
                    {{ slot.hasZh ? slot.zh : '—' }}
                  </span>
                  <button v-if="slot.zhEdited" class="undo" @click.stop="app.revertEdit(slot.key, 'zh')">↺</button>
                </template>
              </div>
              <div class="line en" :class="{ edited: slot.enEdited, missing: !slot.hasEn }">
                <input
                  v-if="editKey === slot.key && editField === 'en'"
                  v-model="editValue"
                  class="edit-input"
                  @click.stop
                  @keydown.enter="commitEdit(slot)"
                  @keydown.esc="cancelEdit"
                  @blur="commitEdit(slot)"
                />
                <template v-else>
                  <span class="tx" @click.stop="startEdit(slot, 'en')">
                    {{ slot.hasEn ? slot.en : '—' }}
                  </span>
                  <button v-if="slot.enEdited" class="undo" @click.stop="app.revertEdit(slot.key, 'en')">↺</button>
                </template>
              </div>
            </div>

            <div class="tone">
              <button
                :class="{ on: toneOf(slot) === 'material' }"
                @click.stop="setTone(slot, 'material')"
              >{{ t('sum.replace') }}</button>
              <button
                class="blank"
                :class="{ on: toneOf(slot) === 'blank' }"
                @click.stop="setTone(slot, 'blank')"
              >{{ t('sum.blank') }}</button>
              <button
                class="keep"
                :class="{ on: toneOf(slot) === 'keep' }"
                @click.stop="setTone(slot, 'keep')"
              >{{ t('sum.keep') }}</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
