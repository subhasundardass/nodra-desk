package cli

import (
	"fmt"
	"os"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
	"github.com/incurl/nodra-desk/internal/seed"
	"github.com/spf13/cobra"
)

func newSeedCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Create development and demo data",
		Long:  "Run explicit seeders for development data. Seeders are not executed automatically at application startup.",
	}
	cmd.AddCommand(newSeedTestDocumentsCommand())
	return cmd
}

func newSeedTestDocumentsCommand() *cobra.Command {
	var configPath string
	var count int
	cmd := &cobra.Command{
		Use:   "test-documents",
		Short: "Seed TestDocument with realistic demo records",
		Long:  "Create deterministic TestDocument records through the runtime. Existing TD-DEMO records are skipped, so the command is safe to run repeatedly.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, db, err := openConfiguredDatabase(cmd.Context(), configPath)
			if err != nil {
				return err
			}
			defer db.Close()

			// Framework tables are managed by Ent. DocType physical tables
			// must already have been created by 'nodra db migrate'.
			if err := db.Client().Schema.Create(cmd.Context()); err != nil {
				return fmt.Errorf("synchronize framework database schema: %w", err)
			}

			metadataService, err := metadata.NewService(cmd.Context(), metadata.NewRepository(db.Client()))
			if err != nil {
				return fmt.Errorf("initialize metadata service: %w", err)
			}
			if _, err := metadataService.GetPublished("TestDocument"); err != nil {
				return fmt.Errorf("TestDocument is not published; publish doctypes/custom/TestDocument/doctype.json and run 'nodra db migrate' first: %w", err)
			}

			documentService := platformdocuments.NewService(
				platformdocuments.NewRepositoryWithDB(db.Client(), db.SQLDB(), db.Dialect()),
			)
			runtimeService := platformruntime.New(nil, nil, metadataService, nil, documentService, nil)

			cmd.Printf("Seeding TestDocument records...\n")
			summary, err := seed.TestDocuments(cmd.Context(), runtimeService, count)
			if err != nil {
				return err
			}
			cmd.Printf("TestDocument seeding complete.\n")
			cmd.Printf("Created: %d\n", summary.Created)
			cmd.Printf("Skipped: %d (already exist)\n", summary.Skipped)
			cmd.Printf("Total:   %d\n", summary.Created+summary.Skipped)
			return nil
		},
	}
	cmd.Flags().StringVar(&configPath, "config", os.Getenv("NODRA_DESK_CONFIG"), "Application configuration file")
	cmd.Flags().IntVar(&count, "count", 100, "Number of demo records to create (1-10000)")
	return cmd
}
