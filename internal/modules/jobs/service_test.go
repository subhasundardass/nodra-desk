package jobs_test

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
)

func TestCreateListAndCancel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cfg := config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = t.TempDir() + "/test.db"
	cfg.Database.MaxOpenConnections = 1
	cfg.Database.MaxIdleConnections = 1
	cfg.Database.AutoMigrate = true
	cfg.Storage.Driver = "local"
	db, err := database.Open(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	svc := jobs.NewService(entjobs.New(db.Client()))
	created, err := svc.Create(ctx, "sample", map[string]any{"kind": "demo"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != "queued" {
		t.Fatalf("status = %q, want queued", created.Status)
	}
	rows, err := svc.List(ctx, 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].ID != created.ID {
		t.Fatalf("unexpected jobs: %#v", rows)
	}
	if err := svc.Cancel(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "cancelled" {
		t.Fatalf("status = %q, want cancelled", updated.Status)
	}
}

func TestGetMissingJob(t *testing.T) {
	cfg := config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = t.TempDir() + "/test.db"
	cfg.Database.MaxOpenConnections = 1
	cfg.Database.MaxIdleConnections = 1
	cfg.Database.AutoMigrate = true
	cfg.Storage.Driver = "local"
	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = jobs.NewService(entjobs.New(db.Client())).Get(context.Background(), 12345)
	if err != jobs.ErrNotFound {
		t.Fatalf("Get error = %v, want %v", err, jobs.ErrNotFound)
	}
}
