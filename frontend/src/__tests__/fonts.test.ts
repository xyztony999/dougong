/**
 * 界面字体守卫（字体轮，v0.7.1，2026-12-09）——源码断言 + 文件读取，沿全仓先例不引 DOM 库。
 *
 * 守住四件事（visual-theme-control-room-2026-12-09.md §2.1）：
 *   ① 自托管：@font-face 只出现在 src/assets/fonts/fonts.css，且不引用任何外部地址；
 *      引用的字体文件都在、确实是 woff2。
 *   ② 字体栈：Roboto → Noto Sans SC UI → Noto Sans SC Extra → 系统 CJK 兜底；等宽栈里
 *      中文同样落 Noto；明暗两套同一字体栈。
 *   ③ 体积与加载：各文件不超上限（防止换回完整字体）；index.html 预加载首屏两套；
 *      main.ts 在挂载前等字体到位。
 *   ④ 覆盖：界面文案（前端源码 + 后端源码 + Naive UI 中文语言包）里的非 ASCII 字符都在
 *      界面子集里。新增文案含子集外的字时这里会失败，按提示重跑构建脚本即可。
 */
import { existsSync, readFileSync, readdirSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { DG_FONT_VARS, FONT_FAMILY_MONO, darkThemeOverrides, lightThemeOverrides } from '@/theme'

const SRC = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const ROOT = path.resolve(SRC, '..', '..')
const FONT_DIR = path.join(SRC, 'assets', 'fonts')
const BUILD_SCRIPT = path.join(SRC, '..', 'scripts', 'fonts', 'build-ui-fonts.py')
const REBUILD = 'python frontend/scripts/fonts/build-ui-fonts.py'

interface Face {
  family: string
  weight: string
  display: string
  file: string
  range: string
}

function parseFaces(css: string): Face[] {
  return [...css.matchAll(/@font-face\s*\{([^}]*)\}/g)].map((m) => {
    const body = m[1]
    const pick = (re: RegExp): string => body.match(re)?.[1]?.trim() ?? ''
    return {
      family: pick(/font-family:\s*"?([^";]+)"?;/),
      weight: pick(/font-weight:\s*([^;]+);/),
      display: pick(/font-display:\s*([^;]+);/),
      file: pick(/src:\s*url\(([^)]+)\)/),
      range: pick(/unicode-range:\s*([^;]+);/)
    }
  })
}

const fontCss = readFileSync(path.join(FONT_DIR, 'fonts.css'), 'utf8')
const faces = parseFaces(fontCss)

/** 仓库里会上屏的源码（测试文件与自动生成的声明文件不上屏，不算） */
function walk(dir: string, exts: string[], skipParts: string[], skipSuffixes: string[]): string[] {
  const out: string[] = []
  const visit = (current: string): void => {
    for (const entry of readdirSync(current, { withFileTypes: true })) {
      const full = path.join(current, entry.name)
      if (entry.isDirectory()) {
        if (!['node_modules', '.git', 'dist', 'vendor'].includes(entry.name)) visit(full)
      } else if (entry.isFile() && exts.some((ext) => entry.name.endsWith(ext))) {
        out.push(full)
      }
    }
  }
  visit(dir)
  return out.filter((file) => {
    const posix = file.split(path.sep).join('/')
    return !skipParts.some((part) => posix.includes(part)) && !skipSuffixes.some((s) => posix.endsWith(s))
  })
}

/** 去掉注释再数字：注释里的字不上屏，不该进字体。与 build-ui-fonts.py 的 strip_comments 同口径。 */
function stripComments(text: string): string {
  return text
    .replace(/\/\*[\s\S]*?\*\//g, ' ')
    .replace(/(?:^|(?<=[ (={[,;]))\/\/.*$/gm, ' ')
    .replace(/<!--[\s\S]*?-->/g, ' ')
}

/** 零宽字符、方向控制符、变体选择符：不占字形，浏览器直接跳过——不进字体，也不算缺字。 */
function isIgnorable(code: number): boolean {
  return (
    (code >= 0x200b && code <= 0x200f) ||
    (code >= 0x202a && code <= 0x202e) ||
    (code >= 0x2060 && code <= 0x206f) ||
    (code >= 0xfe00 && code <= 0xfe0f) ||
    code === 0xfeff ||
    code === 0xfffd
  )
}

function requiredChars(): Set<string> {
  const files = [
    ...walk(SRC, ['.vue', '.ts', '.css', '.html'], ['__tests__', '__test__', '.test.', '.spec.'], [
      'auto-imports.d.ts',
      'components.d.ts'
    ]),
    ...walk(path.join(ROOT, 'backend'), ['.go', '.json', '.yaml', '.yml', '.txt'], ['vendor'], ['_test.go'])
  ]
  const locales = path.join(SRC, '..', 'node_modules', 'naive-ui', 'es', 'locales')
  for (const rel of ['common/zhCN.js', 'common/zhCN.mjs', 'date/zhCN.js', 'date/zhCN.mjs']) {
    const full = path.join(locales, rel)
    if (existsSync(full)) files.push(full)
  }
  const chars = new Set<string>()
  for (const file of files) {
    for (const ch of stripComments(readFileSync(file, 'utf8'))) {
      const code = ch.codePointAt(0) ?? 0
      if (code > 0x7f && !isIgnorable(code)) chars.add(ch)
    }
  }
  return chars
}

describe('① 自托管：@font-face 只在 fonts.css，引用的字体文件都在', () => {
  it('每个 @font-face 都是同目录 woff2、swap 展示；样式表不含外部地址', () => {
    expect(faces.length).toBeGreaterThanOrEqual(3)
    for (const face of faces) {
      expect(face.file, `${face.family} 的 src`).toMatch(/^\.\/[a-z0-9.-]+\.woff2$/)
      expect(face.display, `${face.family} 的 font-display`).toBe('swap')
      const fullPath = path.join(FONT_DIR, face.file.slice(2))
      expect(existsSync(fullPath), `缺字体文件 ${face.file}`).toBe(true)
      expect(readFileSync(fullPath).subarray(0, 4).toString('latin1'), `${face.file} 不是 woff2`).toBe('wOF2')
    }
    expect(fontCss).not.toMatch(/https?:\/\//)
  })

  it('其余源码不再声明 @font-face，也不连任何字体服务', () => {
    const files = walk(
      SRC,
      ['.vue', '.ts', '.css'],
      ['__tests__', '__test__', '.test.', '.spec.', 'assets/fonts/fonts.css'],
      []
    )
    files.push(path.resolve(SRC, '..', 'index.html'))
    for (const file of files) {
      const text = readFileSync(file, 'utf8')
      expect(text, path.relative(ROOT, file)).not.toMatch(
        /@font-face\s*\{|fonts\.googleapis|fonts\.gstatic|gstatic\.com|use\.typekit\.net/
      )
    }
  })
})

describe('② 字体栈：Roboto → Noto 界面子集 → 常用字余量 → 系统 CJK 兜底', () => {
  it('明暗两套同一字体栈，前三个家族即 fonts.css 里的三个家族', () => {
    const sans = lightThemeOverrides.common!.fontFamily!
    expect(sans.startsWith('Roboto, "Noto Sans SC UI", "Noto Sans SC Extra", ')).toBe(true)
    expect(darkThemeOverrides.common!.fontFamily).toBe(sans)
    // 兜底栈保留：字体没加载到、或两套子集都没有的字，逐字回退到系统中文字体
    for (const fallback of ['"PingFang SC"', '"Hiragino Sans GB"', '"Microsoft YaHei"']) {
      expect(sans).toContain(fallback)
    }
    const declared = new Set(faces.map((face) => face.family))
    expect([...declared].sort()).toEqual(['Noto Sans SC Extra', 'Noto Sans SC UI', 'Roboto'])
  })

  it('等宽栈：不带连字的等宽字体在前，中文同样落 Noto；明暗同一套，并以 --dg-font-mono 令牌下发', () => {
    const mono = lightThemeOverrides.common!.fontFamilyMono!
    expect(mono).toBe(FONT_FAMILY_MONO)
    expect(darkThemeOverrides.common!.fontFamilyMono).toBe(mono)
    expect(DG_FONT_VARS['--dg-font-mono']).toBe(mono)
    // 配置和日志里的 != => 要按原样显示：Cascadia Mono / Menlo / Consolas 排在前面，
    // 带连字的 JetBrains Mono、Cascadia Code 不进栈
    expect(mono.indexOf('"Cascadia Mono"')).toBeGreaterThan(0)
    expect(mono.indexOf('"Cascadia Mono"')).toBeLessThan(mono.indexOf('Menlo'))
    expect(mono.indexOf('Menlo')).toBeLessThan(mono.indexOf('Consolas'))
    expect(mono).not.toMatch(/JetBrains|Cascadia Code/)
    // 中文排在系统等宽字体之后、通用族之前
    const ui = mono.indexOf('"Noto Sans SC UI"')
    const extra = mono.indexOf('"Noto Sans SC Extra"')
    const generic = mono.lastIndexOf('monospace')
    expect(ui).toBeGreaterThan(mono.indexOf('Consolas'))
    expect(extra).toBeGreaterThan(ui)
    expect(generic).toBeGreaterThan(extra)
  })

  it('视图层不再各写各的等宽字体栈：一律 var(--dg-font-mono)；终端取同一条栈', () => {
    const allowed = [/var\(--dg-font-mono\)/, /font-family:\s*inherit/, /fontFamily:\s*FONT_FAMILY_MONO/]
    for (const dir of ['views', 'components', 'layouts']) {
      for (const file of walk(path.join(SRC, dir), ['.vue', '.ts', '.css'], ['__tests__', '__test__', '.test.', '.spec.'], [])) {
        readFileSync(file, 'utf8')
          .split('\n')
          .forEach((line, index) => {
            if (!/font-?[fF]amily\s*:/.test(line)) return
            expect(allowed.some((re) => re.test(line)), `${path.relative(ROOT, file)}:${index + 1} ${line.trim()}`).toBe(true)
          })
      }
    }
    // App.vue 把字体令牌（等宽 + 按主题的标题字体）与颜色令牌一起写到根元素
    const appSource = readFileSync(path.join(SRC, 'App.vue'), 'utf8')
    expect(appSource).toContain('...vars')
    expect(appSource).toContain('...DG_FONT_VARS')
    expect(appSource).toContain("'--dg-font-heading': DG_HEADING_FONTS[palette]")
  })
})

describe('③ 体积与加载', () => {
  const sizeOf = (file: string): number => statSync(path.join(FONT_DIR, file.slice(2))).size

  it('各文件在上限内（防止换回完整字体）', () => {
    const byFamily = (family: string) => faces.filter((face) => face.family === family)
    const roboto = byFamily('Roboto')
    const ui = byFamily('Noto Sans SC UI')
    const extra = byFamily('Noto Sans SC Extra')
    expect(roboto).toHaveLength(1)
    expect(ui).toHaveLength(1)
    expect(extra.length).toBeGreaterThanOrEqual(2)
    expect(sizeOf(roboto[0].file), 'Roboto').toBeLessThanOrEqual(45 * 1024)
    expect(sizeOf(ui[0].file), '界面子集').toBeLessThanOrEqual(400 * 1024)
    expect(ui[0].range, '界面子集不设 unicode-range：始终加载').toBe('')
    expect(ui[0].weight, '中文下限字重 430（规格 §2.1）').toBe('430 700')
    let total = 0
    for (const face of extra) {
      expect(face.range, '余量片必须声明 unicode-range 才是懒加载').toMatch(/^U\+[0-9A-F]/)
      expect(face.weight).toBe('430 700')
      const size = sizeOf(face.file)
      expect(size, face.file).toBeLessThanOrEqual(120 * 1024)
      total += size
    }
    expect(total, '余量片合计').toBeLessThanOrEqual(900 * 1024)
  })

  it('index.html 预加载首屏两套；main.ts 引入 fonts.css 并在挂载前等字体', () => {
    const html = readFileSync(path.resolve(SRC, '..', 'index.html'), 'utf8')
    expect(html.match(/rel="preload"/g)).toHaveLength(2)
    for (const name of ['roboto-latin.woff2', 'noto-sans-sc-ui.woff2']) {
      expect(html).toContain(`href="./src/assets/fonts/${name}" as="font" type="font/woff2" crossorigin`)
    }
    const main = readFileSync(path.join(SRC, 'main.ts'), 'utf8')
    expect(main).toContain("import './assets/fonts/fonts.css'")
    expect(main.indexOf("app.mount('#app')")).toBeGreaterThan(main.indexOf('waitUiFonts().then('))
  })
})

describe('④ 覆盖：界面文案用到的非 ASCII 字符都在界面子集里', () => {
  it('构建脚本与本测试的取字口径一致（注释正则、文件范围两处都改才算改口径）', () => {
    const script = readFileSync(BUILD_SCRIPT, 'utf8')
    for (const pattern of ["'/[*].*?[*]/'", "'(?m)(?:^|(?<=[ (={[,;]))//.*$'", "'<!--.*?-->'"]) {
      expect(script, `构建脚本里的取字正则被改了：${pattern}`).toContain(pattern)
    }
    for (const rule of [
      "('.vue', '.ts', '.css', '.html')",
      "('__tests__', '__test__', '.test.', '.spec.')",
      "('.go', '.json', '.yaml', '.yml', '.txt')",
      "('common/zhCN.js', 'common/zhCN.mjs', 'date/zhCN.js', 'date/zhCN.mjs')",
      '0xFE00 <= code <= 0xFE0F'
    ]) {
      expect(script, `构建脚本里的取字范围被改了：${rule}`).toContain(rule)
    }
  })

  it('没有缺字', () => {
    const covered = new Set([...readFileSync(path.join(FONT_DIR, 'ui-corpus.txt'), 'utf8')])
    const missing = [...requiredChars()].filter((ch) => !covered.has(ch)).sort()
    expect(
      missing,
      `界面文案里有界面字体子集没有的字（上屏会回退到系统字体）：${missing.join('')}。重跑 ${REBUILD} 重新生成后提交。`
    ).toEqual([])
  })
})
