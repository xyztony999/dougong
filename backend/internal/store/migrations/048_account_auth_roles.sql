-- 048 · account-auth 角色与权限管理（api-account-auth.md v2.12 §F）：纯建 role 表 + panel_user ADD COLUMN。
CREATE TABLE IF NOT EXISTS role (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  code        TEXT    NOT NULL UNIQUE,
  name        TEXT    NOT NULL UNIQUE COLLATE NOCASE,
  description TEXT    NOT NULL DEFAULT '',
  permissions TEXT    NOT NULL DEFAULT '[]',
  created_by  TEXT    NOT NULL,
  created_at  DATETIME NOT NULL,
  updated_at  DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_role_code ON role(code);
ALTER TABLE panel_user ADD COLUMN custom_role_id INTEGER REFERENCES role(id);
CREATE INDEX IF NOT EXISTS idx_panel_user_custom_role ON panel_user(custom_role_id);
