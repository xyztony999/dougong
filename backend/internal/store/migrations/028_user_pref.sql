-- 028_user_pref.sql — 用户级视图偏好（键值对，按用户隔离；首个消费者=监控概览卡片布局）。
-- 来源：d0-clarification-monitoring-layout-2026-12-10.md（用户拍板：存库按用户）。
-- 键由各模块自行约定（如 monitoring.layout）；值=JSON 文本（≤4KB，服务层校验形状）；
-- 用户删除时偏好随 panel_user 级联清理；updated_at 为 UTC RFC3339（001 时间口径）。

CREATE TABLE IF NOT EXISTS user_pref (
  user_id    INTEGER  NOT NULL REFERENCES panel_user(id) ON DELETE CASCADE,
  pref_key   TEXT     NOT NULL,
  value      TEXT     NOT NULL,
  updated_at DATETIME NOT NULL,
  PRIMARY KEY (user_id, pref_key)
);
