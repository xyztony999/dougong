package migration_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	storemig "github.com/dougong/dougong/backend/internal/store/migration"
)

// TestReadPanelMetaTolerant 覆盖宝塔面板元数据只读容错解析（⚠️A17）：按表/列
// 存在性容错提取站点备注/计划任务/Node 项目/防火墙规则；损坏数据库降级不报错。
func TestReadPanelMetaTolerant(t *testing.T) {
	ctx := context.Background()
	panelDir := filepath.Join(t.TempDir(), "panel")
	dataDir := filepath.Join(panelDir, "data")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "version.pl"), []byte("8.0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "default.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		`CREATE TABLE sites (id INTEGER, name TEXT, path TEXT, ps TEXT)`,
		`INSERT INTO sites VALUES (1, 'example.com', '/www/wwwroot/example.com', '主站备注')`,
		`CREATE TABLE crontab (id INTEGER, name TEXT, type TEXT, where_hour TEXT, where_minute TEXT, sBody TEXT)`,
		`INSERT INTO crontab VALUES (1, '每日备份', 'day', '2', '30', 'cd /www/server/panel && sh backup.sh')`,
		`INSERT INTO crontab VALUES (2, '每小时', 'hour', '', '15', '/usr/bin/true')`,
		`CREATE TABLE nodejs (id INTEGER, name TEXT, project_dir TEXT, node_version TEXT, start_mode TEXT, pm2_process_name TEXT, port INTEGER, domains TEXT)`,
		`INSERT INTO nodejs VALUES (1, 'api', '/www/wwwroot/api', 'v18.12.0', 'start', 'api-pm2', 3000, 'api.example.com,api2.example.com')`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	_ = db.Close()
	// 独立 firewall.db（只读容错）。
	fwDB, err := sql.Open("sqlite", filepath.Join(dataDir, "firewall.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE firewall (id INTEGER, port TEXT, protocol TEXT, address TEXT, types TEXT)`,
		`INSERT INTO firewall VALUES (1, '8080', 'tcp', 'all', 'allow')`,
		`INSERT INTO firewall VALUES (2, '443', 'tcp', '10.0.0.0/8', 'allow')`,
	} {
		if _, err := fwDB.Exec(q); err != nil {
			t.Fatalf("seed fw %q: %v", q, err)
		}
	}
	_ = fwDB.Close()

	meta, read, note := storemig.ReadPanelMeta(ctx, panelDir)
	if !read || note != "" {
		t.Fatalf("metadataRead=%v note=%q", read, note)
	}
	if meta.Version != "8.0.5" {
		t.Fatalf("version = %q", meta.Version)
	}
	if len(meta.Sites) != 1 || meta.Sites[0].Name != "example.com" || meta.Sites[0].Remark != "主站备注" {
		t.Fatalf("sites = %+v", meta.Sites)
	}
	if len(meta.Crons) != 2 || meta.Crons[0].Name != "每日备份" || meta.Crons[0].Expr != "30 2 * * *" || !meta.Crons[0].ExprOK {
		t.Fatalf("crons = %+v", meta.Crons)
	}
	if meta.Crons[1].Expr != "15 * * * *" || !meta.Crons[1].ExprOK {
		t.Fatalf("hour cron = %+v", meta.Crons[1])
	}
	if len(meta.NodeProjects) != 1 || meta.NodeProjects[0].ProjectDir != "/www/wwwroot/api" ||
		meta.NodeProjects[0].PM2Process != "api-pm2" || meta.NodeProjects[0].Port != 3000 ||
		len(meta.NodeProjects[0].Domains) != 2 || meta.NodeProjects[0].StartMode != "start" {
		t.Fatalf("node projects = %+v", meta.NodeProjects)
	}
	if len(meta.Firewall) != 2 || meta.Firewall[0].PortRange != "8080" || meta.Firewall[0].Protocol != "tcp" ||
		meta.Firewall[1].Source != "10.0.0.0/8" || meta.Firewall[1].Action != "allow" {
		t.Fatalf("firewall = %+v", meta.Firewall)
	}

	// 面板目录不存在 → 降级（不报错）。
	meta2, read2, note2 := storemig.ReadPanelMeta(ctx, filepath.Join(t.TempDir(), "missing"))
	if read2 || note2 == "" || len(meta2.Sites) != 0 {
		t.Fatalf("missing panel meta = read=%v note=%q", read2, note2)
	}
	// 损坏数据库 → 降级为无元数据（不报错、不修改文件）。
	badPanel := filepath.Join(t.TempDir(), "panel")
	badData := filepath.Join(badPanel, "data")
	if err := os.MkdirAll(badData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badData, "default.db"), []byte("not a sqlite database"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, read3, note3 := storemig.ReadPanelMeta(ctx, badPanel)
	if read3 || note3 == "" {
		t.Fatalf("corrupt db must degrade: read=%v note=%q", read3, note3)
	}
}
