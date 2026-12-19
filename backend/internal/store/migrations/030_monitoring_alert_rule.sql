-- 030_monitoring_alert_rule.sql — 监控告警规则（v0.8）。
-- 指标 cpu/mem/disk 的阈值是百分比，load 的阈值是 1 分钟负载原值。
-- 事件不建表：触发与恢复只留在进程内存环形里（最多 200 条）。

CREATE TABLE IF NOT EXISTS monitoring_alert_rule (
  id               INTEGER PRIMARY KEY AUTOINCREMENT,
  metric           TEXT    NOT NULL CHECK (metric IN ('cpu', 'mem', 'disk', 'load')),
  threshold        REAL    NOT NULL,
  duration_minutes INTEGER NOT NULL CHECK (duration_minutes >= 1 AND duration_minutes <= 1440),
  enabled          INTEGER NOT NULL CHECK (enabled IN (0, 1)),
  created_at       DATETIME NOT NULL,
  updated_at       DATETIME NOT NULL,
  CHECK (
    (metric IN ('cpu', 'mem', 'disk') AND threshold > 0 AND threshold <= 100)
    OR (metric = 'load' AND threshold > 0 AND threshold <= 10000)
  )
);
