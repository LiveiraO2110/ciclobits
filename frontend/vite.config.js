import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'
import { fileURLToPath } from 'node:url'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const proxy = { '/api/v1': env.API_TARGET || 'http://localhost:8080' }
  const repositorio = fileURLToPath(new URL('..', import.meta.url))
  return { plugins: [vue()], server: { proxy, fs: { allow: [repositorio] } }, preview: { proxy } }
})
