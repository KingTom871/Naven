<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NInput, NCheckbox, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'

const app = useApp()
const { t } = useI18n()
const tagOptions = computed(() => ['ALL', ...(app.data?.tags ?? [])])

// 输入防抖：几千条时逐键过滤会把主线程占满
const local = ref(app.filter.q)
let timer: number | undefined

watch(local, (v) => {
  window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    app.filter.q = v
  }, 180)
})

watch(
  () => app.filter.q,
  (v) => {
    if (v !== local.value) local.value = v
  }
)
</script>

<template>
  <div class="toolbar" data-tour="search">
    <n-input v-model:value="local" :placeholder="t('search')" size="small" clearable class="search" />

    <div class="seg tags">
      <button
        v-for="tag in tagOptions"
        :key="tag"
        :class="{ on: app.filter.tag === tag }"
        @click="app.filter.tag = tag"
      >
        {{ tag === 'ALL' ? t('filter.all') : tag === 'NONE' ? '—' : tag }}
      </button>
    </div>

    <div class="toolbar-right">
      <n-checkbox v-model:checked="app.filter.hideDone">{{ t('filter.hideDone') }}</n-checkbox>
      <n-checkbox v-model:checked="app.filter.onlySel">{{ t('filter.onlySel') }}</n-checkbox>
      <n-button size="small" quaternary @click="app.selectVisible()">{{ t('bar.allVisible') }}</n-button>
      <n-button size="small" quaternary @click="app.clearSelection()">{{ t('bar.clear') }}</n-button>
    </div>
  </div>
</template>
