import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  build: {
    chunkSizeWarningLimit: 900,
    rollupOptions: {
      output: {
        // 把大依赖拆成独立可缓存分块，首屏并行加载、app 代码(index)保持小
        manualChunks(id) {
          if (!id.includes('node_modules')) return
          if (id.includes('@arco-design')) return 'arco'
          if (id.includes('echarts') || id.includes('zrender')) return 'echarts'
          if (/[\\/](vue|@vue|vue-router|pinia)[\\/]/.test(id)) return 'vue'
          return 'vendor'
        },
      },
    },
  },
  server: {
    host: '0.0.0.0',
    port: 5183,
    proxy: {
      '/api': {
        target: process.env.VITE_API_TARGET || 'http://localhost:8088',
        changeOrigin: true,
      },
    },
  },
})
