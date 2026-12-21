-- 040 · env-mgmt PHP 多版本并存（api-env-mgmt.md v1.11 增量 E 节）：环境任务台账增目标版本列。
-- ADD COLUMN 型，无表重建（沿 012 先例：SQLite 支持带 CHECK 的可空列追加）；既有行全部 NULL。
ALTER TABLE env_install_task
  ADD COLUMN target_version TEXT
  CHECK (target_version IS NULL OR env_type = 'php_fpm');
