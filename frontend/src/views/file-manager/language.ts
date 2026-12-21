/**
 * Monaco 语言映射（编辑页与版本只读预览共用）：
 * 按扩展名映射局部清单，未识别 → plaintext（PageSpec 第 5 节诚实声明）。
 */

const LANGUAGE_MAP: ReadonlyArray<readonly [string, string]> = [
  ['.ts', 'typescript'],
  ['.js', 'javascript'],
  ['.mjs', 'javascript'],
  ['.go', 'go'],
  ['.py', 'python'],
  ['.sh', 'shell'],
  ['.md', 'markdown'],
  ['.json', 'json'],
  ['.yaml', 'yaml'],
  ['.yml', 'yaml'],
  ['.conf', 'ini'],
  ['.ini', 'ini'],
  ['.sql', 'sql'],
  ['.css', 'css'],
  ['.html', 'html'],
  ['.xml', 'xml'],
  ['.c', 'c'],
  ['.h', 'c'],
  ['.cpp', 'cpp'],
  ['.java', 'java'],
  ['.rs', 'rust']
]

export function languageOf(path: string): string {
  const lower = path.toLowerCase()
  for (const [ext, lang] of LANGUAGE_MAP) {
    if (lower.endsWith(ext)) return lang
  }
  return 'plaintext'
}
