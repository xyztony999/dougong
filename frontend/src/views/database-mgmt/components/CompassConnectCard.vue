<script setup lang="ts">
import { computed } from 'vue'
import { useMessage } from 'naive-ui'
import type { DbInstanceItem } from '@/types/database'
import { compassGuide } from '../compass-guide'

const props = defineProps<{ instance: DbInstanceItem }>()
const message = useMessage()

const guide = computed(() => {
  const host = typeof window !== 'undefined' ? window.location.hostname : ''
  return compassGuide(props.instance, host)
})

/** 模板里 v-else 收不窄联合类型，TCP 字段只从这里读。 */
const tcpGuide = computed(() => (guide.value.kind === 'tcp' ? guide.value : null))

async function copyText(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text)
    message.success('已复制')
  } catch {
    message.error('复制失败，请手动选择文本')
  }
}
</script>

<template>
  <n-card size="small" title="用 MongoDB Compass 连接">
    <template v-if="guide.kind === 'socket'">
      <p class="lead">
        这个实例走本机套接字，Compass 的 SSH 端口转发用不上。请用本页管理，或在数据库工具里打开 mongo-express。
      </p>
    </template>
    <template v-else-if="guide.kind === 'incomplete'">
      <p class="lead">还没有 TCP 地址和端口，无法生成 Compass 连接说明。</p>
    </template>
    <template v-else-if="tcpGuide !== null">
      <p class="lead">
        数据库端口不要对公网开放。在你自己的电脑上打开 SSH 隧道，Compass 只连接你电脑上的
        {{ tcpGuide.localPort }} 端口。浏览器里继续用本页，或到数据库工具打开 mongo-express。
      </p>
      <div class="step">
        <div class="step-title">1. 在你的电脑上执行</div>
        <p class="hint">把「你的SSH用户」换成登录这台服务器的用户名。</p>
        <div class="cmd-row">
          <code class="cmd">{{ tcpGuide.sshCommand }}</code>
          <n-button size="tiny" @click="copyText(tcpGuide.sshCommand)">复制</n-button>
        </div>
      </div>
      <div class="step">
        <div class="step-title">2. Compass 新建连接，地址填</div>
        <div class="cmd-row">
          <code class="cmd">{{ tcpGuide.compassUri }}</code>
          <n-button size="tiny" @click="copyText(tcpGuide.compassUri)">复制</n-button>
        </div>
        <p v-if="tcpGuide.username !== null" class="hint">
          密码填写你在面板里为该实例保存的密码。这里不显示密码。认证库是 admin。
        </p>
        <p v-else class="hint">先在实例清单里配置账号密码，再在 Compass 里填写同一套账号。认证库是 admin。</p>
      </div>
    </template>
  </n-card>
</template>

<style scoped>
.lead,
.hint {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
}
.hint {
  margin-top: 6px;
  color: var(--dg-text-3);
}
.step {
  margin-top: 14px;
}
.step-title {
  font-size: 13px;
  font-weight: 600;
}
.cmd-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  margin-top: 8px;
}
.cmd {
  flex: 1;
  min-width: 0;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--dg-surface-2);
  font-family: var(--dg-font-mono);
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
