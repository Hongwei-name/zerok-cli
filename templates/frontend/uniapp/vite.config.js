import { defineConfig, loadEnv } from 'vite'
import uni from '@dcloudio/vite-plugin-uni'
// https://vitejs.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const target = process.env.BACKEND_URL || env.BACKEND_URL || 'http://127.0.0.1:8080'
  return {
    server: { proxy: { '/api': { target } } },
    preview: { proxy: { '/api': { target } } },
    plugins: [
      uni(),
    ],
  }
})
