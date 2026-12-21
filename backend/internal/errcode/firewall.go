package errcode

// firewall 模块错误码（api-firewall.md §3.4，FW_001~015——v1.0 10 个 + v1.1
// 五个〔FW_011~015〕；鉴权/CSRF/越界/参数绑定复用 AUTH 码族）。symbol 即契约
// code 列原值，经响应包络 code 字段上线符号串。
var (
	// ErrFwInvalidRuleParam FW_001 端口/端口段/协议/动作取值非法（1-65535、N≤M、枚举值域；R-14/D-05）。
	ErrFwInvalidRuleParam = New("FW_001", "端口/端口段/协议/动作取值非法", "Invalid port/port range/protocol/action value")
	// ErrFwInvalidSource FW_002 来源限制 CIDR 非法（IPv4/IPv6 网段格式，D-05）。
	ErrFwInvalidSource = New("FW_002", "来源限制 CIDR 非法（须为 IPv4/IPv6 网段格式）", "Invalid source restriction CIDR (must be IPv4/IPv6 network format)")
	// ErrFwRuleNotFound FW_003 删除目标不存在（面板外已删，D-07；不静默成功）。
	ErrFwRuleNotFound = New("FW_003", "删除目标规则不存在（可能已在面板外被删除）", "Target rule to delete does not exist (may have been deleted outside the panel)")
	// ErrFwActionNotSupported FW_004 动作不在当前后端支持面（firewalld×limit——
	// deny/reject 经富规则支持〔D-13〕；none 后端全部动作；I-04/D-01）。
	ErrFwActionNotSupported = New("FW_004", "该动作不在当前防火墙后端支持面内", "This action is not supported by the current firewall backend")
	// ErrFwPanelPortAtRisk FW_005 面板端口涉险且未确认（I-05/D-06；data 携带命中详情，
	// confirmDanger=true 后重提交放行——保护不阻止操作本身；v1.1 三维度共用——
	// data.hit ∈ panel_port / client_source / zone_switch，D-16）。
	ErrFwPanelPortAtRisk = New("FW_005", "操作可能使面板失去访问入口，需二次确认", "This operation may lock the panel out; confirmation required")
	// ErrFwRuleAlreadyExists FW_006 等价规则已存在（ufw skipping/firewalld already enabled 语义透传，D-07）。
	ErrFwRuleAlreadyExists = New("FW_006", "等价规则已存在", "An equivalent rule already exists")
	// ErrFwRuntimeApplyFailed FW_007 firewalld permanent 已写入、runtime 应用失败（D-08 两层状态；不回滚）。
	ErrFwRuntimeApplyFailed = New("FW_007", "规则已写入永久配置，但运行态应用失败（重启后生效）", "Rule written to persistent configuration, but runtime apply failed (effective after restart)")
	// ErrFwBackendExecFailed FW_008 后端命令执行失败（data.reason 如实携带）。
	ErrFwBackendExecFailed = New("FW_008", "防火墙后端命令执行失败", "Firewall backend command execution failed")
	// ErrFwNoBackend FW_009 backend=none 时访问规则面（I-01：不返回空规则列表——无后端≠无规则）。
	ErrFwNoBackend = New("FW_009", "未检测到防火墙后端（ufw/firewalld）", "No firewall backend detected (ufw/firewalld)")
	// ErrFwBackendNotActive FW_010 后端已识别但不可用（如 firewalld 服务停止）；不返回过期数据（I-01）。
	ErrFwBackendNotActive = New("FW_010", "防火墙后端已识别但当前不可用（未运行）", "Firewall backend detected but currently unavailable (not running)")
)

// v1.1 错误码（api-firewall.md v1.1 §3.4；FW_011~015 接 FW_010 号段接力）。
var (
	// ErrFwInvalidAddress FW_011 名单条目的来源地址非法（须为单个 IPv4 / IPv6
	// 地址或 CIDR 网段；D-15）。
	ErrFwInvalidAddress = New("FW_011", "来源地址非法（须为单个 IP 地址或 IP 网段）", "Invalid source address (must be a single IP address or IP network)")
	// ErrFwInvalidService FW_012 服务名非法或不存在于候选清单（形态白名单 +
	// --get-services 存在性；D-14）。
	ErrFwInvalidService = New("FW_012", "服务名非法或当前系统中不存在该服务", "Invalid service name or service does not exist on this system")
	// ErrFwFeatureNotSupported FW_013 当前后端不具备该能力面（如 ufw 访问服务
	// 规则 / 区域接口；不返回空清单——后端不支持 ≠ 无规则，D-19）。
	ErrFwFeatureNotSupported = New("FW_013", "当前防火墙后端不支持此能力", "Current firewall backend does not support this capability")
	// ErrFwZoneNotFound FW_014 区域名非法或不存在（区域清单实况复核；D-18）。
	ErrFwZoneNotFound = New("FW_014", "区域名非法或不存在", "Invalid or non-existent zone name")
	// ErrFwInterfaceNotFound FW_015 网卡名非法或不存在于主机网卡清单（D-18）。
	ErrFwInterfaceNotFound = New("FW_015", "网卡名非法或主机上不存在该网卡", "Invalid interface name or interface does not exist on host")
)

// v1.2 错误码（api-firewall.md v1.2 §C；FW_016~020 接力）。
var (
	// ErrFwHighRiskConfirm FW_016 高风险动作需二次确认（v1.2，D-21）；
	// data={action, risk:"high_risk", hint}。
	ErrFwHighRiskConfirm = New("FW_016", "高风险操作需要二次确认", "High-risk operation requires confirmation")
	// ErrFwInvalidCountryCode FW_017 国家/地区代码非法（v1.2，D-26）；data={countryCode}。
	ErrFwInvalidCountryCode = New("FW_017", "国家/地区代码非法", "Invalid country/region code")
	// ErrFwGeoSourceFailed FW_018 国家地址段列表拉取/校验失败（v1.2，D-26）；
	// data={countryCode, reason}。
	ErrFwGeoSourceFailed = New("FW_018", "国家地址段列表拉取或校验失败", "Failed to fetch or validate the country address list")
	// ErrFwIcmpTypeInvalid FW_019 ICMP 类型非法或不在候选清单（v1.2，D-24）；
	// data={icmpType}。
	ErrFwIcmpTypeInvalid = New("FW_019", "ICMP 类型非法或不在系统候选清单中", "Invalid ICMP type or not in the system candidate list")
	// ErrFwInvalidAppProfile FW_020 应用配置名非法或不存在（v1.2，D-28）；data={app}。
	ErrFwInvalidAppProfile = New("FW_020", "应用配置名非法或不存在", "Invalid or non-existent application profile")
)
