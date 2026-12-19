package documents_test

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/platform/documents"
)

func TestGenericRepositoryUpdateRejectsStaleRevision(t *testing.T) {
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
	defer db.Close()

	repository := documents.NewRepository(db.Client())
	doc := documents.NewDocument("Test", map[string]any{"title": "first"})
	doc.Name = "TEST-0001"
	if err := repository.Create(context.Background(), doc); err != nil {
		t.Fatalf("create document: %v", err)
	}

	current, err := repository.Get(context.Background(), "Test", doc.Name)
	if err != nil {
		t.Fatalf("get created document: %v", err)
	}
	if current.Revision != 1 {
		t.Fatalf("new document revision = %d, want 1", current.Revision)
	}

	stale := current
	stale.Values = map[string]any{"title": "stale"}
	if err := repository.Update(context.Background(), stale); err != nil {
		t.Fatalf("first update: %v", err)
	}

	stale.Values = map[string]any{"title": "overwritten"}
	if err := repository.Update(context.Background(), stale); !errors.Is(err, documents.ErrRevisionConflict) {
		t.Fatalf("stale update error = %v, want ErrRevisionConflict", err)
	}

	saved, err := repository.Get(context.Background(), "Test", doc.Name)
	if err != nil {
		t.Fatalf("get updated document: %v", err)
	}
	if saved.Revision != 2 {
		t.Fatalf("saved revision = %d, want 2", saved.Revision)
	}
	if saved.Values["title"] != "stale" {
		t.Fatalf("stale write overwrote current value: %#v", saved.Values["title"])
	}
}
