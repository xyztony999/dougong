package errcode

// migration 错误码（api-migration.md v1.0 §3.4，MIG_001~026；鉴权/CSRF/越界复用
// account-auth 码族 AUTH_001/002/003/008，限流复用 panel-core RATE_LIMITED）。
//
// 执行期错误码（MIG_007/008/009/012/015/019/022）主要经 task.error 文本与
// item_results.reason 呈现；同步前置拒绝码以失败包络返回（data 载荷见各码说明）。
var (
	// ErrMigInvalidParam MIG_001 参数错误（body/query 绑定失败、必填缺失、枚举值
	// 非法、分页越界、items 为空或超上限、taskId 非正整数、confirmText 缺失等）；
	// data.reason（可含 fields）；全部接口。
	ErrMigInvalidParam = New("MIG_001", "参数错误", "Invalid parameters")
	// ErrMigItemNotFound MIG_002 preview/detail 的 itemId 不在当前扫描结果；
	// data.itemId。
	ErrMigItemNotFound = New("MIG_002", "迁移项已变化，请刷新预览", "The migration item has changed; refresh the preview")
	// ErrMigInvalidSelection MIG_003 task/apply 勾选项含不合规项（不存在/需人工/
	// 不可迁/已处理）——整体拒绝；data.items:[{itemId, reason, feasibility?}]。
	ErrMigInvalidSelection = New("MIG_003", "所选迁移项不可迁移，请刷新预览后重试", "The selected migration items cannot be migrated; refresh the preview and try again")
	// ErrMigTaskInFlight MIG_004 全机已有在途迁移任务（pending/running）——重复
	// 发起拒绝；data.taskId 指向在途任务。
	ErrMigTaskInFlight = New("MIG_004", "已有迁移任务正在进行，请等待其完成", "Another migration task is already in progress; wait for it to finish")
	// ErrMigTaskNotFound MIG_005 taskId 不存在；data.taskId。
	ErrMigTaskNotFound = New("MIG_005", "迁移任务不存在", "Migration task not found")
	// ErrMigTaskStateConflict MIG_006 任务动作/状态不允许该操作；data.reason
	// （可附 data.rollbackTaskId）。
	ErrMigTaskStateConflict = New("MIG_006", "当前任务状态不允许该操作", "The current task state does not allow this operation")
	// ErrMigBackupFailed MIG_007 迁移前快照生成失败——apply 任务 failed 且不执行；
	// 写入 task.error 文本（MIG_007: 迁移前备份失败[: reason]）。
	ErrMigBackupFailed = New("MIG_007", "迁移前备份失败", "Pre-migration backup failed")
	// ErrMigApplyFailed MIG_008 迁移执行失败——task.error 文本。
	ErrMigApplyFailed = New("MIG_008", "迁移执行失败", "Migration execution failed")
	// ErrMigRollbackFailed MIG_009 迁移回滚执行失败——task.error 文本。
	ErrMigRollbackFailed = New("MIG_009", "迁移回滚失败", "Migration rollback failed")
	// ErrMigSwitchUnsupported MIG_010 标准版切换不支持（目标非已接管外部宝塔装
	// 服务/发行版或包管理器不在支持矩阵/服务类型不在首批六类）；data.reason。
	ErrMigSwitchUnsupported = New("MIG_010", "标准版切换不支持该目标", "Switching to the standard version is not supported for this target")
	// ErrMigSwitchNotExecutable MIG_011 标准版切换预检结论为 manual，不可执行；
	// data.reason + data.conclusion:"manual"。
	ErrMigSwitchNotExecutable = New("MIG_011", "标准版切换需人工处理后再执行", "The standard-version switch requires manual handling before it can run")
	// ErrMigSwitchFailed MIG_012 标准版切换执行失败——task.error 文本。
	ErrMigSwitchFailed = New("MIG_012", "标准版切换失败", "Standard-version switch failed")
	// ErrMigServiceNotStandard MIG_013 目标服务当前不是「标准版」登记状态；
	// data.service。
	ErrMigServiceNotStandard = New("MIG_013", "目标服务当前不是标准版登记状态", "The target service is not registered as a standard version")
	// ErrMigSwitchRollbackUnsupported MIG_014 切换回滚存在不可自动回滚的数据
	// 格式/目录变更，拒绝并给人工指引；data.reason。
	ErrMigSwitchRollbackUnsupported = New("MIG_014", "该服务存在不可自动回滚的变更，请按指引人工处理", "This service has changes that cannot be rolled back automatically; follow the manual guidance")
	// ErrMigSwitchRollbackFailed MIG_015 标准版切换回滚执行失败——task.error 文本。
	ErrMigSwitchRollbackFailed = New("MIG_015", "标准版切换回滚失败", "Standard-version switch rollback failed")
	// ErrMigCleanupBlocked MIG_016 残留清理存在未迁移依赖阻断；data.findings。
	ErrMigCleanupBlocked = New("MIG_016", "存在未迁移依赖，已阻断清理", "Unmigrated dependencies block cleanup")
	// ErrMigCleanupConfirmMismatch MIG_017 清理确认文本 confirmText 不等于服务端
	// 确认短语——不执行任何动作；data.reason（不返回正确短语）。
	ErrMigCleanupConfirmMismatch = New("MIG_017", "确认文本与服务端确认短语不一致", "The confirmation text does not match the server confirmation phrase")
	// ErrMigCleanupItemInvalid MIG_018 清理项不合法/不可清理/不在当前预览结果；
	// data.items:[{itemId, reason}]。
	ErrMigCleanupItemInvalid = New("MIG_018", "所选清理项不可清理，请刷新清理预览后重试", "The selected cleanup items cannot be cleaned; refresh the cleanup preview and try again")
	// ErrMigCleanupFailed MIG_019 残留清理执行失败——task.error 文本。
	ErrMigCleanupFailed = New("MIG_019", "清理宝塔残留失败", "Failed to clean up Baota leftovers")
	// ErrMigRestoreUnavailable MIG_020 清理恢复前置不可用（隔离目录/清理清单缺失、
	// 不可读、与任务不符，或隔离目录条目 sha256 与清单不符）；data.reason。
	ErrMigRestoreUnavailable = New("MIG_020", "隔离目录或清理清单不可用，无法恢复", "The quarantine directory or cleanup manifest is unavailable; restore is not possible")
	// ErrMigRestoreConflict MIG_021 清理恢复冲突（原路径已存在/不可写/空间不足）；
	// data.reason（可附 data.itemId）。
	ErrMigRestoreConflict = New("MIG_021", "恢复目标路径存在冲突或不可写", "The restore target path conflicts or is not writable")
	// ErrMigRestoreFailed MIG_022 残留清理恢复执行失败——task.error 文本。
	ErrMigRestoreFailed = New("MIG_022", "清理恢复失败", "Cleanup restore failed")
	// ErrMigUnsupportedPlatform MIG_023 非 Linux / 无 systemd 环境不支持迁移；
	// data.reason。
	ErrMigUnsupportedPlatform = New("MIG_023", "当前环境不支持迁移（需要 Linux 与 systemd）", "Migration is not supported on this environment (Linux with systemd is required)")
	// ErrMigScanFailed MIG_024 迁移源扫描不可用（读取宝塔配置/系统状态失败且无法
	// 降级）；data.reason。
	ErrMigScanFailed = New("MIG_024", "迁移源扫描失败", "Failed to scan the migration source")
	// ErrMigQuarantineUnavailable MIG_025 隔离目录不可用（不可写/空间不足/路径非法/
	// 位于受保护路径）；data.reason。
	ErrMigQuarantineUnavailable = New("MIG_025", "隔离目录不可用", "The quarantine directory is unavailable")
	// ErrMigSnapshotMissing MIG_026 迁移回滚前置快照缺失/不完整；data.reason +
	// data.missingFiles?。
	ErrMigSnapshotMissing = New("MIG_026", "迁移前快照不完整，无法回滚", "The pre-migration snapshot is incomplete; rollback is not possible")
)
