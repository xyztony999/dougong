-- 038 · monitoring v0.8.1 增量（告警通知渠道，ADR-036）：通知渠道与发送记录。
CREATE TABLE IF NOT EXISTS monitoring_notify_channel (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  name           TEXT    NOT NULL UNIQUE,                       -- ≤64 字符
  type           TEXT    NOT NULL CHECK (type IN ('smtp','webhook','wecom','dingtalk','feishu','telegram')),
  enabled        INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1)),
  rule_ids       TEXT    NOT NULL DEFAULT '[]',                 -- JSON 数组；空=全部规则
  notify_recover INTEGER NOT NULL DEFAULT 1 CHECK (notify_recover IN (0, 1)),
  config         TEXT    NOT NULL,                              -- JSON 非机密配置
  secret_cipher  BLOB,                                          -- 机密密文（AES-256-GCM，JSON 对象整体加密）；NULL=未设置
  created_at     DATETIME NOT NULL,
  updated_at     DATETIME NOT NULL
);

CREATE TABLE IF NOT EXISTS monitoring_notify_log (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  kind          TEXT    NOT NULL CHECK (kind IN ('alert','recover','test')),
  channel_id    INTEGER NOT NULL,                               -- 写入时快照引用（无 FK，渠道删除不级联）
  channel_name  TEXT    NOT NULL,
  channel_type  TEXT    NOT NULL,
  rule_id       INTEGER,                                        -- kind=test 为 NULL
  rule_label    TEXT,                                            -- 规则显示名快照
  status        TEXT    NOT NULL CHECK (status IN ('success','failure')),
  attempts      INTEGER NOT NULL,
  http_status   INTEGER,
  error_summary TEXT,
  duration_ms   INTEGER NOT NULL,
  created_at    DATETIME NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notify_log_created ON monitoring_notify_log(created_at);
CREATE INDEX IF NOT EXISTS idx_notify_log_channel ON monitoring_notify_log(channel_id, id DESC);
