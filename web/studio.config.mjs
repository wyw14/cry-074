import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

const apiTargets = ['/api', '/healthz', '/readyz']

function localProxy() {
  return Object.fromEntries(apiTargets.map((path) => [path, {
    target: 'http://127.0.0.1:8080',
    changeOrigin: false,
  }]))
}

export default defineConfig(({ mode }) => ({
  appType: 'spa',
  plugins: [vue()],
  clearScreen: mode !== 'test',
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: localProxy(),
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    reportCompressedSize: true,
  },
  test: {
    environment: 'jsdom',
    clearMocks: true,
  },
}))
