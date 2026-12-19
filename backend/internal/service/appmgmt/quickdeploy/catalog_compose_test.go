package quickdeploy

import (
	"strings"
	"testing"
)

func TestTemplatesCatalogExact(t *testing.T) {
	q := NewQuickDeploy(nil, nil, nil, nil, nil)
	list := q.Templates()
	want := []DeployTemplateItem{
		{ID: "wordpress", Name: "WordPress", Summary: "WordPress 博客与内容站点",
			Description: "开源博客与内容管理系统；需要 MySQL 或 MariaDB，首次访问向导设置管理员。",
			Category:    "blog", Image: "wordpress:6-apache", ContainerPort: 80,
			DefaultHostPort: 8080, RequiresDatabase: true, DatabaseEngine: "mysql"},
		{ID: "cloudreve", Name: "Cloudreve", Summary: "Cloudreve 网盘与文件分享",
			Description: "自建网盘与分享服务；使用内置 SQLite 存储，管理员密码在首次启动日志查看。",
			Category:    "cloud", Image: "cloudreve/cloudreve:3.8.3", ContainerPort: 5212,
			DefaultHostPort: 5212},
		{ID: "halo", Name: "Halo", Summary: "Halo 博客与内容站点",
			Description: "现代化博客与内容管理系统；使用内置 H2 存储，首次访问设置管理员。",
			Category:    "blog", Image: "halohub/halo:2.20", ContainerPort: 8090,
			DefaultHostPort: 8090},
		{ID: "typecho", Name: "Typecho", Summary: "Typecho 轻量博客",
			Description: "轻量博客系统；需要 MySQL 或 MariaDB，使用部署结果中的数据库信息在首次向导中配置。",
			Category:    "blog", Image: "joyqi/typecho:1.2.1-php8.2-apache", ContainerPort: 80,
			DefaultHostPort: 8081, RequiresDatabase: true, DatabaseEngine: "mysql"},
		{ID: "alist", Name: "Alist", Summary: "Alist 网盘与目录列表",
			Description: "多存储网盘与目录列表；使用内置 SQLite 存储，首次启动日志查看初始密码。",
			Category:    "cloud", Image: "xhofe/alist:v3.44.0", ContainerPort: 5244,
			DefaultHostPort: 5244},
		{ID: "gitea", Name: "Gitea", Summary: "Gitea 代码托管",
			Description: "轻量代码托管与协作平台；使用内置 SQLite 存储，仅暴露 Web 端口，首次访问设置管理员。",
			Category:    "code", Image: "gitea/gitea:1.23", ContainerPort: 3000,
			DefaultHostPort: 3000},
		{ID: "wikijs", Name: "Wiki.js", Summary: "Wiki.js 知识库",
			Description: "团队知识库与文档系统；使用 SQLite 存储模式，首次访问设置管理员。",
			Category:    "knowledge", Image: "requarks/wiki:2", ContainerPort: 3000,
			DefaultHostPort: 3001},
		{ID: "nextcloud", Name: "Nextcloud", Summary: "Nextcloud 私有云盘",
			Description: "私有云盘与协作平台；需要 MySQL 或 MariaDB，自动创建管理员 admin 与随机密码（只显示一次）。",
			Category:    "cloud", Image: "nextcloud:30-apache", ContainerPort: 80,
			DefaultHostPort: 8082, RequiresDatabase: true, DatabaseEngine: "mysql"},
	}
	if len(list.Items) != len(want) {
		t.Fatalf("templates = %d, want %d", len(list.Items), len(want))
	}
	for i := range want {
		if list.Items[i] != want[i] {
			t.Fatalf("template[%d] = %+v\nwant %+v", i, list.Items[i], want[i])
		}
	}
}

func TestRenderComposeMarkersPortsVolumes(t *testing.T) {
	for _, def := range builtinTemplates {
		body := renderCompose(def, composeParams{hostPort: 18080})
		if !strings.HasPrefix(body, "# dougong-quick-deploy\n# template="+def.id+"\n") {
			t.Fatalf("%s compose header wrong:\n%s", def.id, body)
		}
		for _, want := range []string{
			"services:\n  app:\n",
			"    image: " + def.image + "\n",
			"      - \"18080:" + itoa(def.containerPort) + "\"\n",
			"    restart: unless-stopped\n",
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("%s compose missing %q:\n%s", def.id, want, body)
			}
		}
		for _, path := range def.dataPaths {
			if !strings.Contains(body, "      - ./data:"+path+"\n") {
				t.Fatalf("%s compose missing volume ./data:%s:\n%s", def.id, path, body)
			}
		}
		if def.requiresDatabase {
			if !strings.Contains(body, "    extra_hosts:\n      - \"host.docker.internal:host-gateway\"\n") {
				t.Fatalf("%s compose missing extra_hosts:\n%s", def.id, body)
			}
		} else if strings.Contains(body, "extra_hosts") || strings.Contains(body, "environment:") {
			t.Fatalf("%s non-db compose should not contain env/extra_hosts:\n%s", def.id, body)
		}
	}
}

func TestRenderComposeDatabaseEnvs(t *testing.T) {
	wp, _ := findTemplate("wordpress")
	body := renderCompose(wp, composeParams{
		hostPort: 8080, dbPort: 3306, dbName: "qd_wp", dbUser: "qd_wp", dbPassword: "A1b2C3",
	})
	for _, want := range []string{
		`      WORDPRESS_DB_HOST: "host.docker.internal:3306"`,
		`      WORDPRESS_DB_NAME: "qd_wp"`,
		`      WORDPRESS_DB_USER: "qd_wp"`,
		`      WORDPRESS_DB_PASSWORD: "A1b2C3"`,
		`      - "host.docker.internal:host-gateway"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("wordpress compose missing %q:\n%s", want, body)
		}
	}

	tc, _ := findTemplate("typecho")
	body = renderCompose(tc, composeParams{
		hostPort: 8081, dbPort: 3307, dbName: "qd_tc", dbUser: "qd_tc", dbPassword: "Pw123",
	})
	for _, want := range []string{
		`      TYPECHO_DB_HOST: "host.docker.internal:3307"`,
		`      TYPECHO_DB_NAME: "qd_tc"`,
		`      TYPECHO_DB_USER: "qd_tc"`,
		`      TYPECHO_DB_PASSWORD: "Pw123"`,
		`      - ./data:/var/www/html`,
		`      - "host.docker.internal:host-gateway"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("typecho compose missing %q:\n%s", want, body)
		}
	}

	nc, _ := findTemplate("nextcloud")
	body = renderCompose(nc, composeParams{
		hostPort: 8082, dbPort: 3308, dbName: "qd_nc", dbUser: "qd_nc", dbPassword: "DbPw",
		domain: "cloud.example.com", adminPassword: "AdminPw24",
	})
	for _, want := range []string{
		`      MYSQL_HOST: "host.docker.internal:3308"`,
		`      MYSQL_DATABASE: "qd_nc"`,
		`      MYSQL_USER: "qd_nc"`,
		`      MYSQL_PASSWORD: "DbPw"`,
		`      NEXTCLOUD_ADMIN_USER: "admin"`,
		`      NEXTCLOUD_ADMIN_PASSWORD: "AdminPw24"`,
		`      NEXTCLOUD_TRUSTED_DOMAINS: "cloud.example.com"`,
		`      - ./data:/var/www/html`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("nextcloud compose missing %q:\n%s", want, body)
		}
	}
	// 无域名时 TRUSTED_DOMAINS 回落 localhost。
	body = renderCompose(nc, composeParams{
		hostPort: 8082, dbPort: 3308, dbName: "qd_nc", dbUser: "qd_nc", dbPassword: "DbPw",
		adminPassword: "AdminPw24",
	})
	if !strings.Contains(body, `      NEXTCLOUD_TRUSTED_DOMAINS: "localhost"`) {
		t.Fatalf("nextcloud no-domain trusted domains:\n%s", body)
	}
}

func TestRenderComposeLimits(t *testing.T) {
	cr, _ := findTemplate("cloudreve")
	mem := 512
	cpu := 0.5
	body := renderCompose(cr, composeParams{hostPort: 5212, memoryLimitMB: &mem, cpuLimit: &cpu})
	if !strings.Contains(body, `    mem_limit: "512m"`) {
		t.Fatalf("missing mem_limit:\n%s", body)
	}
	if !strings.Contains(body, `    cpus: "0.5"`) {
		t.Fatalf("missing cpus:\n%s", body)
	}
	cpu2 := 2.0
	body = renderCompose(cr, composeParams{hostPort: 5212, cpuLimit: &cpu2})
	if !strings.Contains(body, `    cpus: "2"`) {
		t.Fatalf("cpus formatting:\n%s", body)
	}
	if strings.Contains(body, "mem_limit") {
		t.Fatalf("unexpected mem_limit:\n%s", body)
	}
}

func TestFindCoveringCert(t *testing.T) {
	certs := []CertInfo{
		{ID: 1, PrimaryDomain: "expired.test", Domains: []string{"expired.test"}, Status: "expired"},
		{ID: 2, PrimaryDomain: "*.example.com", Domains: []string{"*.example.com"}, Status: "expiring_soon"},
		{ID: 3, PrimaryDomain: "exact.test", Domains: []string{"exact.test"}, Status: "valid"},
	}
	if c, ok := findCoveringCert(certs, "app.example.com"); !ok || c.ID != 2 {
		t.Fatalf("wildcard match = %+v ok=%v, want cert 2", c, ok)
	}
	if _, ok := findCoveringCert(certs, "a.b.example.com"); ok {
		t.Fatal("wildcard must not cover multi-level subdomain")
	}
	if c, ok := findCoveringCert(certs, "exact.test"); !ok || c.ID != 3 {
		t.Fatalf("exact match = %+v ok=%v, want cert 3", c, ok)
	}
	if _, ok := findCoveringCert(certs, "expired.test"); ok {
		t.Fatal("expired cert must not be selected")
	}
	if _, ok := findCoveringCert(certs, "example.com"); ok {
		t.Fatal("wildcard must not cover bare parent domain")
	}
	if _, ok := findCoveringCert(certs, "other.test"); ok {
		t.Fatal("unexpected match")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
