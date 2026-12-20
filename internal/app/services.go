package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	httptransport "github.com/incurl/nodra-desk/internal/transport/http"
	platformauth "github.com/incurl/nodra-desk/platform/auth"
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
	server, _, err := buildServices(ctx, db, logger, false, modules...)
	return server, err
}

func NewServicesWithJobs(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	modules ...Module,
) (*http.Server, *RuntimeShutdown, error) {
	return buildServices(ctx, db, logger, true, modules...)
}

func buildServices(
	ctx context.Context,
	db *database.Database,
	logger *slog.Logger,
	startJobs bool,
	modules ...Module,
) (*http.Server, *RuntimeShutdown, error) {
	if db == nil {
		return nil, nil, fmt.Errorf("database is required")
	}

	client := db.Client()
	authService := platformauth.NewService(
		platformauth.NewRepository(client),
	)

	runtimeService, err := NewRuntimeWithModules(ctx, db, modules...)
	if err != nil {
		return nil, nil, fmt.Errorf("initialize runtime: %w", err)
	}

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
		Handler: httptransport.New(
			runtimeService.MetadataService(),
			authService,
			runtimeService,
			logger,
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
