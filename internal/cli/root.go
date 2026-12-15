package cli

import "github.com/spf13/cobra"

// Build information is supplied through -ldflags when producing release binaries.
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

// NewRootCommand creates the root command for the Nodra CLI.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "nodra",
		Short:         "Nodra application framework CLI",
		Long:          "Nodra application framework CLI. Nodra is a metadata-driven application framework. Use this CLI to manage your Nodra application.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newVersionCommand(),
		newGenerateCommand(),
		newDocTypeCommand(),
		newDBCommand(),
		newDoctorCommand(),
		newAdminCommand(),
	)
	return root
}
