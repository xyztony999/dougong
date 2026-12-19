-- 032 · cron-backup：backup_job.target_type 增加 s3。
-- SQLite 不能修改已有 CHECK，按 007 的方式在事务内重建表。
-- 列与 021 之后的形态一致（含 enabled），只放宽目标类型。

CREATE TABLE backup_job_v32 (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  name            TEXT    NOT NULL UNIQUE,
  source_items    TEXT    NOT NULL,
  target_type     TEXT    NOT NULL CHECK (target_type IN ('local','rsync','s3')),
  target_config   TEXT    NOT NULL,
  retention_count INTEGER NOT NULL CHECK (retention_count BETWEEN 1 AND 100),
  schedule_cron   TEXT    NOT NULL,
  enabled         INTEGER NOT NULL DEFAULT 1,
  created_at      DATETIME NOT NULL,
  updated_at      DATETIME NOT NULL
);

INSERT INTO backup_job_v32
  (id, name, source_items, target_type, target_config, retention_count,
   schedule_cron, enabled, created_at, updated_at)
SELECT id, name, source_items, target_type, target_config, retention_count,
       schedule_cron, enabled, created_at, updated_at
  FROM backup_job;

DROP TABLE backup_job;
ALTER TABLE backup_job_v32 RENAME TO backup_job;
