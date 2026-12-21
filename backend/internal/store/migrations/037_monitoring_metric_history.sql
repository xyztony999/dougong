-- 037 · monitoring v0.8.1 增量（监控历史落库，ADR-034）：纯建新表，无表重建。
-- Gate 1 订正（W-05，2026-12-21）：迁移只含结构变更、不含数据写入；
-- 单例配置行由面板启动时 EnsureSingleton 写入（幂等 INSERT OR IGNORE，沿 panel_config 先例；D-13）。
CREATE TABLE IF NOT EXISTS monitoring_history_setting (      -- 单行配置（沿 trash_cleanup 先例）
  id               INTEGER PRIMARY KEY CHECK (id = 1),
  retention_days   INTEGER NOT NULL CHECK (retention_days BETWEEN 7 AND 365),
  last_cleanup_at  DATETIME,
  last_cleanup_info TEXT,                                    -- JSON：{deletedRows, error?}
  updated_at       DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS monitoring_minute (               -- 分钟主表：一行一分钟
  ts                TEXT PRIMARY KEY,                        -- 分钟锚点（ISO-8601 UTC）
  cpu_total         REAL,                                    -- CPU 总使用率 %
  cpu_per_core      TEXT,                                    -- JSON：[float]（按核心序）
  mem_used_bytes    INTEGER, mem_total_bytes INTEGER, mem_used_percent REAL,
  load_1m REAL, load_5m REAL, load_15m REAL,
  disk_io_read_bps  INTEGER, disk_io_write_bps  INTEGER,     -- 磁盘 IO 合计
  net_up_bps        INTEGER, net_down_bps        INTEGER     -- 所列网卡合计
);

CREATE TABLE IF NOT EXISTS monitoring_minute_mount (          -- 逐挂载点容量
  ts TEXT NOT NULL, mount TEXT NOT NULL,
  total_bytes INTEGER, used_bytes INTEGER,
  PRIMARY KEY (ts, mount)
);

CREATE TABLE IF NOT EXISTS monitoring_minute_disk (           -- 逐磁盘读写速率
  ts TEXT NOT NULL, device TEXT NOT NULL, read_bps INTEGER, write_bps INTEGER,
  PRIMARY KEY (ts, device)
);

CREATE TABLE IF NOT EXISTS monitoring_minute_net (            -- 逐网卡收发速率
  ts TEXT NOT NULL, interface TEXT NOT NULL, up_bps INTEGER, down_bps INTEGER,
  PRIMARY KEY (ts, interface)
);
CREATE INDEX IF NOT EXISTS idx_minute_disk_ts ON monitoring_minute_disk(ts);
CREATE INDEX IF NOT EXISTS idx_minute_net_ts   ON monitoring_minute_net(ts);
