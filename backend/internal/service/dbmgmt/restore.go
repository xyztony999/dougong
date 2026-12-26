package dbmgmt

import (
	"context"
	"io"

	"github.com/dougong/dougong/backend/internal/adapter/dbconn"
	"github.com/dougong/dougong/backend/internal/errcode"
)

// restore.go 是 BackupInstanceGateway 的第⑤方法 RestoreStream（api-database-mgmt.md
// v2.10 §4.10 提供方登记，Gate 1 订正 W-02；消费方=cron-backup 备份还原，契约
// 权威定义 api-cron-backup.md v2.4 D-25）：MySQL/MariaDB 覆盖导入通道。

// mysqlRestorer 是 dbmysql.Gateway 的可选放宽超时导入面（还原导入不受交互导入
// 10min 上限约束；未实现时回落 ImportDatabase，不改 MySQLGateway 契约）。
type mysqlRestorer interface {
	RestoreDatabase(ctx context.Context, t dbconn.Target, c dbconn.Creds, db string, r io.Reader) error
}

// RestoreStream MySQL/MariaDB 覆盖导入：I-05 前置链（familyMySQL：档案 → 引擎 →
// 可达 → 已配置登录信息 → 解密）→ busy 检查（D-12：实例忙锁同样覆盖还原任务，
// 已有导出/导入/还原在途即拒绝 DBM_016）→ 标记 busy → 库不存在先建库（默认
// utf8mb4，表级字符集沿转储文件）→ 以已存凭据建连流式导入 → 解除 busy。
// 凭据解密在本域内完成、明文不出域（⚠️A18/I-15）；本方法不判定还原业务规则
// （来源可还原性/强确认/快照归 cron-backup），不另写审计（还原审计由 cron-backup
// 承载，api-database-mgmt.md v2.10 §4.10「不触发审计」注）。
func (s *Service) RestoreStream(ctx context.Context, instanceID int64, database string, sqlStream io.Reader) error {
	inst, t, c, err := s.governTargetByID(ctx, instanceID, familyMySQL)
	if err != nil {
		return err
	}
	if err := validateDatabaseName(database); err != nil {
		return err
	}
	if !s.busy.Acquire(inst.ID) {
		return errcode.ErrDBMInstanceBusy
	}
	defer s.busy.Release(inst.ID) // 任务结束（成功/失败）即解除（D-12）
	exists, err := s.mysql.DatabaseExists(ctx, t, c, database)
	if err != nil {
		return translateGatewayErr(err)
	}
	if !exists {
		if err := s.mysql.CreateDatabase(ctx, t, c, database, DefaultCharset); err != nil {
			return translateGatewayErr(err)
		}
	}
	if rr, ok := s.mysql.(mysqlRestorer); ok {
		return translateGatewayErr(rr.RestoreDatabase(ctx, t, c, database, sqlStream))
	}
	return translateGatewayErr(s.mysql.ImportDatabase(ctx, t, c, database, sqlStream))
}
