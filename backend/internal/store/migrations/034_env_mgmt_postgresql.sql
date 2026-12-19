-- 034 · env-mgmt（v0.8：env_type CHECK 扩十值 +postgresql）。SQLite CHECK 不可 ALTER，
-- 按 016 重建表：全量拷贝后改名，既有任务不丢。重建会丢掉已删除行留下的自增序号，
-- 所以先记下旧序号，改名后再写回，避免已删 id 被重新发放。
CREATE TEMP TABLE env_install_task_seq AS
  SELECT seq FROM sqlite_sequence WHERE name = 'env_install_task';
CREATE TABLE env_install_task_rebuild (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type     TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')),
  action       TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  status       TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail  TEXT    NOT NULL DEFAULT '',
  error        TEXT,
  requested_by TEXT    NOT NULL,
  created_at   DATETIME NOT NULL,
  updated_at   DATETIME NOT NULL,
  started_at   DATETIME,
  finished_at  DATETIME,
  bootstrap_status TEXT CHECK (bootstrap_status IN ('succeeded','failed','skipped')),
  bootstrap_note   TEXT
);
INSERT INTO env_install_task_rebuild (id, env_type, action, status, output_tail, error,
  requested_by, created_at, updated_at, started_at, finished_at, bootstrap_status, bootstrap_note)
  SELECT id, env_type, action, status, output_tail, error,
         requested_by, created_at, updated_at, started_at, finished_at, bootstrap_status, bootstrap_note
  FROM env_install_task;
DROP TABLE env_install_task;
ALTER TABLE env_install_task_rebuild RENAME TO env_install_task;
CREATE INDEX IF NOT EXISTS idx_env_task_env_status ON env_install_task(env_type, status);
CREATE INDEX IF NOT EXISTS idx_env_task_created ON env_install_task(created_at);
UPDATE sqlite_sequence
SET seq = (SELECT seq FROM env_install_task_seq)
WHERE name = 'env_install_task'
  AND EXISTS (SELECT 1 FROM env_install_task_seq)
  AND seq < (SELECT seq FROM env_install_task_seq);
DROP TABLE env_install_task_seq;
