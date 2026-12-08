import { reactive } from 'vue'

// 几个弹窗的开关放在这里，省得层层透传
export const ui = reactive({
  addLib: false,
  csv: false,
  csvWhich: 'zh' as 'zh' | 'en',
  writeback: false,
  writebackWhich: 'zh' as 'zh' | 'en',
  pak: false,
  unpack: false,
  update: false,
  docOpen: false,
  docAnchor: '' as string
})
