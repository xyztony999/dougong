package cronback

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	"github.com/dougong/dougong/backend/internal/i18n"
	storecron "github.com/dougong/dougong/backend/internal/store/cronback"
)

// validate.go 是 SourceValidator/TargetValidator 领域服务（§4.1.1 I-09/I-10，
// R-14 逐字段错误）。路径判定用 path 包（POSIX 语义——目标环境 Linux；本地
// Windows 开发机测试路径以 / 形态书写）。

var (
	hostnameRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,251}[a-zA-Z0-9])?$`)
	unixUserRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	dbNameRe   = regexp.MustCompile(`^[A-Za-z0-9_$]{1,64}$`)
	s3BucketRe = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	s3RegionRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// validateJobDef 校验任务定义四要素（name/源清单/目标/保留数/表达式——
// I-06/I-07/I-09/I-10；名称唯一性在 service 层对仓储判定，排除自身）。
func (s *Service) validateJobDef(ctx context.Context, req *BackupJobReq) (*storecron.Job, *errcode.Error) {
	fields := make([]errcode.FieldError, 0, 6)

	name := strings.TrimSpace(req.Name)
	if name == "" {
		fields = append(fields, errcode.Field("name", "任务名不能为空", "Job name is required"))
	} else if utf8.RuneCountInString(name) > MaxNameLength {
		fields = append(fields, errcode.Field("name", "任务名不能超过 64 字符",
			"Job name cannot exceed 64 characters"))
	}

	if len(req.SourceItems) == 0 {
		fields = append(fields, errcode.Field("sourceItems", "源清单不能为空", "Source list is required"))
	}
	items := make([]storecron.SourceItem, 0, len(req.SourceItems))
	for i, it := range req.SourceItems {
		field := func(zh, en string) errcode.FieldError {
			return errcode.Field("sourceItems", zh, en)
		}
		switch it.Type {
		case storecron.SourceSiteDir:
			if !isAbsPOSIX(it.Path) {
				fields = append(fields, field("站点目录项 path 须为绝对路径",
					"Site directory item path must be absolute"))
				continue
			}
			items = append(items, storecron.SourceItem{Type: it.Type, Path: it.Path})
		case storecron.SourceDatabase:
			if it.InstanceID <= 0 {
				fields = append(fields, field("数据库项 instanceId 须为正整数",
					"Database item instanceId must be a positive integer"))
				continue
			}
			if it.Database != "" && !dbNameRe.MatchString(it.Database) {
				fields = append(fields, field("database 为非法库名",
					"database is not a valid database name"))
				continue
			}
			arch, err := s.instArchive.InstanceArchive(ctx, it.InstanceID)
			if err != nil {
				return nil, errcode.ErrInternal
			}
			if !arch.Found {
				fields = append(fields, field("数据库项实例不存在（instanceId 悬空）",
					"Database item instance does not exist (dangling instanceId)"))
				continue
			}
			// 可备份引擎门槛（I-12/D-18，v2.0；v2.3 扩 postgres）：redis 与
			// socket 方式 mongodb/postgres 保存即拒——把执行期必败前移到保存时
			// （失败尽早暴露 R-14）。
			if zh, en := backupEligibilityTexts(arch.Engine, arch.ConnMode); zh != "" {
				fields = append(fields, field(zh, en))
				continue
			}
			items = append(items, storecron.SourceItem{
				Type: it.Type, InstanceID: it.InstanceID, Database: it.Database})
		default:
			fields = append(fields, field("源类型非法（site_dir|database）",
				"Invalid source type (site_dir|database)"))
		}
		_ = i
	}

	var target storecron.TargetConfig
	switch req.TargetType {
	case storecron.TargetLocal:
		if !isAbsPOSIX(req.TargetConfig.Path) {
			fields = append(fields, errcode.Field("targetConfig.path", "本地目标须为绝对路径",
				"Local target path must be absolute"))
		} else if s.dataDir != "" && overlapsPanelDataDir(req.TargetConfig.Path, s.dataDir) {
			fields = append(fields, errcode.Field("targetConfig.path",
				"本地目标不能与面板数据目录相同或互相包含（防备份递归覆盖自身数据）",
				"Local target cannot be the same as or contain the panel data directory (prevents backups from recursively overwriting panel data)"))
		}
		target = storecron.TargetConfig{Path: req.TargetConfig.Path}
	case storecron.TargetRsync:
		if !hostnameRe.MatchString(req.TargetConfig.Host) {
			fields = append(fields, errcode.Field("targetConfig.host", "host 须为合法主机名或 IP",
				"host must be a valid hostname or IP"))
		}
		if !unixUserRe.MatchString(req.TargetConfig.User) {
			fields = append(fields, errcode.Field("targetConfig.user", "user 须为合法 Unix 用户名",
				"user must be a valid Unix username"))
		}
		if !isAbsPOSIX(req.TargetConfig.Path) {
			fields = append(fields, errcode.Field("targetConfig.path", "rsync 目标路径须为远端绝对路径",
				"rsync target path must be an absolute remote path"))
		}
		if p := req.TargetConfig.Port; p != 0 && (p < 1 || p > 65535) {
			fields = append(fields, errcode.Field("targetConfig.port", "port 须在 1..65535",
				"port must be within 1..65535"))
		}
		target = storecron.TargetConfig{
			Host: req.TargetConfig.Host, User: req.TargetConfig.User,
			Port: req.TargetConfig.Port, Path: req.TargetConfig.Path}
	case storecron.TargetS3:
		if zh, en := validateS3Endpoint(req.TargetConfig.Endpoint); zh != "" {
			fields = append(fields, errcode.Field("targetConfig.endpoint", zh, en))
		}
		if zh, en := validateS3Bucket(req.TargetConfig.Bucket); zh != "" {
			fields = append(fields, errcode.Field("targetConfig.bucket", zh, en))
		}
		if zh, en := validateS3Region(req.TargetConfig.Region); zh != "" {
			fields = append(fields, errcode.Field("targetConfig.region", zh, en))
		}
		if zh, en := validateS3AccessKey(req.TargetConfig.AccessKey); zh != "" {
			fields = append(fields, errcode.Field("targetConfig.accessKey", zh, en))
		}
		target = storecron.TargetConfig{
			Endpoint:  strings.TrimSpace(req.TargetConfig.Endpoint),
			Bucket:    strings.TrimSpace(req.TargetConfig.Bucket),
			Region:    strings.TrimSpace(req.TargetConfig.Region),
			AccessKey: strings.TrimSpace(req.TargetConfig.AccessKey),
		}
	default:
		fields = append(fields, errcode.Field("targetType", "目标类型非法（local|rsync|s3）",
			"Invalid target type (local|rsync|s3)"))
	}

	if req.RetentionCount < MinRetention || req.RetentionCount > MaxRetention {
		fields = append(fields, errcode.Field("retentionCount", "保留份数须在 1..100",
			"Retention count must be within 1..100"))
	}

	if _, exprErrs := parseCronExprLang(req.ScheduleCron, i18n.FromContext(ctx)); len(exprErrs) > 0 {
		// 表达式非法走 CB_002 专用码（段位级 errors[]），不混入 CB_001 fields。
		return nil, errcode.ErrCronExprInvalid.WithData(map[string]any{"errors": exprErrs})
	}

	if len(fields) > 0 {
		return nil, errcode.ErrCBValidation.WithFields(fields...)
	}
	return &storecron.Job{
		Name: name, SourceItems: items, TargetType: req.TargetType,
		TargetConfig: target, RetentionCount: req.RetentionCount,
		ScheduleCron: NormalizeCronExpr(req.ScheduleCron), // 宏归一化写入（D-03）
	}, nil
}

func validateS3Endpoint(raw string) (zh, en string) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "服务地址须为 http 或 https，例如 https://s3.oss-cn-hangzhou.aliyuncs.com",
			"Endpoint must use http or https, e.g. https://s3.oss-cn-hangzhou.aliyuncs.com"
	}
	if u.User != nil {
		return "服务地址不能带账号密码", "Endpoint must not contain credentials"
	}
	if u.Path != "" && u.Path != "/" {
		return "服务地址不要带路径，只填到主机",
			"Endpoint must not include a path; provide only the host"
	}
	return "", ""
}

func validateS3Bucket(bucket string) (zh, en string) {
	bucket = strings.TrimSpace(bucket)
	if !s3BucketRe.MatchString(bucket) || strings.Contains(bucket, "..") {
		return "存储桶名称须为 3 到 63 位小写字母、数字、点或短横线",
			"Bucket name must be 3 to 63 lowercase letters, digits, dots, or hyphens"
	}
	return "", ""
}

func validateS3Region(region string) (zh, en string) {
	if !s3RegionRe.MatchString(strings.TrimSpace(region)) {
		return "地域不能为空，例如 oss-cn-hangzhou 或 us-east-1",
			"Region is required, e.g. oss-cn-hangzhou or us-east-1"
	}
	return "", ""
}

func validateS3AccessKey(key string) (zh, en string) {
	key = strings.TrimSpace(key)
	if key == "" || strings.ContainsAny(key, " \t\r\n") || len(key) > 128 {
		return "访问密钥 ID 不能为空，且不能含空白",
			"Access key ID is required and must not contain whitespace"
	}
	return "", ""
}

// applyS3Secret 把访问密钥加密进任务定义。新建必须提供密钥；修改时留空则沿用原密文。
func (s *Service) applyS3Secret(job *storecron.Job, req *BackupJobReq, existing *storecron.Job) *errcode.Error {
	if job.TargetType != storecron.TargetS3 {
		return nil
	}
	secret := req.TargetConfig.Secret
	if strings.TrimSpace(secret) == "" {
		if existing != nil && existing.TargetType == storecron.TargetS3 && existing.TargetConfig.SecretEnc != "" {
			job.TargetConfig.SecretEnc = existing.TargetConfig.SecretEnc
			return nil
		}
		return errcode.ErrCBValidation.WithFields(errcode.Field(
			"targetConfig.secret", "请填写访问密钥 Secret", "Access key secret is required"))
	}
	if len(secret) > 256 {
		return errcode.ErrCBValidation.WithFields(errcode.Field(
			"targetConfig.secret", "访问密钥 Secret 不能超过 256 字符",
			"Access key secret cannot exceed 256 characters"))
	}
	enc, err := s.sealSecret(secret)
	if err != nil {
		return errcode.ErrInternal
	}
	job.TargetConfig.SecretEnc = enc
	return nil
}

// isAbsPOSIX POSIX 绝对路径判定（目标环境 Linux；path 包跨平台一致）。
func isAbsPOSIX(p string) bool { return len(p) > 0 && p[0] == '/' }

// backupEligibilityMessage 可备份引擎门槛（BackupEligibilityRule，I-12/D-18）
// 中文文案兼容入口（内部走 backupEligibilityTexts）。
func backupEligibilityMessage(engine, connMode string) string {
	zh, _ := backupEligibilityTexts(engine, connMode)
	return zh
}

// backupEligibilityTexts 可备份引擎门槛（BackupEligibilityRule，I-12/D-18；
// v2.3 扩 postgres）：可备份=engine ∈ {mysql, mariadb}，或 engine=mongodb 且
// conn_mode=tcp，或 engine=postgres 且 conn_mode=tcp；redis 不可（备份材料
// 未列）；mongodb/postgres + socket 拒（MongoDB 已裁决不支持 D0 §8.1，
// PostgreSQL socket+peer 无法经 pg_dump 用已存凭据连接）。返回 CB_001 字段
// 错误中英双语文案；zh=""=放行。执行期实例变为不可备份→run.failure 如实
// 记录（不在此拦截）。
func backupEligibilityTexts(engine, connMode string) (zh, en string) {
	switch {
	case storedbEngineMySQLFamily(engine):
		return "", ""
	case engine == "mongodb":
		if connMode == "tcp" {
			return "", ""
		}
		return "socket 连接方式的 MongoDB 实例暂不支持备份，请改用 TCP 连接方式的实例档案",
			"Socket-mode MongoDB instances cannot be backed up yet; please use a TCP instance profile instead"
	case engine == "postgres":
		if connMode == "tcp" {
			return "", ""
		}
		return "socket 连接方式的 PostgreSQL 实例暂不支持备份，请改用 TCP 连接方式的实例档案",
			"Socket-mode PostgreSQL instances cannot be backed up yet; please use a TCP instance profile instead"
	case engine == "redis":
		return "Redis 实例不支持作为备份源",
			"Redis instances cannot be used as a backup source"
	default:
		return "实例引擎不支持作为备份源",
			"Instance engine is not supported as a backup source"
	}
}

// storedbEngineMySQLFamily mysql/mariadb 判定（避免本包直依赖 store/dbmgmt
// 的窄判定——引擎字面量为 db_engine 枚举池定稿值）。
func storedbEngineMySQLFamily(engine string) bool {
	return engine == "mysql" || engine == "mariadb"
}

// overlapsPanelDataDir 判定目标路径与面板数据目录的重叠（A-C8 四向拒绝：
// 相同 / 目标含数据目录 / 数据目录含目标——双向包含均引发备份滚雪球或递归
// 覆盖自身 SQLite，D-06）。
func overlapsPanelDataDir(target, dataDir string) bool {
	t := cleanPOSIX(target)
	d := cleanPOSIX(dataDir)
	if t == d {
		return true
	}
	return strings.HasPrefix(t, d+"/") || strings.HasPrefix(d, t+"/")
}

// cleanPOSIX POSIX 语义清洗（斜杠规范化；Windows 开发机写入的数据目录以
// filepath 清洗后转斜杠）。
func cleanPOSIX(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	return strings.TrimSuffix(p, "/")
}

// validateCronJobInput 校验计划任务写入（expr 五段 CB_002 / command 非空
// CB_001，§4.3.4 create 校验）。
func validateCronJobInput(ctx context.Context, expr, command string) (normExpr string, ec *errcode.Error) {
	if strings.TrimSpace(command) == "" {
		return "", errcode.ErrCBValidation.WithFields(
			errcode.Field("command", "命令不能为空", "Command is required"))
	}
	norm := NormalizeCronExpr(expr)
	if _, errs := parseCronExprLang(norm, i18n.FromContext(ctx)); len(errs) > 0 {
		return "", errcode.ErrCronExprInvalid.WithData(map[string]any{"errors": errs})
	}
	return norm, nil
}
