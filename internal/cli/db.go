package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/incurl/nodra-desk/platform/migrations"
	"github.com/incurl/nodra-desk/platform/schema"
	"github.com/spf13/cobra"
)

// newDBCommand groups database inspection and migration commands.
func newDBCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Inspect and migrate the application database",
		Long:  "Inspect database connectivity and synchronize the physical schema with published DocType definitions.",
	}
	cmd.AddCommand(newDBStatusCommand(), newDBMigrateCommand())
	return cmd
}

func newDBStatusCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show database connection status",
		Long:  "Verify that the configured database accepts connections without running schema migrations.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			cmd.Printf("Database status: connected\n")
			cmd.Printf("Driver:          %s\n", cfg.Database.Driver)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

type databaseMigrationSummary struct {
	DocTypes        int
	Columns         int
	Indexes         int
	TablesCreated   int
	ColumnsAdded    int
	IndexesAdded    int
	IndexesUpdated  int
	IndexesRemoved  int
	DocTypesUpdated int
	AlreadyCurrent  int
	Skipped         int
	Failed          int
}

func newDBMigrateCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Create and synchronize DocType database schemas",
		Long:  "Synchronize all published DocType tables, columns, and indexes with their metadata definitions. Safe supported changes are applied automatically. Breaking or unsupported changes are reported and left untouched.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			cmd.Printf("Starting database migration...\n")
			cmd.Printf("Synchronizing framework database schema...\n")

			// This explicit command also ensures Nodra's Ent-managed framework
			// tables (including metadata and migration history) exist.
			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}

			cmd.Printf("Loading published DocTypes...\n")
			items, err := newMetadataRepository(db).ListPublished(cmd.Context())
			if err != nil {
				return fmt.Errorf("list published DocTypes: %w", err)
			}
			service, err := newMigrationService(cfg, db)
			if err != nil {
				return err
			}

			type plannedMigration struct {
				preview migrations.MigrationPreview
			}
			plans := make([]plannedMigration, 0, len(items))
			summary := databaseMigrationSummary{DocTypes: len(items)}
			for _, item := range items {
				// Child DocTypes are migrated with their owning parent Table
				// relationship, not as independent root document tables.
				if item.Definition.IsChild {
					continue
				}
				cmd.Printf("Checking schema: %s\n", item.Definition.Name)
				preview, err := service.Preview(cmd.Context(), item.Definition)
				if err != nil {
					return fmt.Errorf("plan DocType %q: %w", item.Definition.Name, err)
				}
				for _, table := range preview.Plan.Tables {
					summary.Columns += len(table.Columns)
					summary.Indexes += len(table.Indexes)
				}
				if len(preview.Plan.Tables) == 0 {
					summary.Columns += len(preview.DesiredSchema.Table.Columns)
					summary.Indexes += len(preview.DesiredSchema.Table.Indexes)
				}
				plans = append(plans, plannedMigration{preview: preview})
			}

			cmd.Printf("Starting database migration...\n\n")
			for _, item := range plans {
				preview := item.preview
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
						cmd.Printf("          - %s %s: %s\n", operation.Kind, operation.Column+operation.Index, operation.Reason)
					}
					continue
				}

				if err := service.Execute(cmd.Context(), preview, migrations.MigrationApproval{Approved: true}); err != nil {
					summary.Failed++
					writeDatabaseMigrationSummary(cmd, summary)
					return fmt.Errorf("migrate DocType %q: %w", preview.DocType, err)
				}

				createdTable := preview.ExistingSchema == nil
				if createdTable {
					cmd.Printf("[CREATED] %s (table %s)\n", preview.DocType, preview.Plan.Table)
				} else {
					summary.DocTypesUpdated++
					cmd.Printf("[UPDATED] %s\n", preview.DocType)
				}
				tableSchemas := make(map[string]schema.TableSchema, len(preview.Plan.Tables))
				for _, table := range preview.Plan.Tables {
					tableSchemas[table.Name] = table
				}
				createdTables := make(map[string]bool)
				for _, operation := range operations {
					if operation.Kind == "create_table" && !createdTables[operation.Table] {
						createdTables[operation.Table] = true
						summary.TablesCreated++
						if table, ok := tableSchemas[operation.Table]; ok && len(table.Columns) > 0 {
							summary.ColumnsAdded += len(table.Columns) - 1
						}
					}
				}

				droppedIndexes := make(map[string]bool)
				createdIndexes := make(map[string]bool)
				for _, operation := range operations {
					switch operation.Kind {
					case "add_column":
						summary.ColumnsAdded++
					case "create_index":
						createdIndexes[operation.Index] = true
						summary.IndexesAdded++
					case "drop_index":
						droppedIndexes[operation.Index] = true
					}
				}
				for name := range droppedIndexes {
					if createdIndexes[name] {
						summary.IndexesUpdated++
						summary.IndexesAdded--
					} else {
						summary.IndexesRemoved++
					}
				}
			}

			writeDatabaseMigrationSummary(cmd, summary)
			if summary.Skipped > 0 {
				return fmt.Errorf("%d DocType(s) require manual migration review", summary.Skipped)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

func writeDatabaseMigrationSummary(cmd *cobra.Command, summary databaseMigrationSummary) {
	cmd.Printf("\nMigration summary\n")
	writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	_, _ = fmt.Fprintf(writer, "Published DocTypes\t%d\n", summary.DocTypes)
	_, _ = fmt.Fprintf(writer, "Total columns (including system)\t%d\n", summary.Columns)
	_, _ = fmt.Fprintf(writer, "Total DocType indexes\t%d\n", summary.Indexes)
	_, _ = fmt.Fprintf(writer, "New DocTypes / tables\t%d\n", summary.TablesCreated)
	_, _ = fmt.Fprintf(writer, "New columns\t%d\n", summary.ColumnsAdded)
	_, _ = fmt.Fprintf(writer, "New indexes\t%d\n", summary.IndexesAdded)
	_, _ = fmt.Fprintf(writer, "Updated indexes\t%d\n", summary.IndexesUpdated)
	_, _ = fmt.Fprintf(writer, "Removed indexes\t%d\n", summary.IndexesRemoved)
	_, _ = fmt.Fprintf(writer, "Updated DocTypes\t%d\n", summary.DocTypesUpdated)
	_, _ = fmt.Fprintf(writer, "Already up to date\t%d\n", summary.AlreadyCurrent)
	_, _ = fmt.Fprintf(writer, "Skipped for review\t%d\n", summary.Skipped)
	_, _ = fmt.Fprintf(writer, "Failed\t%d\n", summary.Failed)
	_ = writer.Flush()
}
