package cli

import "github.com/spf13/cobra"

// newGenerateCommand groups commands that generate Nodra application resources.
func newGenerateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate application resources",
		Long:  "Generate metadata and other resources for a Nodra application.",
	}
	cmd.AddCommand(newGenerateDocTypeCommand())
	return cmd
}
