#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""面板界面字体构建（v0.7.1 字体轮）——从上游可变字体裁出随面板自托管的界面字体。

为什么自带字体：此前字体栈里的 Roboto 只是个名字，仓库不带字体文件，各平台实际落到系统
字体（Windows = 微软雅黑），观感陈旧且不一致。Material 的标准搭配是 Roboto（拉丁）+
Noto Sans SC（中文），这里把两者按界面实际用字裁小后随面板下发，不连任何外部字体服务。

产出（frontend/src/assets/fonts/，全部进构建产物）：
  roboto-latin.woff2        Roboto 拉丁：英文、数字、半角标点，字重 400-700
  noto-sans-sc-ui.woff2     Noto Sans SC 界面子集：界面与后端提示文案用到的全部非 ASCII
                            字符 + 基础拉丁与标点，字重 430-700；随 index.html 预加载
  noto-sans-sc-ext-N.woff2  Noto Sans SC 常用汉字余量（GB2312 一级字里界面子集没有的，
                            按字频分片并各自声明 unicode-range，页面出现这些字才加载）
  fonts.css                 上述字体的 @font-face 声明（theme.ts 的字体栈引用这里的家族名）
  ui-corpus.txt             界面子集覆盖的非 ASCII 字符（字体守卫 src/__tests__/fonts.test.ts 用）

中文下限字重取 430 而不是 400：实测 Windows 100% 缩放下 12px/13px 中文，Noto 标准字重的
像素墨量比微软雅黑浅 17%/12%，取 430 只浅 7%/3%，与 Roboto 拉丁（浅 4-8%）正好平衡。

何时重跑：界面或后端新增文案、含 ui-corpus.txt 之外的字时，pnpm test 的字体守卫会失败并列出
缺字，此时执行
    python frontend/scripts/fonts/build-ui-fonts.py
依赖：Python 3.10+、fonttools、brotli（python -m pip install fonttools brotli）。上游字体首次
运行时下载到 ~/.cache/dougong-panel/fonts/ 并按固定哈希校验，之后离线可重跑。
"""
import base64
import hashlib
import io
import os
import re
import shutil
import sys
import tarfile
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FRONTEND = os.path.normpath(os.path.join(HERE, '..', '..'))
ROOT = os.path.normpath(os.path.join(FRONTEND, '..'))
OUT = os.path.join(FRONTEND, 'src', 'assets', 'fonts')
CACHE = os.path.join(os.path.expanduser('~'), '.cache', 'dougong-panel', 'fonts')
NL = chr(10)
NUL = bytes([0])

# ---- 上游来源（版本与哈希全部钉死；换版本必须同步改这里）----
# Noto Sans SC 可变字体：google/fonts 仓库 ofl/notosanssc/NotoSansSC[wght].ttf，内容按 git blob sha1 校验
NOTO_COMMIT = 'a85815a42757630ce188fdad368c2dfc444d4773'
NOTO_BLOB = 'fb0637bafbcd804fe32152370a1225990745b4bc'
NOTO_URLS = [
    'https://api.github.com/repos/google/fonts/git/blobs/' + NOTO_BLOB,
    'https://raw.githubusercontent.com/google/fonts/' + NOTO_COMMIT
    + '/ofl/notosanssc/NotoSansSC%5Bwght%5D.ttf',
]
NOTO_HEADERS = {'Accept': 'application/vnd.github.raw+json'}
# Roboto 可变字体（拉丁子集，fontsource 官方构建）：npm 包，tarball 按 sha512 校验
ROBOTO_VER = '5.3.1'
ROBOTO_SHA512 = 'EwmnbMFAw4WSkTuo6P2UFdOxW5EEN/A2dVMWy1w22/NXbH2yo0opHgaN95lbdKYoGsWBv11LbTesm8oX42DijQ=='
ROBOTO_TARBALL = 'fontsource-variable-roboto-' + ROBOTO_VER + '.tgz'
ROBOTO_URLS = [
    'https://registry.npmjs.org/@fontsource-variable/roboto/-/roboto-' + ROBOTO_VER + '.tgz',
    'https://registry.npmmirror.com/@fontsource-variable/roboto/-/roboto-' + ROBOTO_VER + '.tgz',
]
ROBOTO_MEMBER = 'package/files/roboto-latin-wght-normal.woff2'
UA = {'User-Agent': 'dougong-panel-font-build/1.0'}

# ---- 裁剪口径 ----
NOTO_WGHT = (430, 700)        # 中文：下限 430（见模块说明）
ROBOTO_WGHT = (400, 700)
EXTRA_CHUNKS = 8              # 常用汉字余量分几片懒加载
# 体积上限（字节）：超出即失败——防止有人换回完整字体，或语料统计失手
BUDGET = {
    'roboto': 45 * 1024,
    'noto-ui': 400 * 1024,
    'noto-ext-each': 120 * 1024,
    'noto-ext-total': 900 * 1024,
}

SKIP_DIRS = ('node_modules', '.git', 'dist', 'vendor')


# ---------------- 下载与校验 ----------------

def git_blob_ok(path):
    with open(path, 'rb') as f:
        data = f.read()
    digest = hashlib.sha1(('blob %d' % len(data)).encode('ascii') + NUL + data).hexdigest()
    return digest == NOTO_BLOB


def sha512_ok(expected):
    def check(path):
        with open(path, 'rb') as f:
            data = f.read()
        return base64.b64encode(hashlib.sha512(data).digest()).decode('ascii') == expected
    return check


def fetch(name, urls, check, headers=None):
    """下载到缓存目录并校验；已缓存且校验通过则直接复用。返回本地路径。"""
    path = os.path.join(CACHE, name)
    if os.path.exists(path) and check(path):
        return path
    os.makedirs(CACHE, exist_ok=True)
    errors = []
    for url in urls:
        tmp = path + '.part'
        try:
            req = urllib.request.Request(url, headers=dict(UA, **(headers or {})))
            with urllib.request.urlopen(req, timeout=300) as resp, open(tmp, 'wb') as f:
                shutil.copyfileobj(resp, f)
            if check(tmp):
                os.replace(tmp, path)
                return path
            errors.append(url + '：内容与固定哈希不符')
        except Exception as exc:    # 换下一个地址再试
            errors.append(url + '：' + str(exc))
        finally:
            if os.path.exists(tmp):
                os.remove(tmp)
    raise SystemExit('字体源下载失败：' + NL + NL.join(errors) + NL + '也可以按上面的来源手动放到 ' + path)


# ---------------- 语料 ----------------

def walk_files(base, exts, skip_parts, skip_suffixes):
    found = []
    for folder, dirs, files in os.walk(base):
        dirs[:] = [d for d in dirs if d not in SKIP_DIRS]
        for name in files:
            if not name.endswith(exts):
                continue
            path = os.path.join(folder, name).replace(os.sep, '/')
            if any(part in path for part in skip_parts) or name.endswith(skip_suffixes):
                continue
            found.append(path)
    return sorted(found)


def strip_comments(text):
    """去掉注释再数字：注释里的字不上屏，不该进字体。与 fonts.test.ts 的 stripComments 同口径，
    改这里必须同步改测试。"""
    text = re.sub('/[*].*?[*]/', ' ', text, flags=re.S)
    text = re.sub('(?m)(?:^|(?<=[ (={[,;]))//.*$', ' ', text)
    return re.sub('<!--.*?-->', ' ', text, flags=re.S)


def read_text(path):
    with io.open(path, encoding='utf-8', errors='replace') as f:
        return f.read()


def corpus_files():
    files = walk_files(FRONTEND + '/src', ('.vue', '.ts', '.css', '.html'),
                       ('__tests__', '__test__', '.test.', '.spec.'),
                       ('auto-imports.d.ts', 'components.d.ts'))
    files += walk_files(ROOT + '/backend', ('.go', '.json', '.yaml', '.yml', '.txt'),
                        ('vendor',), ('_test.go',))
    locales = FRONTEND + '/node_modules/naive-ui/es/locales/'
    files += [locales + rel for rel in
              ('common/zhCN.js', 'common/zhCN.mjs', 'date/zhCN.js', 'date/zhCN.mjs')
              if os.path.exists(locales + rel)]
    return files


def is_ignorable(code):
    """零宽字符、方向控制符、变体选择符：不占字形，浏览器直接跳过——不进字体，也不算缺字。"""
    return (0x200B <= code <= 0x200F or 0x202A <= code <= 0x202E
            or 0x2060 <= code <= 0x206F or 0xFE00 <= code <= 0xFE0F
            or code == 0xFEFF or code == 0xFFFD)    # U+FFFD：读到非法 UTF-8 时的替代符


def corpus_chars():
    """界面文案里出现的全部非 ASCII 字符：前端源码 + 后端源码 + Naive UI 中文语言包。"""
    chars = set()
    files = corpus_files()
    for path in files:
        for ch in strip_comments(read_text(path)):
            if ord(ch) > 0x7F and not is_ignorable(ord(ch)):
                chars.add(ch)
    return chars, len(files)


def base_chars(corpus):
    """界面子集的字符集：语料 + ASCII + Latin-1 + 常用标点（Roboto 没加载到时中文这套也能独立成文）。"""
    return corpus | set(chr(c) for c in range(0x20, 0x7F)) | set(chr(c) for c in range(0xA0, 0x100)) \
        | set(chr(c) for c in range(0x2000, 0x2070))


# ---------------- 字体裁剪 ----------------

def subset_font(src, text):
    opts = subset.Options()
    opts.flavor = 'woff2'
    # 只留横排默认会用的排版特性：上游还带全角/半角/比例宽度变体（fwid/hwid/pwid）、竖排
    # （vert/vrt2/vpal/vhal）、palt/halt 等，浏览器默认不开，却会连带约 400 个变体字形进子集
    # （界面子集 310 KB -> 268 KB）。默认渲染结果不变。
    opts.layout_features = ['ccmp', 'locl', 'kern', 'liga', 'clig', 'calt', 'rlig', 'mark', 'mkmk']
    opts.name_IDs = ['*']
    opts.name_legacy = True
    opts.notdef_outline = True
    opts.drop_tables += ['DSIG', 'vhea', 'vmtx']    # 竖排度量表
    font = subset.load_font(src, opts)
    cutter = subset.Subsetter(options=opts)
    cutter.populate(text=text)
    cutter.subset(font)
    return font


def limit_weight(font, lo, hi):
    instancer.instantiateVariableFont(font, {'wght': (lo, hi)}, inplace=True, updateFontNames=False)
    font['OS/2'].usWeightClass = lo


def rename(font, family, ps_name, lo, hi):
    """把默认实例写成 family / Regular。上游可变字体的默认实例是 Thin，工具里会显示成
    「Noto Sans SC Thin」；版权、许可证等记录原样保留。"""
    name = font['name']
    kept = [rec for rec in name.names if rec.nameID not in (1, 2, 3, 4, 6, 16, 17)]
    name.names = []
    values = {1: family, 2: 'Regular', 3: '%s; wght %d-%d' % (ps_name, lo, hi), 4: family,
              6: ps_name, 16: family, 17: 'Regular'}
    for nid, value in sorted(values.items()):
        name.setName(value, nid, 3, 1, 0x409)    # Windows / Unicode / en-US
        name.setName(value, nid, 1, 0, 0)        # Macintosh / Roman / English
    name.names = kept + name.names


def save_woff2(font, filename):
    font.flavor = 'woff2'
    path = os.path.join(OUT, filename)
    font.save(path)
    return os.path.getsize(path)


def codepoint_ranges(chars):
    """把一组字符合并成 unicode-range 写法（连续码位并成一段）。"""
    points = sorted(set(ord(c) for c in chars))
    parts = []
    start = prev = points[0]
    for point in points[1:]:
        if point == prev + 1:
            prev = point
            continue
        parts.append((start, prev))
        start = prev = point
    parts.append((start, prev))
    return ','.join('U+%X' % a if a == b else 'U+%X-%X' % (a, b) for a, b in parts)


def face(family, url, weight, extra=''):
    lines = ['@font-face {',
             '  font-family: "%s";' % family,
             '  font-style: normal;',
             '  font-weight: %d %d;' % weight,
             '  font-display: swap;',
             '  src: url(./%s) format("woff2");' % url]
    if extra:
        lines.append('  unicode-range: %s;' % extra)
    lines.append('}')
    return NL.join(lines) + NL


# ---------------- 主流程 ----------------

def main():
    global subset, instancer, TTFont
    if not _importable('fontTools'):
        raise SystemExit('缺少依赖：先执行 python -m pip install fonttools brotli')
    if not (_importable('brotli') or _importable('brotlicffi')):
        raise SystemExit('缺少依赖 brotli（woff2 压缩用）：先执行 python -m pip install fonttools brotli')
    import fontTools
    from fontTools import subset
    from fontTools.varLib import instancer
    from fontTools.ttLib import TTFont

    started = time.time()
    noto_src = fetch('NotoSansSC-VF.ttf', NOTO_URLS, git_blob_ok, NOTO_HEADERS)
    roboto_tgz = fetch(ROBOTO_TARBALL, ROBOTO_URLS, sha512_ok(ROBOTO_SHA512))
    with tarfile.open(roboto_tgz) as tar:
        roboto_bytes = tar.extractfile(ROBOTO_MEMBER).read()

    corpus, file_count = corpus_chars()
    base = base_chars(corpus)
    os.makedirs(OUT, exist_ok=True)
    for name in os.listdir(OUT):          # 片数变化时不留旧片
        if re.match('noto-sans-sc-ext-[0-9]+[.]woff2$', name):
            os.remove(os.path.join(OUT, name))

    # 中文界面子集
    ui = subset_font(noto_src, ''.join(sorted(base)))
    covered = set(chr(c) for c in ui.getBestCmap() if c > 0x7F)
    limit_weight(ui, *NOTO_WGHT)
    rename(ui, 'Noto Sans SC UI', 'NotoSansSC-UI', *NOTO_WGHT)
    ui_size = save_woff2(ui, 'noto-sans-sc-ui.woff2')
    del ui

    # 常用汉字余量：字频序表里、字体有的、界面子集没覆盖的字，等分成片
    common_path = os.path.join(HERE, 'common-han.txt')
    common = ''.join(line for line in read_text(common_path).split(NL) if line and not line.startswith('#'))
    full_cmap = TTFont(noto_src, lazy=True).getBestCmap()
    extra = [c for c in common if ord(c) in full_cmap and c not in covered]
    chunk_len = -(-len(extra) // EXTRA_CHUNKS)
    chunks = [extra[i:i + chunk_len] for i in range(0, len(extra), chunk_len)]
    ext_sizes = []
    ext_faces = []
    for index, chunk in enumerate(chunks, 1):
        font = subset_font(noto_src, ''.join(chunk))
        limit_weight(font, *NOTO_WGHT)
        rename(font, 'Noto Sans SC Extra', 'NotoSansSC-Extra-%d' % index, *NOTO_WGHT)
        filename = 'noto-sans-sc-ext-%d.woff2' % index
        ext_sizes.append(save_woff2(font, filename))
        ext_faces.append(face('Noto Sans SC Extra', filename, NOTO_WGHT, codepoint_ranges(chunk)))
        del font

    # 拉丁
    roboto = TTFont(io.BytesIO(roboto_bytes))
    limit_weight(roboto, *ROBOTO_WGHT)
    rename(roboto, 'Roboto', 'Roboto-Regular', *ROBOTO_WGHT)
    roboto_size = save_woff2(roboto, 'roboto-latin.woff2')

    # 语料清单 + 样式表
    with io.open(os.path.join(OUT, 'ui-corpus.txt'), 'w', encoding='utf-8', newline='') as f:
        f.write(''.join(sorted(covered)) + NL)

    def kb(size):
        return '%.0f' % (size / 1024.0)

    css = NL.join([
        '/* 面板界面字体——由 frontend/scripts/fonts/build-ui-fonts.py 生成，勿手改。',
        ' * Roboto（拉丁）+ Noto Sans SC（中文）两套可变字体随面板自托管，不连任何外部字体服务：',
        ' *   Roboto              英文、数字、半角标点，字重 %d-%d，%s KB' % (ROBOTO_WGHT + (kb(roboto_size),)),
        ' *   Noto Sans SC UI     界面与后端提示文案用到的全部字，字重 %d-%d，%s KB，随 index.html 预加载'
        % (NOTO_WGHT + (kb(ui_size),)),
        ' *   Noto Sans SC Extra  常用汉字余量，按字频分 %d 片并各自声明 unicode-range，' % len(chunks),
        ' *                       页面出现这些字才加载（用户自己起的中文名等）。',
        ' * 字体栈在 src/theme.ts；界面新增用字后字体守卫（src/__tests__/fonts.test.ts）会提示重跑脚本。',
        ' * 上游：google/fonts ofl/notosanssc（Noto Sans SC）、@fontsource-variable/roboto %s，'
        '均为 SIL OFL 1.1；许可证见同目录 LICENSE-*.txt。' % ROBOTO_VER,
        ' * 构建：fonttools %s，%s。 */' % (fontTools.version, time.strftime('%Y-%m-%d')),
        face('Roboto', 'roboto-latin.woff2', ROBOTO_WGHT).rstrip(NL),
        face('Noto Sans SC UI', 'noto-sans-sc-ui.woff2', NOTO_WGHT).rstrip(NL),
        NL.join(ext_faces).rstrip(NL),
    ]) + NL
    with io.open(os.path.join(OUT, 'fonts.css'), 'w', encoding='utf-8', newline='') as f:
        f.write(css)

    total_extra = sum(ext_sizes)
    print('语料：%d 个文件，非 ASCII 字符 %d 个；界面子集共覆盖 %d 个非 ASCII 字符（含 Latin-1 与常用标点）'
          % (file_count, len(corpus), len(covered)))
    print('roboto-latin.woff2        %7d 字节' % roboto_size)
    print('noto-sans-sc-ui.woff2     %7d 字节' % ui_size)
    for index, size in enumerate(ext_sizes, 1):
        print('noto-sans-sc-ext-%d.woff2   %7d 字节（%d 字）' % (index, size, len(chunks[index - 1])))
    print('合计 %d 字节（首屏预加载 %d 字节），耗时 %.1f 秒'
          % (roboto_size + ui_size + total_extra, roboto_size + ui_size, time.time() - started))

    over = []
    if roboto_size > BUDGET['roboto']:
        over.append('Roboto 超出上限')
    if ui_size > BUDGET['noto-ui']:
        over.append('界面子集超出上限：界面文案是否混入了大段非界面文本？')
    if any(size > BUDGET['noto-ext-each'] for size in ext_sizes) or total_extra > BUDGET['noto-ext-total']:
        over.append('常用汉字余量超出上限')
    if over:
        raise SystemExit('体积超限：' + '；'.join(over))


def _importable(mod):
    try:
        __import__(mod)
        return True
    except ImportError:
        return False


if __name__ == '__main__':
    sys.stdout.reconfigure(encoding='utf-8')
    main()
