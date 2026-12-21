-- 047 · env-mgmt 配置历史快照（api-env-mgmt.md v1.12 增量 E 节）：纯建新表 + 两索引，无种子行。
CREATE TABLE env_config_history (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type    TEXT    NOT NULL CHECK (env_type IN ('nginx','apache','docker','mysql','redis','php_fpm','mongodb','node','python','postgresql')),
  file_id     TEXT    NOT NULL,
  php_version TEXT,
  file_path   TEXT    NOT NULL,
  content     TEXT    NOT NULL,
  size_bytes  INTEGER NOT NULL,
  sha256      TEXT    NOT NULL,
  source      TEXT    NOT NULL CHECK (source IN ('config_file','settings')),
  saved_by    TEXT    NOT NULL,
  saved_at    DATETIME NOT NULL
);
CREATE INDEX idx_env_cfg_hist_file ON env_config_history(env_type, file_id, php_version, saved_at DESC, id DESC);
CREATE INDEX idx_env_cfg_hist_created ON env_config_history(saved_at);
