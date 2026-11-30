import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const proxy = { '/api/v1': env.API_TARGET || 'http://localhost:8080' }
  return { plugins: [vue()], server: { proxy }, preview: { proxy } }
})
