package quickdeploy

// templateCategory 取值域（api-app-mgmt.md v1.7 §B：blog/cloud/code/knowledge）。
const (
	categoryBlog      = "blog"
	categoryCloud     = "cloud"
	categoryCode      = "code"
	categoryKnowledge = "knowledge"
)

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

// builtinTemplates 固定顺序（api §B 内置模板表）。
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
}

func findTemplate(id string) (templateDef, bool) {
	for _, t := range builtinTemplates {
		if t.id == id {
			return t, true
		}
	}
	return templateDef{}, false
}

// templateName 按 templateId 映射模板名（未知 id 原样回显——api §B）。
func templateName(id string) string {
	if t, ok := findTemplate(id); ok {
		return t.name
	}
	return id
}

// Templates 返回内置模板目录（固定顺序，含中英共用的中文 summary/description）。
func (q *QuickDeploy) Templates() TemplateList {
	items := make([]DeployTemplateItem, 0, len(builtinTemplates))
	for _, t := range builtinTemplates {
		items = append(items, DeployTemplateItem{
			ID:               t.id,
			Name:             t.name,
			Summary:          t.summary,
			Description:      t.description,
			Category:         t.category,
			Image:            t.image,
			ContainerPort:    t.containerPort,
			DefaultHostPort:  t.defaultHostPort,
			RequiresDatabase: t.requiresDatabase,
			DatabaseEngine:   t.databaseEngine,
		})
	}
	return TemplateList{Items: items}
}
