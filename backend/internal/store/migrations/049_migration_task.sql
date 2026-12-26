-- 049_migration_task.sql（迁移 049，api-migration.md v1.0 §5.3 定稿）——迁移任务台账（migration_task 聚合根，单表）。
-- 纯建表，无外键；related_task_id 为同域弱引用（无 FK）。
-- 全机单迁移任务互斥由部分唯一表达式索引承载（D-03 / I-01）：status IN ('pending','running') 的行至多一条。
-- items / item_results / snapshot / cleanup_manifest 为 JSON 文本列（空数组 '[]' / 空串 ''）；凭据/私钥不入本表。
CREATE TABLE migration_task (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  action           TEXT    NOT NULL CHECK (action IN ('apply','rollback','switch_standard','switch_standard_rollback','cleanup','cleanup_restore')),
  status           TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','partial','failed')),
  source           TEXT    NOT NULL DEFAULT 'web' CHECK (source IN ('web','cli')),
  requested_by     TEXT    NOT NULL,
  target_service   TEXT,
  related_task_id  INTEGER,
  items            TEXT    NOT NULL DEFAULT '[]',
  item_results     TEXT    NOT NULL DEFAULT '[]',
  snapshot         TEXT    NOT NULL DEFAULT '',
  cleanup_manifest TEXT    NOT NULL DEFAULT '',
  failed_stage     TEXT    NOT NULL DEFAULT '',
  error            TEXT    NOT NULL DEFAULT '',
  output_tail      TEXT    NOT NULL DEFAULT '',
  created_at       DATETIME NOT NULL,
  updated_at       DATETIME NOT NULL,
  started_at       DATETIME,
  finished_at      DATETIME
);
CREATE INDEX idx_migration_task_status ON migration_task(status);
CREATE INDEX idx_migration_task_created ON migration_task(created_at);
CREATE INDEX idx_migration_task_related ON migration_task(related_task_id);
CREATE UNIQUE INDEX idx_migration_task_inflight ON migration_task(status IN ('pending','running')) WHERE status IN ('pending','running');
