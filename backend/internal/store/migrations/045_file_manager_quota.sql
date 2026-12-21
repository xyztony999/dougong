-- 045_file_manager_quota.sql (v0.8.1 B3, api-file-manager.md v1.3):
-- dir_quota + dir_quota_alert 纯建新表。
CREATE TABLE IF NOT EXISTS dir_quota (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  path              TEXT    NOT NULL UNIQUE,
  limit_bytes       INTEGER NOT NULL,
  warn_percent      INTEGER NOT NULL DEFAULT 80,
  enabled           INTEGER NOT NULL DEFAULT 1,
  last_status       TEXT    CHECK (last_status IS NULL OR last_status IN ('ok','warning','exceeded','unavailable')),
  last_used_bytes   INTEGER,
  last_file_count   INTEGER,
  last_dir_count    INTEGER,
  last_partial      INTEGER NOT NULL DEFAULT 0,
  last_error        TEXT,
  last_evaluated_at DATETIME,
  created_at        DATETIME NOT NULL,
  updated_at        DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS dir_quota_alert (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  quota_id     INTEGER NOT NULL,
  path         TEXT    NOT NULL,
  level        TEXT    NOT NULL CHECK (level IN ('warning','exceeded','recovered')),
  used_bytes   INTEGER NOT NULL,
  limit_bytes  INTEGER NOT NULL,
  used_percent REAL    NOT NULL,
  created_at   DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_quota_alert_created ON dir_quota_alert(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_quota_alert_quota ON dir_quota_alert(quota_id, created_at DESC);
