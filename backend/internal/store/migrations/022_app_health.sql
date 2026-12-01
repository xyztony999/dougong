-- 022 · app-mgmt v0.7 增量（C6 应用健康检查）：app 表增三列——
--   health_url TEXT NULL（NULL=未配置/关闭健康检查，存量行与新建应用缺省 NULL）
--   health_interval_seconds INTEGER NOT NULL DEFAULT 30 CHECK (10~3600)
--   health_expected_status  INTEGER NOT NULL DEFAULT 200 CHECK (100~599)
-- 健康结论（healthy/unhealthy/unknown）不落库（后台探测的进程内数据，D-19）。
--
-- SQLite CHECK 约束不可 ALTER，迁移内表重建（单事务原子，沿 010/014/016/017/018
-- 先例：建新表〔含 018 的 runtime 列与五值 start_mode CHECK + 本轮三列〕→ 全量
-- 拷贝〔既有行 health_url 取 NULL、间隔取 30、状态码取 200〕→ 把旧表自增序号
-- 带到新表 → 弃旧表 → 改名 → 重建唯一索引；既有档案零丢失）。
--
-- 自增高水位（沿 018，必需）：拷贝只会把新表的序号带到「现存最大 id」。旧表里若
-- 删除过 id 更大的项目，序号本停在更大的数上，重建后那些 id 会被重新发放给新
-- 项目——而 app_task 永久保留，新项目会挂上旧项目的历史任务。所以弃旧表之前先
-- 把旧序号带到新表。旧表从未写入过时两条语句自然不生效。
CREATE TABLE app_rebuild (
  id                      INTEGER PRIMARY KEY AUTOINCREMENT,
  name                    TEXT    NOT NULL UNIQUE,
  dir                     TEXT    NOT NULL,
  entry                   TEXT    NOT NULL,
  runtime                 TEXT    NOT NULL DEFAULT 'python' CHECK (runtime IN ('python','node')),
  start_mode              TEXT    NOT NULL CHECK (start_mode IN ('preset_fastapi','custom','container','node_file','npm_script')),
  start_spec              TEXT    NOT NULL DEFAULT '{}',
  listen_port             INTEGER NOT NULL CHECK (listen_port BETWEEN 1024 AND 65535),
  unit_name               TEXT    NOT NULL,
  health_url              TEXT,                                                       -- v1.3 健康检查地址（NULL=未配置/关闭）
  health_interval_seconds INTEGER NOT NULL DEFAULT 30  CHECK (health_interval_seconds BETWEEN 10 AND 3600),
  health_expected_status  INTEGER NOT NULL DEFAULT 200 CHECK (health_expected_status  BETWEEN 100 AND 599),
  created_by              TEXT    NOT NULL,
  created_at              DATETIME NOT NULL,
  updated_at              DATETIME NOT NULL
);
INSERT INTO app_rebuild (id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name,
  health_url, health_interval_seconds, health_expected_status, created_by, created_at, updated_at)
  SELECT id, name, dir, entry, runtime, start_mode, start_spec, listen_port, unit_name,
         NULL, 30, 200, created_by, created_at, updated_at FROM app;
-- 自增高水位（两条语句缺一不可：前者处理新表已有序号行的情况，后者处理新表
-- 尚无序号行的情况）。
UPDATE sqlite_sequence
   SET seq = MAX(seq, COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'app'), 0))
 WHERE name = 'app_rebuild';
INSERT INTO sqlite_sequence (name, seq)
  SELECT 'app_rebuild', seq FROM sqlite_sequence
   WHERE name = 'app' AND NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'app_rebuild');
DROP TABLE app;
ALTER TABLE app_rebuild RENAME TO app;
CREATE UNIQUE INDEX IF NOT EXISTS idx_app_unit ON app(unit_name);
