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
		Use: "doctype", Short: "Work with DocType definitions",
		Long: "Inspect and validate Nodra DocType metadata definitions.",
	}
	cmd.AddCommand(newDocTypeListCommand(), newDocTypeValidateCommand())
	return cmd
}

func newDocTypeValidateCommand() *cobra.Command {
	return &cobra.Command{
		Use: "validate <path>", Short: "Validate a DocType definition",
		Long: "Load a doctype.json file and validate it against Nodra's metadata contract.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := os.Open(args[0])
			if err != nil { return fmt.Errorf("open DocType definition %q: %w", args[0], err) }
			defer file.Close()
			decoder := json.NewDecoder(file)
			decoder.DisallowUnknownFields()
			var definition metadata.Definition
			if err := decoder.Decode(&definition); err != nil {
				return fmt.Errorf("decode DocType definition %q: %w", args[0], err)
			}
			var trailing any
			if err := decoder.Decode(&trailing); err != io.EOF {
				if err == nil { return fmt.Errorf("decode DocType definition %q: contains multiple JSON values", args[0]) }
				return fmt.Errorf("decode DocType definition %q: %w", args[0], err)
			}
			definition = metadata.Normalize(definition)
			if err := definition.Validate(); err != nil {
				return fmt.Errorf("validate DocType definition %q: %w", args[0], err)
			}
			cmd.Printf("Valid DocType %s: %s\n", definition.Name, args[0])
			return nil
		},
	}
}
