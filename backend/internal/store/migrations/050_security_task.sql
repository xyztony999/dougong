-- 050_security_task.sql（迁移 050，server-security D3 定稿）——安全变更任务台账（security_task 聚合根，单表）。
-- 纯建表，无外键；package_names / result 为 JSON 文本列（空数组 '[]' / 空串 ''）；不含敏感信息。
-- 全机单在途安全任务互斥由部分唯一表达式索引承载（D-03 / I-01）：status IN ('pending','running') 的行至多一条。
CREATE TABLE security_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  action        TEXT    NOT NULL CHECK (action IN ('fail2ban_install','security_update_install')),
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  package_names TEXT    NOT NULL DEFAULT '[]',
  output_tail   TEXT    NOT NULL DEFAULT '',
  error         TEXT    NOT NULL DEFAULT '',
  result        TEXT    NOT NULL DEFAULT '',
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
CREATE INDEX idx_security_task_status ON security_task(status);
CREATE INDEX idx_security_task_created ON security_task(created_at);
CREATE UNIQUE INDEX idx_security_task_inflight ON security_task(status IN ('pending','running')) WHERE status IN ('pending','running');
