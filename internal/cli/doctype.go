package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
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
