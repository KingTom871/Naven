<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { NButton } from 'naive-ui'
import { useI18n } from 'vue-i18n'
import { useApp } from '../store'

const app = useApp()
const { t } = useI18n()

// 每一步只写"看哪里 + 讲什么"；目标用 data-tour 标记，页面结构变了也不用改这里
const steps = [
  { key: 'welcome', target: '' },
  { key: 'library', target: 'lib' },
  { key: 'version', target: 'version' },
  { key: 'stats', target: 'stats' },
  { key: 'search', target: 'search' },
  { key: 'list', target: 'list' },
  { key: 'mode', target: 'mode' },
  { key: 'materials', target: 'materials' },
  { key: 'build', target: 'build' },
  { key: 'csv', target: 'csv' },
  { key: 'history', target: 'history' },
  { key: 'pak', target: 'pak' },
  { key: 'settings', target: 'layout' },
  { key: 'done', target: '' }
] as const

type Box = { top: number; left: number; width: number; height: number }

const ring = ref<Box | null>(null)
const current = computed(() => steps[app.tourStep] ?? steps[0])
const isLast = computed(() => app.tourStep >= steps.length - 1)

// 高亮目标在屏幕下半部分时，把卡片放到上面，免得挡住目标
const cardTop = computed(() => {
  const r = ring.value
  if (!r) return false
  return r.top + r.height / 2 > window.innerHeight / 2
})

// 用四块遮罩围出高亮区域（比 box-shadow 挖洞在不同浏览器里可靠）
const shade = computed(() => {
  const r = ring.value
  if (!r) return { full: true, x1: 0, y1: 0, x2: 0, y2: 0, vw: 0, vh: 0 }
  const pad = 8
  const vw = window.innerWidth
  const vh = window.innerHeight
  const x1 = Math.max(0, r.left - pad)
  const y1 = Math.max(0, r.top - pad)
  const x2 = Math.min(vw, r.left + r.width + pad)
  const y2 = Math.min(vh, r.top + r.height + pad)
  return { full: false, x1, y1, x2, y2, vw, vh }
})

const ringStyle = computed(() => {
  const r = ring.value
  if (!r) return {}
  return {
    top: `${r.top - 6}px`,
    left: `${r.left - 6}px`,
    width: `${r.width + 12}px`,
    height: `${r.height + 12}px`
  }
})

function targetEl(): HTMLElement | null {
  if (!current.value.target) return null
  const el = document.querySelector<HTMLElement>(`[data-tour="${current.value.target}"]`)
  if (!el) return null
  const r = el.getBoundingClientRect()
  if (r.width < 4 || r.height < 4) return null
  return el
}

function measure() {
  const el = targetEl()
  if (!el) {
    ring.value = null
    return
  }
  const r = el.getBoundingClientRect()
  ring.value = { top: r.top, left: r.left, width: r.width, height: r.height }
}

async function goto(i: number) {
  if (i < 0 || i >= steps.length) return
  app.tourStep = i
  await nextTick()
  const el = targetEl()
  el?.scrollIntoView({ block: 'center', inline: 'nearest' })
  await nextTick()
  measure()
}

function next() {
  if (isLast.value) return finish()
  void goto(app.tourStep + 1)
}

function prev() {
  void goto(app.tourStep - 1)
}

function jump(i: number) {
  void goto(i)
}

function finish() {
  void app.endTour(true)
}

function skip() {
  void app.endTour(true)
}

function onKey(e: KeyboardEvent) {
  if (!app.tourActive) return
  if (e.key === 'Escape') skip()
  else if (e.key === 'ArrowRight') next()
  else if (e.key === 'ArrowLeft') prev()
}

watch(
  () => app.tourActive,
  async (on) => {
    if (!on) {
      ring.value = null
      return
    }
    await nextTick()
    measure()
  },
  { immediate: true }
)

let raf = 0
function scheduleMeasure() {
  if (!app.tourActive) return
  cancelAnimationFrame(raf)
  raf = requestAnimationFrame(measure)
}

onMounted(() => {
  window.addEventListener('resize', scheduleMeasure)
  window.addEventListener('scroll', scheduleMeasure, true)
  window.addEventListener('keydown', onKey)
})

onUnmounted(() => {
  window.removeEventListener('resize', scheduleMeasure)
  window.removeEventListener('scroll', scheduleMeasure, true)
  window.removeEventListener('keydown', onKey)
  cancelAnimationFrame(raf)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="app.tourActive"
      class="tour"
      :class="{ 'card-top': cardTop }"
      @click.self="next"
    >
      <div v-if="shade.full" class="tour-shade full" />
      <template v-else>
        <div class="tour-shade" :style="{ left: '0', top: '0', width: '100%', height: `${shade.y1}px` }" />
        <div
          class="tour-shade"
          :style="{ left: '0', top: `${shade.y2}px`, width: '100%', height: `${shade.vh - shade.y2}px` }"
        />
        <div
          class="tour-shade"
          :style="{ left: '0', top: `${shade.y1}px`, width: `${shade.x1}px`, height: `${shade.y2 - shade.y1}px` }"
        />
        <div
          class="tour-shade"
          :style="{ left: `${shade.x2}px`, top: `${shade.y1}px`, width: `${shade.vw - shade.x2}px`, height: `${shade.y2 - shade.y1}px` }"
        />
      </template>

      <div v-if="ring" class="tour-ring" :style="ringStyle" />

      <div class="tour-card">
        <div class="tour-kicker">
          Naven · {{ t('tour.progress', { n: app.tourStep + 1, total: steps.length }) }}
        </div>
        <h2>{{ t(`tour.${current.key}.title`) }}</h2>
        <p>{{ t(`tour.${current.key}.body`) }}</p>

        <div class="tour-dots">
          <button
            v-for="(s, i) in steps"
            :key="s.key"
            class="tour-dot"
            :class="{ on: i === app.tourStep, done: i < app.tourStep }"
            :title="t(`tour.${s.key}.title`)"
            @click="jump(i)"
          />
        </div>

        <div class="tour-actions">
          <n-button size="small" quaternary @click="skip">{{ t('tour.skip') }}</n-button>
          <div class="grow" />
          <n-button size="small" :disabled="app.tourStep === 0" @click="prev">
            {{ t('tour.prev') }}
          </n-button>
          <n-button size="small" type="primary" @click="next">
            {{ isLast ? t('tour.start') : t('tour.next') }}
          </n-button>
        </div>
      </div>
    </div>
  </Teleport>
</template>
