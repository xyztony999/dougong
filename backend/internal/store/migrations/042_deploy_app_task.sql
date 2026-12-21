-- 042 · app-mgmt v0.8.1 B2 一键部署增强（api-app-mgmt.md v1.8 §D/5.3）：
-- 已部署应用变更任务（升级/备份）与备份记录两张表。纯建新表，无外键；
-- status 取值域复用 app_task_status（pending→running→succeeded/failed 四态 /
-- deploy_app_backup 复用 running/succeeded/failed 三值），不另立枚举。
CREATE TABLE deploy_app_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL,
  action        TEXT    NOT NULL CHECK (action IN ('upgrade','backup')),
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail   TEXT    NOT NULL DEFAULT '',
  error_code    TEXT    NOT NULL DEFAULT '',
  reason        TEXT    NOT NULL DEFAULT '',
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
CREATE INDEX idx_deploy_app_task_project_status ON deploy_app_task(project, status);
CREATE INDEX idx_deploy_app_task_created ON deploy_app_task(created_at);
-- 同应用在途互斥（D-28 ③；沿 backup_run / restore_run 部分唯一索引先例）
CREATE UNIQUE INDEX idx_deploy_app_task_inflight ON deploy_app_task(project) WHERE status IN ('pending','running');

CREATE TABLE deploy_app_backup (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL,
  task_id       INTEGER NOT NULL,
  file_path     TEXT,
  size_bytes    INTEGER NOT NULL DEFAULT 0,
  has_data      INTEGER NOT NULL DEFAULT 0,
  has_database  INTEGER NOT NULL DEFAULT 0,
  status        TEXT    NOT NULL DEFAULT 'running' CHECK (status IN ('running','succeeded','failed')),
  created_by    TEXT    NOT NULL,
  created_at    DATETIME NOT NULL
);
CREATE INDEX idx_deploy_app_backup_project_created ON deploy_app_backup(project, created_at);
CREATE INDEX idx_deploy_app_backup_task ON deploy_app_backup(task_id);
CREATE UNIQUE INDEX idx_deploy_app_backup_file ON deploy_app_backup(file_path) WHERE file_path IS NOT NULL;
