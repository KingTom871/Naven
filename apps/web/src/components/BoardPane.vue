<script setup lang="ts">
import { ref } from 'vue'
import { NCheckbox } from 'naive-ui'
import { useApp } from '../store'
import type { Family } from '../api'
import SearchBar from './SearchBar.vue'
import SlotRow from './SlotRow.vue'

const app = useApp()
const openKey = ref('')

const famKey = (f: Family) => f.tag + '|' + f.family

function state(f: Family) {
  const n = f.slots.filter((s) => app.selected.has(s.key)).length
  return { n, all: n > 0 && n === f.slots.length, some: n > 0 && n < f.slots.length }
}

function preview(f: Family) {
  return f.slots[0]?.zh || f.slots[0]?.en || f.slots[0]?.key || ''
}
</script>

<template>
  <div class="pane">
    <SearchBar />
    <div class="board">
      <div
        v-for="item in app.visible"
        :key="famKey(item.fam)"
        class="bcard"
        :class="{
          wide: openKey === famKey(item.fam),
          touched: state(item.fam).n > 0
        }"
      >
        <div class="bhead" @click="openKey = openKey === famKey(item.fam) ? '' : famKey(item.fam)">
          <n-checkbox
            :checked="state(item.fam).all"
            :indeterminate="state(item.fam).some"
            @click.stop
            @update:checked="(v: boolean) => app.setFamily(item.fam, v)"
          />
          <span class="tag" :class="{ none: item.fam.tag === 'NONE' }">
            {{ item.fam.tag === 'NONE' ? '—' : item.fam.tag }}
          </span>
          <span class="fam-name">{{ item.fam.family }}</span>
          <div class="grow" />
          <span v-if="item.fam.done" class="fam-done">{{ item.fam.done }}/{{ item.fam.count }}</span>
          <span class="fam-count">{{ item.fam.count }}</span>
        </div>
        <div class="bprev">{{ preview(item.fam) }}</div>
        <div v-if="state(item.fam).n" class="bmeta">{{ state(item.fam).n }} selected</div>

        <Transition name="expand">
          <div v-if="openKey === famKey(item.fam)" class="bslots">
            <SlotRow v-for="slot in item.fam.slots" :key="slot.key" :slot="slot" />
          </div>
        </Transition>
      </div>
    </div>
  </div>
</template>
