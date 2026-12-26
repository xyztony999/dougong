package dbmgmt

import (
	"context"
	"io"
	"sort"

	storedb "github.com/dougong/dougong/backend/internal/store/dbmgmt"
)

// 本文件是 database-mgmt 对 cron-backup 的进程内 OHS（api-database-mgmt.md
// §4.1.5/§5.1 预告的 DbGateway.DumpDatabase 消费契约兑现——api-cron-backup.md
// §3.2 正式登记消费）。凭据解密在本域内完成（governTargetByID → vault），
// 明文不出域（⚠️A18/D-02）；不占 busy 互斥（其为交互导出/导入 UX 互斥 D-12；
// 备份线执行互斥由 backup_run.idx_run_running 承载，api-cron-backup I-01）。

// systemSchemas 整实例全库展开时剔除的系统库（mysqldump --all-databases 同
// 语义排除；api-cron-backup A-C6）。
var systemSchemas = map[string]bool{
	"information_schema": true,
	"performance_schema": true,
	"sys":                true,
}

// DumpStream 单库导出流（cron-backup 执行编排消费）：I-05 前置链（档案/引擎/
// 可达/凭据——错误携带 DBM 语义，调用方按执行失败呈现）→ charset 按库实况
// 尽力解析（查不到不阻塞，mysqldump 按默认字符集导出）→ mysqldump 流。
// 流由调用方 Close（进程生命周期见 DumpReader）。
func (s *Service) DumpStream(ctx context.Context, instanceID int64, database string) (io.ReadCloser, error) {
	_, t, c, err := s.governTargetByID(ctx, instanceID, familyMySQL)
	if err != nil {
		return nil, err
	}
	charset := ""
	if dbs, lerr := s.mysql.ListDatabases(ctx, t, c); lerr == nil {
		for _, d := range dbs {
			if d.Name == database {
				charset = d.Charset
				break
			}
		}
	}
	return s.mysql.DumpDatabase(ctx, t, c, database, charset)
}

// DatabaseNames 实况库清单（整实例全库备份项的执行期展开，已滤系统库；按名
// 字典序稳定产出——产物文件序确定性）。v2.8：按实例引擎分流——mysql/mariadb
// 走既有路径；postgres 走 dbpostgres 库清单（滤 postgres / template0 /
// template1），签名不变（api-database-mgmt.md §4.10 D-31）。
func (s *Service) DatabaseNames(ctx context.Context, instanceID int64) ([]string, error) {
	inst, err := s.loadInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	if storedb.IsPostgresEngine(inst.Engine) {
		_, t, c, err := s.governTargetByID(ctx, instanceID, familyPostgres)
		if err != nil {
			return nil, err
		}
		dbs, err := s.postgres.ListDatabases(ctx, t, c)
		if err != nil {
			return nil, translateGatewayErr(err)
		}
		names := make([]string, 0, len(dbs))
		for _, d := range dbs {
			if postgresSystemDB[d.Name] {
				continue
			}
			names = append(names, d.Name)
		}
		sort.Strings(names)
		return names, nil
	}
	_, t, c, err := s.governTargetByID(ctx, instanceID, familyMySQL)
	if err != nil {
		return nil, err
	}
	dbs, err := s.mysql.ListDatabases(ctx, t, c)
	if err != nil {
		return nil, translateGatewayErr(err)
	}
	names := make([]string, 0, len(dbs))
	for _, d := range dbs {
		if systemSchemas[d.Name] {
			continue
		}
		names = append(names, d.Name)
	}
	sort.Strings(names)
	return names, nil
}

// InstanceArchiveInfo 是实例档案只读结论（§4.10 OHS 签名块；v2.5 扩返回
// ConnMode——可备份性判定 D-18 的数据源，消费方 cron-backup 按 D-18 实现规则）。
type InstanceArchiveInfo struct {
	Found        bool   // 实例档案是否存在（false 时其余字段为零值）
	Engine       string // db_engine：mysql / mariadb / redis / mongodb / postgres
	ConnMode     string // db_conn_mode：socket / tcp（v2.5 扩返回）
	InstanceName string // 显示名（socket→"local"；tcp→"host-port"，hostPortLabel 既有口径）
}

// InstanceArchive db_instance 档案只读读取（cron-backup 消费：创建/编辑时
// 悬空拒绝 CB_001 与可备份引擎门槛 I-12/D-18 的数据源——只读档案校验，
// 不要求可达；执行期悬空/变为不可备份→run.failure 不级联）。本方法只如实
// 返回事实（engine 含 postgres——v0.8 实例档案；D-18/D-31），可备份规则由
// 消费方实现。
func (s *Service) InstanceArchive(ctx context.Context, instanceID int64) (InstanceArchiveInfo, error) {
	inst, err := s.store.Instance().GetByID(ctx, instanceID)
	if err != nil {
		return InstanceArchiveInfo{}, err
	}
	if inst == nil {
		return InstanceArchiveInfo{}, nil
	}
	return InstanceArchiveInfo{
		Found:        true,
		Engine:       inst.Engine,
		ConnMode:     inst.ConnMode,
		InstanceName: hostPortLabel(targetOf(inst)),
	}, nil
}
