/**
 * v0.7 env-mgmt 入口可达性与用户裁决落实测试（源码断言，R6 logEntry.test.ts 先例）——
 * 逐环断言「触发 → 弹层 → Action → 端点」在代码里真实连通：
 *
 *   ① 新版本提示：列表卡片标记仅 upgradeAvailable===true 渲染；title 含「面板不会自动升级」；
 *     envUpgradeCheck = GET /env/env/upgrade-check；store 在 loadList 成功后异步拉取
 *   ② 四类操作二次确认补齐（停止/重启/升级到最新/切换版本）：触发按钮只开弹层，
 *     弹层确认（positive-click）才发写请求；启动无确认（无破坏性）
 *   ③ 切换确认文案据 versions[].relation（W-10）；older 对数据库类加数据格式风险
 *   ④ 保存生效结果（D-25）：failed 不弹成功、常驻警示条 +「重启服务」（二次确认）/
 *     「稍后处理」；applied/skipped 分流文案
 *   ⑤ Docker daemon.json 保存前强确认（W-11）；触发按钮只开弹层
 *   ⑥ 文件过大（tooLarge）：不请求内容、编辑与保存禁用、警示条；提交 >1 MiB 拦截
 *   ⑦ 只读角色：常用配置 NInput/NSwitch 一律 disabled；「保存配置」无改动禁用、只提交改动项
 *   ⑧ 文案卫生：用户可见文案无内部编号、无感叹号堆叠、术语映射
 */
import { describe, expect, it } from 'vitest'
import indexSource from '../index.vue?raw'
import detailSource from '../detail.vue?raw'
import metaSource from '../envMeta.ts?raw'
import apiSource from '@/api/env.ts?raw'
import typesSource from '@/types/env.ts?raw'
import storeSource from '@/stores/env.ts?raw'

/** 模板段（用户可见文案与控件所在）；剥除 HTML 注释 */
function templateOf(src: string): string {
  return src.slice(src.indexOf('<template>')).replace(/<!--[\s\S]*?-->/g, '')
}

const indexTemplate = templateOf(indexSource)
const detailTemplate = templateOf(detailSource)

/** 取源码中某函数体（从 export function 起，到下一个顶层 export function / 结尾） */
function bodyOf(src: string, name: string): string {
  const start = src.indexOf(`export function ${name}(`)
  expect(start, `缺少函数 ${name}`).toBeGreaterThanOrEqual(0)
  const next = src.slice(start + 1).search(/\nexport (async )?function \w+\(/)
  return next === -1 ? src.slice(start) : src.slice(start, start + 1 + next)
}

describe('① 新版本提示（C5：只提示不自动升级）', () => {
  it('envUpgradeCheck = GET /env/env/upgrade-check（无 POST 通道）', () => {
    expect(apiSource).toContain("'/env/env/upgrade-check'")
    expect(bodyOf(apiSource, 'envUpgradeCheck')).not.toContain("method: 'POST'")
  })

  it('卡片标记仅 upgradeAvailable===true 渲染（false/null 不显示、不冒充已是最新）', () => {
    expect(indexSource).toContain('upgradeAvailable !== true) return null')
    expect(indexTemplate).toContain('有新版本可升')
    // title 文案在 upgradeMark（脚本段）：说明目标版本与「不自动升级」
    expect(indexSource).toContain('面板不会自动升级')
    expect(indexTemplate).toContain(':title="upgradeMark(item)?.title"')
  })

  it('store 在 loadList 成功后异步拉取；失败静默（catch 空处理保留旧标记）', () => {
    expect(storeSource).toContain('void loadUpgradeCheck()')
    const fn = storeSource.slice(storeSource.indexOf('async function loadUpgradeCheck'))
    expect(fn).toContain('upgradeInFlight')
    expect(fn).toMatch(/catch \{[\s]*\/\/ 静默/)
  })

  it('类型层：EnvUpgradeCheckItem 三态结论 + EnvVersionListData +latest/upgradeAvailable/note', () => {
    expect(typesSource).toMatch(/export interface EnvUpgradeCheckItem \{[\s\S]*?upgradeAvailable: boolean \| null[\s\S]*?\}/)
    expect(typesSource).toMatch(/export interface EnvVersionListData \{[\s\S]*?upgradeAvailable: boolean \| null[\s\S]*?\}/)
  })
})

describe('② 四类操作二次确认补齐（触发只开弹层，确认才执行）', () => {
  it('停止 / 重启经 NPopconfirm，确认（positive-click）才调 onServiceOp', () => {
    expect(detailTemplate).toContain('确认停止该服务？运行中的服务将被中断。')
    expect(detailTemplate).toContain('确认重启该服务？服务将短暂中断。')
    const stopIdx = detailTemplate.indexOf("onServiceOp('stop')")
    expect(stopIdx).toBeGreaterThan(-1)
    // stop 的执行点在 popconfirm 的 positive-click 上（触发按钮无 @click 直调）
    expect(detailTemplate.slice(0, stopIdx)).toContain('@positive-click')
  })

  it('「升级到最新」经 NPopconfirm（v0.6.0 实况直接执行——本轮补齐）', () => {
    const idx = detailTemplate.indexOf('升级到最新')
    expect(idx).toBeGreaterThan(-1)
    const seg = detailTemplate.slice(Math.max(0, idx - 400), idx)
    expect(seg).toContain('n-popconfirm')
    expect(seg.indexOf('@positive-click')).toBeGreaterThan(seg.indexOf('n-popconfirm') - 1)
    expect(detailTemplate).toContain("{{ t('将把 {name} 升级到仓库最新版，大约几分钟。', { name: item.displayName }) }}")
  })

  it('「切换」经 NPopconfirm 且确认携带目标版本（onInstall(row.version)）', () => {
    expect(detailTemplate).toContain('@positive-click="onInstall(row.version)"')
  })

  it('「启动」保留直接执行（无破坏性不确认）；自启开关即操作（既有口径）', () => {
    expect(detailTemplate).toContain('@click="onServiceOp(\'start\')"')
    expect(detailTemplate).toContain('@update:value="(v: boolean) => onServiceOp(v ? \'enable\' : \'disable\')"')
  })
})

describe('③ 切换确认文案据 versions[].relation（W-10）', () => {
  it('模板按 switchRelationNote(row.relation, envType) 出新旧关系文案', () => {
    expect(detailTemplate).toContain('switchRelationNote(row.relation, envType)')
    expect(detailTemplate).toContain("{{ t('将切换到 {version}，大约几分钟。', { version: row.version }) }}")
  })

  it('meta 层文案：newer/same/older 三态 + older 对数据库类加数据格式风险提示', () => {
    expect(metaSource).toContain("if (relation === 'newer') return t('这一版比当前版本新。')")
    expect(metaSource).toContain("if (relation === 'same') return t('这一版与当前版本相同。')")
    expect(metaSource).toContain('注意：这一版比当前版本旧。')
    expect(metaSource).toContain('降级可能导致数据格式不兼容，请先备份。')
    expect(metaSource).toMatch(/envType === 'mysql' \|\| envType === 'redis' \|\| envType === 'mongodb'/)
  })

  it('类型层 relation 为可空联合（服务端计算，前端不自行推导）', () => {
    expect(typesSource).toMatch(/relation: 'newer' \| 'same' \| 'older' \| null/)
  })
})

describe('④ 保存生效结果（D-25：保存成功与配置生效是两件事）', () => {
  it('failed 不弹任何成功提示；页签顶部常驻警示条 +「重启服务」（NPopconfirm 二次确认）+「稍后处理」', () => {
    // handleApplyResult 函数体（到下一个函数为止）
    const start = detailSource.indexOf('function handleApplyResult')
    const end = detailSource.indexOf('function clearApplyAlert')
    const fn = detailSource.slice(start, end)
    expect(fn).toContain("apply.outcome === 'applied'")
    expect(fn).toContain("apply.outcome === 'skipped'")
    // failed 分支只写警示条状态，不含 message.success
    const failedSeg = fn.slice(fn.indexOf('applyAlert.value = { title:'))
    expect(failedSeg).not.toContain('message.success')
    expect(detailTemplate).toContain('稍后处理')
    expect(detailTemplate).toContain('@positive-click="onApplyRestart"')
    expect(detailTemplate).toContain("{{ t('确认重启 {name}？服务将短暂中断。', { name: item.displayName }) }}")
  })

  it('警示条标题按 action 区分（reload/restart；I-06 订正口径）', () => {
    expect(metaSource).toContain("'配置已保存，但服务未能重新加载'")
    expect(metaSource).toContain("'配置已保存，但服务未能重启'")
    expect(detailTemplate).toContain(':title="applyAlert.title"')
    expect(detailTemplate).toContain('class="apply-alert"')
    expect(detailSource).toContain('reason: apply.reason')
  })

  it('「重启服务」复用 envServiceOp restart（不新增接口）', () => {
    const fn = detailSource.slice(detailSource.indexOf('async function onApplyRestart'))
    expect(fn).toContain("envServiceOp('restart'")
  })

  it('applied/skipped 文案落位（按 reload/restart 区分；skipped 说明服务端原因）', () => {
    expect(metaSource).toContain("'已保存，服务已重新加载'")
    expect(metaSource).toContain("'已保存，服务已重启'")
    expect(metaSource).toContain("t('已保存。{reason}', { reason })")
  })

  it('响应类型带 apply（EnvApplyResult：outcome/action/reason/unit）', () => {
    expect(typesSource).toMatch(/export interface EnvApplyResult \{[\s\S]*?outcome: 'applied' \| 'failed' \| 'skipped'[\s\S]*?action: 'reload' \| 'restart' \| null[\s\S]*?\}/)
    expect(typesSource).toMatch(/export interface EnvSaveConfigFileData \{[\s\S]*?apply: EnvApplyResult[\s\S]*?\}/)
    expect(typesSource).toMatch(/export interface EnvSaveSettingsData \{[\s\S]*?apply: EnvApplyResult[\s\S]*?\}/)
  })
})

describe('⑤ Docker daemon.json 保存前强确认（W-11）', () => {
  it('「保存文件」触发按钮只开弹层（requestSaveFile 对 docker 先开确认，不越过弹层直接保存）', () => {
    const fn = detailSource.slice(detailSource.indexOf('function requestSaveFile'))
    expect(fn).toContain("envType.value === 'docker'")
    expect(fn).toContain('dockerConfirmShow.value = true')
    // docker 分支在直接保存之前拦截（docker 检查位于 void doSaveFile() 之前）
    expect(fn.indexOf("envType.value === 'docker'")).toBeLessThan(fn.indexOf('void doSaveFile()'))
    expect(detailTemplate).toContain('@click="requestSaveFile"')
  })

  it('强确认弹层写明中断后果（live-restore 例外）；「确认保存」是唯一执行点', () => {
    expect(detailTemplate).toContain('保存后会自动重启 Docker，正在运行的容器会中断（除非已启用 live-restore）。')
    expect(detailTemplate).toContain('@click="onDockerConfirm"')
    const fn = detailSource.slice(detailSource.indexOf('function onDockerConfirm'))
    expect(fn).toContain('doSaveFile()')
  })
})

describe('⑥ 文件过大（D-26：tooLarge / 1 MB 上限）', () => {
  it('tooLarge 不请求内容（loadFile 早退）、编辑与保存禁用、警示条说明', () => {
    const fn = detailSource.slice(detailSource.indexOf('async function loadFile'))
    expect(fn).toContain('meta.tooLarge === true')
    expect(detailTemplate).toContain('文件大小超过读取上限 1 MB，无法在面板中打开')
    expect(detailTemplate).toContain('请在服务器上直接查看和修改。')
    expect(detailTemplate).toContain('selectedFile?.exists !== true || fileTooLarge')
    expect(detailTemplate).toMatch(/:disabled="!authStore.isAdmin \|\| selectedFile\?\.exists !== true \|\| fileTooLarge"/)
  })

  it('提交内容超上限不发请求并提示（服务端 AUTH_012 field=content 兜底）', () => {
    const fn = detailSource.slice(detailSource.indexOf('function requestSaveFile'))
    expect(fn).toContain('contentByteLength(fileContent.value) > ENV_CONFIG_FILE_MAX_BYTES')
    expect(fn).toContain('内容超过 1 MB 上限，无法保存')
  })

  it('类型层 configFiles[] +sizeBytes/tooLarge（additive）', () => {
    expect(typesSource).toMatch(/export interface EnvConfigFileView \{[\s\S]*?sizeBytes: number \| null[\s\S]*?tooLarge: boolean[\s\S]*?\}/)
  })
})

describe('⑦ 只读角色与脏检查（用户裁决 c/d）', () => {
  it('常用配置 NInput / NSwitch 一律 disabled（readonly——不只是没有保存按钮）', () => {
    expect(detailTemplate).toMatch(/n-switch[\s\S]{0,220}:disabled="!authStore.isAdmin"/)
    expect(detailTemplate).toMatch(/n-input[\s\S]{0,220}:disabled="!authStore.isAdmin"[\s\S]{0,120}:placeholder/)
    const foot = detailTemplate.indexOf('保存配置')
    expect(foot).toBeGreaterThan(-1)
    // 保存按钮仅 admin 区渲染（v-if="authStore.isAdmin" 的 foot 容器）
    expect(detailTemplate).toContain('v-if="authStore.isAdmin" class="sheet-foot"')
  })

  it('「保存配置」只提交改动过的项：无改动禁用不发请求；基线=服务端回读值', () => {
    expect(detailTemplate).toContain(':disabled="settingsChanged.length === 0"')
    const save = detailSource.slice(detailSource.indexOf('async function onSaveSettings'))
    expect(save).toContain('Object.fromEntries(settingsChanged.value)')
    expect(save).toContain('if (Object.keys(values).length === 0) return')
    expect(detailSource).toContain('settingsBaseline.value = { ...next }')
  })
})

describe('⑧ 文案卫生（ER-04：人话、无内部编号、无感叹号堆叠）', () => {
  it('用户可见模板段无错误码字样、无感叹号、无 emoji、无内部术语', () => {
    for (const [name, tpl] of [['index', indexTemplate], ['detail', detailTemplate]] as const) {
      expect(tpl.match(/[ENV]_\d{3}/g), name).toBeNull()
      expect(tpl.includes('！'), name).toBe(false)
      expect(tpl.includes('🎉') || tpl.includes('✨'), name).toBe(false)
      expect(tpl.includes('Journal'), name).toBe(false)
    }
    // 关系文案直说结果，不带「幂等」「在途」等内部术语
    expect(detailTemplate.includes('幂等')).toBe(false)
  })

  it('index 卡片标记 title 说明含目标版本与「面板不会自动升级」', () => {
    expect(indexSource).toContain('仓库有更新的版本')
    expect(indexSource).toContain('到「设置」的「版本」栏可升级')
  })
})
