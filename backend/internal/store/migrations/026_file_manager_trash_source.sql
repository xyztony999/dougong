-- 026 · file-manager v0.7 增量（api-file-manager.md v1.2 §5.3，D-19 来源标记）：
-- trash_entry 加列 source / source_ref——回收站对外入站契约 TrashIntake（§4.3）
-- 的来源标记（site-mgmt 删除站点时的根目录入站标识）。
-- ADD COLUMN 型（无表重建）：存量行 source 一律回填 'file_manager'（DEFAULT，
-- 既有 HTTP 删除入站语义不变）、source_ref 为 NULL（无来源补充标识）。
-- 重复执行由 schema_migrations 版本登记挡住（SQLite 重复 ADD COLUMN 会报错，
-- Migrate 不会二次进入）。
ALTER TABLE trash_entry ADD COLUMN source     TEXT NOT NULL DEFAULT 'file_manager';
ALTER TABLE trash_entry ADD COLUMN source_ref TEXT;
