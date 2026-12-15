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

// MigrateSystemTableNames removes the application prefix from known
// Nodra-owned tables. If both old and canonical tables exist, migration stops
// rather than guessing which table contains authoritative data.
func MigrateSystemTableNames(ctx context.Context, db *sql.DB, dialect SQLDialect) (int, error) {
	if db == nil {
		return 0, fmt.Errorf("system table migration: database is required")
	}
	if dialect == nil {
		return 0, fmt.Errorf("system table migration: dialect is required")
	}
	introspector, err := NewIntrospector(db, dialect)
	if err != nil {
		return 0, err
	}
	pairs := [][2]string{
		{"tbl_name_series", "naming_series"},
		{"tbl_nameseries", "naming_series"},
		{"tbl_name series", "naming_series"},
		{"tbl_naming_series", "naming_series"},
		{"name_series", "naming_series"},
		{"tbl_report_defination", "report_definition"},
		{"tbl_report_definition", "report_definition"},
		{"report_defination", "report_definition"},
	}
	renamed := 0
	for _, pair := range pairs {
		oldName, newName := pair[0], pair[1]
		oldExists, err := introspector.TableExists(ctx, oldName)
		if err != nil {
			return renamed, fmt.Errorf("inspect legacy system table %q: %w", oldName, err)
		}
		if !oldExists {
			continue
		}
		newExists, err := introspector.TableExists(ctx, newName)
		if err != nil {
			return renamed, fmt.Errorf("inspect canonical system table %q: %w", newName, err)
		}
		if newExists {
			return renamed, fmt.Errorf("both %q and %q exist; no table was changed because their data must be reconciled manually", oldName, newName)
		}
		oldTable, err := dialect.QuoteIdentifier(oldName)
		if err != nil {
			return renamed, err
		}
		newTable, err := dialect.QuoteIdentifier(newName)
		if err != nil {
			return renamed, err
		}
		if _, err := db.ExecContext(ctx, "ALTER TABLE "+oldTable+" RENAME TO "+newTable); err != nil {
			return renamed, fmt.Errorf("rename Nodra system table %q to %q: %w", oldName, newName, err)
		}
		renamed++
	}
	return renamed, nil
}

// MigrateLegacyTableNames upgrades the previous dt_* physical table names to
// tbl_* before the synchronizer creates any missing destination tables.
// If both names contain data, startup fails safely instead of discarding either.
func MigrateLegacyTableNames(
	ctx context.Context,
	db *sql.DB,
	dialect SQLDialect,
	definitions []metadata.VersionedDefinition,
) error {
	if db == nil {
		return fmt.Errorf("table-name migration: database is required")
	}
	if dialect == nil {
		return fmt.Errorf("table-name migration: dialect is required")
	}
	introspector, err := NewIntrospector(db, dialect)
	if err != nil {
		return err
	}
	for _, published := range definitions {
		definition := metadata.Normalize(published.Definition)
		if definition.IsVirtual || definition.IsSingle {
			continue
		}
		oldName, newName := LegacyTableName(definition.Name), TableName(definition.Name)
		oldExists, err := introspector.TableExists(ctx, oldName)
		if err != nil {
			return fmt.Errorf("inspect legacy table %q: %w", oldName, err)
		}
		if !oldExists {
			continue
		}
		newExists, err := introspector.TableExists(ctx, newName)
		if err != nil {
			return fmt.Errorf("inspect current table %q: %w", newName, err)
		}
		oldTable, err := dialect.QuoteIdentifier(oldName)
		if err != nil {
			return err
		}
		newTable, err := dialect.QuoteIdentifier(newName)
		if err != nil {
			return err
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin table-name migration: %w", err)
		}
		var oldCount int64
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+oldTable).Scan(&oldCount); err != nil {
			tx.Rollback()
			return fmt.Errorf("count legacy table %q: %w", oldName, err)
		}
		if !newExists {
			if _, err := tx.ExecContext(ctx, "ALTER TABLE "+oldTable+" RENAME TO "+newTable); err != nil {
				tx.Rollback()
				return fmt.Errorf("rename %q to %q: %w", oldName, newName, err)
			}
		} else {
			var newCount int64
			if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+newTable).Scan(&newCount); err != nil {
				tx.Rollback()
				return fmt.Errorf("count current table %q: %w", newName, err)
			}
			switch {
			case oldCount == 0:
				if _, err := tx.ExecContext(ctx, "DROP TABLE "+oldTable); err != nil {
					tx.Rollback()
					return fmt.Errorf("drop empty legacy table %q: %w", oldName, err)
				}
			case newCount == 0:
				if _, err := tx.ExecContext(ctx, "DROP TABLE "+newTable); err != nil {
					tx.Rollback()
					return fmt.Errorf("drop empty current table %q: %w", newName, err)
				}
				if _, err := tx.ExecContext(ctx, "ALTER TABLE "+oldTable+" RENAME TO "+newTable); err != nil {
					tx.Rollback()
					return fmt.Errorf("rename %q to %q: %w", oldName, newName, err)
				}
			default:
				tx.Rollback()
				return fmt.Errorf("cannot automatically merge populated legacy table %q and current table %q; both are preserved", oldName, newName)
			}
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit table-name migration %q: %w", oldName, err)
		}
	}
	return nil
}
