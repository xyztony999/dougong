-- 023_site_mgmt_site_exclusion.sql（v0.7，api-site-mgmt.md v3.0 §5.3 D-26）
-- site_exclusion 移出管理登记表：登记「不管理」的存量站点例外（纯建表，
-- 无数据迁移、无表重建；零站点台账口径不变——本表只记例外，不是站点台账）。
-- UNIQUE(source_file, server_names)：同一站点只登记一条（移出幂等的结构保证）。
CREATE TABLE IF NOT EXISTS site_exclusion (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  source_file   TEXT    NOT NULL,                 -- 被移出管理的站点配置文件绝对路径
  server_names  TEXT    NOT NULL,                 -- 归一化域名集合键（小写、排序、\x00 连接；与列表聚合键同构）
  created_at    DATETIME NOT NULL,                -- 移出时间（ISO-8601 UTC）
  UNIQUE(source_file, server_names)
);
