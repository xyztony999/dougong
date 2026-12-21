-- 041 · app-mgmt v0.8.1 B2 一键部署增强（api-app-mgmt.md v1.8 §D/5.3）：自定义部署模板表。
-- 纯建新表，无外键；compose_content 明文（≤64 KiB 由应用层校验），slug 唯一。
CREATE TABLE deploy_template (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  slug              TEXT    NOT NULL UNIQUE,
  name              TEXT    NOT NULL,
  description       TEXT    NOT NULL DEFAULT '',
  category          TEXT    NOT NULL DEFAULT 'custom',
  container_port    INTEGER NOT NULL CHECK (container_port BETWEEN 1 AND 65535),
  default_host_port INTEGER NOT NULL CHECK (default_host_port BETWEEN 1 AND 65535),
  requires_database INTEGER NOT NULL DEFAULT 0,
  database_engine   TEXT    NOT NULL DEFAULT '',
  image             TEXT    NOT NULL DEFAULT '',
  compose_content   TEXT    NOT NULL,
  created_by        TEXT    NOT NULL,
  created_at        DATETIME NOT NULL,
  updated_at        DATETIME NOT NULL
);
