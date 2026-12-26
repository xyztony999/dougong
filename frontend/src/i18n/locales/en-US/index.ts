/**
 * en-US 英文分组字典合并入口。
 * 每个分组文件 default export `Record<string, string>`：键 = 中文原文，值 = 英文。
 * 分组对应模块见 ../../README.md。
 */
import core from './core'
import panelAuth from './panel-auth'
import siteMgmt from './site-mgmt'
import databaseMgmt from './database-mgmt'
import misc from './misc'
import monitor from './monitor'
import fileCron from './file-cron'
import dockerEnv from './docker-env'
import firewallApp from './firewall-app'
import migration from './migration'
import security from './security'

/** 分组名 → 字典（合并/冲突检测时用来报告来源分组） */
export const DICTIONARY_GROUPS: Readonly<Record<string, Readonly<Record<string, string>>>> = {
  core,
  'panel-auth': panelAuth,
  'site-mgmt': siteMgmt,
  'database-mgmt': databaseMgmt,
  misc,
  monitor,
  'file-cron': fileCron,
  'docker-env': dockerEnv,
  'firewall-app': firewallApp,
  migration,
  security
}

export interface DictionaryConflict {
  /** 重复的词条键（中文原文） */
  key: string
  /** 出现该键的分组名 */
  groups: string[]
  /** 各分组给出的英文值（同序） */
  values: string[]
}

/**
 * 冲突检测 helper：同一中文键出现在多个分组、且英文值不一致时报告。
 * （值完全一致的重复键不算冲突，合并时去重即可。）
 */
export function detectDictionaryConflicts(
  groups: Readonly<Record<string, Readonly<Record<string, string>>>>
): DictionaryConflict[] {
  const seen = new Map<string, { groups: string[]; values: string[] }>()
  for (const [group, dict] of Object.entries(groups)) {
    for (const [key, value] of Object.entries(dict)) {
      const hit = seen.get(key)
      if (hit === undefined) {
        seen.set(key, { groups: [group], values: [value] })
      } else {
        hit.groups.push(group)
        hit.values.push(value)
      }
    }
  }
  const conflicts: DictionaryConflict[] = []
  for (const [key, hit] of seen) {
    if (hit.groups.length > 1 && new Set(hit.values).size > 1) {
      conflicts.push({ key, groups: hit.groups, values: hit.values })
    }
  }
  return conflicts
}

/** 合并分组字典（按分组顺序，先出现者生效；冲突由 detectDictionaryConflicts 报告） */
export function mergeDictionaries(
  groups: Readonly<Record<string, Readonly<Record<string, string>>>>
): Record<string, string> {
  const out: Record<string, string> = {}
  for (const [group, dict] of Object.entries(groups)) {
    for (const [key, value] of Object.entries(dict)) {
      if (Object.prototype.hasOwnProperty.call(out, key)) {
        if (out[key] !== value) {
          console.warn(
            `[i18n] 词条冲突：${JSON.stringify(key)}（分组 ${group} 与更早分组译文不一致，保留先出现的译文）`
          )
        }
        continue
      }
      out[key] = value
    }
  }
  return out
}

/** 合并后的英文总字典（键 = 中文原文） */
export const EN_US_DICT: Readonly<Record<string, string>> = mergeDictionaries(DICTIONARY_GROUPS)
