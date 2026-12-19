-- 035 · app-mgmt 一键部署应用目录（api-app-mgmt.md v1.7 §D）：已部署应用登记表。
-- 不存任何密码；https 为 0/1 布尔；无外键（dbInstanceId 弱引用）。
CREATE TABLE quick_deploy_app (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  project       TEXT    NOT NULL UNIQUE,
  template_id   TEXT    NOT NULL,
  directory     TEXT    NOT NULL,
  host_port     INTEGER NOT NULL,
  domain        TEXT    NOT NULL DEFAULT '',
  https         INTEGER NOT NULL DEFAULT 0,
  site_id       TEXT    NOT NULL DEFAULT '',
  db_instance_id INTEGER,
  db_name       TEXT    NOT NULL DEFAULT '',
  db_user       TEXT    NOT NULL DEFAULT '',
  created_by    TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL
);
CREATE INDEX idx_quick_deploy_app_created ON quick_deploy_app(created_at);
