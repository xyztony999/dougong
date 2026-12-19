/**
 * site-mgmt 分组英文字典（views/site-mgmt/**）。
 * 键 = 中文原文（含 {name} 占位符），值 = 英文；只放用户可见文案。
 * 分组约定见 ../../README.md。
 */
const dict: Record<string, string> = {
  '30 天内到期': 'Expires within 30 days',
  'DNS 凭证': 'DNS credentials',
  'DNS 凭证已创建（加密存储，不再显示）': 'DNS credential created (stored encrypted and no longer shown)',
  'DNS 凭证已删除': 'DNS credential deleted',
  'DNS 凭证管理': 'DNS credential management',
  'DNS-01 需选择 DNS 服务商凭证': 'DNS-01 requires a DNS provider credential',
  'DNS-01（面板经 DNS 服务商 API 自动管理 TXT 记录；适用 80/443 不可达与泛域名）':
    'DNS-01 (the panel manages TXT records automatically via the DNS provider API; for unreachable port 80/443 and wildcard domains)',
  'Host 头': 'Host header',
  'Host 头（可空）': 'Host header (optional)',
  'Node 项目': 'Node projects',
  'PEM 解析失败：内容不是有效的证书（CERT_008）': 'PEM parsing failed: the content is not a valid certificate (CERT_008)',
  'PHP 站点须选择 php-fpm pool': 'PHP sites require a php-fpm pool',
  'Python 项目': 'Python projects',
  'Raw 未识别指令块': 'Unrecognized raw blocks',
  'TLS-ALPN（需 443 端口 HTTPS，无需 80）': 'TLS-ALPN (needs HTTPS on port 443, no port 80)',
  'WebSocket 转发': 'WebSocket forwarding',
  'location 清单': 'Location blocks',
  'nginx 已平滑重载': 'nginx reloaded gracefully',
  'nginx 已重载；网站根目录仍在原位置，可到文件管理中处理该目录':
    'nginx reloaded; the site root directory is still in place. You can handle it under Files',
  'nginx 未检出或无法执行 nginx -t。': 'nginx was not found or cannot run nginx -t.',
  'nginx 校验错误行': 'nginx validation error lines',
  'nginx 没有加载任何可用于写入站点配置的目录，暂时无法新建站点':
    'nginx has not loaded any directory that can be used for site configuration, so new sites cannot be created right now',
  '{domains}（{listen}）：': '{domains} ({listen}):',
  '{domain}（SAN {n} 个域名）': '{domain} (SAN: {n} domains)',
  '{name}（{provider}）': '{name} ({provider})',
  '{name}（{socket}）': '{name} ({socket})',
  '{n} 张': '{n}',
  '{n} 站': '{n} sites',
  '{n} 行': '{n} lines',
  '{output}\n（nginx -t 已通过，重载失败多为环境性原因，请检查环境后重试）':
    '{output}\n(nginx -t passed; reload failures are usually environmental. Check the environment and try again.)',
  '{output}\n（请检查环境后手动重试重载）':
    '{output}\n(Check the environment and retry the reload manually.)',
  '{output}\n（配置已保留，请检查环境后重试）':
    '{output}\n(The configuration was kept. Check the environment and try again.)',
  '{reason}\n（原证书仍有效，面板已记录失败原因）':
    '{reason}\n(The existing certificate is still valid; the panel recorded the failure reason.)',
  '{reason}\n（证书保持「续期失败」状态，可修正后重试）':
    '{reason}\n(The certificate stays in the "renewal failed" state. Fix the issue and try again.)',
  '{reason}\n（证书已转入「续期失败」状态，修正挑战前提后可重试）':
    '{reason}\n(The certificate moved to the "renewal failed" state. Fix the challenge prerequisites and try again.)',
  '{sites}（{siteId}）': '{sites} ({siteId})',
  '{text}：{detail}': '{text}: {detail}',
  '—— 面板修改时只写入优先级最高的文件（sites-enabled > conf.d > vhost.d），重复定义未被修改。':
    '— Panel changes are written only to the highest-priority file (sites-enabled > conf.d > vhost.d); duplicate definitions are not modified.',
  '—（导入证书无挑战方式）': '— (imported certificates have no challenge method)',
  '—（无 location 块）': '— (no location blocks)',
  '—（无未识别指令块）': '— (no unrecognized blocks)',
  '—（沿用原 Host）': '— (keep the original Host)',
  '—（该站点非反向代理类型）': '— (this site is not a reverse proxy)',
  '、': ', ',
  '上次失败原因：{reason}。将重新发起 ACME 续期（同步等待 ≤2 分钟）。':
    'Last failure reason: {reason}. ACME renewal will be attempted again (waits synchronously, up to 2 minutes).',
  '上游地址': 'Upstream',
  '上游地址须为 http(s)://host[:port] 形态（SITE_008）':
    'Upstream must be in the form http(s)://host[:port] (SITE_008)',
  '下方证书记录不受影响。': 'Certificate records below are not affected.',
  '不符': 'Mismatch',
  '与当前绑定域名是否相符': 'Matches bound domain',
  '丢弃并重新加载': 'Discard and reload',
  '为当前域名申请': 'Request for current domain',
  '主域名': 'Primary domain',
  '仅解除面板管理关系，不删除源站证书文件，确认删除？':
    'This only removes the certificate from panel management and does not delete the origin certificate files. Delete it?',
  '从面板解除': 'Detach from panel',
  '以下 {n} 张 DNS-01 证书的自动续期将失败（证书行保留不受影响）：\n{list}':
    'Auto-renewal will fail for the following {n} DNS-01 certificates (the certificate rows are kept and not affected):\n{list}',
  '以下指令块在保存时按原文本原样保留。': 'These blocks are kept verbatim when saving.',
  '以下站点仍在引用该证书（CERT_005）。请先解除部署，再执行删除——面板不提供强制删除。':
    'The following sites still reference this certificate (CERT_005). Undeploy it before deleting; the panel does not offer forced deletion.',
  '保存失败：nginx -t 校验未通过': 'Save failed: nginx -t validation failed',
  '保存已回滚，文件为修改前原内容；请修正后重试':
    'The save was rolled back; the file has its original content. Fix the errors and try again',
  '保存并生效': 'Save and apply',
  '保存（Ctrl/Cmd+S）': 'Save (Ctrl/Cmd+S)',
  '停用': 'Disabled',
  '先配置 DNS 凭证': 'Configure DNS credentials first',
  '入册时间': 'Added at',
  '全部域名': 'All domains',
  '共 {n} 个站点 · 扫描于 {time}': '{n} sites · scanned at {time}',
  '共 {n} 张 · 生成于 {time}': '{n} certificates · generated at {time}',
  '共 {total} 个 server 块，当前显示：第 {index} 块（点击行可切换）':
    '{total} server blocks; currently showing block {index} (click a row to switch)',
  '关闭': 'Close',
  '内容已保存，nginx 重载失败': 'Content saved, but nginx failed to reload',
  '内容超过 1MiB 上限（SITE_014），请精简后保存或下载后本地处理':
    'The content exceeds the 1 MiB limit (SITE_014). Shorten it before saving, or download it and edit locally',
  '写回内容与原文件差异': 'Diff between written content and original file',
  '凭证不存在（可能已被删除），已刷新清单':
    'Credential not found (it may have been deleted); the list was refreshed',
  '凭证内容不可恢复。确认删除？': 'The credential content cannot be recovered. Delete it?',
  '凭证将以加密形式存储且不再显示；有效性在申请证书时由服务商验证。服务商初始清单：Cloudflare / 阿里云 DNS / 腾讯云 DNSPod。':
    'Credentials are stored encrypted and are never shown again; the provider verifies them when requesting a certificate. Initially supported providers: Cloudflare / Alibaba Cloud DNS / Tencent Cloud DNSPod.',
  '凭证已删除（存在引用证书）': 'Credential deleted (referenced by certificates)',
  '创建凭证': 'Create credential',
  '创建失败：凭证格式校验未通过': 'Creation failed: credential format validation failed',
  '创建并生效': 'Create and apply',
  '创建时间': 'Created at',
  '删除': 'Delete',
  '删除凭证后这些 DNS-01 证书的自动续期将失败（I-C01）':
    'Deleting this credential will break auto-renewal for these DNS-01 certificates (I-C01)',
  '删除前的配置文件备份在 {path}': 'Pre-deletion configuration backup: {path}',
  '删除未完成：nginx -t 校验未通过': 'Deletion incomplete: nginx -t validation failed',
  '删除站点': 'Delete site',
  '删除站点 {domain}': 'Delete site {domain}',
  '刷新': 'Refresh',
  '前往文件管理': 'Go to Files',
  '前往文件管理的回收站': 'Go to Trash under Files',
  '去源码编辑拆分': 'Open the source editor to split it',
  '去解除部署': 'Go to Undeploy',
  '去证书页': 'Go to Certificates',
  '去证书页部署/管理': 'Go to Certificates to deploy or manage',
  '去配置 DNS 凭证': 'Configure DNS credentials',
  '反向代理': 'Reverse proxy',
  '反向代理上游': 'Proxy upstream',
  '反向代理配置已保存：目标站点已生效，其他站点不受影响':
    'Reverse proxy configuration saved: the target site is active; other sites are unaffected',
  '取消': 'Cancel',
  '可在文件管理的回收站中找到并还原（来源显示为「站点管理 · {domain}」）。若该目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围。':
    'You can find and restore it in Trash under Files (shown as "Sites · {domain}"). If the directory is outside the scope managed by Files, adjust that scope there before restoring.',
  '同域名+监听端口的站点已存在，可直接查看已有站点。':
    'A site with the same domain and listen port already exists. You can view the existing site directly.',
  '同时把网站根目录': 'Also move the site root directory',
  '名称': 'Name',
  '启停': 'Enabled',
  '启停状态（空=全部）': 'Status (empty = all)',
  '启用': 'Enabled',
  '在本机安装并启动 nginx 后，重新进入本页会自动识别已有站点。':
    'Install and start nginx on this machine, then reopen this page to pick up existing sites automatically.',
  '域名': 'Domain',
  '域名来源': 'Domain source',
  '域名（SAN）': 'Domains (SAN)',
  '域名（首个为主域名）': 'Domains (the first is the primary domain)',
  '基本信息': 'Basic information',
  '如 80 或 80,443 ssl': 'e.g. 80 or 80,443 ssl',
  '如 80,443 ssl': 'e.g. 80,443 ssl',
  '如 cf-main': 'e.g. cf-main',
  '安全响应头': 'Security headers',
  '安装到面板': 'Install on panel',
  '安装已有证书': 'Install an existing certificate',
  '导入证书无自动续签（面板不持有其签发账户）：到期前上传新文件替换；或点右上「申请证书」以 ACME 重新签发，即获得自动续期能力':
    'Imported certificates are not renewed automatically (the panel does not hold their issuing account): upload a new file before expiry to replace it, or click "Request certificate" at the top right to issue a new ACME certificate and get automatic renewal.',
  '将 {site} 重新加入面板管理？': 'Add {site} back to panel management?',
  '将删除证书与托管文件及其续期任务，确认删除？':
    'This will delete the certificate, its managed files, and its renewal task. Delete it?',
  '将删除配置文件': 'This will delete the configuration file',
  '将向该站点添加安全响应头并重载 nginx。': 'Add security headers to this site and reload nginx.',
  '将备份原文件后写回源站路径并重载 nginx。私钥不在替换范围（续期同 key 场景；更换私钥请经源码/文件管理通道）。':
    'The original file is backed up, the new certificate is written to the origin path, and nginx is reloaded. The private key is not replaced (for renewal with the same key; to change the key, use the source editor or Files).',
  '将平滑重载 nginx 使配置生效。': 'Reload nginx gracefully to apply the configuration.',
  '将恢复该站点为部署前原证书引用（接管不破坏：解除部署=回到面板接入前状态）。':
    'The site returns to its original certificate reference from before deployment (undeploying restores the state before the panel took over).',
  '将移除面板添加的安全响应头并重载 nginx；手工编写的同名响应头会保留。':
    'Remove the security headers added by the panel and reload nginx; manually written headers with the same names are kept.',
  '已保存并重载生效': 'Saved and nginx reloaded',
  '已停用所选 server 块（配置与证书引用已保留，停用≠删除）':
    'Selected server block disabled (configuration and certificate references kept; disabling is not deleting)',
  '已启用所选 server 块并生效': 'Selected server block enabled and active',
  '已存在手工编写的 HSTS 响应头，面板未改动它。':
    'A manually written HSTS header already exists; the panel has not changed it.',
  '已安装到面板': 'Installed on panel',
  '已开启（手工配置）': 'Enabled (manual)',
  '已有凭证': 'Saved credentials',
  '已有证书不在当前筛选结果中，已清除筛选':
    'The existing certificate was not in the current filter results; filters cleared',
  '已移出的站点': 'Removed sites',
  '已移出的站点 ({n})': 'Removed sites ({n})',
  '已移出管理，可随时在「已移出的站点」中恢复':
    'Removed from management. You can restore it at any time under "Removed sites"',
  '已被外部修改': 'Changed externally',
  '已解除部署，站点恢复部署前原证书引用':
    'Undeployed; the site restored its pre-deployment certificate reference',
  '已解除面板管理（源站证书文件未动）':
    'Removed from panel management (the origin certificate files were not changed)',
  '已部署并重载生效': 'Deployed and nginx reloaded',
  '已重新加入管理': 'Added back to panel management',
  '并重载 nginx，站点 {domain} 将立即无法访问。证书的部署关系会一并解除，证书本身保留。':
    'and reload nginx. The site {domain} will become unreachable immediately. Certificate deployment links are removed; the certificates themselves are kept.',
  '序号': 'No.',
  '开启': 'Turn on',
  '开启后将为该站点添加 4 项安全响应头（强制 HTTPS 访问 / 禁止类型嗅探 / 防嵌入页面 / 来源策略）。若某路径规则（location）内自行声明了 add_header，该路径的响应不继承站点级响应头。':
    'When enabled, four security headers are added to this site (force HTTPS / block MIME sniffing / prevent framing / referrer policy). If a location block declares its own add_header, responses from that path do not inherit the site-level headers.',
  '引用站点': 'Referenced sites',
  '引用证书': 'Referenced certificates',
  '当前': 'Current',
  '当前基线 mtime：': 'Current baseline mtime: ',
  '待重启': 'Restart pending',
  '所选 DNS 凭证不存在或未选择。请先在 DNS 凭证管理中配置服务商 API 凭证（CERT_009）。':
    'The selected DNS credential does not exist or none was selected. Configure a provider API credential under DNS credentials first (CERT_009).',
  '手动输入域名（泛域名）': 'Enter domains manually (wildcards)',
  '托管证书': 'Managed certificate',
  '挑战方式': 'Challenge',
  '操作': 'Actions',
  '操作失败，请重试': 'Operation failed. Try again',
  '操作进行中，稍后再切换': 'An operation is in progress. Try again shortly',
  '文件在打开后被面板外渠道修改（shell / file-manager 通道，SITE_010）。':
    'The file was changed outside the panel after it was opened (shell / file-manager, SITE_010).',
  '文件已替换，但 nginx 重载失败': 'The file was replaced, but nginx failed to reload',
  '文件超过 1MiB 编辑上限，请下载后本地处理':
    'The file exceeds the 1 MiB editing limit. Download it and edit it locally',
  '文件验证 HTTP-01（验证文件由面板自动放置；需域名可经 80 端口 HTTP 访问）':
    'HTTP-01 file validation (the panel places the validation file automatically; the domain must be reachable over HTTP on port 80)',
  '新建凭证': 'New credential',
  '新建站点': 'Create site',
  '新有效期至': 'New expiry',
  '新签发者': 'New issuer',
  '新证书 PEM': 'New certificate PEM',
  '无引用': 'No reference',
  '无引用站点': 'No referencing sites',
  '无证书引用': 'No certificate reference',
  '日志': 'Logs',
  '日志文件不存在或不可读（该站点未配置日志路径，且 nginx 默认路径不可用）':
    'The log file does not exist or is unreadable (no log path is configured for this site, and the nginx default path is unavailable)',
  '日志较长，仅展示最近 {n} 行。': 'The log is long; only the last {n} lines are shown.',
  '旧版建站': 'Legacy site',
  '暂无 DNS 凭证': 'No DNS credentials',
  '更多': 'More',
  '更新失败': 'Update failed',
  '更新证书': 'Renew certificate',
  '替换并重载': 'Replace and reload',
  '替换证书文件': 'Replace certificate file',
  '替换证书文件（手动导入的证书）': 'Replace certificate file (manually imported certificate)',
  '最近失败原因': 'Last failure reason',
  '有效期': 'Validity',
  '有效期至': 'Valid until',
  '服务商': 'Provider',
  '服务端最新 mtime：': 'Latest server mtime: ',
  '未保存': 'Unsaved',
  '未保存的修改': 'Unsaved changes',
  '未保存的修改将丢失，确认离开？': 'Unsaved changes will be lost. Leave anyway?',
  '未匹配到站点': 'No matching sites',
  '未匹配到证书': 'No matching certificates',
  '未在证书清单中找到该证书（可能已被删除）':
    'Certificate not found in the list (it may have been deleted)',
  '未托管': 'Not managed',
  '未检出 nginx，无可接管站点': 'nginx not found; no sites to manage',
  '未检出 php-fpm pool。面板只使用已有 pool，不创建 pool。请先在本机配置 pool 后重试。':
    'No php-fpm pool found. The panel only uses existing pools and does not create them. Configure a pool on this machine and try again.',
  '未被修改': 'Up to date',
  '来源': 'Source',
  '来源文件': 'Source file',
  '来源（空=全部）': 'Source (empty = all)',
  '查看已有站点': 'View existing site',
  '查看已有证书': 'View existing certificate',
  '查看已移出的站点': 'View removed sites',
  '查看这一块': 'View this block',
  '根目录': 'Root directory',
  '根目录必填': 'Root directory is required',
  '检测到同域名多文件重复定义': 'Duplicate definitions for the same domain in multiple files',
  '正在为新域名 {domain} 签发证书（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面':
    'Issuing a certificate for the new domain {domain} (validation via nginx, up to about 2 minutes). Do not close this page',
  '正在向 ACME 服务申请，最长约 2 分钟…': 'Requesting from the ACME service, up to about 2 minutes…',
  '正在向 ACME 服务申请，最长约 2 分钟（DNS-01 含 TXT 记录传播等待，请勿关闭弹窗）。':
    'Requesting from the ACME service, up to about 2 minutes (DNS-01 includes waiting for TXT record propagation; do not close this dialog).',
  '正在签发（经 nginx 验证域名，最长约 2 分钟），请勿关闭页面':
    'Issuing a certificate (validation via nginx, up to about 2 minutes). Do not close this page',
  '没有已移出的站点': 'No removed sites',
  '源码编辑': 'Source Editor',
  '源站路径': 'Origin path',
  '点击某一块可在详情中查看并操作该块': 'Click a block to view and manage it in the details',
  '点击查看这一块': 'View this block',
  '状态': 'Status',
  '状态（空=全部）': 'Status (empty = all)',
  '申请': 'Request',
  '申请失败': 'Request failed',
  '申请证书': 'Request certificate',
  '申请证书（ACME）': 'Request certificate (ACME)',
  '留下': 'Stay',
  '留在本页修改': 'Stay and edit',
  '监听': 'Listen',
  '监听 {listen}': 'Listen {listen}',
  '监听端口非法：逗号分隔，每项 1~65535（SITE_006）':
    'Invalid listen port: comma-separated values, each 1-65535 (SITE_006)',
  '监听端口（多值逗号分隔）': 'Listen ports (comma-separated)',
  '监听（多值逗号分隔）': 'Listen (comma-separated)',
  '目标站点（仅已启用站点）': 'Target site (enabled sites only)',
  '相符': 'Match',
  '知道了': 'Got it',
  '确认': 'Confirm',
  '确认停用当前选中的 server 块？将注释该块并重载 nginx；保留配置与证书引用，停用≠删除。':
    'Disable the selected server block? The block will be commented out and nginx reloaded; the configuration and certificate references are kept. Disabling is not deleting.',
  '确认停用该站点？将整体注释 server 块并重载 nginx；保留配置与证书引用，停用≠删除。':
    'Disable this site? Its server block will be commented out and nginx reloaded; the configuration and certificate references are kept. Disabling is not deleting.',
  '确认停用？保留配置与证书引用，停用≠删除。':
    'Disable this site? The configuration and certificate references will be kept; disabling is not deleting.',
  '确认删除': 'Delete',
  '确认启用当前选中的 server 块？将还原该块并重载 nginx。':
    'Enable the selected server block? The block will be restored and nginx reloaded.',
  '确认启用该站点？将还原 server 块并重载 nginx。':
    'Enable this site? Its server block will be restored and nginx reloaded.',
  '确认启用该站点？将还原 server 块并重载生效。':
    'Enable this site? Its server block will be restored and nginx reloaded.',
  '确认操作': 'Confirm action',
  '确认移出': 'Remove',
  '离开': 'Leave',
  '移入回收站': 'to Trash',
  '移出后，这个站点不再出现在面板里，但它的配置文件、证书和运行状态都不会变化，nginx 也不会重新加载。你可以随时把它重新加回来。':
    'After removal, this site no longer appears in the panel, but its configuration file, certificates, and running state do not change, and nginx is not reloaded. You can add it back at any time.',
  '移出时间': 'Removed at',
  '移出管理': 'Remove from management',
  '移出管理 {domain}': 'Remove {domain} from management',
  '立即向 ACME 续期并替换部署，约 1~2 分钟（DNS-01 自动管理 TXT 记录）。':
    'Renew via ACME now and redeploy, about 1-2 minutes (DNS-01 manages TXT records automatically).',
  '站点不存在（可能已被删除），请刷新列表':
    'Site not found (it may have been deleted). Refresh the list',
  '站点不存在（可能已被面板外改动）': 'Site not found (it may have been changed outside the panel)',
  '站点不存在（可能已被面板外改动），请刷新列表':
    'Site not found (it may have been changed outside the panel). Refresh the list',
  '站点信息已保存并生效': 'Site information saved and applied',
  '站点列表': 'Site list',
  '站点已停用（配置与证书引用已保留，停用≠删除）':
    'Site disabled (configuration and certificate references kept; disabling is not deleting)',
  '站点已创建并生效': 'Site created and active',
  '站点已删除': 'Site deleted',
  '站点已删除，但网站根目录未能移入回收站。可到文件管理中手动处理该目录。':
    'The site was deleted, but the site root directory could not be moved to Trash. You can handle the directory manually under Files.',
  '站点已启用并生效': 'Site enabled and active',
  '站点已存在': 'Site already exists',
  '站点类型': 'Site type',
  '站点类型：{type}': 'Site type: {type}',
  '站点详情': 'Site details',
  '站点（域名集合即证书 SAN）': 'Site (its domains become the certificate SANs)',
  '端口范围 1~65535（SITE_006）': 'Port must be between 1 and 65535 (SITE_006)',
  '端口须为数字（多值用逗号分隔）': 'Ports must be numbers (separate multiple values with commas)',
  '第 {n} 块': 'Block {n}',
  '签发者': 'Issuer',
  '粘贴 PEM（-----BEGIN CERTIFICATE----- … -----END CERTIFICATE-----）':
    'Paste PEM (-----BEGIN CERTIFICATE----- … -----END CERTIFICATE-----)',
  '编辑': 'Edit',
  '编辑器加载失败，请重试': 'Failed to load the editor. Try again',
  '缺少 DNS 凭证': 'Missing DNS credential',
  '网站': 'Sites',
  '网站根目录仍在原位置': 'Site root directory is still in its original location',
  '网站根目录已移入回收站': 'Site root directory moved to Trash',
  '网站根目录（含全部内容）将移入文件管理的回收站，之后可在文件管理的回收站中还原； 若网站根目录不在文件管理的管理范围内，还原前需要先在那里调整管理范围。':
    'The site root directory (including all contents) will be moved to Trash under Files and can be restored from there later. If the site root directory is outside the scope managed by Files, adjust that scope there before restoring.',
  '腾讯云 SecretId': 'Tencent Cloud SecretId',
  '腾讯云 SecretKey': 'Tencent Cloud SecretKey',
  '至少 1 个合法域名（不允许空值、空格或通配符，SITE_007）':
    'Enter at least one valid domain (no empty values, spaces, or wildcards; SITE_007)',
  '获取预检信息失败，请重试。': 'Failed to load the pre-check information. Try again.',
  '覆盖域名': 'Covered domains',
  '解除后面板 HTTPS 将关闭（不换用自签证书）；这条证书记录与文件都不受影响。重启面板服务前，面板仍按启动时的方式提供服务':
    'After detaching, panel HTTPS will be turned off (no self-signed certificate is used); this certificate record and its files are not affected. Until the panel service restarts, the panel keeps serving the way it started.',
  '解除部署': 'Undeploy',
  '访问日志': 'Access log',
  '证书': 'Certificate',
  '证书不存在，请刷新后重试': 'Certificate not found. Refresh and try again',
  '证书与托管文件已删除': 'Certificate and managed files deleted',
  '证书仍被站点引用': 'Certificate is still referenced by sites',
  '证书内容已写入源站路径；请检查 nginx 环境后手动重试重载（SITE_004）。':
    'The certificate content was written to the origin path. Check the nginx environment and retry the reload manually (SITE_004).',
  '证书列表': 'Certificate list',
  '证书已存在': 'Certificate already exists',
  '证书已更新并重新部署': 'Certificate renewed and redeployed',
  '证书已签发并替换，面板 HTTPS 使用新域名的证书':
    'Certificate issued and replaced. Panel HTTPS now uses the certificate for the new domain',
  '证书引用': 'Certificate reference',
  '证书文件已替换并重载 nginx': 'Certificate file replaced and nginx reloaded',
  '证书状态不允许部署（CERT_002）{detail}': 'Certificate status does not allow deployment (CERT_002){detail}',
  '证书申请成功，已签发并生效': 'Certificate requested, issued, and active',
  '证书详情': 'Certificate details',
  '该凭证被 {n} 张 DNS-01 证书引用，删除后其自动续期将失败；凭证内容不可恢复。确认删除？':
    'This credential is referenced by {n} DNS-01 certificates. Deleting it will break their auto-renewal; the credential content cannot be recovered. Delete it?',
  '该域名已有生效中的 ACME 证书或进行中的申请（CERT_003）——可直接部署已有证书；如需续期请用证书列表行的「更新证书」。':
    'An active ACME certificate or a pending request already exists for this domain (CERT_003). You can deploy the existing certificate directly; to renew it, use "Renew certificate" in the certificate list.',
  '该引用未纳入面板管理，可在证书页识别后部署。':
    'This reference is not managed by the panel. Recognize it on the Certificates page to deploy it.',
  '该站点仍在使用面板签发的证书：{domains}。 移出后这些证书会失去引用保护，可能被误删导致站点 HTTPS 中断，请先解除部署。':
    'This site still uses a panel-issued certificate: {domains}. Removing it would leave these certificates without reference protection, and they could be deleted by mistake, breaking HTTPS for the site. Undeploy them first.',
  '该站点当前未部署此证书（CERT_006），请刷新列表确认引用关系':
    'This site does not currently have this certificate deployed (CERT_006). Refresh the list to confirm the references',
  '该站点未启用 HTTPS，无法开启安全响应头。':
    'This site does not use HTTPS, so security headers cannot be enabled.',
  '该站点由早期版本的面板创建，配置文件中没有面板标记':
    'This site was created by an earlier panel version; its configuration file has no panel marker',
  '该配置文件内还包含其他站点：{sites} ，不能整文件删除。':
    'This configuration file also contains other sites: {sites}. The whole file cannot be deleted.',
  '请粘贴新证书 PEM（-----BEGIN CERTIFICATE----- 开头）':
    'Paste the new certificate PEM (starts with -----BEGIN CERTIFICATE-----)',
  '请输入显示名（≤64）': 'Enter a display name (up to 64 characters)',
  '请输入监听端口': 'Enter a listen port',
  '请输入至少一个域名（支持 *.domain 泛域名）':
    'Enter at least one domain (*.domain wildcards are supported)',
  '请选择引用站点': 'Select a referencing site',
  '请选择目标站点（仅已启用站点）': 'Select a target site (enabled sites only)',
  '请选择站点（域名集合即证书 SAN）': 'Select a site (its domains become the certificate SANs)',
  '路径：{path}': 'Path: {path}',
  '输入 {domain} 以确认': 'Type {domain} to confirm',
  '返回列表': 'Back to list',
  '这个站点之前被移出管理，同域名+监听端口已被它占用。可在「已移出的站点」中查看；是否重新加入管理由你在那里确认。':
    'This site was previously removed from management and already uses this domain and listen port. You can view it under "Removed sites" and decide there whether to add it back.',
  '这些站点仍按原配置运行，只是不再由面板展示与修改。可随时重新加入管理。':
    'These sites still run with their existing configuration; they are just no longer shown or edited by the panel. You can add them back to management at any time.',
  '这张证书当前正被面板 HTTPS 使用':
    'This certificate is currently used by the panel for HTTPS',
  '这条证书记录当前没有任何站点引用，删除只会从面板移除这条记录，不影响任何文件。确认删除？':
    'This certificate record is not referenced by any site. Deleting it only removes the record from the panel and does not affect any files. Delete it?',
  '选择 DNS 服务商 API 凭证': 'Select a DNS provider API credential',
  '选择本机 pool（实时读取）': 'Select a local pool (read in real time)',
  '选择站点': 'Select a site',
  '部署': 'Deploy',
  '部署并生效': 'Deploy and apply',
  '部署证书': 'Deploy certificate',
  '配置已自动恢复到修改前。请根据以下错误修正内容后重新提交。':
    'The configuration was restored to its previous state. Fix the errors below and submit again.',
  '配置已被外部修改': 'Configuration changed externally',
  '配置文件已删除，但 nginx 重载失败：网站根目录未移入回收站，仍在原位置':
    'The configuration file was deleted, but nginx failed to reload: the site root directory was not moved to Trash and is still in place',
  '配置文件已删除，但 nginx 重载失败：网站根目录未移入回收站，仍在原位置。请先重载 nginx，再到文件管理中处理该目录。':
    'The configuration file was deleted, but nginx failed to reload: the site root directory was not moved to Trash and is still in place. Reload nginx first, then handle the directory under Files.',
  '重新加载将丢弃当前全部未保存修改，以服务端最新内容为准。确认继续？':
    'Reloading discards all unsaved changes and uses the latest server content. Continue?',
  '重新加载（丢弃本地编辑）': 'Reload (discard local edits)',
  '重新管理': 'Manage again',
  '重试': 'Retry',
  '重载 nginx': 'Reload nginx',
  '重载失败：配置已保留': 'Reload failed: configuration kept',
  '错误日志': 'Error log',
  '阿里云 AccessKeyId': 'Alibaba Cloud AccessKeyId',
  '阿里云 AccessKeySecret': 'Alibaba Cloud AccessKeySecret',
  '静态站点须填写根目录': 'Static sites require a root directory',
  '面板尚未配置证书': 'No certificate is configured for the panel yet',
  '面板访问证书': 'Panel access certificate',
  '高级选项': 'Advanced options',
  '默认沿用原 Host': 'Defaults to the original Host',
  '（将解除 {n} 张面板证书的部署关系）': '(Removes deployment links for {n} panel certificates)',
  '（无记录）': '(no record)',
  '（无输出）': '(no output)',
  '（无）': '(none)',
  '（服务端未返回原因）': '(no reason returned by the server)',
  '（服务端未返回错误行明细）': '(no error line details returned by the server)',
  '（空日志）': '(empty log)',
  '，已解除 {n} 张证书的部署关系': ', deployment links for {n} certificates were removed',
  '，网站根目录已移入回收站': ', the site root directory was moved to Trash',
  '：当前状态为「{status}」，仅有效/即将到期可部署':
    ': current status is "{status}"; only valid or expiring-soon certificates can be deployed',
  '；': '; ',
  '；配置已写入 {dir}（未能确认该目录是否被 nginx 加载，请核对页面提示）':
    '; configuration written to {dir} (could not confirm whether nginx loads this directory; check the page notice)',

  // ---- types/site.ts（错误文案表与呈现层纯函数） ----
  '保存失败：nginx -t 校验未通过，配置已自动回滚':
    'Save failed: nginx -t validation failed; the configuration was rolled back automatically',
  '配置已保存，但 nginx 重载失败': 'Configuration saved, but nginx failed to reload',
  '同域名+端口的站点已存在': 'A site with the same domain and port already exists',
  '监听端口非法（须为 1~65535）': 'Invalid listen port (must be 1-65535)',
  '域名形态非法（不允许空值、空格或通配符）':
    'Invalid domain format (empty values, spaces, and wildcards are not allowed)',
  '上游地址非法（须为 http(s)://host[:port] 形态）':
    'Invalid upstream address (must be in the form http(s)://host[:port])',
  '指定的 php-fpm pool 不存在': 'The specified php-fpm pool does not exist',
  '配置已被外部修改，请重新加载后编辑':
    'The configuration was changed externally. Reload before editing',
  '日志文件不存在或不可读': 'The log file does not exist or is unreadable',
  '未检出 nginx 或无法执行 nginx -t': 'nginx was not found or nginx -t cannot be run',
  '写前快照失败，本次写入未执行（配置未动）':
    'Failed to snapshot before writing; this write was not performed (configuration unchanged)',
  '内容非法：超过 1MiB 上限或非 UTF-8':
    'Invalid content: exceeds the 1 MiB limit or is not UTF-8',
  '该站点未启用 HTTPS，无法开启安全响应头':
    'This site does not use HTTPS, so security headers cannot be enabled',
  '面板创建的站点请使用删除，存量导入的站点请使用移出管理':
    'Use Delete for sites created by the panel; use Remove from management for imported sites',
  '该配置文件内还包含其他站点，不能整文件删除':
    'This configuration file also contains other sites and cannot be deleted as a whole',
  '网站根目录不满足移入回收站的条件，已保留在原位置':
    'The site root directory does not meet the conditions for moving to Trash and was left in place',
  '该站点仍部署着面板证书，请先解除部署再移出管理':
    'This site still has a panel certificate deployed. Undeploy it before removing the site from management',
  'nginx 没有加载任何可用于写入站点配置的目录':
    'nginx has not loaded any directory that can be used for site configuration',
  '证书不存在': 'Certificate not found',
  '证书状态不允许该操作': 'The certificate status does not allow this operation',
  '该域名已有生效中的 ACME 证书或进行中的申请':
    'An active ACME certificate or a pending request already exists for this domain',
  'ACME 签发/续期失败': 'ACME issuance/renewal failed',
  '证书仍被站点引用，请先解除部署': 'The certificate is still referenced by sites. Undeploy it first',
  '该站点当前未部署此证书': 'This site does not currently have this certificate deployed',
  '证书 PEM 非法（解析失败或超 1MiB）':
    'Invalid certificate PEM (parsing failed or exceeds 1 MiB)',
  'DNS 凭证不存在': 'DNS credential not found',
  '域名输入非法（siteId 与 domains 二选一；泛域名须为 *.domain 形态）':
    'Invalid domain input (provide either siteId or domains; wildcards must be in the form *.domain)',
  '未被 nginx 加载': 'Not loaded by nginx',
  '无法确认是否加载': 'Loading status unknown',
  '；新建站点已按默认顺序选择了目录 {dir}，请核对该目录是否被 nginx 加载':
    '; the new site used directory {dir} in the default order; check whether nginx loads that directory',
  '等': ' etc.',
  'nginx 当前加载的站点目录：{dirs}。': 'Site directories currently loaded by nginx: {dirs}. ',
  'nginx 当前没有加载面板管理的站点目录。':
    'nginx is not currently loading any site directory managed by the panel. ',
  '请在 nginx 配置文件（{conf}）的 http 段加入对 {dirs} 的 include，或把站点配置文件移动到已加载的目录':
    'Add an include for {dirs} to the http block of the nginx configuration file ({conf}), or move the site configuration files to a loaded directory',
  '请检查 nginx 配置文件（{conf}）的 include 设置，或把站点配置文件移动到已加载的目录':
    'Check the include settings in the nginx configuration file ({conf}), or move the site configuration files to a loaded directory',
  '有站点的配置文件没有被 nginx 加载': 'Some site configuration files are not loaded by nginx',
  '有 {count} 个站点的配置文件所在目录没有被 nginx 加载，修改后不会生效：{names}{more}（其余在行内标记）{fallback}':
    'The configuration directories for {count} sites are not loaded by nginx; changes will not take effect: {names}{more} (the rest are marked in their rows){fallback}',
  '无法新建站点': 'Cannot create new sites',
  '请在 {conf} 的 http 段加入一行，例如 include /etc/nginx/conf.d/*.conf;（目录取面板管理的三个目录之一），保存后点刷新':
    'Add a line to the http block of {conf}, for example include /etc/nginx/conf.d/*.conf; (use one of the three directories managed by the panel), save, and click Refresh',
  'nginx 配置读取不完整': 'Incomplete nginx configuration read',
  '未能完整读取 nginx 的配置引用，加载情况可能不准：{reason}{fallback}':
    'Could not fully read nginx include references; loading status may be inaccurate: {reason}{fallback}',
  '未能完整读取 nginx 的配置引用，加载情况可能不准{fallback}':
    'Could not fully read nginx include references; loading status may be inaccurate{fallback}',
  '请检查 {conf} 中 include 指向的文件是否可读；新建站点将写入：{dir}':
    'Check that the files referenced by include in {conf} are readable; new sites will be written to: {dir}',
  '（暂未确定）': '(not determined yet)',
  '无法读取 nginx 主配置（{conf}），无法确认面板管理的目录是否被加载{fallback}':
    'Cannot read the nginx main configuration ({conf}); cannot confirm whether directories managed by the panel are loaded{fallback}',
  '新建站点时将按默认顺序（sites-enabled > conf.d > vhost.d）选择目录，请确认该目录已被 nginx 加载；并检查配置文件路径与读取权限':
    'New sites will use the default directory order (sites-enabled > conf.d > vhost.d). Confirm that nginx loads that directory, and check the configuration file path and read permissions',
  'nginx 还加载了面板管理范围之外的站点配置目录：{dirs}；这些目录中的站点不会出现在面板里':
    'nginx also loads site configuration directories outside the panel-managed scope: {dirs}. Sites in these directories do not appear in the panel',
  '如需在面板中管理，请把站点配置放入面板管理的目录':
    'To manage them in the panel, move the site configuration files into a panel-managed directory',
  '主配置：{conf}': 'Main config: {conf}',
  '已被加载': 'loaded',
  '未被加载': 'not loaded',
  '可放入新站点配置': 'accepts new site configuration',
  '不可放入新配置': 'does not accept new configuration',
  '目录不存在': 'directory does not exist',
  '不可写': 'not writable',
  '{dir}（{parts}）': '{dir} ({parts})',
  '，': ', ',
  '新建站点将写入：{dir}': 'New sites will be written to: {dir}',
  '该站点没有网站根目录': 'This site has no site root directory',
  '该站点的各配置块声明的根目录不一致':
    'The server blocks for this site declare different root directories',
  '该目录同时被其他站点使用，不能整体移入回收站':
    'This directory is also used by other sites and cannot be moved to Trash as a whole',
  '该目录属于系统目录或面板自身使用的目录，不允许移入回收站':
    'This directory belongs to the system or is used by the panel itself and cannot be moved to Trash',
  '该目录本身是一个符号链接，为避免误动其他位置的内容不会移入回收站':
    'This directory is a symbolic link; to avoid affecting content elsewhere, it will not be moved to Trash',
  '该目录是一个挂载点，不允许移入回收站':
    'This directory is a mount point and cannot be moved to Trash',
  '网站目录与回收站不在同一块磁盘上，无法移入回收站':
    'The site directory and Trash are on different disks, so the directory cannot be moved to Trash',
  '该路径不是一个目录，无法移入回收站':
    'This path is not a directory and cannot be moved to Trash',
  '网站根目录路径无效，无法移入回收站':
    'The site root directory path is invalid and cannot be moved to Trash',
  '网站根目录已不存在，无需处理': 'The site root directory no longer exists; no action needed',
  '网站根目录暂时无法移入回收站': 'The site root directory cannot be moved to Trash right now',
  '站点已删除，但网站根目录未能移入回收站，仍在原位置。原因：{reason}。可到文件管理中手动处理':
    'The site was deleted, but the site root directory could not be moved to Trash and remains in place. Reason: {reason}. You can handle it manually under Files',
  '站点已删除；网站根目录已不存在，未做处理':
    'The site was deleted; the site root directory no longer exists and was not touched',
  '站点已删除；因 nginx 重载失败，网站根目录未移入回收站，仍在原位置':
    'The site was deleted; because nginx failed to reload, the site root directory was not moved to Trash and remains in place',
  '证书部署关系记录清理未完成，可到证书页检查':
    'Certificate deployment records were not fully cleaned up. Check the Certificates page',
  '已开启': 'Enabled',
  '未开启': 'Not enabled',
  '未发现面板添加的响应头，手工编写的已保留':
    'No headers added by the panel were found; manually written headers were kept',
  '已开启安全响应头并生效': 'Security headers enabled and active',
  '已关闭安全响应头并生效': 'Security headers disabled and active'
}

export default dict
