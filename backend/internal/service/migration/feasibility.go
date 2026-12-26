package migration

import (
	"context"
	"strings"
)

// feasibility.go 是迁移可行性判定（S-93-01）与「已处理」读时推导（⚠️A3/A4）：
// 按编译期内置规则逐项判定 migratable / manual / unmigratable + 风险/原因/人工
// 指引 + 建议迁移顺序（环境 → 站点/证书 → 数据库 → 计划任务/防火墙 → 容器/Node
// 项目）；按提供方既有登记/纳管实况推导 processed；读取提供方实况失败保守判 manual。

// evaluateItems 对扫描结果逐项判定（原地更新 items 并返回）。
func (s *Service) evaluateItems(ctx context.Context, items []MigrationItem, sc *scanContext) []MigrationItem {
	_ = ctx
	counters := map[int]int{}
	for i := range items {
		it := &items[i]
		it.Processed = deriveProcessed(it, sc)
		it.SuggestedOrder = nextOrder(counters, orderBase(it))
		it.Risk = nil
		it.Reason = nil
		it.Guidance = nil
		if !sc.factsOK {
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("无法读取面板既有登记实况，请稍后重试")
			it.Guidance = strPtr("确认面板服务运行正常后重新扫描")
			continue
		}
		s.evaluateOne(it, sc)
	}
	return items
}

// orderBase 返回类别的建议顺序基数（环境 10 / 站点证书 20 / 数据库 30 /
// 计划任务防火墙 40 / Node 项目与容器 15~17 归入环境阶段之后）。
func orderBase(it *MigrationItem) int {
	switch it.Category {
	case CategoryEnvContainer:
		switch it.Kind {
		case "env_service":
			return 10
		case "node_project":
			return 15
		case "docker_container":
			return 16
		case "compose_project":
			return 17
		}
		return 10
	case CategorySiteCert:
		if it.Kind == "cert" {
			return 22
		}
		return 20
	case CategoryDatabase:
		return 30
	case CategoryCronFirewall:
		if it.Kind == "firewall_rule" {
			return 42
		}
		return 40
	}
	return 90
}

func nextOrder(counters map[int]int, base int) int {
	n := counters[base]
	counters[base] = n + 1
	return base + n
}

// deriveProcessed 读时推导「已处理」（按提供方既有登记/纳管实况；不落清单台账）。
func deriveProcessed(it *MigrationItem, sc *scanContext) bool {
	if !sc.factsOK {
		return false
	}
	switch it.Kind {
	case "site":
		d, ok := it.Detail.(*SiteDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.Sites {
			if d.ConfigFile != "" && f.SourceFile == d.ConfigFile {
				return true
			}
			if domainsOverlap(d.Domains, f.Domains) {
				return true
			}
		}
		return false
	case "cert":
		d, ok := it.Detail.(*CertDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.Certs {
			if domainsOverlap(d.Domains, f.Domains) {
				return true
			}
		}
		return false
	case "env_service":
		d, ok := it.Detail.(*EnvServiceDetail)
		if !ok {
			return false
		}
		if f, ok := sc.facts.Envs[d.EnvType]; ok && f.Installed {
			return true
		}
		return false
	case "node_project":
		d, ok := it.Detail.(*NodeProjectDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.NodeProjects {
			if (d.ProjectDir != "" && f.ProjectDir == d.ProjectDir) || (it.Name != "" && f.Name == it.Name) {
				return true
			}
		}
		return false
	case "db_instance":
		d, ok := it.Detail.(*DBInstanceDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.Databases {
			if f.Engine != d.Engine || f.ConnMode != d.ConnMode {
				continue
			}
			if d.ConnMode == ConnModeSocket {
				if f.SocketPath != "" && d.SocketPath != nil && f.SocketPath == *d.SocketPath {
					return true
				}
				continue
			}
			if f.Host == "" && f.Port == 0 {
				return true
			}
			if d.Host != nil && d.Port != nil && f.Host == *d.Host && f.Port == *d.Port {
				return true
			}
		}
		return false
	case "cron_job":
		d, ok := it.Detail.(*CronJobDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.Crons {
			if f.Command != d.Command {
				continue
			}
			if d.CronExpr == "" || f.Expr == d.CronExpr {
				return true
			}
		}
		return false
	case "firewall_rule":
		d, ok := it.Detail.(*FirewallRuleDetail)
		if !ok {
			return false
		}
		for _, f := range sc.facts.Firewall {
			if f.PortRange == d.PortRange && f.Protocol == d.Protocol {
				return true
			}
		}
		return false
	case "docker_container", "compose_project":
		// 容器/Compose 沿用 docker-mgmt 既有发现与识别，不重复登记（视为已纳管）。
		return true
	}
	return false
}

func domainsOverlap(a, b []string) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for _, x := range a {
		for _, y := range b {
			if x != "" && strings.EqualFold(x, y) {
				return true
			}
		}
	}
	return false
}

// evaluateOne 单项可行性规则。
func (s *Service) evaluateOne(it *MigrationItem, sc *scanContext) {
	if it.forceManual {
		it.Feasibility = FeasibilityManual
		it.Reason = strPtrOrNil(it.forceReason)
		it.Guidance = strPtrOrNil(it.forceGuidance)
		it.Risk = strPtrOrNil(it.forceRisk)
		return
	}
	switch it.Kind {
	case "env_service":
		d := it.Detail.(*EnvServiceDetail)
		if f, ok := sc.facts.Envs[d.EnvType]; ok && f.Standard {
			d.ConflictsWithStandard = true
		}
		switch {
		case d.ConflictsWithStandard:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("系统已存在标准版环境，需人工确认冲突处理")
			it.Guidance = strPtr("在环境管理中确认标准版与宝塔装服务并存情况后再接管")
		case !fileExistsInFS(s.fs, d.BinaryPath):
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("服务二进制缺失，无法按原路径接管")
			it.Guidance = strPtr("确认宝塔服务安装完整性后重新扫描")
		default:
			it.Feasibility = FeasibilityMigratable
			it.Risk = strPtr("按宝塔原路径接管为外部环境（外部/宝塔装），不重装不替换不强制启停")
		}
	case "node_project":
		d := it.Detail.(*NodeProjectDetail)
		switch {
		case !d.PM2Detected:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("未识别到 PM2 进程，需人工确认启动方式")
			it.Guidance = strPtr("确认项目 PM2 进程后重新扫描，或在应用管理中手工登记该项目")
		case d.StartMode == "unknown":
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("启动方式无法识别，需人工确认")
			it.Guidance = strPtr("确认项目启动命令后重新扫描，或在应用管理中手工登记该项目")
		default:
			it.Feasibility = FeasibilityMigratable
			it.Risk = strPtr("接管既有 PM2 进程为 Node 项目档案，不重复启动不重装依赖")
		}
	case "docker_container", "compose_project":
		it.Feasibility = FeasibilityMigratable
	case "site":
		d := it.Detail.(*SiteDetail)
		it.Feasibility = FeasibilityMigratable
		switch {
		case d.RenewalScriptPath != nil:
			it.Risk = strPtr("站点引用宝塔自动续期脚本，迁移后需人工确认证书续期方式")
		case len(d.Domains) == 0:
			it.Risk = strPtr("站点未配置 server_name，导入后需人工确认访问域名")
		}
	case "cert":
		d := it.Detail.(*CertDetail)
		switch {
		case d.RenewalScriptPath != nil:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("宝塔自动续期脚本不直接迁移，需人工确认迁移后证书续期方式")
			it.Guidance = strPtr("迁移后在 SSL 证书页人工确认并配置该证书的续期方式（不自动签发或替换证书）")
		case !d.KeyPathPresent:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("未找到证书私钥文件引用，无法完整接管")
			it.Guidance = strPtr("确认证书与私钥路径完整后重新扫描")
		default:
			it.Feasibility = FeasibilityMigratable
			it.Risk = strPtr("证书保留原路径接管（imported/letsencrypt），不自动重新签发或续期")
		}
	case "db_instance":
		d := it.Detail.(*DBInstanceDetail)
		switch {
		case d.Engine == DBEnginePostgres:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("PostgreSQL 实例需人工登记（默认不自动登记）")
			it.Guidance = strPtr("到数据库管理页手工添加该 PostgreSQL 实例并配置凭据")
		case !d.CredentialReady:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("缺少可用凭据或连通性校验未通过，请到数据库管理配置凭据")
			it.Guidance = strPtr("在数据库管理页为该实例配置并验证凭据后重新扫描")
		default:
			it.Feasibility = FeasibilityMigratable
			it.Risk = strPtr("数据原地保留，不搬库不重启；凭据由提供方加密落库、零回显")
		}
	case "cron_job":
		d := it.Detail.(*CronJobDetail)
		switch {
		case d.DependsOnPanelPath:
			it.Feasibility = FeasibilityManual
			it.Reason = strPtr("计划任务命令引用宝塔路径，需人工改为斗拱路径后导入")
			it.Guidance = strPtr("将命令中的宝塔脚本路径改为新路径或经斗拱计划任务重建后重新扫描")
		default:
			it.Feasibility = FeasibilityMigratable
			if d.Origin == "crontab_existing" {
				it.Risk = strPtr("接管 root crontab 既有条目，不重复写入")
			} else {
				it.Risk = strPtr("按等价命令导入面板任务")
			}
		}
	case "firewall_rule":
		d := it.Detail.(*FirewallRuleDetail)
		if !d.Mappable {
			it.Feasibility = FeasibilityManual
			reason := "规则超出当前防火墙后端可映射能力，需人工处理（不删除原规则）"
			if d.MappedNote != nil && *d.MappedNote != "" {
				reason = *d.MappedNote
			}
			it.Reason = strPtr(reason)
			it.Guidance = strPtr("到防火墙页按等价端口/协议/来源手工添加放行规则（不删除原规则）")
		} else {
			it.Feasibility = FeasibilityMigratable
			it.Risk = strPtr("在当前防火墙后端能力内幂等导入；命中面板端口沿用面板端口保护")
		}
	default:
		it.Feasibility = FeasibilityManual
		it.Reason = strPtr("未知迁移项类型，保守判为需人工")
		it.Guidance = strPtr("确认该对象类型后手工处理")
	}
}

// summaryOf 统计全量扫描结果（preview summary 基于筛选前全量）。
func summaryOf(items []MigrationItem) PreviewSummary {
	s := PreviewSummary{Total: len(items)}
	for _, it := range items {
		switch it.Feasibility {
		case FeasibilityMigratable:
			s.Migratable++
		case FeasibilityManual:
			s.Manual++
		case FeasibilityUnmigratable:
			s.Unmigratable++
		}
		if it.Processed {
			s.Processed++
		}
	}
	return s
}
