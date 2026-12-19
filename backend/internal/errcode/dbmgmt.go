package errcode

// database-mgmt（数据库管理）模块错误码（api-database-mgmt.md §3.4 v2.3，
// DBM_001~028 契约码 + DBM_029 引擎操作被拒〔A-DB13 编号裁定〕；鉴权/CSRF/
// 越界/参数校验复用 AUTH 码族）。symbol 即契约 code 列原值，经响应包络
// code 字段上线符号串。
var (
	// ErrDBMInvalidInstanceID DBM_001 instanceId 非法（R-14）。
	ErrDBMInvalidInstanceID = New("DBM_001", "instanceId 非法", "Invalid instanceId")
	// ErrDBMInstanceNotFound DBM_002 实例档案不存在（已移除/从未纳管）。
	ErrDBMInstanceNotFound = New("DBM_002", "实例不存在", "Instance not found")
	// ErrDBMInstanceUnreachable DBM_003 连接状态 unreachable（治理/观测前置拒绝；
	// data.reason；启停实例归 service-mgmt）。
	ErrDBMInstanceUnreachable = New("DBM_003", "实例连接不可达", "Instance connection unreachable")
	// ErrDBMCredentialsNotSet DBM_004 实例未配置凭据（data.hint=credentials）。
	ErrDBMCredentialsNotSet = New("DBM_004", "实例未配置账号密码", "No credentials configured for the instance")
	// ErrDBMCredentialsInvalid DBM_005 凭据验证失败=认证被拒（data.reason；不落库，D-03）。
	ErrDBMCredentialsInvalid = New("DBM_005", "账号密码验证失败：认证被拒", "Credential verification failed: authentication rejected")
	// ErrDBMConnTestFailed DBM_006 凭据验证失败=网络/socket 层（data.reason；不落库）。
	ErrDBMConnTestFailed = New("DBM_006", "账号密码验证失败：连接失败", "Credential verification failed: connection failed")
	// ErrDBMDatabaseNotFound DBM_007 目标库不存在（实况校验）。
	ErrDBMDatabaseNotFound = New("DBM_007", "目标数据库不存在", "Target database does not exist")
	// ErrDBMDatabaseExists DBM_008 同名库已存在（实况）。
	ErrDBMDatabaseExists = New("DBM_008", "同名数据库已存在", "A database with the same name already exists")
	// ErrDBMDBUserNotFound DBM_009 目标用户不存在（实况）。
	ErrDBMDBUserNotFound = New("DBM_009", "目标数据库用户不存在", "Target database user does not exist")
	// ErrDBMDBUserExists DBM_010 同名同 host 用户已存在（实况）。
	ErrDBMDBUserExists = New("DBM_010", "同名同 host 用户已存在", "A user with the same name and host already exists")
	// ErrDBMGrantNotFound DBM_011 revoke 目标授权关系不存在（实况，D-10）。
	ErrDBMGrantNotFound = New("DBM_011", "授权关系不存在", "Grant relationship does not exist")
	// ErrDBMDumpFailed DBM_012 mysqldump 执行失败（data.reason；不虚构成功）。
	ErrDBMDumpFailed = New("DBM_012", "数据库导出失败", "Database export failed")
	// ErrDBMImportFailed DBM_013 导入执行失败（data.reason；不自动回滚）。
	ErrDBMImportFailed = New("DBM_013", "数据库导入失败", "Database import failed")
	// ErrDBMDumpSizeExceeded DBM_014 导入文件超过 512MiB（D-06）。
	ErrDBMDumpSizeExceeded = New("DBM_014", "导入文件超过大小上限（512MiB）", "Import file exceeds the size limit (512MiB)")
	// ErrDBMKeyNotFound DBM_015 TTL 查询的 key 不存在（实况；过期即消失）。
	ErrDBMKeyNotFound = New("DBM_015", "key 不存在", "Key does not exist")
	// ErrDBMInstanceBusy DBM_016 实例有导出/导入在途（D-12 内存任务表）。
	ErrDBMInstanceBusy = New("DBM_016", "实例有导出/导入任务正在进行，请稍后重试", "An export/import task is already running on this instance, please try again later")
	// ErrDBMInvalidPattern DBM_017 key 匹配模式非法（R-14；禁 KEYS 全量语义）。
	ErrDBMInvalidPattern = New("DBM_017", "key 匹配模式非法", "Invalid key match pattern")
	// ErrDBMEngineMismatch DBM_018 接口与实例引擎不符（I-05 前置链）。
	ErrDBMEngineMismatch = New("DBM_018", "接口与实例引擎不符", "Endpoint does not match the instance engine")
	// ErrDBMCredSyncFailed DBM_019 引擎侧改密成功、面板密文同步失败（D-05；
	// data.recoverHint=credentials；不回滚引擎侧）。
	ErrDBMCredSyncFailed = New("DBM_019", "密码已修改，但面板保存的账号密码同步失败", "Password has been changed, but syncing the credentials saved by the panel failed")
	// ErrDBMIdentityConflict DBM_020 连接目标纠正后 identity_key 冲突（I-01/D-03）。
	ErrDBMIdentityConflict = New("DBM_020", "连接目标与既有实例档案冲突", "Connection target conflicts with an existing instance record")
	// ErrDBMChannelUnavailable DBM_021 引擎客户端通道不可用（mysql/redis-cli
	// 二进制未检出；data.reason。区别于 DBM_006 网络不可达——实例可能正常，
	// 是宿主机缺客户端，v0.1.4 凭据 INTERNAL bug 修复轮补齐）。
	ErrDBMChannelUnavailable = New("DBM_021", "数据库命令行工具不可用（宿主机未安装 mysql/redis-cli）", "Database command-line tool unavailable (mysql/redis-cli not installed on host)")
	// ErrDBMTableNotFound DBM_022 目标表不存在（实况校验；table/structure、
	// table/drop、row/* 前置，api v2.3 §3.4）。
	ErrDBMTableNotFound = New("DBM_022", "目标表不存在", "Target table does not exist")
	// ErrDBMNoSinglePK DBM_023 表无单列主键，行写禁用（I-10/D-22；data.reason
	// 如实提示——无主键/复合主键；服务端为最终守卫）。
	ErrDBMNoSinglePK = New("DBM_023", "该表无单列主键，不支持行级编辑/删除", "This table has no single-column primary key; row editing/deletion is not supported")
	// ErrDBMRowNotFound DBM_024 行定位失败（WHERE 主键=旧值匹配 0 行——行已
	// 删除或主键值已被面板外修改；不静默成功）。
	ErrDBMRowNotFound = New("DBM_024", "行已不存在或主键值已被修改", "Row no longer exists or its primary key value has been modified")
	// ErrDBMCollectionNotFound DBM_025 目标集合不存在（实况校验；mcoll/drop、
	// mdoc/* 前置）。
	ErrDBMCollectionNotFound = New("DBM_025", "目标集合不存在", "Target collection does not exist")
	// ErrDBMInvalidDocumentJSON DBM_026 文档 JSON 非法（服务端校验 R-14；
	// mdoc/insert、mdoc/update）。
	ErrDBMInvalidDocumentJSON = New("DBM_026", "文档 JSON 非法", "Invalid document JSON")
	// ErrDBMDocumentNotFound DBM_027 目标文档不存在（_id 定位匹配 0——已删除/
	// 从未存在；mdoc/update、mdoc/delete；不静默成功）。
	ErrDBMDocumentNotFound = New("DBM_027", "文档已不存在", "Document no longer exists")
	// ErrDBMSystemDatabaseProtected DBM_028 Mongo 系统库（admin/config/local）
	// 删除保护（I-12/D-25；mdb/dropdb 服务端硬校验）。
	ErrDBMSystemDatabaseProtected = New("DBM_028", "系统库（admin/config/local）不可删除", "System database (admin/config/local) cannot be deleted")
	// ErrDBMEngineUnauthorized DBM_029 引擎操作被拒（凭据账户权限不足——
	// MongoDB Unauthorized（code 13）类；data.reason。区别于 DBM_005 认证被拒
	// （身份错）——这是身份对但无权执行该命令）。
	// 编号沿革（A-DB13）：v0.1.4 修复轮原占 DBM_022；api v2.3 §3.4 定稿
	// DBM_022=TABLE_NOT_FOUND，本码续接空号改 DBM_029（语义不变，前端映射
	// 须同步——见 backend/tasks.md 增量轮裁定表）。
	ErrDBMEngineUnauthorized = New("DBM_029", "引擎操作被拒（当前账号权限不足）", "Engine operation rejected (current account has insufficient permissions)")
	// ErrDBMBackupTargetUnsupported DBM_030 备份目标不支持（v0.7 api v2.5）：
	// 进程内 OHS MongoDumpTarget 对 socket 连接方式的 mongodb 实例拒绝提供
	// 连接信息与登录信息（data.reason="socket_mode"，零文件生成）——仅由进程内
	// OHS 返回、无 HTTP 接口直接产生；消费方 cron-backup 执行期按失败如实记录
	//（任务保存阶段已按 InstanceArchive 提前以 CB_001 拒绝）。socket 方式备份
	// 已裁决不支持（D0 §8.1，2026-11-30 用户接受，不放宽）。
	ErrDBMBackupTargetUnsupported = New("DBM_030", "备份目标不支持", "Backup target not supported")
	// ErrDBMTableExists DBM_031 同名表已存在（建表实况前置）。
	ErrDBMTableExists = New("DBM_031", "同名表已存在", "A table with the same name already exists")
	// ErrDBMSQLRejected DBM_032 工作台语句被拒（空语句，或除末尾分号外还有分号）。
	ErrDBMSQLRejected = New("DBM_032", "语句为空，或一次写了多条语句", "Statement is empty or contains multiple statements")
	// ErrDBMSQLFailed DBM_033 语句执行失败（data.reason 为引擎原文或超时说明）。
	ErrDBMSQLFailed = New("DBM_033", "语句执行失败", "Statement execution failed")
	// ErrDBMKeyWriteFailed DBM_034 Redis 键写入失败（data.reason；不含完整大值）。
	ErrDBMKeyWriteFailed = New("DBM_034", "键操作失败", "Key operation failed")
)
