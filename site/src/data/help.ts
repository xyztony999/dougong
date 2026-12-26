/**
 * 官网帮助数据入口（help-frontend-contract §2 / §4.1）：
 * 全部来自构建期生成的 `site/src/generated/help/*.json`（不入库）；零 fetch / 零 XHR。
 */
import type {
  HelpDocs,
  HelpDownloadGuide,
  HelpErrorCodeCatalog,
  HelpLang,
  HelpMeta,
  HelpNav,
  HelpSearchIndex,
  HelpVersionManifest
} from '../types/help'
import metaJson from '../generated/help/meta.json'
import navZhJson from '../generated/help/nav.zh-CN.json'
import navEnJson from '../generated/help/nav.en-US.json'
import docsZhJson from '../generated/help/docs.zh-CN.json'
import docsEnJson from '../generated/help/docs.en-US.json'
import errorsJson from '../generated/help/errors.json'
import searchZhJson from '../generated/help/search.zh-CN.json'
import searchEnJson from '../generated/help/search.en-US.json'
import versionsJson from '../generated/help/versions.json'
import downloadGuideJson from '../generated/help/download-guide.json'

export const helpMeta = metaJson as unknown as HelpMeta

export const helpNav: Record<HelpLang, HelpNav> = {
  'zh-CN': navZhJson as unknown as HelpNav,
  'en-US': navEnJson as unknown as HelpNav
}

export const helpDocs: Record<HelpLang, HelpDocs> = {
  'zh-CN': docsZhJson as unknown as HelpDocs,
  'en-US': docsEnJson as unknown as HelpDocs
}

export const helpErrors = errorsJson as unknown as HelpErrorCodeCatalog

export const helpSearch: Record<HelpLang, HelpSearchIndex> = {
  'zh-CN': searchZhJson as unknown as HelpSearchIndex,
  'en-US': searchEnJson as unknown as HelpSearchIndex
}

export const helpVersions = versionsJson as unknown as HelpVersionManifest
export const helpDownloadGuide = downloadGuideJson as unknown as HelpDownloadGuide
