package cli

import (
	"fmt"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

func newMetadataRepository(db *database.Database) *metadata.Repository {
	return metadata.NewRepository(db.Client())
}

func newMigrationService(cfg config.Config, db *database.Database) (*migrations.Service, error) {
	dialect, err := schema.NewDialect(schema.Dialect(cfg.Database.Driver))
	if err != nil {
		return nil, fmt.Errorf("configure schema dialect: %w", err)
	}
	introspector, err := schema.NewIntrospector(db.SQLDB(), dialect)
	if err != nil {
		return nil, fmt.Errorf("create schema introspector: %w", err)
	}
	executor := schema.NewExecutor(db.SQLDB(), dialect)
	repository := migrations.NewRepository(db.Client())
	return migrations.NewService(introspector, executor, repository), nil
}
