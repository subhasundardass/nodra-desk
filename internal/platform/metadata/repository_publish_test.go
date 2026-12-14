package metadata_test

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestRepositoryPublishCreatesAndUpdatesImmutableRevisions(t *testing.T) {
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

	repository := metadata.NewRepository(db.Client())
	definition := metadata.Definition{
		Name: "Test",
		Module: "Custom",
		TitleField: "title",
		SearchFields: []string{"title"},
		Fields: []metadata.Field{{
			Fieldname: "title",
			Label: "Title",
			Fieldtype: "Data",
			Required: true,
		}},
	}

	first, err := repository.Publish(context.Background(), definition)
	if err != nil {
		t.Fatalf("publish initial definition: %v", err)
	}
	if first.Version != 1 {
		t.Fatalf("expected initial version 1, got %d", first.Version)
	}

	unchanged, err := repository.Publish(context.Background(), definition)
	if err != nil {
		t.Fatalf("republish unchanged definition: %v", err)
	}
	if unchanged.Version != 1 {
		t.Fatalf("unchanged publication created a revision: version %d", unchanged.Version)
	}

	definition.Description = "Updated test definition"
	updated, err := repository.Publish(context.Background(), definition)
	if err != nil {
		t.Fatalf("publish updated definition: %v", err)
	}
	if updated.Version != 2 {
		t.Fatalf("expected updated version 2, got %d", updated.Version)
	}

	items, err := repository.ListPublished(context.Background())
	if err != nil {
		t.Fatalf("list published definitions: %v", err)
	}
	if len(items) != 1 || items[0].Version != 2 || items[0].Definition.Description != definition.Description {
		t.Fatalf("unexpected published catalog: %+v", items)
	}
}


func TestNewServiceDoesNotSeedApplicationDocTypes(t *testing.T) {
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

	service, err := metadata.NewService(context.Background(), metadata.NewRepository(db.Client()))
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}
	if got := service.ListPublished(); len(got) != 0 {
		t.Fatalf("new platform unexpectedly seeded application DocTypes: %+v", got)
	}
}
