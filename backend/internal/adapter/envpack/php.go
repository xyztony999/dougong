package envpack

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// v1.11 PHP 多版本并存（api-env-mgmt.md v1.11 §4.1.5 EnvPackGateway 扩展，
// D-33~D-35）：已装版本集合 / 版本内包清单 / sury 源代配。全部命令字面量
// 参数数组（R-08）；只读探测沿 30s 超时；os-release 判定 / 文件写入 / HTTP
// 下载均经 Gateway 注入点（测试零实况依赖）。

// sury 源常量（api-env-mgmt.md §3.4 SURY_*；模板编译期内置）。
const (
	// SuryListPath sury 源文件落位。
	SuryListPath = "/etc/apt/sources.list.d/dougong-php.list"
	// SuryKeyringPath sury 公钥落位（signed-by 引用）。
	SuryKeyringPath = "/usr/share/keyrings/sury-php.asc"
	// SuryRepoURL sury 仓库地址前缀（后接 debian/ubuntu codename main）。
	SuryRepoURL = "https://packages.sury.org/php/"
	// SuryKeyURL sury 仓库公钥下载地址。
	SuryKeyURL = "https://packages.sury.org/php/apt.gpg"
)

// phpQueryTimeout 只读探测超时（沿 QUERY_TIMEOUT=30s）。
const phpQueryTimeout = 30 * time.Second

var (
	phpVersionedFpmRe = regexp.MustCompile(`^php([0-9]+\.[0-9]+)-fpm$`)
	phpVersionRe      = regexp.MustCompile(`^[0-9]+\.[0-9]+$`)
	phpMajorMinorRe   = regexp.MustCompile(`^([0-9]+\.[0-9]+)`)
)

// PHPVersionFact 表示一个已装 PHP-FPM 版本（Version=X.Y，PackageVersion=包版本）。
type PHPVersionFact struct {
	Version        string
	PackageVersion string
}

// PhpVersionFact 是契约文档命名（api-env-mgmt.md §4.1.5）的类型别名。
type PhpVersionFact = PHPVersionFact

// OSReleaseInfo 读取并解析 /etc/os-release（id / codename / versionID；
// 供服务层判定 PHP 发行版支持矩阵与 sury 源）。
func (g *Gateway) OSReleaseInfo(ctx context.Context) (id, codename, versionID string, err error) {
	_ = ctx
	rel, err := g.readOSRelease()
	if err != nil {
		return "", "", "", err
	}
	return rel.ID, rel.Codename, rel.VersionID, nil
}

// ListPhpVersions 已装 PHP-FPM 版本集合（D-33 ②；R-08 参数数组）。
// apt：dpkg-query -W -f='${Package}|${Status}|${Version}\n' 'php[0-9]*.[0-9]*-fpm'
// 只留已装两态；rpm：rpm -q --qf '%{VERSION}' php-fpm 取主次版本。
func (g *Gateway) ListPhpVersions(ctx context.Context, family string) ([]PHPVersionFact, error) {
	if family == "" {
		return nil, fmt.Errorf("envpack: channel unavailable")
	}
	cctx, cancel := context.WithTimeout(ctx, phpQueryTimeout)
	defer cancel()
	if family == "apt" {
		out, err := g.runCmd(cctx, map[string]string{"LC_ALL": "C"}, "dpkg-query",
			[]string{"-W", "-f=${Package}|${Status}|${Version}\\n", "php[0-9]*.[0-9]*-fpm"})
		if err != nil {
			if strings.Contains(out, "no packages found matching") {
				return []PHPVersionFact{}, nil
			}
			return nil, cmdErr("envpack: dpkg-query php versions", out, err)
		}
		return parsePhpVersionFactsApt(out), nil
	}
	out, err := g.runCmd(cctx, map[string]string{"LC_ALL": "C"}, "rpm",
		[]string{"-q", "--qf", "%{VERSION}", "php-fpm"})
	if err != nil {
		if strings.Contains(strings.ToLower(out), "not installed") {
			return []PHPVersionFact{}, nil
		}
		if code, ok := exitCodeOf(err); ok && code == 1 && strings.TrimSpace(out) == "" {
			return []PHPVersionFact{}, nil
		}
		return nil, cmdErr("envpack: rpm php-fpm", out, err)
	}
	facts := parsePhpVersionFactsRpm(out)
	return facts, nil
}

func parsePhpVersionFactsApt(out string) []PHPVersionFact {
	seen := map[string]bool{}
	outFacts := []PHPVersionFact{}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.Split(strings.TrimSpace(line), "|")
		if len(parts) != 3 {
			continue
		}
		status := strings.TrimSpace(parts[1])
		if status != "install ok installed" && status != "hold ok installed" {
			continue
		}
		m := phpVersionedFpmRe.FindStringSubmatch(strings.TrimSpace(parts[0]))
		if m == nil || seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		outFacts = append(outFacts, PHPVersionFact{
			Version: m[1], PackageVersion: strings.TrimSpace(parts[2]),
		})
	}
	sort.Slice(outFacts, func(i, j int) bool { return comparePHPVersion(outFacts[i].Version, outFacts[j].Version) < 0 })
	return outFacts
}

func parsePhpVersionFactsRpm(out string) []PHPVersionFact {
	v := strings.TrimSpace(out)
	if v == "" {
		return []PHPVersionFact{}
	}
	m := phpMajorMinorRe.FindStringSubmatch(v)
	if m == nil {
		return []PHPVersionFact{}
	}
	return []PHPVersionFact{{Version: m[1], PackageVersion: v}}
}

// comparePHPVersion 比较 X.Y 版本（数值比较；非数字按字符串）。
func comparePHPVersion(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var av, bv int
		if i < len(as) {
			av = atoiSafe(as[i])
		}
		if i < len(bs) {
			bv = atoiSafe(bs[i])
		}
		if av < bv {
			return -1
		}
		if av > bv {
			return 1
		}
	}
	return strings.Compare(a, b)
}

func atoiSafe(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}

// ListPhpVersionPackages 该版本全部已装包名 php{X.Y}-*（D-35 ⑤；卸载显式
// 枚举用；包名前逐一由服务层过 distro 白名单；rpm 无版本段仅返回 php-fpm）。
func (g *Gateway) ListPhpVersionPackages(ctx context.Context, family, phpVersion string) ([]string, error) {
	if family == "" {
		return nil, fmt.Errorf("envpack: channel unavailable")
	}
	if !phpVersionRe.MatchString(phpVersion) {
		return nil, fmt.Errorf("envpack: invalid php version %q", phpVersion)
	}
	cctx, cancel := context.WithTimeout(ctx, phpQueryTimeout)
	defer cancel()
	if family == "apt" {
		pattern := "php" + phpVersion + "-*"
		out, err := g.runCmd(cctx, map[string]string{"LC_ALL": "C"}, "dpkg-query",
			[]string{"-W", "-f=${Package}|${Status}|${Version}\\n", pattern})
		if err != nil {
			if strings.Contains(out, "no packages found matching") {
				return []string{}, nil
			}
			return nil, cmdErr("envpack: dpkg-query php version packages", out, err)
		}
		prefix := "php" + phpVersion + "-"
		seen := map[string]bool{}
		pkgs := []string{}
		for _, line := range strings.Split(out, "\n") {
			parts := strings.Split(strings.TrimSpace(line), "|")
			if len(parts) != 3 {
				continue
			}
			status := strings.TrimSpace(parts[1])
			if status != "install ok installed" && status != "hold ok installed" {
				continue
			}
			name := strings.TrimSpace(parts[0])
			if !strings.HasPrefix(name, prefix) || seen[name] {
				continue
			}
			seen[name] = true
			pkgs = append(pkgs, name)
		}
		sort.Strings(pkgs)
		return pkgs, nil
	}
	out, err := g.runCmd(cctx, map[string]string{"LC_ALL": "C"}, "rpm", []string{"-q", "php-fpm"})
	if err != nil {
		if strings.Contains(strings.ToLower(out), "not installed") {
			return []string{}, nil
		}
		if code, ok := exitCodeOf(err); ok && code == 1 {
			return []string{}, nil
		}
		return nil, cmdErr("envpack: rpm -q php-fpm", out, err)
	}
	return []string{"php-fpm"}, nil
}

// EnsureSuryRepo sury 源代配（D-34，D-06 同构）：写 SURY_LIST_PATH + HTTPS
// 下载公钥落 SURY_KEYRING_PATH（PGP armored 头校验）；已存在且内容一致
// changed=false；矩阵外组合 / 下载失败 = err 如实零写入。
func (g *Gateway) EnsureSuryRepo(ctx context.Context) (summary string, changed bool, err error) {
	rel, err := g.readOSRelease()
	if err != nil {
		return "", false, err
	}
	if rel.ID != "debian" && rel.ID != "ubuntu" {
		return "", false, unsupportedSury(ctx, rel)
	}
	if rel.Codename == "" {
		return "", false, unsupportedSury(ctx, rel)
	}
	arch := runtime.GOARCH
	if arch != "amd64" && arch != "arm64" {
		return "", false, fmt.Errorf("envpack: sury repo does not support architecture %s", arch)
	}
	// 先下载公钥（尚未写入任何文件——下载/校验失败零写入）。
	keyWritten := false
	keyPart := ""
	if _, rerr := g.readFile(SuryKeyringPath); rerr == nil {
		keyPart = "公钥已存在（复用 " + SuryKeyringPath + "）"
	} else {
		key, herr := g.httpGet(ctx, SuryKeyURL)
		if herr != nil {
			return "", false, fmt.Errorf("envpack: download sury key %s: %w", SuryKeyURL, herr)
		}
		if !strings.Contains(string(key), pgpArmorHeader) {
			return "", false, fmt.Errorf("envpack: sury key content invalid (missing %q)", pgpArmorHeader)
		}
		if mkerr := g.mkdirAll(vendorKeyringDir, 0o755); mkerr != nil {
			return "", false, fmt.Errorf("envpack: mkdir %s: %w", vendorKeyringDir, mkerr)
		}
		if werr := g.writeFile(SuryKeyringPath, key, 0o644); werr != nil {
			return "", false, fmt.Errorf("envpack: write key %s: %w", SuryKeyringPath, werr)
		}
		keyWritten = true
		keyPart = "公钥已写入 " + SuryKeyringPath
	}
	listContent := fmt.Sprintf("deb [arch=%s signed-by=%s] %s %s main\n",
		arch, SuryKeyringPath, SuryRepoURL, rel.Codename)
	listWritten := false
	listPart := ""
	if old, rerr := g.readFile(SuryListPath); rerr == nil && string(old) == listContent {
		listPart = "源文件已存在且一致（" + SuryListPath + "）"
	} else {
		if mkerr := g.mkdirAll(vendorAptListDir, 0o755); mkerr != nil {
			return "", false, fmt.Errorf("envpack: mkdir %s: %w", vendorAptListDir, mkerr)
		}
		if werr := g.writeFile(SuryListPath, []byte(listContent), 0o644); werr != nil {
			return "", false, fmt.Errorf("envpack: write %s: %w", SuryListPath, werr)
		}
		listWritten = true
		listPart = "已写入 " + SuryListPath
	}
	changed = keyWritten || listWritten
	sum := "sury PHP 源（" + rel.ID + " " + rel.Codename + "）：" + listPart + "（" + keyPart + "）"
	return sum, changed, nil
}

func unsupportedSury(ctx context.Context, rel osRelease) error {
	detail := rel.ID + " " + rel.VersionID
	if rel.Codename != "" {
		detail = rel.ID + " " + rel.Codename
	}
	return fmt.Errorf("envpack: sury 源不支持 %s（支持矩阵外，未写入任何源文件）", detail)
}
