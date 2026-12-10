<script setup lang="ts">
/**
 * AppTerminal —— xterm.js 通用终端宿主（frontend-rules §4.5 / stack-specs frontend-03 §5.2）。
 * 职责：xterm 实例生命周期 + FitAddon 尺寸自适应 addon（PageSpec §1 组件体系）+ ResizeObserver。
 * 不含业务/会话逻辑：连接管理归调用方（stores/terminal），键入/尺寸经 emits 上抛、
 * 输出经 expose 的 write() 直写（PTY 负责回显，前端不本地拼接）。
 * 卸载清理配对（frontend-rules §4.5）：observer.disconnect + term.dispose 于 onUnmounted。
 */
import { FitAddon } from '@xterm/addon-fit'
import { Terminal } from '@xterm/xterm'
import '@xterm/xterm/css/xterm.css'
import { onMounted, onUnmounted, ref } from 'vue'
import { FONT_FAMILY_MONO } from '@/theme'

const emit = defineEmits<{
  /** 键入（UTF-16 字符串；方向键等功能键为转义序列——Base64 编码归上层） */
  input: [data: string]
  /** 尺寸变化（FitAddon 计算后的 cols/rows） */
  resize: [cols: number, rows: number]
}>()

const host = ref<HTMLDivElement | null>(null)
let term: Terminal | null = null
let fitAddon: FitAddon | null = null
let observer: ResizeObserver | null = null

/**
 * xterm 主题取控制室令牌（规格 §6：终端黑底白字改 surface-0/text-1 变量）。
 * canvas 渲染解析不了 CSS 变量——挂载时读 documentElement 上的计算值（App.vue 按
 * 当前主题写入）；变量缺失时返回 undefined，落 xterm 自带默认色。
 */
function cssColor(name: string): string | undefined {
  if (typeof window === 'undefined') return undefined
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return v === '' ? undefined : v
}

/** 6 位 hex → 8 位带 alpha hex（xterm 选区色用；源码不落 rgba 字面量） */
function withAlpha(hex: string | undefined, alpha: number): string | undefined {
  if (hex === undefined || !/^#[0-9a-fA-F]{6}$/.test(hex)) return hex
  const a = Math.round(alpha * 255).toString(16).padStart(2, '0')
  return hex + a
}

/** 适配容器尺寸（隐藏 pane 宽高为 0 时跳过——n-tabs display-directive=show 隐藏态） */
function fit(): void {
  const el = host.value
  if (el === null || el.clientWidth === 0 || el.clientHeight === 0) return
  try {
    fitAddon?.fit()
  } catch {
    // 尺寸计算异常（如字符测量未就绪）不致命，后续 ResizeObserver 触发重试
  }
}

onMounted(() => {
  const el = host.value
  if (el === null) return
  term = new Terminal({
    // 光标主题/字号：固定默认值（PageSpec 4.1——全局设置面未定义，不虚构）
    fontSize: 14,
    // 与日志、配置同一条等宽字体栈（theme.ts）。xterm 画布不认 CSS 变量，这里取具体值
    fontFamily: FONT_FAMILY_MONO,
    cursorBlink: true,
    // 缓冲上限防内存膨胀（stack-specs frontend-03 §5.2）
    scrollback: 5000,
    theme: {
      background: cssColor('--dg-surface-0'),
      foreground: cssColor('--dg-text-1'),
      cursor: cssColor('--dg-primary'),
      selectionBackground: withAlpha(cssColor('--dg-primary'), 0.35)
    }
  })
  fitAddon = new FitAddon()
  term.loadAddon(fitAddon)
  term.open(el)
  term.onData((data) => {
    emit('input', data)
  })
  term.onResize(({ cols, rows }) => {
    emit('resize', cols, rows)
  })
  observer = new ResizeObserver(() => {
    fit()
  })
  observer.observe(el)
  fit()
})

onUnmounted(() => {
  observer?.disconnect()
  observer = null
  term?.dispose()
  term = null
  fitAddon = null
})

defineExpose({
  /** 输出直写（output 帧 Base64 解码后的字节流；xterm 原生按 UTF-8 解码） */
  write: (data: Uint8Array | string): void => {
    term?.write(data)
  },
  /**
   * 粘贴入口（PageSpec 4.2/4.4）：粘贴确认「继续粘贴」后经终端组件粘贴接口原样送入，
   * 保持 bracketed paste 语义、内容不改写（onData → 上层分片下发）。
   */
  paste: (text: string): void => {
    term?.paste(text)
  },
  fit,
  dims: (): { cols: number; rows: number } => ({
    cols: term?.cols ?? 80,
    rows: term?.rows ?? 24
  }),
  focus: (): void => {
    term?.focus()
  }
})
</script>

<template>
  <div ref="host" class="app-terminal"></div>
</template>

<style scoped>
.app-terminal {
  height: 100%;
  min-height: 0;
  background: var(--dg-surface-0);
}
</style>
