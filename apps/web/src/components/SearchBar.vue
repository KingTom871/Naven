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
      <n-button size="small" quaternary @click="app.clearSelection()">{{ t('bar.clear') }}</n-button>
    </div>
  </div>
</template>
