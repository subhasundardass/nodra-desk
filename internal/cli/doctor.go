package cli

import (
	"fmt"
	"os"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/spf13/cobra"
)

// newDoctorCommand checks application configuration, database connectivity,
// and availability of the published DocType catalog.
func newDoctorCommand() *cobra.Command {
	var configPath string
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the Nodra application environment",
		Long:  "Check application configuration, database connectivity, and the published DocType catalog without running schema migrations.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadDoctorConfig(configPath)
			if err != nil {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[FAIL] Configuration: %v\n", err)
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[ OK ] Configuration loaded (database driver: %s)\n", cfg.Database.Driver)

			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[FAIL] Database connection: %v\n", err)
				return err
			}
			defer db.Close()
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "[ OK ] Database connection")

			items, err := metadata.NewRepository(db.Client()).ListPublished(cmd.Context())
			if err != nil {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[WARN] DocType catalog unavailable: %v\n", err)
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "       Initialize the application database before using metadata commands.")
				return nil
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "[ OK ] Published DocType catalog (%d definitions)\n", len(items))
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Schema auto-migration was not run.")
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	return cmd
}

func loadDoctorConfig(path string) (config.Config, error) {
	return config.Load(path)
}
