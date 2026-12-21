-- 036 · cron-backup v0.8.1 增量（备份自动还原，ADR-035）：还原记录表。
-- 纯建新表：backup_job / backup_run 不变。全机单还原由部分唯一索引承载（D-23）。
CREATE TABLE IF NOT EXISTS restore_run (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id        INTEGER NOT NULL,                 -- 来源 backup_run.id（弱引用，无 FK：来源被轮转删除后记录保留，D-21）
  job_id        INTEGER NOT NULL,                 -- 来源任务标识快照
  job_name      TEXT    NOT NULL,                 -- 来源任务名快照
  rollback_of   INTEGER,                          -- 非空=回退记录，指向被回退的还原记录（D-22）
  status        TEXT    NOT NULL DEFAULT 'running'
                CHECK (status IN ('running','success','partial','failure')),   -- restore_run_status
  requested_by  TEXT    NOT NULL,                 -- 发起者用户名快照
  sources       TEXT    NOT NULL,                 -- JSON：逐源还原结果 + 恢复前快照清单（4.4.1）
  error_message TEXT,
  started_at    DATETIME NOT NULL,
  finished_at   DATETIME
);
CREATE INDEX IF NOT EXISTS idx_restore_run  ON restore_run(run_id);
CREATE INDEX IF NOT EXISTS idx_restore_job  ON restore_run(job_id, id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_restore_running
  ON restore_run(status) WHERE status='running';  -- I-13 全机单还原（D-23）：status='running' 的行至多一条
