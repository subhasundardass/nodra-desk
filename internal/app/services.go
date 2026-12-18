package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	"github.com/incurl/nodra-desk/internal/infrastructure/database/entjobs"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
 platformjob "github.com/incurl/nodra-desk/internal/platform/job"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
)

func NewServices(ctx context.Context, db *database.Database, logger *slog.Logger, modules ...Module) (*http.Server, error) {
	server, _, err := buildServices(ctx, db, logger, false, modules...)
	return server, err
}

// NewServicesWithJobs builds the HTTP server and starts the platform job workers.
func NewServicesWithJobs(ctx context.Context, db *database.Database, logger *slog.Logger, modules ...Module) (*http.Server, *platformjob.Engine, error) {
	return buildServices(ctx, db, logger, true, modules...)
}

func buildServices(ctx context.Context, db *database.Database, logger *slog.Logger, startJobs bool, modules ...Module) (*http.Server, *platformjob.Engine, error) {
	if db == nil {
		return nil, nil, fmt.Errorf("database is required")
	}

	client := db.Client()

	// Authentication.
	authRepository := platformauth.NewRepository(client)
	authService := platformauth.NewService(authRepository)

	// Jobs (application-specific demo module).
	jobService := jobs.NewService(entjobs.New(client))

	// Shared runtime and its metadata service.
	runtimeService, err := NewRuntimeWithModules(ctx, db, modules...)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize runtime: %w", err)
	}

	jobEngine := runtimeService.JobEngine()
	if startJobs {
		if err := jobEngine.Start(ctx); err != nil { return nil, nil, fmt.Errorf("start background job engine: %w", err) }
	}
	transportJobEngine := jobEngine
	if !startJobs { transportJobEngine = nil }
	return &http.Server{
		Handler: httptransport.New(
			jobService,
			runtimeService.MetadataService(),
			authService,
			runtimeService,
			logger,
			transportJobEngine,
		).Handler(),
	}, jobEngine, nil
}
