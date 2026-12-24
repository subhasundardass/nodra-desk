package cli

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/config"
	"github.com/incurl/nodra-desk/internal/infrastructure/database"
)

// openConfiguredDatabase loads application configuration and opens the
// configured database without running framework SQL schema migration.
func openConfiguredDatabase(ctx context.Context, configPath string) (config.Config, *database.Database, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return config.Config{}, nil, fmt.Errorf("load application configuration: %w", err)
	}

	cfg.Database.AutoMigrate = false
	db, err := database.Open(ctx, cfg)
	if err != nil {
		return config.Config{}, nil, fmt.Errorf("open application database: %w", err)
	}

	return cfg, db, nil
}
