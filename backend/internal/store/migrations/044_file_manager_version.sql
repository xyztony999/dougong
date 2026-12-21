-- 044_file_manager_version.sql (v0.8.1 B3, api-file-manager.md v1.3):
-- file_version + file_version_setting 纯建新表；无种子行（EnsureSingleton 启动写入）。
CREATE TABLE IF NOT EXISTS file_version (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  file_path       TEXT    NOT NULL,
  size            INTEGER NOT NULL,
  storage_relpath TEXT    NOT NULL UNIQUE,
  operator_id     INTEGER,
  operator_name   TEXT    NOT NULL,
  created_at      DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_file_version_path ON file_version(file_path, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_file_version_created ON file_version(created_at, id);

CREATE TABLE IF NOT EXISTS file_version_setting (
  id             INTEGER PRIMARY KEY CHECK (id = 1),
  keep_per_file  INTEGER NOT NULL,
  capacity_bytes INTEGER NOT NULL,
  updated_at     DATETIME NOT NULL
);
