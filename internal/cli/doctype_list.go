package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/spf13/cobra"
)

// newDocTypeListCommand lists published DocTypes from the configured database.
func newDocTypeListCommand() *cobra.Command {
	var configPath string
	var module string
	var outputFormat string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List published DocTypes",
		Long:  "List DocType definitions published in the application's configured database.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if outputFormat != "table" && outputFormat != "json" {
				return fmt.Errorf("unsupported output format %q (use table or json)", outputFormat)
			}

			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("load application configuration: %w", err)
			}

			// Listing must never trigger schema changes as a side effect.
			cfg.Database.AutoMigrate = false

			ctx := cmd.Context()
			db, err := database.Open(ctx, cfg)
			if err != nil {
				return fmt.Errorf("open application database: %w", err)
			}
			defer db.Close()

			repository := metadata.NewRepository(db.SQLDB(), db.Dialect())
			items, err := repository.ListPublished(ctx)
			if err != nil {
				return fmt.Errorf("list published DocTypes: %w", err)
			}

			if module != "" {
				filtered := make([]metadata.VersionedDefinition, 0, len(items))
				for _, item := range items {
					if strings.EqualFold(item.Definition.Module, module) {
						filtered = append(filtered, item)
					}
				}
				items = filtered
			}

			switch outputFormat {
			case "table":
				return writeDocTypeTable(cmd.OutOrStdout(), items)
			case "json":
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				if err := encoder.Encode(items); err != nil {
					return fmt.Errorf("encode DocType list: %w", err)
				}
				return nil
			default:
				return nil
			}
		},
	}

	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().StringVarP(&module, "module", "m", "", "Filter DocTypes by module")
	cmd.Flags().StringVar(&outputFormat, "format", "table", "Output format: table or json")

	return cmd
}

func writeDocTypeTable(out io.Writer, items []metadata.VersionedDefinition) error {
	writer := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "NAME\tMODULE\tVERSION\tDESCRIPTION"); err != nil {
		return err
	}
	for _, item := range items {
		if _, err := fmt.Fprintf(
			writer,
			"%s\t%s\t%d\t%s\n",
			item.Definition.Name,
			item.Definition.Module,
			item.Version,
			item.Definition.Description,
		); err != nil {
			return err
		}
	}
	if len(items) == 0 {
		if _, err := fmt.Fprintln(writer, "(no published DocTypes)"); err != nil {
			return err
		}
	}
	if err := writer.Flush(); err != nil {
		return fmt.Errorf("write DocType list: %w", err)
	}
	return nil
}
