package quickdeploy

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/dougong/dougong/backend/internal/store"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestQuickDeployRepoRoundTrip(t *testing.T) {
	db := openTestDB(t)
	repo := New(db).App()
	ctx := context.Background()

	if _, err := repo.GetByProject(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get missing = %v, want ErrNotFound", err)
	}
	rows, err := repo.List(ctx)
	if err != nil || len(rows) != 0 {
		t.Fatalf("empty list = %+v err=%v", rows, err)
	}

	dbID := int64(7)
	id1, err := repo.Create(ctx, App{
		Project: "wp-blog", TemplateID: "wordpress", Directory: "/opt/apps/wp-blog",
		HostPort: 8080, Domain: "blog.example.com", HTTPS: true, SiteID: "site-1",
		DBInstanceID: &dbID, DBName: "qd_wp_blog", DBUser: "qd_wp_blog",
		CreatedBy: "admin",
	})
	if err != nil || id1 <= 0 {
		t.Fatalf("create 1: id=%d err=%v", id1, err)
	}
	id2, err := repo.Create(ctx, App{
		Project: "cloudreve", TemplateID: "cloudreve", Directory: "/opt/apps/cloudreve",
		HostPort: 5212, CreatedBy: "ops",
	})
	if err != nil || id2 <= id1 {
		t.Fatalf("create 2: id=%d err=%v", id2, err)
	}

	got, err := repo.GetByProject(ctx, "wp-blog")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != id1 || got.TemplateID != "wordpress" || got.Directory != "/opt/apps/wp-blog" ||
		got.HostPort != 8080 || got.Domain != "blog.example.com" || !got.HTTPS ||
		got.SiteID != "site-1" || got.DBInstanceID == nil || *got.DBInstanceID != 7 ||
		got.DBName != "qd_wp_blog" || got.DBUser != "qd_wp_blog" || got.CreatedBy != "admin" ||
		got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("row = %+v", got)
	}
	got2, err := repo.GetByProject(ctx, "cloudreve")
	if err != nil {
		t.Fatalf("get 2: %v", err)
	}
	if got2.HTTPS || got2.DBInstanceID != nil || got2.Domain != "" || got2.SiteID != "" ||
		got2.DBName != "" || got2.DBUser != "" {
		t.Fatalf("row 2 = %+v", got2)
	}

	list, err := repo.List(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v err=%v", list, err)
	}

	// project UNIQUE 冲突。
	if _, err := repo.Create(ctx, App{Project: "wp-blog", TemplateID: "wordpress",
		Directory: "/x/wp-blog", HostPort: 1, CreatedBy: "admin"}); err == nil {
		t.Fatal("duplicate project should fail")
	}

	if err := repo.DeleteByProject(ctx, "wp-blog"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := repo.DeleteByProject(ctx, "wp-blog"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete = %v, want ErrNotFound", err)
	}
	list, err = repo.List(ctx)
	if err != nil || len(list) != 1 || list[0].Project != "cloudreve" {
		t.Fatalf("after delete = %+v err=%v", list, err)
	}
}

func TestQuickDeployRepoListOrderCreatedAtDesc(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewAppRepo(db)
	rows := []struct{ project, ts string }{
		{"older", "2026-01-01T00:00:00Z"},
		{"newer", "2026-01-02T00:00:00Z"},
		{"mid", "2026-01-01T12:00:00Z"},
	}
	for _, r := range rows {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO quick_deploy_app (project, template_id, directory, host_port,
			 created_by, created_at, updated_at) VALUES (?, 'halo', ?, 8090,
			 'admin', ?, ?)`, r.project, "/opt/"+r.project, r.ts, r.ts); err != nil {
			t.Fatal(err)
		}
	}
	list, err := repo.List(ctx)
	if err != nil || len(list) != 3 {
		t.Fatalf("list = %+v err=%v", list, err)
	}
	if list[0].Project != "newer" || list[1].Project != "mid" || list[2].Project != "older" {
		t.Fatalf("order = %+v", []string{list[0].Project, list[1].Project, list[2].Project})
	}
}
