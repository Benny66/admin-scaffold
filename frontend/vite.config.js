import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'
import AutoImport from 'unplugin-auto-import/vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiBase = env.VITE_API_BASE || 'http://localhost:8080'

  return {
    plugins: [
      vue(),
      // 只自动导入 vue / vue-router / pinia 的组合式 API。
      //
      // 不要给 AutoImport 或 unplugin-vue-components 挂 ElementPlusResolver：
      // main.js 已经全量注册 Element Plus（app.use(ElementPlus) + 全量 CSS），
      // 解析器只会在转换阶段往页面里注入 `element-plus/es/components/x/style/css`
      // 这类深层导入；这类导入源码里不存在，Vite 启动扫描看不到，直到首次进入
      // 该页面才被发现 → 「optimized dependencies changed. reloading」→ 整页刷新。
      // 即「点没点过的菜单会闪一下」的根因（见 openspec/changes/archive/*-fix-vite-dep-reload）。
      AutoImport({
        imports: ['vue', 'vue-router', 'pinia'],
      }),
    ],
    resolve: {
      alias: {
        '@': resolve(__dirname, 'src'),
      },
    },
    server: {
      port: 5173,
      proxy: {
        '/api': {
          target: apiBase,
          changeOrigin: true,
        },
        '/static': {
          target: apiBase,
          changeOrigin: true,
        },
      },
    },
    build: {
      chunkSizeWarningLimit: 1500,
      rollupOptions: {
        output: {
          manualChunks: {
            'vue-vendor': ['vue', 'vue-router', 'pinia'],
            'element-plus': ['element-plus', '@element-plus/icons-vue'],
          },
        },
      },
    },
  }
})
