# 安全策略 / Security Policy

| 属性 | 值 |
|------|-----|
| 适用项目 | 斗拱 Dougong 面板（github.com/xyztony999/dougong） |
| 最后更新 | 2026-12-21 |
| 适用范围 | 面板二进制、install.sh、发布产物与签名工作流 |

## 一、漏洞报告（Reporting a Vulnerability）

- **首选渠道（私密）**：通过 GitHub 仓库 Security 页的「Report a vulnerability」提交私密漏洞报告（Security Advisory）：`https://github.com/xyztony999/dougong/security/advisories/new`。**不要**在公开 issue 里贴漏洞细节、利用代码或用户数据。
- **渠道不可用时的兜底**：开一个不含任何细节的 issue，说明希望走私密渠道并请维护者开启私密报告或建立联系；不要在公开区展开细节。
- **报告请包含**：
  - 面板版本（`dougong version`）、操作系统与架构；
  - 安装/升级方式（`install.sh`、面板内在线更新或本地二进制）；
  - 受影响的接口、页面或文件；
  - 复现步骤或最小验证（示例主机名请用 `example.com`、示例 IP 请用 `203.0.113.10`，并去掉真实凭据与日志敏感行）；
  - 影响评估；如有修复建议可一并附上。
- **处理与披露**：维护者尽力在 7 个自然日内确认收到。修复版本与披露时间按影响和复杂度协调，修复发布前不公开细节；修复后在 CHANGELOG / Release 说明（如报告者希望署名可注明）。项目暂无漏洞赏金计划。
- **测试边界（授权范围）**：只在你拥有或获得明确授权的实例上测试；不访问他人数据；不进行拒绝服务、社会工程、物理攻击或针对第三方服务的大规模扫描。
- **范围**：
  - 在范围内：面板 Go 二进制与前端、`install.sh`、`.github/workflows/release.yml` 与签名/发布产物、默认配置的安全边界（认证、会话、入口路径、权限、审计、命令执行）。
  - 通常不在范围内：面板所管理的第三方软件自身的漏洞（nginx / MySQL / Redis / Docker 等，请报给上游，也欢迎告知以便升级适配）；第三方依赖漏洞（请同时报上游并在本项目登记）；用户自行改坏的配置；已停止支持的旧版本；未授权环境或纯理论、无实际影响的报告。

## 二、支持版本（Supported Versions）

| 版本 | 是否接受安全修复 |
|------|------------------|
| v0.8.x 最新 Release（截至 2026-12-21 为 v0.8.0；v0.8.1 发布后以最新 Release 为准） | 支持：在最新 Release 上修复并发布 |
| v0.7.x 及更早 | 不支持：不单独回补，请先升级到最新版本复测 |

- 说明：项目处于 `0.x` 单机面板阶段，只维护最新发布版本；升级方式见 README「安装与升级」（重跑 `install.sh`，数据目录 `/var/lib/dougong` 不动）。

## 三、发布签名校验（Verifying Release Signatures）

- **发布产物**：每个 Release 附 `dougong-linux-amd64.tar.gz`、`dougong-linux-arm64.tar.gz`、`sha256sums.txt`，以及三者各自的 `<文件名>.sigstore.json`（Sigstore 签名包：证书 + 签名 + 透明日志证明）。
- **签名方式**：Sigstore 无密钥签名，由 GitHub Actions OIDC 身份完成（`.github/workflows/release.yml`，cosign v3.1.6）；仓库不保存任何私钥。
- **身份与颁发方**（必须写全、精确匹配、不用通配）：
  - `certificate-identity`：`https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/<版本 tag>`（如 `...@refs/tags/v0.8.0`）
  - `certificate-oidc-issuer`：`https://token.actions.githubusercontent.com`
- **版本边界**：v0.7.0 起的 Release 有 `*.sigstore.json`；v0.6.11 及更早没有签名包，只能做 sha256 校验。签名包与 `sha256sums.txt` 由同一发布工作流生成。
- **`install.sh` 的行为**：
  - 网络安装/升级默认校验：**先 sha256（始终执行）→ 再 Sigstore 校验安装包自身签名包**。
  - 缺少 `cosign`：自动检测架构并从 cosign 官方 Release 下载对应二进制（`cosign-linux-amd64` / `cosign-linux-arm64`，与安装包同走 `DOUGONG_MIRROR` 镜像前缀；能获取官方 `cosign_checksums.txt` 时先核验 sha256，并实跑 `cosign version` 确认可运行），安装到 `/usr/local/bin/cosign` 后继续验签（后续升级直接复用）。仅当自动下载/安装失败时才报错中止（fail-closed），并给出手动安装指引；确需在当前环境安装时可显式设置 `DOUGONG_SKIP_SIGSTORE=1` 跳过签名校验（**sha256 仍会校验**），并打印警告。示例：
    ```bash
    curl -fsSL https://raw.githubusercontent.com/xyztony999/dougong/main/install.sh \
      | sudo DOUGONG_SKIP_SIGSTORE=1 bash
    ```
  - 签名校验失败（篡改、身份不符、cosign 过旧、信任根不可达）：一律中止安装，不会自动跳过。本机已有的 `cosign` 不会被自动升级（版本过旧时请手动升级）。
  - 本地二进制模式 `bash install.sh ./dougong-linux-amd64` 不做 sha256 / Sigstore 校验（文件由用户自行提供），请自行确认来源。
  - 镜像（`DOUGONG_MIRROR`）只加速传输：签名仍按 GitHub Release 工作流身份校验；镜像需同步 `.sigstore.json`；镜像也可能影响「最新版本」查询结果，需要确定版本可信时请直连 GitHub 或使用 `DOUGONG_VERSION=<tag>`。
  - 面板内在线更新（Linux + systemd 托管）使用同一身份/颁发方口径，但由编译期依赖的 sigstore-go 与内嵌信任根离线校验，不依赖本机 `cosign`。
- **手工校验**（把 `TAG` 换成实际版本 tag，如 `v0.8.0`）：
  ```bash
  TAG=v0.8.0
  BASE="https://github.com/xyztony999/dougong/releases/download/$TAG"
  mkdir -p dougong-verify && cd dougong-verify
  curl -fsSLO "$BASE/dougong-linux-amd64.tar.gz"
  curl -fsSLO "$BASE/sha256sums.txt"
  curl -fsSLO "$BASE/dougong-linux-amd64.tar.gz.sigstore.json"

  # 1) 校验安装包自己的签名（install.sh 默认路径）：失败即停止
  cosign verify-blob dougong-linux-amd64.tar.gz \
    --bundle dougong-linux-amd64.tar.gz.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/$TAG" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"

  # 2) 用 sha256sums.txt 核对安装包（两组命令都要执行）
  sha256sum -c sha256sums.txt --ignore-missing
  ```
  也可以先校验 `sha256sums.txt` 自身签名再核对安装包（等价链路）：
  ```bash
  curl -fsSLO "$BASE/sha256sums.txt.sigstore.json"
  cosign verify-blob sha256sums.txt \
    --bundle sha256sums.txt.sigstore.json \
    --certificate-identity "https://github.com/xyztony999/dougong/.github/workflows/release.yml@refs/tags/$TAG" \
    --certificate-oidc-issuer "https://token.actions.githubusercontent.com"
  sha256sum -c sha256sums.txt --ignore-missing
  ```
- **环境要求**：`cosign` 安装见 `https://github.com/sigstore/cosign`（`install.sh` 在缺少时自动下载安装；手工校验需自行安装）；首次校验需联网获取 Sigstore 信任根（TUF / 透明日志）；版本旧于 v0.7.0 的 Release 只能做 sha256 校验。

## 四、其他安全说明

- 面板的安全设计要点（审计、零遥测、命令参数数组、配置写入回滚等）见 README「安全设计」；依赖/仓库漏洞扫描由 CI 的 `govulncheck` 与 `pnpm audit` 承担（高危/严重阻断，见 `.github/workflows/ci.yml`）。

## 更新记录

| 版本 | 日期 | 更新说明 |
|------|------|---------|
| v1.0 | 2026-12-21 | 首版：漏洞报告渠道与范围、支持版本、发布签名校验（install.sh 默认验签、手工 cosign 命令、版本边界、镜像与本地模式说明） |
| v1.1 | 2026-12-23 | `install.sh` 缺少 `cosign` 时自动检测架构并下载安装官方二进制（自愈；官方校验清单可用时核验 sha256），自动安装失败才中止并给出跳过指引 |
