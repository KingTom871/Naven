<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'
import type { Family } from '../api'
import SearchBar from './SearchBar.vue'
import SlotRow from './SlotRow.vue'

const app = useApp()
const { t } = useI18n()

const famKey = (f: Family) => f.tag + '|' + f.family
const isOpen = (f: Family) => app.expanded.has(famKey(f))

const searching = computed(() => app.filter.q.trim() !== '')

function state(f: Family) {
  const n = f.slots.filter((s) => app.selected.has(s.key)).length
  return { n, all: n > 0 && n === f.slots.length, some: n > 0 && n < f.slots.length }
}

function ctxVaries(f: Family) {
  const set = new Set(f.slots.filter((x) => x.ctx).map((x) => x.ctx))
  return set.size > 1
}
</script>

<template>
  <div class="pane">
    <SearchBar />
    <div class="list" data-tour="list">
      <div v-if="!app.families.length" class="empty fade-in">
        {{ app.data?.empty ? t('lib.none') : t('common.none') }}
      </div>

      <div class="famlist">
        <div
          v-for="item in app.visible"
          :key="famKey(item.fam)"
          class="fam"
          :class="{ open: isOpen(item.fam), touched: state(item.fam).n > 0 }"
        >
          <div class="fam-head" @click="app.toggleExpand(famKey(item.fam))">
            <span class="caret">▶</span>
            <n-checkbox
              :checked="state(item.fam).all"
              :indeterminate="state(item.fam).some"
              :title="t('fam.selectAll')"
              @click.stop
              @update:checked="(v: boolean) => app.setFamily(item.fam, v)"
            />
            <span class="tag" :class="{ none: item.fam.tag === 'NONE' }">
              {{ item.fam.tag === 'NONE' ? '—' : item.fam.tag }}
            </span>
            <span class="fam-name">{{ item.fam.family }}</span>
            <span class="fam-count">{{ item.fam.count }}</span>
            <span v-if="item.fam.done" class="fam-done">{{ item.fam.done }}/{{ item.fam.count }}</span>
            <span v-if="searching && item.slots.length < item.fam.count" class="fam-hit">
              {{ item.slots.length }}
            </span>
            <span class="fam-preview">{{ item.fam.slots[0]?.zh || item.fam.slots[0]?.en || '' }}</span>

            <span class="fam-actions" @click.stop>
              <template v-if="state(item.fam).n">
                <span class="fam-picked">{{ t('fam.selected', { n: state(item.fam).n, total: item.fam.count }) }}</span>
                <button class="fam-act" @click="app.setFamily(item.fam, false)">{{ t('fam.clear') }}</button>
              </template>
              <button v-else class="fam-act" @click="app.setFamily(item.fam, true)">
                {{ t('fam.selectAll') }}
              </button>
            </span>
          </div>

          <Transition name="expand">
            <div v-if="isOpen(item.fam)" class="slots">
              <SlotRow
                v-for="slot in item.slots"
                :key="slot.key"
                :slot="slot"
                :ctx-varies="ctxVaries(item.fam)"
              />
            </div>
          </Transition>
        </div>
      </div>
    </div>
  </div>
</template>
