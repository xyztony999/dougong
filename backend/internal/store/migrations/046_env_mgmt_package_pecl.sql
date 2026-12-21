-- 046 · env-mgmt 包管理器通道扩 pecl（api-env-mgmt.md v1.12 增量 E 节）：
-- SQLite CHECK 不可 ALTER → 表重建（沿 010/014/016/018 先例：建新表 → 全量拷贝 →
-- 带 sqlite_sequence 高水位迁移 → 弃旧表 → 改名 → 重建两索引；既有台账零丢失）。
CREATE TABLE env_package_task_rebuild (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type      TEXT    NOT NULL CHECK (env_type IN ('php_fpm','node','python')),
  manager       TEXT    NOT NULL CHECK (manager IN ('npm','bun','pnpm','pip','distro','pecl')),
  action        TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  package_names TEXT    NOT NULL DEFAULT '[]',
  version       TEXT    NOT NULL DEFAULT '',
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail   TEXT    NOT NULL DEFAULT '',
  error         TEXT,
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
INSERT INTO env_package_task_rebuild (id, env_type, manager, action, package_names, version,
  status, output_tail, error, requested_by, created_at, updated_at, started_at, finished_at)
  SELECT id, env_type, manager, action, package_names, version,
         status, output_tail, error, requested_by, created_at, updated_at, started_at, finished_at
  FROM env_package_task;
UPDATE sqlite_sequence
   SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'env_package_task'), 0))
 WHERE name = 'env_package_task_rebuild';
INSERT INTO sqlite_sequence (name, seq)
  SELECT 'env_package_task_rebuild', seq FROM sqlite_sequence
   WHERE name = 'env_package_task' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'env_package_task_rebuild');
DROP TABLE env_package_task;
ALTER TABLE env_package_task_rebuild RENAME TO env_package_task;
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_env_mgr_status ON env_package_task(env_type, manager, status);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_created ON env_package_task(created_at);
