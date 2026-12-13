package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/spf13/cobra"
)

// newDocTypeCommand groups commands for working with DocType definitions.
func newDocTypeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctype",
		Short: "Work with DocType definitions",
		Long:  "Inspect and validate Nodra DocType metadata definitions.",
	}

	cmd.AddCommand(
		newDocTypeListCommand(),
		newDocTypeValidateCommand(),
		newDocTypePublishCommand(),
	)
	return cmd
}

// newDocTypeValidateCommand validates a DocType definition from a JSON file.
func newDocTypeValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "validate <path>",
		Short: "Validate a DocType definition",
		Long:  "Load a doctype.json file and validate it against Nodra's metadata contract.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := args[0]
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("open DocType definition %q: %w", path, err)
			}
			defer file.Close()

			decoder := json.NewDecoder(file)
			decoder.DisallowUnknownFields()

			var definition metadata.Definition
			if err := decoder.Decode(&definition); err != nil {
				return fmt.Errorf("decode DocType definition %q: %w", path, err)
			}

			var trailing any
			if err := decoder.Decode(&trailing); err != io.EOF {
				if err == nil {
					return fmt.Errorf("decode DocType definition %q: contains multiple JSON values", path)
				}
				return fmt.Errorf("decode DocType definition %q: %w", path, err)
			}

			if err := definition.Validate(); err != nil {
				return fmt.Errorf("validate DocType definition %q: %w", path, err)
			}

			cmd.Printf("Valid DocType %s: %s\n", definition.Name, path)
			return nil
		},
	}
}


// newDocTypePublishCommand validates and publishes a DocType definition file.
func newDocTypePublishCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use:   "publish <path>",
		Short: "Publish a DocType definition to the application database",
		Long:  "Validate a doctype.json file and publish it as a new immutable metadata revision. Run 'nodra db migrate' afterward to synchronize its physical table.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := os.Open(args[0])
			if err != nil {
				return fmt.Errorf("open DocType definition %q: %w", args[0], err)
			}
			defer file.Close()

			decoder := json.NewDecoder(file)
			decoder.DisallowUnknownFields()
			var definition metadata.Definition
			if err := decoder.Decode(&definition); err != nil {
				return fmt.Errorf("decode DocType definition %q: %w", args[0], err)
			}
			var trailing any
			if err := decoder.Decode(&trailing); err != io.EOF {
				if err == nil {
					return fmt.Errorf("decode DocType definition %q: contains multiple JSON values", args[0])
				}
				return fmt.Errorf("decode DocType definition %q: %w", args[0], err)
			}
			definition = metadata.Normalize(definition)
			if err := definition.Validate(); err != nil {
				return fmt.Errorf("validate DocType definition %q: %w", args[0], err)
			}

			cfg, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("load application configuration: %w", err)
			}
			cfg.Database.AutoMigrate = false
			db, err := database.Open(cmd.Context(), cfg)
			if err != nil {
				return fmt.Errorf("open application database: %w", err)
			}
			defer db.Close()

			// Ensure the framework metadata tables exist before publishing.
			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}

			published, err := metadata.NewRepository(db.Client()).Publish(cmd.Context(), definition)
			if err != nil {
				return fmt.Errorf("publish DocType %q: %w", definition.Name, err)
			}
			cmd.Printf("Published DocType %s (version %d, module %s)\n", definition.Name, published.Version, definition.Module)
			cmd.Printf("Next: run 'nodra db migrate' to create or update its database table.\n")
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}
