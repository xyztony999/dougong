package quickdeploy

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dougong/dougong/backend/internal/errcode"
	storequick "github.com/dougong/dougong/backend/internal/store/quickdeploy"
)

// templateCategory 取值域（api-app-mgmt.md v1.8 D-22：blog/cloud/code/knowledge/tools/custom）。
const (
	categoryBlog      = "blog"
	categoryCloud     = "cloud"
	categoryCode      = "code"
	categoryKnowledge = "knowledge"
	categoryTools     = "tools"
	categoryCustom    = "custom"
)

// templateCategories 合法分类集合（编译期目录键，不入枚举池）。
var templateCategories = map[string]bool{
	categoryBlog: true, categoryCloud: true, categoryCode: true,
	categoryKnowledge: true, categoryTools: true, categoryCustom: true,
}

// databaseEngineMySQL 表示 MySQL/MariaDB 族（requiresDatabase=true 时唯一取值）。
const databaseEngineMySQL = "mysql"

// templateDef 是内置模板定义（元数据 + compose 生成规则；模板随版本编译进
// 二进制，不访问远端应用商店）。summary/description 为前后端共用的逐字字符串。
type templateDef struct {
	id               string
	name             string
	summary          string
	description      string
	category         string
	image            string
	containerPort    int
	defaultHostPort  int
	requiresDatabase bool
	databaseEngine   string
	dataPaths        []string // 容器内数据路径（bind 卷 ./data:<path>）
}

// builtinTemplates 固定顺序：v1.7 8 个在前 + v1.8 新增 8 个按表序在后
// （api-app-mgmt.md v1.8 §B 内置模板表；单数据路径）。
var builtinTemplates = []templateDef{
	{
		id: "wordpress", name: "WordPress",
		summary:       "WordPress 博客与内容站点",
		description:   "开源博客与内容管理系统；需要 MySQL 或 MariaDB，首次访问向导设置管理员。",
		category:      categoryBlog,
		image:         "wordpress:6-apache",
		containerPort: 80, defaultHostPort: 8080,
		requiresDatabase: true, databaseEngine: databaseEngineMySQL,
		dataPaths: []string{"/var/www/html"},
	},
	{
		id: "cloudreve", name: "Cloudreve",
		summary:       "Cloudreve 网盘与文件分享",
		description:   "自建网盘与分享服务；使用内置 SQLite 存储，管理员密码在首次启动日志查看。",
		category:      categoryCloud,
		image:         "cloudreve/cloudreve:3.8.3",
		containerPort: 5212, defaultHostPort: 5212,
		dataPaths: []string{"/cloudreve/uploads", "/cloudreve/data"},
	},
	{
		id: "halo", name: "Halo",
		summary:       "Halo 博客与内容站点",
		description:   "现代化博客与内容管理系统；使用内置 H2 存储，首次访问设置管理员。",
		category:      categoryBlog,
		image:         "halohub/halo:2.20",
		containerPort: 8090, defaultHostPort: 8090,
		dataPaths: []string{"/root/.halo2"},
	},
	{
		id: "typecho", name: "Typecho",
		summary:       "Typecho 轻量博客",
		description:   "轻量博客系统；需要 MySQL 或 MariaDB，使用部署结果中的数据库信息在首次向导中配置。",
		category:      categoryBlog,
		image:         "joyqi/typecho:1.2.1-php8.2-apache",
		containerPort: 80, defaultHostPort: 8081,
		requiresDatabase: true, databaseEngine: databaseEngineMySQL,
		dataPaths: []string{"/var/www/html"},
	},
	{
		id: "alist", name: "Alist",
		summary:       "Alist 网盘与目录列表",
		description:   "多存储网盘与目录列表；使用内置 SQLite 存储，首次启动日志查看初始密码。",
		category:      categoryCloud,
		image:         "xhofe/alist:v3.44.0",
		containerPort: 5244, defaultHostPort: 5244,
		dataPaths: []string{"/opt/alist/data"},
	},
	{
		id: "gitea", name: "Gitea",
		summary:       "Gitea 代码托管",
		description:   "轻量代码托管与协作平台；使用内置 SQLite 存储，仅暴露 Web 端口，首次访问设置管理员。",
		category:      categoryCode,
		image:         "gitea/gitea:1.23",
		containerPort: 3000, defaultHostPort: 3000,
		dataPaths: []string{"/data"},
	},
	{
		id: "wikijs", name: "Wiki.js",
		summary:       "Wiki.js 知识库",
		description:   "团队知识库与文档系统；使用 SQLite 存储模式，首次访问设置管理员。",
		category:      categoryKnowledge,
		image:         "requarks/wiki:2",
		containerPort: 3000, defaultHostPort: 3001,
		dataPaths: []string{"/wiki/data"},
	},
	{
		id: "nextcloud", name: "Nextcloud",
		summary:       "Nextcloud 私有云盘",
		description:   "私有云盘与协作平台；需要 MySQL 或 MariaDB，自动创建管理员 admin 与随机密码（只显示一次）。",
		category:      categoryCloud,
		image:         "nextcloud:30-apache",
		containerPort: 80, defaultHostPort: 8082,
		requiresDatabase: true, databaseEngine: databaseEngineMySQL,
		dataPaths: []string{"/var/www/html"},
	},
	// ---- v1.8 新增 8 个内置模板（单数据路径；镜像标签为设计取值）----
	{
		id: "uptime-kuma", name: "Uptime Kuma",
		summary:       "Uptime Kuma 站点与端口监控",
		description:   "自托管可用性监控工具；使用内置 SQLite 存储，首次访问设置管理员账号。",
		category:      categoryTools,
		image:         "louislam/uptime-kuma:1",
		containerPort: 3001, defaultHostPort: 3003,
		dataPaths: []string{"/data"},
	},
	{
		id: "vaultwarden", name: "Vaultwarden",
		summary:       "Vaultwarden 密码管理器",
		description:   "兼容 Bitwarden 的轻量密码管理服务；使用内置 SQLite 存储，首次访问创建账号。",
		category:      categoryTools,
		image:         "vaultwarden/server:1",
		containerPort: 80, defaultHostPort: 8083,
		dataPaths: []string{"/data"},
	},
	{
		id: "n8n", name: "n8n",
		summary:       "n8n 工作流自动化",
		description:   "可视化工作流自动化平台；使用内置 SQLite 存储，首次访问设置管理员。",
		category:      categoryTools,
		image:         "n8nio/n8n:1",
		containerPort: 5678, defaultHostPort: 5678,
		dataPaths: []string{"/home/node/.n8n"},
	},
	{
		id: "ghost", name: "Ghost",
		summary:       "Ghost 博客与出版平台",
		description:   "现代化博客与内容出版平台；使用内置 SQLite 存储，首次访问设置站点与管理员。",
		category:      categoryBlog,
		image:         "ghost:5-alpine",
		containerPort: 2368, defaultHostPort: 2368,
		dataPaths: []string{"/var/lib/ghost/content"},
	},
	{
		id: "memos", name: "Memos",
		summary:       "Memos 轻量笔记与知识碎片",
		description:   "轻量自托管笔记工具；使用内置 SQLite 存储，首次访问创建管理员账号。",
		category:      categoryTools,
		image:         "usememos/memos:stable",
		containerPort: 5230, defaultHostPort: 5230,
		dataPaths: []string{"/var/opt/memos"},
	},
	{
		id: "syncthing", name: "Syncthing",
		summary:       "Syncthing 文件同步",
		description:   "开源点对点文件同步工具；Web 管理界面默认监听 8384 端口，首次访问设置管理密码。",
		category:      categoryTools,
		image:         "syncthing/syncthing:1",
		containerPort: 8384, defaultHostPort: 8384,
		dataPaths: []string{"/config"},
	},
	{
		id: "nocodb", name: "NocoDB",
		summary:       "NocoDB 表格数据库",
		description:   "把数据库变成在线表格的协作平台；使用内置 SQLite 存储，首次访问创建管理员。",
		category:      categoryTools,
		image:         "nocodb/nocodb:latest",
		containerPort: 8080, defaultHostPort: 8084,
		dataPaths: []string{"/usr/app/data"},
	},
	{
		id: "freshrss", name: "FreshRSS",
		summary:       "FreshRSS 订阅阅读器",
		description:   "自托管 RSS 订阅阅读器；使用内置 SQLite 存储，首次访问完成安装向导。",
		category:      categoryTools,
		image:         "freshrss/freshrss:latest",
		containerPort: 80, defaultHostPort: 8085,
		dataPaths: []string{"/var/www/FreshRSS/data"},
	},
}

func findTemplate(id string) (templateDef, bool) {
	for _, t := range builtinTemplates {
		if t.id == id {
			return t, true
		}
	}
	return templateDef{}, false
}

// templateName 按 templateId 映射内置模板名（未知 id 原样回显——api §B）。
func templateName(id string) string {
	if t, ok := findTemplate(id); ok {
		return t.name
	}
	return id
}

func builtinTemplateItem(t templateDef) DeployTemplateItem {
	return DeployTemplateItem{
		ID: t.id, Name: t.name, Summary: t.summary, Description: t.description,
		Category: t.category, Image: t.image, ContainerPort: t.containerPort,
		DefaultHostPort: t.defaultHostPort, RequiresDatabase: t.requiresDatabase,
		DatabaseEngine: t.databaseEngine, Source: TemplateSourceBuiltin,
	}
}

// customSummary 自定义模板摘要：description 首行派生（≤120 字符）。
func customSummary(desc string) string {
	line := firstLine(desc)
	return truncateRunes(line, 120)
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func customTemplateItem(t storequick.Template) DeployTemplateItem {
	content := t.ComposeContent
	return DeployTemplateItem{
		ID: t.Slug, Name: t.Name, Summary: customSummary(t.Description),
		Description: t.Description, Category: t.Category, Image: t.Image,
		ContainerPort: t.ContainerPort, DefaultHostPort: t.DefaultHostPort,
		RequiresDatabase: t.RequiresDatabase, DatabaseEngine: t.DatabaseEngine,
		Source: TemplateSourceCustom, ComposeContent: &content,
	}
}

// Templates GET /app/deploy/templates（v1.8）：内置 16 个固定顺序在前 +
// 自定义模板（created_at 倒序）在后；query category? 筛选（非法 → AUTH_012）。
func (q *QuickDeploy) Templates(ctx context.Context, category string) (*TemplateList, error) {
	if category != "" && !templateCategories[category] {
		return nil, errcode.ErrValidation.WithFields(errcode.Field(
			"category", "模板分类筛选值非法（blog|cloud|code|knowledge|tools|custom）",
			"Invalid template category filter (blog|cloud|code|knowledge|tools|custom)"))
	}
	items := make([]DeployTemplateItem, 0, len(builtinTemplates))
	for _, t := range builtinTemplates {
		if category != "" && t.category != category {
			continue
		}
		items = append(items, builtinTemplateItem(t))
	}
	if q.store != nil {
		rows, err := q.store.ListTemplates(ctx)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if category != "" && r.Category != category {
				continue
			}
			items = append(items, customTemplateItem(r))
		}
	}
	return &TemplateList{Items: items}, nil
}

// lookupTemplate 按 id / slug 查找模板：内置优先，其次自定义；都无 → QD_001。
func (q *QuickDeploy) lookupTemplate(ctx context.Context, id string) (item DeployTemplateItem, builtin *templateDef, custom *storequick.Template, err error) {
	if def, ok := findTemplate(id); ok {
		d := def
		return builtinTemplateItem(def), &d, nil, nil
	}
	if q.store != nil {
		row, gerr := q.store.GetTemplateBySlug(ctx, id)
		if gerr == nil {
			r := row
			return customTemplateItem(row), nil, &r, nil
		}
		if !errors.Is(gerr, storequick.ErrTemplateNotFound) {
			return DeployTemplateItem{}, nil, nil, gerr
		}
	}
	return DeployTemplateItem{}, nil, nil, errcode.ErrQuickDeployTemplateNotFound.WithData(map[string]any{"kind": "custom"})
}

// templateImageFor 模板当前镜像（内置编译期常量 / 自定义模板 image 字段；
// 未知模板返回空串=未知——D-26 ① 离线比对）。
func (q *QuickDeploy) templateImageFor(ctx context.Context, templateID string) string {
	if def, ok := findTemplate(templateID); ok {
		return def.image
	}
	if q.store == nil {
		return ""
	}
	row, err := q.store.GetTemplateBySlug(ctx, templateID)
	if err != nil {
		return ""
	}
	return row.Image
}

// templateNameFor 模板名（内置模板名 / 自定义模板名；未知原样回显）。
func (q *QuickDeploy) templateNameFor(ctx context.Context, templateID string) string {
	if def, ok := findTemplate(templateID); ok {
		return def.name
	}
	if q.store != nil {
		if row, err := q.store.GetTemplateBySlug(ctx, templateID); err == nil {
			return row.Name
		}
	}
	return templateID
}

// templatePlaceholders 占位符白名单（api §3.4 TEMPLATE_PLACEHOLDERS，9 个）。
var templatePlaceholders = map[string]bool{
	"PROJECT_NAME": true, "HOST_PORT": true, "INSTALL_DIR": true,
	"DB_HOST": true, "DB_PORT": true, "DB_NAME": true, "DB_USER": true,
	"DB_PASSWORD": true, "ADMIN_PASSWORD": true,
}

// dbPlaceholders 需要数据库的占位符集合（requiresDatabase=false 出现 → placeholder）。
var dbPlaceholders = []string{"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD"}

// placeholderRegexp 匹配 {{...}} 形态（任何名称）；非法占位符收集用。
var placeholderRegexp = regexp.MustCompile(`\{\{([^{}]*)\}\}`)

// summary/description 中的换行规范化（保持与既有模板一致的纯文本）。
func normalizeDesc(s string) string { return strings.TrimSpace(s) }
