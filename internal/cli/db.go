package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// newDBCommand groups database inspection and synchronization commands.
func newDBCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Inspect and synchronize the application database",
		Long:  "Inspect database connectivity and compare published DocType definitions with physical database tables.",
	}
	cmd.AddCommand(newDBStatusCommand(), newDBSyncCommand())
	return cmd
}

func newDBStatusCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show database connection status",
		Long:  "Load the application configuration and verify that the configured database accepts connections. This command does not run schema migrations.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			cmd.Printf("Database status: connected\n")
			cmd.Printf("Driver:          %s\n", cfg.Database.Driver)
			cmd.Printf("Auto-migration:  disabled for this inspection\n")
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

func newDBSyncCommand() *cobra.Command {
	var configPath string
	var apply bool
	var allowBreaking bool

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Synchronize published DocType schemas",
		Long:  "Compare every published DocType with the physical database schema. By default this only creates migration previews. Use --apply to execute supported changes; breaking changes additionally require --allow-breaking.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if allowBreaking && !apply {
				return fmt.Errorf("--allow-breaking requires --apply")
			}

			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			items, err := newMetadataRepository(db).ListPublished(cmd.Context())
			if err != nil {
				return fmt.Errorf("list published DocTypes: %w", err)
			}
			service, err := newMigrationService(cfg, db)
			if err != nil {
				return err
			}

			type pending struct {
				preview migrationPreview
			}
			previews := make([]pending, 0, len(items))
			hasUnexecutable := false
			hasUnapprovedBreaking := false
			unsupportedSQLiteCreate := false
			unsupportedSQLiteRequiredColumn := false

			for _, item := range items {
				preview, err := service.Preview(cmd.Context(), item.Definition)
				if err != nil {
					return fmt.Errorf("plan DocType %q: %w", item.Definition.Name, err)
				}
				previews = append(previews, pending{preview: preview})
				if !preview.Plan.Executable {
					hasUnexecutable = true
				}
				if cfg.Database.Driver == "sqlite" {
					for _, operation := range preview.Plan.Operations {
						if operation.Kind == "create_table" {
							unsupportedSQLiteCreate = true
						}
						if operation.Kind == "add_column" && operation.Definition != nil && !operation.Definition.Nullable && operation.Definition.Default == nil {
							unsupportedSQLiteRequiredColumn = true
						}
					}
				}
				if preview.Plan.Breaking && !allowBreaking {
					hasUnapprovedBreaking = true
				}
				if err := writeSyncPreview(cmd, preview); err != nil {
					return err
				}
			}

			if !apply {
				cmd.Printf("\nPreview only. No DocType table changes were applied.\n")
				return nil
			}
			if hasUnexecutable {
				return fmt.Errorf("sync aborted: one or more plans contain unsupported schema operations; no plans were applied")
			}
			if unsupportedSQLiteCreate {
				return fmt.Errorf("sync aborted: the current SQLite executor cannot safely create new DocType tables; previews were saved but no plans were applied")
			}
			if unsupportedSQLiteRequiredColumn {
				return fmt.Errorf("sync aborted: SQLite cannot safely add a required column without a default; previews were saved but no plans were applied")
			}
			if hasUnapprovedBreaking {
				return fmt.Errorf("sync aborted: breaking changes require --allow-breaking; no plans were applied")
			}

			for _, item := range previews {
				if len(item.preview.Plan.Operations) == 0 {
					continue
				}
				if err := service.Execute(cmd.Context(), item.preview, migrationApproval{
					Approved:      true,
					AllowBreaking: allowBreaking,
				}); err != nil {
					return fmt.Errorf("apply DocType %q (migration %s): %w", item.preview.DocType, item.preview.ID, err)
				}
				cmd.Printf("Applied: %s (%s)\n", item.preview.DocType, item.preview.ID)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().BoolVar(&apply, "apply", false, "Execute supported schema changes after planning")
	cmd.Flags().BoolVar(&allowBreaking, "allow-breaking", false, "Approve breaking changes (requires --apply)")
	return cmd
}
