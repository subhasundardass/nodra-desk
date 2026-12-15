package cli

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/schema"
	"github.com/spf13/cobra"
)

func newDBCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use: "db", Short: "Inspect and migrate the application database",
		Long: "Inspect database connectivity and synchronize the physical schema with published DocType definitions.",
	}
	cmd.AddCommand(newDBStatusCommand(), newDBMigrateCommand())
	return cmd
}

func newDBStatusCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use: "status", Short: "Show database connection status",
		Long: "Verify that the configured database accepts connections without running schema migrations.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()
			cmd.Printf("Database status: connected\nDriver:          %s\n", cfg.Database.Driver)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

type databaseMigrationSummary struct {
	DocTypes, TablesCreated, TablesExtended, SystemTablesRenamed int
	ColumnsAdded, ColumnsAltered, ColumnsRemovalPending          int
	IndexesCreated, IndexesUpdated, IndexesRemoved               int
	AlreadyCurrent, Skipped, Failed                              int
}

func newDBMigrateCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use: "migrate", Short: "Create and synchronize DocType database schemas",
		Long: "Synchronize all published DocType tables, columns, and indexes with their metadata definitions. Safe supported changes are applied automatically. Breaking or unsupported changes are reported and left untouched.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.Printf("Nodra database migration\n========================\n")
			migrationCtx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			cmd.Printf("[1/4] Connecting to database...\n")
			cfg, db, err := openConfiguredDatabase(migrationCtx, configPath)
			if err != nil {
				return fmt.Errorf("database connection failed: %w", err)
			}
			defer db.Close()
			cmd.Printf("[2/4] Preparing Nodra system tables...\n")
			if err := db.Client().Schema.Create(migrationCtx); err != nil {
				return fmt.Errorf("could not prepare Nodra system tables: %w; check database permissions and connectivity", err)
			}
			cmd.Printf("[3/4] Loading published DocTypes...\n")
			items, err := newMetadataRepository(db).ListPublished(migrationCtx)
			if err != nil {
				return fmt.Errorf("list published DocTypes: %w", err)
			}
			dialect, err := schema.NewDialect(schema.Dialect(cfg.Database.Driver))
			if err != nil {
				return fmt.Errorf("configure database dialect: %w", err)
			}
			if err := schema.MigrateLegacyTableNames(migrationCtx, db.SQLDB(), dialect, items); err != nil {
				return fmt.Errorf("migrate legacy application table names: %w", err)
			}
			renamed, err := schema.MigrateSystemTableNames(migrationCtx, db.SQLDB(), dialect)
			if err != nil {
				return fmt.Errorf("migrate Nodra system table names: %w", err)
			}
			service, err := newMigrationService(cfg, db)
			if err != nil {
				return err
			}
			plans := make([]migrations.MigrationPreview, 0, len(items))
			summary := databaseMigrationSummary{DocTypes: len(items), SystemTablesRenamed: renamed}
			cmd.Printf("[4/4] Planning and applying DocType schemas...\n")
			for _, item := range items {
				preview, err := service.Preview(migrationCtx, item.Definition)
				if err != nil {
					return fmt.Errorf("plan DocType %q: %w", item.Definition.Name, err)
				}
				plans = append(plans, preview)
			}
			cmd.Printf("Starting database migration...\n\n")
			for _, preview := range plans {
				operations := preview.Plan.Operations
				if len(operations) == 0 {
					summary.AlreadyCurrent++
					cmd.Printf("[CURRENT] %s\n", preview.DocType)
					continue
				}
				if !preview.Plan.Executable || preview.Plan.Breaking {
					summary.Skipped++
					cmd.Printf("[SKIPPED] %s: breaking or unsupported schema changes require manual review\n", preview.DocType)
					for _, operation := range operations {
						if operation.Kind == "alter_column" {
							summary.ColumnsAltered++
						}
						if operation.Kind == "drop_column" {
							summary.ColumnsRemovalPending++
						}
						cmd.Printf("          - %s %s: %s\n", operation.Kind, operation.Column+operation.Index, operation.Reason)
					}
					continue
				}
				if err := service.Execute(migrationCtx, preview, migrations.MigrationApproval{Approved: true}); err != nil {
					summary.Failed++
					writeDatabaseMigrationSummary(cmd, summary)
					return fmt.Errorf("migrate DocType %q: %w", preview.DocType, err)
				}
				createdTable := preview.ExistingSchema == nil
				if createdTable {
					summary.TablesCreated++
					if len(preview.DesiredSchema.Table.Columns) > 0 {
						summary.ColumnsAdded += len(preview.DesiredSchema.Table.Columns) - 1
					}
					cmd.Printf("[CREATED] %s (table %s)\n", preview.DocType, preview.Plan.Table)
				} else {
					summary.TablesExtended++
					cmd.Printf("[UPDATED] %s\n", preview.DocType)
				}
				dropped, created := map[string]bool{}, map[string]bool{}
				for _, operation := range operations {
					switch operation.Kind {
					case "add_column":
						if !createdTable {
							summary.ColumnsAdded++
						}
					case "alter_column":
						summary.ColumnsAltered++
					case "create_index":
						created[operation.Index] = true
						summary.IndexesCreated++
					case "drop_index":
						dropped[operation.Index] = true
					}
				}
				for name := range dropped {
					if created[name] {
						summary.IndexesUpdated++
						summary.IndexesCreated--
					} else {
						summary.IndexesRemoved++
					}
				}
			}
			writeDatabaseMigrationSummary(cmd, summary)
			if summary.Skipped > 0 {
				cmd.Printf("\nMigration finished with %d DocType(s) requiring manual review. No unsupported or destructive changes were applied.\n", summary.Skipped)
				return fmt.Errorf("%d DocType(s) require manual migration review", summary.Skipped)
			}
			cmd.Printf("\nMigration completed successfully.\n")
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

func writeDatabaseMigrationSummary(cmd *cobra.Command, summary databaseMigrationSummary) {
	cmd.Printf("\nMigration summary\n-----------------\n")
	writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintf(writer, "Published DocTypes\t%d\n", summary.DocTypes)
	_, _ = fmt.Fprintf(writer, "System tables renamed\t%d\n", summary.SystemTablesRenamed)
	_, _ = fmt.Fprintf(writer, "Tables created\t%d\n", summary.TablesCreated)
	_, _ = fmt.Fprintf(writer, "Tables extended\t%d\n", summary.TablesExtended)
	_, _ = fmt.Fprintf(writer, "Columns added\t%d\n", summary.ColumnsAdded)
	_, _ = fmt.Fprintf(writer, "Columns altered / requiring review\t%d\n", summary.ColumnsAltered)
	_, _ = fmt.Fprintf(writer, "Columns pending removal\t%d\n", summary.ColumnsRemovalPending)
	_, _ = fmt.Fprintf(writer, "Indexes created\t%d\n", summary.IndexesCreated)
	_, _ = fmt.Fprintf(writer, "Indexes updated\t%d\n", summary.IndexesUpdated)
	_, _ = fmt.Fprintf(writer, "Indexes removed\t%d\n", summary.IndexesRemoved)
	_, _ = fmt.Fprintf(writer, "Already up to date\t%d\n", summary.AlreadyCurrent)
	_, _ = fmt.Fprintf(writer, "Skipped for review\t%d\n", summary.Skipped)
	_, _ = fmt.Fprintf(writer, "Failed\t%d\n", summary.Failed)
	_ = writer.Flush()
}
