<script setup lang="ts">
import { computed } from 'vue'
import { NInput, NCheckbox, NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'

const app = useApp()
const { t } = useI18n()
const tagOptions = computed(() => ['ALL', ...(app.data?.tags ?? [])])
</script>

<template>
  <div class="toolbar">
    <n-input v-model:value="app.filter.q" :placeholder="t('search')" size="small" clearable class="search" />
    <div class="seg">
      <button
        v-for="tag in tagOptions"
        :key="tag"
        :class="{ on: app.filter.tag === tag }"
        @click="app.filter.tag = tag"
      >
        {{ tag === 'ALL' ? t('filter.all') : tag === 'NONE' ? '—' : tag }}
      </button>
    </div>
    <div class="seg">
      <button
        v-for="st in (['all', 'todo', 'done'] as const)"
        :key="st"
        :class="{ on: app.filter.status === st }"
        @click="app.filter.status = st"
      >
        {{ t('filter.' + st) }}
      </button>
    </div>
    <n-checkbox v-model:checked="app.filter.onlySel">{{ t('filter.onlySel') }}</n-checkbox>
    <div class="grow" />
    <n-button size="small" quaternary @click="app.clearSelection()">{{ t('bar.clear') }}</n-button>
  </div>
</template>
