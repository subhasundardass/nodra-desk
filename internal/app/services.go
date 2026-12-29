package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type RuntimeShutdown struct {
	runtime *platformruntime.Runtime
}

func (s *RuntimeShutdown) Shutdown(ctx context.Context) error {
	if s == nil || s.runtime == nil {
		return nil
	}
	return s.runtime.Shutdown(ctx)
}

func NewServices(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	modules ...Module,
) (*http.Server, error) {
	server, _, err := buildServices(ctx, db, logger, false, false, modules...)
	return server, err
}

func NewServicesWithJobs(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	modules ...Module,
) (*http.Server, *RuntimeShutdown, error) {
	return buildServices(ctx, db, logger, true, false, modules...)
}

// NewServicesWithJobsAndEnvironment enables detailed diagnostics only in development.
func NewServicesWithJobsAndEnvironment(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	environment string,
	modules ...Module,
) (*http.Server, *RuntimeShutdown, error) {
	developerErrors := strings.EqualFold(strings.TrimSpace(environment), "development")
	return buildServices(ctx, db, logger, true, developerErrors, modules...)
}

func buildServices(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	startJobs bool,
	developerErrors bool,
	modules ...Module,
) (*http.Server, *RuntimeShutdown, error) {
	if db == nil {
		return nil, nil, fmt.Errorf("database is required")
	}

	runtimeService, err := NewRuntimeWithModules(ctx, db, modules...)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize runtime: %w", err)
	}
	authService := runtimeService.AuthService()

	if startJobs {
		if err := runtimeService.JobEngine().Start(ctx); err != nil {
			_ = runtimeService.Shutdown(ctx)
			return nil, nil, fmt.Errorf("start background job engine: %w", err)
		}
	}

	transportJobEngine := runtimeService.JobEngine()
	if !startJobs {
		transportJobEngine = nil
	}

	server := &http.Server{
		Handler: httptransport.NewWithOptions(
			runtimeService.MetadataService(),
			authService,
			runtimeService,
			logger,
			developerErrors,
			transportJobEngine,
		).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}

	return server, &RuntimeShutdown{runtime: runtimeService}, nil
}
