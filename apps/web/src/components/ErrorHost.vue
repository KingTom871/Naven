<script setup lang="ts">
import { h, onMounted } from 'vue'
import { NButton, useNotification } from 'naive-ui'
import { isPageStale, setAppVersion, setErrorSink, reportError } from '../errors'
import { api } from '../api'
import ErrorNotice from './ErrorNotice.vue'

const notification = useNotification()

setErrorSink((info) => {
  notification.error({
    title: `NAV · ${info.code}`,
    content: () => h(ErrorNotice, { info }),
    duration: 0,
    keepAliveOnHover: true,
    closable: true,
    meta: info.message
  })
})

let staleNotified = false
async function checkStale() {
  if (staleNotified) return
  if (!(await isPageStale())) return
  staleNotified = true
  notification.warning({
    title: '页面已过期',
    content: '程序里的前端已经更新，当前页面还是旧的。刷新后新功能才会生效。',
    duration: 0,
    closable: true,
    action: () => h(NButton, { size: 'tiny', type: 'primary', onClick: () => location.reload() }, { default: () => '刷新页面' })
  })
}

onMounted(async () => {
  try {
    const health = await api.health()
    setAppVersion(health.version)
  } catch {
    // 健康检查失败会在别处报，这里不重复打扰
  }

  // 未捕获的异常也走同一套通知，避免只在控制台里躺着
  checkStale()
  window.setInterval(checkStale, 60_000)

  window.addEventListener('unhandledrejection', (e) => reportError(e.reason))
  window.addEventListener('error', (e) => {
    if (e.error) reportError(e.error)
  })
})
</script>

<template>
  <span style="display: none" />
</template>
