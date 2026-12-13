package cli

import (
	"encoding/json"
	"fmt"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/schema"
	"github.com/spf13/cobra"
)

type migrationPreview = migrations.MigrationPreview
type migrationApproval = migrations.MigrationApproval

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

func writeSyncPreview(cmd *cobra.Command, preview migrationPreview) error {
	cmd.Printf("%s  table=%s  operations=%d  breaking=%t  executable=%t  migration=%s\n",
		preview.DocType, preview.Plan.Table, len(preview.Plan.Operations),
		preview.Plan.Breaking, preview.Plan.Executable, preview.ID)
	for _, operation := range preview.Plan.Operations {
		target := operation.Column
		if target == "" {
			target = operation.Index
		}
		if target == "" {
			target = operation.Table
		}
		cmd.Printf("  - %-14s %-32s %s\n", operation.Kind, target, operation.Reason)
	}
	if len(preview.Plan.Operations) == 0 {
		cmd.Printf("  (already synchronized)\n")
	}
	return nil
}

func encodeJSON(value any) ([]byte, error) {
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode JSON output: %w", err)
	}
	return append(body, '\n'), nil
}
