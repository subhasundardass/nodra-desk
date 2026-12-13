package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/spf13/cobra"
)

func newMigrateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Plan and inspect schema migrations",
		Long:  "Preview DocType schema changes and inspect migration execution history.",
	}
	cmd.AddCommand(newMigrateStatusCommand(), newMigratePlanCommand())
	return cmd
}

func newMigrateStatusCommand() *cobra.Command {
	var configPath string
	var outputFormat string
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show migration history",
		Long:  "List recorded framework and DocType migrations, including their current status.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if outputFormat != "table" && outputFormat != "json" {
				return fmt.Errorf("unsupported output format %q (use table or json)", outputFormat)
			}
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			_ = cfg
			defer db.Close()

			repository := migrations.NewRepository(db.Client())
			framework, err := repository.ListByScope(cmd.Context(), migrations.MigrationScopeFramework)
			if err != nil {
				return fmt.Errorf("list framework migrations: %w", err)
			}
			doctypes, err := repository.ListByScope(cmd.Context(), migrations.MigrationScopeDocType)
			if err != nil {
				return fmt.Errorf("list DocType migrations: %w", err)
			}
			records := append(framework, doctypes...)
			sort.Slice(records, func(i, j int) bool {
				return records[i].CreatedAt.After(records[j].CreatedAt)
			})

			if outputFormat == "json" {
				body, err := encodeJSON(records)
				if err != nil {
					return err
				}
				_, err = cmd.OutOrStdout().Write(body)
				return err
			}
			return writeMigrationRecords(cmd, records)
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVar(&outputFormat, "format", "table", "Output format: table or json")
	return cmd
}

func newMigratePlanCommand() *cobra.Command {
	var configPath string
	var outputFormat string
	cmd := &cobra.Command{
		Use:   "plan <DocType>",
		Short: "Preview schema changes for a DocType",
		Long:  "Compare a published DocType definition with its physical database table and save a migration preview. This command never applies schema changes.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if outputFormat != "table" && outputFormat != "json" {
				return fmt.Errorf("unsupported output format %q (use table or json)", outputFormat)
			}
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			definition, err := newMetadataRepository(db).GetPublished(cmd.Context(), args[0])
			if err != nil {
				if err == metadata.ErrNotFound {
					return fmt.Errorf("published DocType %q was not found", args[0])
				}
				return fmt.Errorf("load published DocType %q: %w", args[0], err)
			}
			service, err := newMigrationService(cfg, db)
			if err != nil {
				return err
			}
			preview, err := service.Preview(cmd.Context(), definition.Definition)
			if err != nil {
				return fmt.Errorf("create migration plan for %q: %w", args[0], err)
			}
			if outputFormat == "json" {
				body, err := encodeJSON(preview)
				if err != nil {
					return err
				}
				_, err = cmd.OutOrStdout().Write(body)
				return err
			}
			return writeMigrationPreview(cmd, preview)
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVar(&outputFormat, "format", "table", "Output format: table or json")
	return cmd
}

func writeMigrationRecords(cmd *cobra.Command, records []migrations.MigrationRecord) error {
	writer := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "CREATED\tSCOPE\tDOCTYPE\tTABLE\tSTATUS\tMIGRATION ID"); err != nil {
		return err
	}
	for _, record := range records {
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\n",
			record.CreatedAt.Format("2006-01-02 15:04:05"),
			record.Scope, emptyDash(record.DocType), emptyDash(record.Table),
			record.Status, record.ID); err != nil {
			return err
		}
	}
	if len(records) == 0 {
		if _, err := fmt.Fprintln(writer, "(no migration records)"); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func writeMigrationPreview(cmd *cobra.Command, preview migrations.MigrationPreview) error {
	_, _ = fmt.Fprintf(cmd.OutOrStdout(), "DocType:    %s\nTable:      %s\nMigration:  %s\nBreaking:   %t\nExecutable: %t\n",
		preview.DocType, preview.Plan.Table, preview.ID, preview.Plan.Breaking, preview.Plan.Executable)
	if len(preview.Plan.Operations) == 0 {
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No schema changes required.")
		return nil
	}
	for _, operation := range preview.Plan.Operations {
		target := operation.Column
		if target == "" {
			target = operation.Index
		}
		_, _ = fmt.Fprintf(cmd.OutOrStdout(), "- %-14s %-32s %s\n", operation.Kind, target, operation.Reason)
	}
	_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Preview saved. No schema changes were applied.")
	return nil
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

// Keep the JSON type explicit in this file's imports for stable command output.
var _ = json.Valid
