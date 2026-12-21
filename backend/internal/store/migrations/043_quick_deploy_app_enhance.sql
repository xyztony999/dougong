-- 043 · app-mgmt v0.8.1 B2 一键部署增强（api-app-mgmt.md v1.8 §D/5.3）：
-- quick_deploy_app 补 image / memory_limit_mb / cpu_limit 三列（ADD COLUMN 型，
-- 无表重建；既有行空串 / 0 / 空串=未知）。
ALTER TABLE quick_deploy_app ADD COLUMN image TEXT NOT NULL DEFAULT '';
ALTER TABLE quick_deploy_app ADD COLUMN memory_limit_mb INTEGER NOT NULL DEFAULT 0;
ALTER TABLE quick_deploy_app ADD COLUMN cpu_limit TEXT NOT NULL DEFAULT '';
