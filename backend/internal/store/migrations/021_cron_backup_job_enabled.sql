-- 021 · cron-backup v0.7 增量（C1 备份任务启停）：backup_job 加列 enabled。
-- ADD COLUMN 型（无表重建）：存量任务一律置为启用（DEFAULT 1），升级前后调度行为一致。
-- 重复执行由 schema_migrations 版本登记挡住（SQLite 重复 ADD COLUMN 会报错，Migrate 不会二次进入）。
ALTER TABLE backup_job ADD COLUMN enabled INTEGER NOT NULL DEFAULT 1;
