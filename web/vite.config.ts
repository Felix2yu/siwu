import adapter from '@sveltejs/adapter-static'
import { sveltekit } from '@sveltejs/kit/vite'
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [
    tailwindcss(),
    // SvelteKit 3 起配置统一切入 sveltekit() 插件（svelte.config.js 已移除）
    sveltekit({
      preprocess: vitePreprocess(),
      compilerOptions: {
        // 全局强制 Svelte 5 runes 模式，锁定迁移成果，防止误写遗留语法而不报错
        runes: true,
      },
      // 纯 SPA：构建为静态产物，由 Go 单二进制 go:embed 到 web/dist 后同源托管。
      // dist 是 embed.go / scripts/build.sh 的契约目录名，不要改。
      adapter: adapter({
        pages: 'dist',
        assets: 'dist',
        fallback: 'index.html',
        precompress: false,
        strict: false,
      }),
    }),
  ],
  server: {
    port: 5173,
    proxy: { '/api': 'http://127.0.0.1:8788', '/f': 'http://127.0.0.1:8788' },
  },
  test: {
    include: ['src/**/*.test.ts'],
    // 用例全是纯函数与 fetch/SSE 桩，跑在 node 环境，起 DOM 只会拖慢
    environment: 'node',
    coverage: {
      provider: 'v8',
      // CI 的 frontend-coverage-file 指向 web/coverage/lcov.info
      reporter: ['text', 'lcov'],
      reportsDirectory: 'coverage',
      include: ['src/**/*.ts'],
      exclude: ['src/**/*.test.ts'],
    },
  },
})
