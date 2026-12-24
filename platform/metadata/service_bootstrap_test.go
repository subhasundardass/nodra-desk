package metadata_test

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/platform/metadata"
)

func openMetadataTestDatabase(t *testing.T) *database.Database {
	t.Helper()
	cfg := config.Config{}
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = ":memory:"
	cfg.Database.MaxOpenConnections = 1
	cfg.Database.MaxIdleConnections = 1
	cfg.Database.AutoMigrate = true
	cfg.Storage.Driver = "local"
	cfg.Storage.Path = t.TempDir()
	db, err := database.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestNewServiceDoesNotSeedExamples(t *testing.T) {
	db := openMetadataTestDatabase(t)
	repo := metadata.NewRepository(db.SQLDB(), db.Dialect())
	service, err := metadata.NewService(context.Background(), repo)
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}
	if _, err := service.GetPublished("SalesInvoice"); err == nil {
		t.Fatal("normal metadata service startup must not seed bundled examples")
	}
	items, err := repo.ListPublished(context.Background())
	if err != nil {
		t.Fatalf("list published DocTypes: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty metadata catalog, got %d definitions", len(items))
	}
}

func TestSeedBundledExamplesIsExplicit(t *testing.T) {
	db := openMetadataTestDatabase(t)
	repo := metadata.NewRepository(db.SQLDB(), db.Dialect())
	seeded, err := metadata.SeedBundledExamples(context.Background(), repo)
	if err != nil {
		t.Fatalf("seed bundled examples: %v", err)
	}
	if len(seeded) != 1 || seeded[0].Definition.Name != "SalesInvoice" {
		t.Fatalf("unexpected seeded examples: %#v", seeded)
	}
	service, err := metadata.NewService(context.Background(), repo)
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}
	if _, err := service.GetPublished("SalesInvoice"); err != nil {
		t.Fatalf("explicitly seeded example is not visible: %v", err)
	}
}
