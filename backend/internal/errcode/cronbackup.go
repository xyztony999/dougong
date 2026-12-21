package errcode

// cron-backup（计划任务与备份）模块错误码（api-cron-backup.md §3.4，
// CB_001~009 共 9 个新增；鉴权/CSRF/越界/绑定复用 AUTH 码族）。
// symbol 即契约 code 列原值，经响应包络 code 字段上线符号串。
var (
	// ErrCBValidation CB_001 参数错误；data.fields[] 逐字段错误（R-14）。
	ErrCBValidation = New("CB_001", "参数错误", "Invalid parameters")
	// ErrCronExprInvalid CB_002 表达式解析失败；data.errors[] 段位级错误（D-03）。
	ErrCronExprInvalid = New("CB_002", "cron 表达式非法", "Invalid cron expression")
	// ErrCronJobNotFound CB_003 计划任务不存在（面板外已删——如实报错不静默，D-01）。
	ErrCronJobNotFound = New("CB_003", "计划任务不存在", "Scheduled task not found")
	// ErrBackupJobNotFound CB_004 备份任务不存在。
	ErrBackupJobNotFound = New("CB_004", "备份任务不存在", "Backup job not found")
	// ErrBackupJobNameTaken CB_005 任务名称已存在（I-06）。
	ErrBackupJobNameTaken = New("CB_005", "任务名称已存在", "Job name already exists")
	// ErrBackupJobRunning CB_006 同任务已有执行进行中（I-01 手动侧，D-08）。
	ErrBackupJobRunning = New("CB_006", "该任务已有备份执行进行中", "A backup run is already in progress for this job")
	// ErrBackupRunNotFound CB_007 执行记录不存在。
	ErrBackupRunNotFound = New("CB_007", "执行记录不存在", "Run record not found")
	// ErrRunNotDownloadable CB_008 非 success 状态（failure/running 不可下载，I-04）。
	ErrRunNotDownloadable = New("CB_008", "仅成功的执行可下载产物", "Only successful runs can have their artifacts downloaded")
	// ErrArtifactMissing CB_009 产物文件缺失（面板外被删——记录为历史事实不回改，PRD N2；
	// v2.4：S3 对象缺失同此码，作为还原预检阻断项）。
	ErrArtifactMissing = New("CB_009", "产物文件缺失", "Artifact file is missing")
	// ErrRestoreRunNotFound CB_010 还原记录不存在（v2.4）。
	ErrRestoreRunNotFound = New("CB_010", "还原记录不存在", "Restore record not found")
	// ErrRunNotRestorable CB_011 执行记录不能用于还原——非 success，或目标类型为 rsync
	// （不回读，D-21）；data.reason ∈ {not_success, target_not_readable}（v2.4）。
	ErrRunNotRestorable = New("CB_011", "该执行记录不能用于还原", "This run cannot be used for restore")
	// ErrRestoreConfirmMismatch CB_012 强确认输入的编号与所选记录不一致（D-21）；
	// data.fields[{field:"confirmRunId"|"confirmRestoreRunId"}]（v2.4）。
	ErrRestoreConfirmMismatch = New("CB_012", "确认输入的编号与所选记录不一致，请核对后重新输入", "The confirmation number does not match the selected record; check and re-enter it")
	// ErrRestoreBusy CB_013 已有还原任务进行中（全机单还原，I-13/D-23）；execute/rollback
	// 冲突 data={runningRestoreRunId}；snapshot-delete 拒绝 data={reason:"restore_running"}
	// （两种 data 形状按场景并存，Gate 1 订正 I-08）（v2.4）。
	ErrRestoreBusy = New("CB_013", "已有还原任务进行中，请等待其结束", "A restore task is already in progress; please wait for it to finish")
	// ErrRestoreSnapshotMissing CB_014 恢复前快照不可用（已删除/已到期/文件缺失），不能回退（v2.4）。
	ErrRestoreSnapshotMissing = New("CB_014", "恢复前快照不可用，不能回退", "The pre-restore snapshot is unavailable; rollback is not possible")
	// ErrRestoreTargetInvalid CB_015 还原落点不可用——站点目录路径不存在或不是目录、
	// 数据库实例已移除纳管或引擎不符、快照/暂存空间不足；data={sourceIndex, reason}
	// （reason ∈ {path_missing, path_not_dir, instance_removed, engine_mismatch,
	// snapshot_space, target_space}）（v2.4，I-15）。
	ErrRestoreTargetInvalid = New("CB_015", "还原落点不可用", "The restore target is unavailable")
)
