-- 039 · panel-core v0.8.1 增量（面板内在线更新，ADR-037）：panel_config 加列 online_update。
-- ADD COLUMN 型（无表重建）：默认 0=关闭，存量装机升级后行为不变（在线更新须管理员显式开启）。
-- 重复执行由 schema_migrations 版本登记挡住（SQLite 重复 ADD COLUMN 会报错，Migrate 不会二次进入）。
ALTER TABLE panel_config ADD COLUMN online_update INTEGER NOT NULL DEFAULT 0;
