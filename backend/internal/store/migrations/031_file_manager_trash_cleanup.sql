-- 031_file_manager_trash_cleanup.sql — 回收站自动清理单行配置（v0.8）
-- 默认关闭。保留天数 7，合法范围 1–90。只此一行（id=1）。

CREATE TABLE IF NOT EXISTS trash_cleanup (
  id          INTEGER PRIMARY KEY CHECK (id = 1),
  enabled     INTEGER NOT NULL DEFAULT 0 CHECK (enabled IN (0, 1)),
  retain_days INTEGER NOT NULL DEFAULT 7 CHECK (retain_days BETWEEN 1 AND 90),
  updated_at  DATETIME NOT NULL
);

INSERT INTO trash_cleanup (id, enabled, retain_days, updated_at)
VALUES (1, 0, 7, '1970-01-01T00:00:00Z');
