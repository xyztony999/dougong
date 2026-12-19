package quickdeploy

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// quickMarker 是面板写入编排文件的首行标记（用于识别本面板 compose 文件）。
const quickMarker = "# dougong-quick-deploy\n"

// composeFileName 是安装目录下由面板写入的编排文件名。
const composeFileName = "docker-compose.yml"

// foreignComposeNames 是面板不接管的外来编排文件名（compose.yaml / compose.yml
// 以及非面板写入的 docker-compose.yml，一律 QD_004）。
var foreignComposeNames = []string{"compose.yaml", "compose.yml"}

// composeParams 是渲染编排所需的运行时参数（不含凭证之外的用户输入）。
type composeParams struct {
	hostPort      int
	dbPort        int
	dbName        string
	dbUser        string
	dbPassword    string
	domain        string
	adminPassword string
	memoryLimitMB *int
	cpuLimit      *float64
}

type envKV struct {
	key   string
	value string
}

// templateEnv 按模板生成环境变量（顺序固定）。requiresDatabase 模板注入
// host.docker.internal:<实例端口> 与库名/用户/密码；Nextcloud 额外生成管理员。
func templateEnv(def templateDef, p composeParams) []envKV {
	if !def.requiresDatabase {
		return nil
	}
	host := fmt.Sprintf("host.docker.internal:%d", p.dbPort)
	switch def.id {
	case "wordpress":
		return []envKV{
			{"WORDPRESS_DB_HOST", host},
			{"WORDPRESS_DB_NAME", p.dbName},
			{"WORDPRESS_DB_USER", p.dbUser},
			{"WORDPRESS_DB_PASSWORD", p.dbPassword},
		}
	case "typecho":
		return []envKV{
			{"TYPECHO_DB_HOST", host},
			{"TYPECHO_DB_NAME", p.dbName},
			{"TYPECHO_DB_USER", p.dbUser},
			{"TYPECHO_DB_PASSWORD", p.dbPassword},
		}
	case "nextcloud":
		trusted := p.domain
		if trusted == "" {
			trusted = "localhost"
		}
		return []envKV{
			{"MYSQL_HOST", host},
			{"MYSQL_DATABASE", p.dbName},
			{"MYSQL_USER", p.dbUser},
			{"MYSQL_PASSWORD", p.dbPassword},
			{"NEXTCLOUD_ADMIN_USER", "admin"},
			{"NEXTCLOUD_ADMIN_PASSWORD", p.adminPassword},
			{"NEXTCLOUD_TRUSTED_DOMAINS", trusted},
		}
	default:
		return nil
	}
}

// renderCompose 生成编排正文：首行面板标记 + template 注释；service 名恒为
// app；镜像/端口/restart/数据卷按模板；需要数据库时 env + extra_hosts；
// 可选 mem_limit / cpus。
func renderCompose(def templateDef, p composeParams) string {
	var b strings.Builder
	b.WriteString(quickMarker)
	fmt.Fprintf(&b, "# template=%s\n", def.id)
	b.WriteString("services:\n")
	b.WriteString("  app:\n")
	fmt.Fprintf(&b, "    image: %s\n", def.image)
	b.WriteString("    ports:\n")
	fmt.Fprintf(&b, "      - \"%d:%d\"\n", p.hostPort, def.containerPort)
	b.WriteString("    restart: unless-stopped\n")
	b.WriteString("    volumes:\n")
	for _, path := range def.dataPaths {
		fmt.Fprintf(&b, "      - ./data:%s\n", path)
	}
	if env := templateEnv(def, p); len(env) > 0 {
		b.WriteString("    environment:\n")
		for _, kv := range env {
			fmt.Fprintf(&b, "      %s: %s\n", kv.key, strconv.Quote(kv.value))
		}
	}
	if def.requiresDatabase {
		b.WriteString("    extra_hosts:\n")
		b.WriteString("      - \"host.docker.internal:host-gateway\"\n")
	}
	if p.memoryLimitMB != nil {
		fmt.Fprintf(&b, "    mem_limit: \"%dm\"\n", *p.memoryLimitMB)
	}
	if p.cpuLimit != nil {
		cpus := strconv.FormatFloat(*p.cpuLimit, 'f', -1, 64)
		fmt.Fprintf(&b, "    cpus: %s\n", strconv.Quote(cpus))
	}
	return b.String()
}

// writeComposeFile 写入编排文件并强制 0600 权限（含已存在文件的权限收紧）。
func writeComposeFile(path, body string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(body); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// isPanelComposeFile 判断已有 docker-compose.yml 是否为本面板写入（首行标记）。
func isPanelComposeFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, len(quickMarker))
	n, readErr := io.ReadFull(f, buf)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return false
	}
	return string(buf[:n]) == quickMarker
}
