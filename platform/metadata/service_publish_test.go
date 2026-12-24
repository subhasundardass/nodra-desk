package metadata_test

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestServicePublishRefreshesRuntimeSnapshot(t *testing.T) {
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

	service, err := metadata.NewService(context.Background(), metadata.NewRepository(db.SQLDB(), db.Dialect()))
	if err != nil {
		t.Fatalf("create metadata service: %v", err)
	}

	definition := metadata.Definition{
		Name:   "SnapshotTest",
		Module: "Custom",
		Fields: []metadata.Field{{Fieldname: "title", Label: "Title", Fieldtype: "Data", Required: true}},
	}
	published, err := service.Publish(context.Background(), definition)
	if err != nil {
		t.Fatalf("publish definition: %v", err)
	}
	if published.Version != 1 {
		t.Fatalf("published version = %d, want 1", published.Version)
	}

	loaded, err := service.GetPublished("SnapshotTest")
	if err != nil {
		t.Fatalf("read refreshed snapshot: %v", err)
	}
	if loaded.Version != published.Version || loaded.Checksum != published.Checksum {
		t.Fatalf("snapshot has %+v, publication has %+v", loaded, published)
	}

	definition.Description = "Second revision"
	updated, err := service.Publish(context.Background(), definition)
	if err != nil {
		t.Fatalf("publish updated definition: %v", err)
	}
	if updated.Version != 2 {
		t.Fatalf("updated version = %d, want 2", updated.Version)
	}
	loaded, err = service.GetPublished("SnapshotTest")
	if err != nil {
		t.Fatalf("read second snapshot: %v", err)
	}
	if loaded.Version != 2 || loaded.Definition.Description != definition.Description {
		t.Fatalf("snapshot was not refreshed: %+v", loaded)
	}
}
