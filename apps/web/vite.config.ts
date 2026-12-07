import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// 开发时把 /api 和音频请求转给本地 Go 服务
const target = process.env.NAVEN_API || 'http://127.0.0.1:8777'

const now = new Date()
const pad = (n: number) => String(n).padStart(2, '0')
const buildId = `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())} ${pad(now.getHours())}:${pad(now.getMinutes())}`

export default defineConfig({
  plugins: [vue()],
  define: {
    __BUILD_ID__: JSON.stringify(buildId)
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    chunkSizeWarningLimit: 1500
  },
  server: {
    port: 5173,
    proxy: {
      '/api': { target, changeOrigin: true },
      '/audio': { target, changeOrigin: true },
      '/material': { target, changeOrigin: true },
      '/blank.ogg': { target, changeOrigin: true }
    }
  }
})
