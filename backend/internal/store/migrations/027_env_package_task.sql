-- 027 · env-mgmt v0.7.1 增量（api-env-mgmt.md v1.9 §5.3，D-28/D-31）：包与扩展任务台账。
-- 纯建新表 + 两索引，无表重建；env_install_task 不动（双层互斥为查询编排，非
-- schema 变更）。status / action 复用 env_task_status / env_task_action 取值域
-- （同域不另立枚举，DDL CHECK 同值）；无 bootstrap 两列——包任务不触发安装后
-- 引导 / 仓库代配 / PM2 随装。version 为指定版本安装/切换的目标版本（空串=未指定）。
CREATE TABLE IF NOT EXISTS env_package_task (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  env_type      TEXT    NOT NULL CHECK (env_type IN ('php_fpm','node','python')),
  manager       TEXT    NOT NULL CHECK (manager IN ('npm','bun','pnpm','pip','distro')),
  action        TEXT    NOT NULL CHECK (action IN ('install','upgrade','uninstall')),
  package_names TEXT    NOT NULL DEFAULT '[]',
  version       TEXT    NOT NULL DEFAULT '',
  status        TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','running','succeeded','failed')),
  output_tail   TEXT    NOT NULL DEFAULT '',
  error         TEXT,
  requested_by  TEXT    NOT NULL,
  created_at    DATETIME NOT NULL,
  updated_at    DATETIME NOT NULL,
  started_at    DATETIME,
  finished_at   DATETIME
);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_env_mgr_status ON env_package_task(env_type, manager, status);
CREATE INDEX IF NOT EXISTS idx_env_pkg_task_created ON env_package_task(created_at);
