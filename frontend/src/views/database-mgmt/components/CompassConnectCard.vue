<script setup lang="ts">
import { computed } from 'vue'
import { useMessage } from 'naive-ui'
import { t } from '@/i18n'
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
    message.success(t('已复制'))
  } catch {
    message.error(t('复制失败，请手动选择文本'))
  }
}
</script>

<template>
  <n-card size="small" :title="t('用 MongoDB Compass 连接')">
    <template v-if="guide.kind === 'socket'">
      <p class="lead">
        {{ t('这个实例走本机套接字，Compass 的 SSH 端口转发用不上。请用本页管理，或在数据库工具里打开 mongo-express。') }}
      </p>
    </template>
    <template v-else-if="guide.kind === 'incomplete'">
      <p class="lead">{{ t('还没有 TCP 地址和端口，无法生成 Compass 连接说明。') }}</p>
    </template>
    <template v-else-if="tcpGuide !== null">
      <p class="lead">
        {{ t('数据库端口不要对公网开放。SSH 填在 Compass 的 Proxy/SSH 里，连接地址写服务器上的地址。 浏览器里继续用本页，或到数据库工具打开 mongo-express。') }}
      </p>
      <div class="step">
        <div class="step-title">{{ t('连接地址') }}</div>
        <div class="cmd-row">
          <code class="cmd">{{ tcpGuide.mongoUri }}</code>
          <n-button size="tiny" @click="copyText(tcpGuide.mongoUri)">{{ t('复制') }}</n-button>
        </div>
      </div>
      <div class="step">
        <div class="step-title">Proxy/SSH</div>
        <p class="hint">{{ t('选 SSH with Identity File。用密码登录服务器就改选 SSH with Password。') }}</p>
        <ul class="fields">
          <li>{{ t('SSH Hostname：{host}', { host: tcpGuide.sshHost }) }}</li>
          <li>{{ t('SSH Port：{port}', { port: tcpGuide.sshPort }) }}</li>
          <li>{{ t('SSH Username：登录这台服务器的用户') }}</li>
          <li>{{ t('SSH Identity File：你的私钥') }}</li>
        </ul>
      </div>
      <p v-if="tcpGuide.username !== null" class="hint">
        {{ t('面板保存过登录账号 {username}，密码不在这里显示。MongoDB 默认不强制鉴权时，连接地址不用加账号。 若服务器已开启鉴权，在 Authentication 里填写该账号，认证库选 admin。', { username: tcpGuide.username }) }}
      </p>
      <p v-else class="hint">{{ t('这条实例还没在面板里配置账号密码。MongoDB 默认不强制鉴权，按上面的地址连接即可。') }}</p>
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
.fields {
  margin: 8px 0 0;
  padding-left: 18px;
  font-size: 13px;
  line-height: 1.6;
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
