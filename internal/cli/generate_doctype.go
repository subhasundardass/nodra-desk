package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/spf13/cobra"
)

var moduleSlugPattern = regexp.MustCompile(`[^a-z0-9_-]+`)

// newGenerateDocTypeCommand creates a starter metadata definition for a DocType.
func newGenerateDocTypeCommand() *cobra.Command {
	var module, description, output string
	var child bool
	cmd := &cobra.Command{
		Use:   "doctype <Name>",
		Short: "Generate a DocType definition",
		Long:  "Create a starter doctype.json file that follows Nodra's metadata definition format.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			definition := metadata.Normalize(metadata.Definition{
				Name: args[0], Module: module, Description: description, IsChild: child,
				TitleField: "title", SearchFields: []string{"title"},
				Fields: []metadata.Field{{
					Fieldname: "title", Label: "Title", Fieldtype: "Data",
					Required: true, InListView: true,
				}},
			})
			if err := definition.Validate(); err != nil {
				return fmt.Errorf("cannot generate DocType %q: %w", definition.Name, err)
			}
			path := output
			if path == "" {
				path = filepath.Join("doctypes", slugifyModule(module), definition.Name, "doctype.json")
			}
			path = filepath.Clean(path)
			body, err := json.MarshalIndent(definition, "", "  ")
			if err != nil {
				return fmt.Errorf("encode DocType definition: %w", err)
			}
			body = append(body, '\n')
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return fmt.Errorf("create DocType directory: %w", err)
			}
			file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
			if err != nil {
				if os.IsExist(err) {
					return fmt.Errorf("DocType definition already exists at %q (refusing to overwrite)", path)
				}
				return fmt.Errorf("create DocType definition: %w", err)
			}
			if _, err := file.Write(body); err != nil {
				_ = file.Close()
				_ = os.Remove(path)
				return fmt.Errorf("write DocType definition: %w", err)
			}
			if err := file.Close(); err != nil {
				_ = os.Remove(path)
				return fmt.Errorf("close DocType definition: %w", err)
			}
			cmd.Printf("Created and validated DocType %s: %s\n", definition.Name, path)
			return nil
		},
	}
	cmd.Flags().StringVarP(&module, "module", "m", "Custom", "Module that owns this DocType (default: Custom)")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Description of this DocType")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file path (default: doctypes/<module>/<Name>/doctype.json)")
	cmd.Flags().BoolVar(&child, "child", false, "Generate a child DocType definition")
	return cmd
}

func slugifyModule(module string) string {
	slug := strings.ToLower(strings.TrimSpace(module))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = moduleSlugPattern.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-_")
	if slug == "" {
		return "custom"
	}
	return slug
}
