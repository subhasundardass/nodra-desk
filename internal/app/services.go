package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
)

func NewServices(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
) (*http.Server, error) {
	if db == nil {
		return nil, fmt.Errorf("database is required")
	}

	client := db.Client()

	// Authentication.
	authRepository := platformauth.NewRepository(client)
	authService := platformauth.NewService(authRepository)

	// Jobs (application-specific demo module).
	jobService := jobs.NewService(entjobs.New(client))

	// Shared runtime and its metadata service.
	runtimeService, err := NewRuntime(ctx, db)
	if err != nil {
		return nil, fmt.Errorf("initialize runtime: %w", err)
	}

	return &http.Server{
		Handler: httptransport.New(
			jobService,
			runtimeService.MetadataService(),
			authService,
			runtimeService,
			logger,
		).Handler(),
	}, nil
}
