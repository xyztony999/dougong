<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, ChevronUp, Download, ExternalLink } from 'lucide-vue-next'
import { t } from '@/i18n'
import type { SiteLang } from '@/i18n'
import type { HelpReleaseEntry } from '@/types/help'

const props = defineProps<{
  release: HelpReleaseEntry
  lang: SiteLang
  initiallyExpanded: boolean
}>()

const expanded = ref(props.initiallyExpanded)
const isEn = computed(() => props.lang === 'en-US')

const summaryText = computed(() =>
  isEn.value
    ? props.release.summaryEn !== ''
      ? props.release.summaryEn
      : props.release.summary
    : props.release.summary !== ''
      ? props.release.summary
      : props.release.summaryEn
)

const notesHtml = computed(() =>
  isEn.value
    ? props.release.notesEn !== ''
      ? props.release.notesEn
      : props.release.notes
    : props.release.notes !== ''
      ? props.release.notes
      : props.release.notesEn
)
</script>

<template>
  <article class="release-card" :class="{ latest: release.latest }">
    <header class="release-header">
      <h3 class="release-tag">{{ release.tag }}</h3>
      <span v-if="release.latest" class="badge">{{ t('download.versions.latestBadge') }}</span>
      <span class="release-date">{{ t('download.versions.released', { date: release.date }) }}</span>
    </header>
    <p class="release-summary">{{ summaryText }}</p>
    <div class="release-actions">
      <button
        type="button"
        class="text-button"
        :aria-expanded="expanded"
        :aria-controls="`release-notes-${release.tag}`"
        @click="expanded = !expanded"
      >
        {{ expanded ? t('download.versions.collapse') : t('download.versions.expand') }}
        <ChevronUp v-if="expanded" :size="16" aria-hidden="true" />
        <ChevronDown v-else :size="16" aria-hidden="true" />
      </button>
      <a :href="release.releaseUrl" target="_blank" rel="noopener noreferrer">
        {{ t('download.versions.releaseLink') }}
        <span class="sr-only">{{ t('a11y.external') }}</span>
        <ExternalLink :size="14" aria-hidden="true" />
      </a>
    </div>
    <div
      v-if="expanded"
      :id="`release-notes-${release.tag}`"
      class="release-notes m3-doc"
      v-html="notesHtml"
    ></div>
    <template v-if="release.assets.length > 0">
      <h4 class="assets-title">{{ t('download.versions.assetsTitle') }}</h4>
      <ul class="asset-list">
        <li v-for="asset in release.assets" :key="asset.name">
          <a
            class="asset-link"
            :href="asset.url"
            target="_blank"
            rel="noopener noreferrer"
            :aria-label="`${t('download.versions.download')} ${asset.name}`"
          >
            <span>{{ asset.name }}</span>
            <span class="chip">
              {{ t('download.versions.download') }}
              <Download :size="12" aria-hidden="true" />
            </span>
            <ExternalLink :size="12" aria-hidden="true" />
            <span class="sr-only">{{ t('a11y.external') }}</span>
          </a>
        </li>
      </ul>
    </template>
  </article>
</template>
