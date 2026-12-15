package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/incurl/nodra-desk/internal/platform/migrations"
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
			if err != nil { return err }
			defer db.Close()
			cmd.Printf("Database status: connected\nDriver:          %s\n", cfg.Database.Driver)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

type databaseMigrationSummary struct {
	DocTypes, Columns, Indexes, TablesCreated, ColumnsAdded int
	IndexesAdded, IndexesUpdated, IndexesRemoved, DocTypesUpdated int
	AlreadyCurrent, Skipped, Failed int
}

func newDBMigrateCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use: "migrate", Short: "Create and synchronize DocType database schemas",
		Long: "Synchronize all published DocType tables, columns, and indexes with their metadata definitions. Safe supported changes are applied automatically. Breaking or unsupported changes are reported and left untouched.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil { return err }
			defer db.Close()
			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}
			items, err := newMetadataRepository(db).ListPublished(cmd.Context())
			if err != nil { return fmt.Errorf("list published DocTypes: %w", err) }
			service, err := newMigrationService(cfg, db)
			if err != nil { return err }
			plans := make([]migrations.MigrationPreview, 0, len(items))
			summary := databaseMigrationSummary{DocTypes: len(items)}
			for _, item := range items {
				preview, err := service.Preview(cmd.Context(), item.Definition)
				if err != nil { return fmt.Errorf("plan DocType %q: %w", item.Definition.Name, err) }
				summary.Columns += len(preview.DesiredSchema.Table.Columns)
				summary.Indexes += len(preview.DesiredSchema.Table.Indexes)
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
					summary.TablesCreated++
					if len(preview.DesiredSchema.Table.Columns) > 0 { summary.ColumnsAdded += len(preview.DesiredSchema.Table.Columns)-1 }
					cmd.Printf("[CREATED] %s (table %s)\n", preview.DocType, preview.Plan.Table)
				} else {
					summary.DocTypesUpdated++
					cmd.Printf("[UPDATED] %s\n", preview.DocType)
				}
				dropped, created := map[string]bool{}, map[string]bool{}
				for _, operation := range operations {
					switch operation.Kind {
					case "add_column":
						if !createdTable { summary.ColumnsAdded++ }
					case "create_index":
						created[operation.Index] = true
						summary.IndexesAdded++
					case "drop_index":
						dropped[operation.Index] = true
					}
				}
				for name := range dropped {
					if created[name] { summary.IndexesUpdated++; summary.IndexesAdded-- } else { summary.IndexesRemoved++ }
				}
			}
			writeDatabaseMigrationSummary(cmd, summary)
			if summary.Skipped > 0 { return fmt.Errorf("%d DocType(s) require manual migration review", summary.Skipped) }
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
