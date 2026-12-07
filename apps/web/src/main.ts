import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import { i18n } from './i18n'
import './styles.css'

// 控制台留一行构建号，排查“页面是不是旧的”时先看它
console.info(`%c Naven web ${__BUILD_ID__} `, 'background:#7C8CF8;color:#fff;border-radius:3px')

const app = createApp(App)
app.use(createPinia())
app.use(i18n)
app.mount('#app')
