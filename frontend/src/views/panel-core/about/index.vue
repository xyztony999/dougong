<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { updateStatus, versionGet } from '@/api/panel'
import { aboutUpdateStatusText, type PanelUpdateLastResult, type PanelVersionData } from '@/types/panel'
import { t } from '@/i18n'
import { withBase } from '@/utils/base'
import { formatDateTime, formatUptime } from '@/utils/format'

/** 面板图标：public/ 下的文件不参与打包，地址要自己带上应用基址（utils/base） */
const logoSrc = withBase('/favicon.svg')

/** 进入时 versionGet 一次（api D-P11：需会话；无操作按钮、无检查更新入口——该动作在设置页「更新」卡） */
const version = ref<PanelVersionData | null>(null)
const loading = ref(false)
const failed = ref(false)

/**
 * 更新状态行（v1.14：另拉 updateStatus 一次，仅用于 lastResult 的 rolled_back / failed 呈现；
 * 不受更新检查开关门控——两角色全可看；失败不呈现，不打扰版本信息）。
 */
const lastUpdateResult = ref<PanelUpdateLastResult | null>(null)

async function load(): Promise<void> {
  loading.value = true
  failed.value = false
  try {
    version.value = await versionGet()
  } catch {
    failed.value = true
    // 错误已由拦截器统一提示
  } finally {
    loading.value = false
  }
  if (lastUpdateResult.value === null) {
    updateStatus()
      .then((s) => {
        lastUpdateResult.value = s.lastResult
      })
      .catch(() => {
        // 更新状态为附加信息：失败不打扰版本信息展示
      })
  }
}

function retry(): void {
  void load()
}

/** 关于页更新状态文案（仅自动回退 / 回退失败两态呈现；success / null 不显示） */
const updateStatusLine = computed(() => aboutUpdateStatusText(lastUpdateResult.value))

/** gitCommit 截短 8 位（PageSpec 5.2） */
const shortCommit = computed(() => {
  const c = version.value?.gitCommit ?? ''
  return c === '' ? '—' : c.slice(0, 8)
})

/** 已运行时长：从进程启动时刻起算，30 秒自刷一次（只读展示，不轮询接口） */
const nowTick = ref(Date.now())
let ticker: number | undefined
onMounted(() => {
  void load()
  ticker = window.setInterval(() => {
    nowTick.value = Date.now()
  }, 30000)
})
onUnmounted(() => {
  if (ticker !== undefined) window.clearInterval(ticker)
})

const uptimeText = computed(() => {
  const s = version.value?.startedAt ?? ''
  const started = Date.parse(s)
  if (s === '' || Number.isNaN(started)) return '—'
  return formatUptime(Math.max(0, Math.floor((nowTick.value - started) / 1000)))
})

const repoUrl = 'https://github.com/xyztony999/dougong'
</script>

<template>
  <div class="page">
    <div class="hero">
      <img class="hero-logo" :src="logoSrc" :alt="t('斗拱 Dougong')" />
      <div class="hero-copy">
        <div class="hero-name">{{ t('斗拱 Dougong') }}</div>
        <div class="hero-slogan">{{ t('嵌入你的服务器，而不是重装它') }}</div>
      </div>
    </div>

    <div class="grid">
      <n-card :title="t('版本信息')" size="small" :loading="loading" class="card">
        <template v-if="version !== null">
          <div class="version">{{ version.version }}</div>
          <n-descriptions label-placement="left" :column="1" bordered size="small" class="desc">
            <n-descriptions-item :label="t('Git 提交')">{{ shortCommit }}</n-descriptions-item>
            <n-descriptions-item :label="t('构建时间')">{{ formatDateTime(version.buildTime) }}</n-descriptions-item>
          </n-descriptions>
          <!-- 更新状态（v1.14）：仅自动回退 / 回退失败呈现；更新流程入口只在设置页「更新」卡 -->
          <div v-if="updateStatusLine !== null" class="update-status" :class="`tone-${updateStatusLine.tone}`">
            <span class="update-label">{{ t('更新状态') }}</span>
            <span>{{ updateStatusLine.text }}</span>
          </div>
          <router-link v-if="updateStatusLine !== null" class="update-link" to="/settings">
            {{ t('更新设置') }}
          </router-link>
        </template>
        <n-result
          v-else-if="failed"
          status="error"
          :title="t('版本信息加载失败')"
          :description="t('请检查面板服务是否可达后重试。')"
        >
          <template #footer>
            <n-button type="primary" @click="retry">{{ t('重试') }}</n-button>
          </template>
        </n-result>
      </n-card>

      <n-card :title="t('运行环境')" size="small" :loading="loading" class="card">
        <n-descriptions v-if="version !== null" label-placement="left" :column="1" bordered size="small">
          <n-descriptions-item :label="t('Go 版本')">
            <span class="mono">{{ version.goVersion }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('操作系统')">
            <span class="mono">{{ version.os }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('架构')">
            <span class="mono">{{ version.arch }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t('已运行')">{{ uptimeText }}</n-descriptions-item>
        </n-descriptions>
        <div v-else class="placeholder">
          {{ failed ? t('加载失败，可在「版本信息」卡重试。') : t('版本信息加载后展示运行环境。') }}
        </div>
      </n-card>

      <n-card :title="t('项目')" size="small" class="card wide">
        <p class="blurb">
          {{ t('一个装在服务器上的运维面板：建站、数据库、文件、容器、定时任务都在同一处管理，数据留在你自己的机器上。') }}
          {{ t('开源、无遥测，以 GPL-3.0 发布。') }}
        </p>
        <div class="stack">
          <span class="stack-label">{{ t('技术栈') }}</span>
          <span class="mono">{{ t('Go、Vue 3、Naive UI、SQLite') }}</span>
        </div>
        <div class="links">
          <n-button text type="primary" tag="a" :href="repoUrl" target="_blank" rel="noreferrer">{{ t('开源地址') }}</n-button>
          <n-button text type="primary" tag="a" :href="repoUrl + '/issues'" target="_blank" rel="noreferrer">{{ t('问题反馈') }}</n-button>
          <n-button text type="primary" tag="a" :href="repoUrl + '/releases'" target="_blank" rel="noreferrer">{{ t('版本历史') }}</n-button>
          <n-button text type="primary" tag="a" :href="repoUrl + '/blob/main/CONTRIBUTING.md'" target="_blank" rel="noreferrer">{{ t('参与贡献') }}</n-button>
          <n-tag size="small" :bordered="false">GPL-3.0</n-tag>
        </div>
      </n-card>
    </div>
  </div>
</template>

<style scoped>
.page {
  max-width: 880px;
  margin: 0 auto;
}
.hero {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 16px;
}
.hero-logo {
  width: 44px;
  height: 44px;
}
.hero-name {
  font-size: 20px;
  font-weight: 600;
  line-height: 1.3;
}
.hero-slogan {
  font-size: 13px;
  opacity: 0.75;
  margin-top: 2px;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 16px;
}
.card.wide {
  grid-column: 1 / -1;
}
.version {
  font-family: var(--dg-font-mono);
  font-size: 30px;
  font-weight: 600;
  letter-spacing: 0.5px;
  margin-bottom: 14px;
}
.mono {
  font-family: var(--dg-font-mono);
  font-size: 13px;
}
.placeholder {
  font-size: 13px;
  opacity: 0.6;
}
/* 更新状态行（v1.14）：orange=已自动回退、red=回退失败；与「更新设置」链接同组 */
.update-status {
  margin-top: 12px;
  font-size: 13px;
  line-height: 1.6;
}
.update-label {
  font-weight: 600;
  margin-right: 8px;
}
.update-status.tone-warning {
  color: var(--dg-warn);
}
.update-status.tone-error {
  color: var(--dg-stop);
}
.update-link {
  display: inline-block;
  margin-top: 6px;
  font-size: 13px;
  color: var(--dg-primary);
  text-decoration: none;
}
.update-link:hover {
  text-decoration: underline;
}
.blurb {
  margin: 0 0 12px;
  max-width: 60ch;
  font-size: 13px;
  line-height: 1.7;
  opacity: 0.85;
}
.stack {
  margin-bottom: 14px;
  font-size: 13px;
}
.stack-label {
  opacity: 0.6;
  margin-right: 8px;
}
.links {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
</style>
