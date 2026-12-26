<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import { helpDownloadGuide, helpVersions } from '@/data/help'
import type { HelpBilingualText, HelpReleaseEntry } from '@/types/help'
import CopyButton from '@/components/CopyButton.vue'
import ReleaseCard from '@/components/ReleaseCard.vue'

const route = useRoute()
const lang = computed<SiteLang>(() => (route.meta.lang === 'en-US' ? 'en-US' : 'zh-CN'))
const guide = helpDownloadGuide
const versions = helpVersions
const showAll = ref(false)
const VISIBLE_RELEASES = 5

function bilingual(value: HelpBilingualText): string {
  return lang.value === 'en-US' ? value.en : value.zh
}

function requirementList(kind: 'requirements' | 'afterInstall'): string[] {
  return lang.value === 'en-US' ? guide[kind].en : guide[kind].zh
}

const visibleReleases = computed<HelpReleaseEntry[]>(() => {
  if (showAll.value || versions.releases.length <= VISIBLE_RELEASES) return versions.releases
  return versions.releases.slice(0, VISIBLE_RELEASES)
})

const hasReleases = computed(() => versions.releases.length > 0 && versions.latest !== null)
</script>

<template>
  <div class="page-container">
    <header class="page-header-download">
      <h1 class="page-title download-title">{{ t('download.title') }}</h1>
      <p class="page-lead">{{ t('download.lead') }}</p>
      <nav class="download-anchors" :aria-label="t('download.title')">
        <a href="#install">{{ t('download.anchorInstall') }}</a>
        <a href="#verify">{{ t('download.anchorVerify') }}</a>
        <a href="#versions">{{ t('download.anchorVersions') }}</a>
      </nav>
    </header>

    <section id="install" class="anchor-section" aria-labelledby="install-title">
      <h2 id="install-title">{{ t('download.install.title') }}</h2>

      <div class="command-card">
        <p class="command-label">{{ t('download.install.installLabel') }}</p>
        <div class="code-wrap">
          <pre class="code-block"><code>{{ guide.installCommand }}</code></pre>
          <CopyButton :text="guide.installCommand" :aria-label="t('copy.installAria')" />
        </div>
      </div>

      <div class="command-card">
        <p class="command-label">{{ t('download.install.upgradeLabel') }}</p>
        <div class="code-wrap">
          <pre class="code-block"><code>{{ guide.upgradeCommand }}</code></pre>
          <CopyButton :text="guide.upgradeCommand" :aria-label="t('copy.commandAria')" />
        </div>
        <p class="install-note">{{ bilingual(guide.upgradeNote) }}</p>
      </div>

      <template v-if="guide.mirrorExamples.length > 0">
        <h3>{{ t('download.install.mirrorsTitle') }}</h3>
        <div
          v-for="(example, index) in guide.mirrorExamples"
          :key="`mirror-${index}`"
          class="mirror-card"
        >
          <p class="mirror-label">{{ bilingual(example.label) }}</p>
          <div class="code-wrap">
            <pre class="code-block"><code>{{ example.command }}</code></pre>
            <CopyButton :text="example.command" :aria-label="t('copy.commandAria')" />
          </div>
          <p v-if="example.note !== null" class="mirror-note">{{ bilingual(example.note) }}</p>
        </div>
      </template>

      <h3>{{ t('download.install.requirementsTitle') }}</h3>
      <ul class="plain-list">
        <li v-for="(item, index) in requirementList('requirements')" :key="`req-${index}`">
          {{ item }}
        </li>
      </ul>

      <h3>{{ t('download.install.afterInstallTitle') }}</h3>
      <ol class="plain-list">
        <li v-for="(item, index) in requirementList('afterInstall')" :key="`after-${index}`">
          {{ item }}
        </li>
      </ol>
    </section>

    <section id="verify" class="anchor-section" aria-labelledby="verify-title">
      <h2 id="verify-title">{{ t('download.verify.title') }}</h2>
      <p class="verify-summary">{{ bilingual(guide.verification.summary) }}</p>

      <dl class="verify-identity">
        <div>
          <dt>{{ t('download.verify.identity') }}</dt>
          <dd>{{ guide.verification.identity }}</dd>
        </div>
        <div>
          <dt>{{ t('download.verify.issuer') }}</dt>
          <dd>{{ guide.verification.issuer }}</dd>
        </div>
      </dl>

      <ol class="step-list">
        <li v-for="(step, index) in guide.verification.steps" :key="`step-${index}`">
          <span class="step-title">{{ bilingual(step.title) }}</span>
          <p class="step-detail">{{ bilingual(step.detail) }}</p>
        </li>
      </ol>

      <div class="skip-block" role="note">
        <p class="skip-label">{{ t('download.verify.skipLabel') }}</p>
        <code class="skip-env">{{ guide.verification.skipEnv }}</code>
        <p class="skip-note">{{ bilingual(guide.verification.skipNote) }}</p>
      </div>

      <h3>{{ t('download.verify.manualTitle') }}</h3>
      <div
        v-for="(item, index) in guide.verification.manualCommands"
        :key="`manual-${index}`"
        class="manual-item"
      >
        <p class="manual-title">{{ bilingual(item.title) }}</p>
        <div class="code-wrap">
          <pre class="code-block"><code>{{ item.command }}</code></pre>
          <CopyButton :text="item.command" :aria-label="t('copy.commandAria')" />
        </div>
      </div>
    </section>

    <section id="versions" class="anchor-section" aria-labelledby="versions-title">
      <h2 id="versions-title">{{ t('download.versions.title') }}</h2>
      <div v-if="!hasReleases" class="empty-state">
        <p class="empty-state-title">{{ t('download.versions.empty') }}</p>
      </div>
      <template v-else>
        <div class="release-list">
          <ReleaseCard
            v-for="release in visibleReleases"
            :key="release.tag"
            :release="release"
            :lang="lang"
            :initially-expanded="release.latest"
          />
        </div>
        <button
          v-if="!showAll && versions.releases.length > VISIBLE_RELEASES"
          type="button"
          class="outlined-button show-all-button"
          @click="showAll = true"
        >
          {{ t('download.versions.showAll', { n: versions.releases.length }) }}
        </button>
      </template>
    </section>
  </div>
</template>
