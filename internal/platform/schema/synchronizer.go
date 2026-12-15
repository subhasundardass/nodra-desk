package schema

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

// EnsurePublishedTables creates missing physical tables for published,
// non-virtual DocTypes. Existing tables are deliberately left unchanged;
// schema changes must go through the migration planner and approval flow.
func EnsurePublishedTables(
	ctx context.Context,
	db *sql.DB,
	dialect SQLDialect,
	definitions []metadata.VersionedDefinition,
) error {
	if db == nil {
		return fmt.Errorf("schema synchronizer: database is required")
	}
	if dialect == nil {
		return fmt.Errorf("schema synchronizer: dialect is required")
	}

	introspector, err := NewIntrospector(db, dialect)
	if err != nil {
		return err
	}
	executor := NewExecutor(db, dialect)
	mapper := NewMapper()
	planner := NewPlanner()

	for _, published := range definitions {
		definition := metadata.Normalize(published.Definition)
		if definition.IsVirtual || definition.IsSingle {
			continue
		}

		mapped, err := mapper.Map(definition)
		if err != nil {
			return fmt.Errorf("map DocType %q: %w", definition.Name, err)
		}

		exists, err := introspector.TableExists(ctx, mapped.Table.Name)
		if err != nil {
			return fmt.Errorf("inspect DocType %q table: %w", definition.Name, err)
		}
		if exists {
			continue
		}

		plan, err := planner.Plan(mapped.Table, nil)
		if err != nil {
			return fmt.Errorf("plan initial DocType %q table: %w", definition.Name, err)
		}
		if err := executor.Execute(ctx, plan, true, false); err != nil {
			return fmt.Errorf("create DocType %q table: %w", definition.Name, err)
		}
	}

	return nil
}
