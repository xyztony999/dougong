/// <reference types="vitest" />
import { copyFileSync, existsSync } from 'node:fs'
import { fileURLToPath, URL } from 'node:url'
import { defineConfig, type Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'

// 构建期基础路径：SITE_BASE 未设置时为 /；非运行时配置（api-help.md D-12 / §4.1）。
const env = (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env ?? {}
const siteBase = env.SITE_BASE && env.SITE_BASE.trim() !== '' ? env.SITE_BASE.trim() : '/'

/** 构建后复制 index.html 为 404.html（静态托管无 history 重写时的回退入口）。 */
function copy404Plugin(): Plugin {
  return {
    name: 'dougong-site-404',
    closeBundle() {
      const outDir = fileURLToPath(new URL('./dist', import.meta.url))
      const index = `${outDir}/index.html`
      if (existsSync(index)) {
        copyFileSync(index, `${outDir}/404.html`)
      }
    }
  }
}

export default defineConfig({
  base: siteBase,
  plugins: [vue(), copy404Plugin()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    port: 5174
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true
  },
  test: {
    environment: 'node'
  }
})
