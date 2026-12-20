package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/hooks"
	platformjob "github.com/incurl/nodra-desk/platform/job"
	platformmetadata "github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func NewRuntime(ctx context.Context, db *database.Database) (*platformruntime.Runtime, error) {
	return NewRuntimeWithModules(ctx, db)
}

func NewRuntimeWithModules(ctx context.Context, db *database.Database, modules ...Module) (*platformruntime.Runtime, error) {
	if db == nil {
		return nil, fmt.Errorf("database is required")
	}
	client := db.Client()
	docTypeService, err := platformmetadata.NewService(ctx, platformmetadata.NewRepository(client))
	if err != nil {
		return nil, fmt.Errorf("initialize metadata service: %w", err)
	}
	resourceRegistry := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	documentService := platformdocuments.NewService(platformdocuments.NewRepositoryWithDB(client, db.SQLDB(), db.Dialect()))
	if err := documentService.MigrateNameSeries(ctx); err != nil {
		return nil, fmt.Errorf("initialize name series: %w", err)
	}
	hookRegistry := hooks.NewRegistry()
	jobStore, err := platformjob.NewStore(db.SQLDB(), db.Dialect())
	if err != nil {
		return nil, fmt.Errorf("initialize job store: %w", err)
	}
	if err := jobStore.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate job store: %w", err)
	}
	jobEngine, err := platformjob.NewEngine(jobStore, nil, platformjob.Config{})
	if err != nil {
		return nil, fmt.Errorf("initialize job engine: %w", err)
	}
	moduleContext := &ModuleContext{Metadata: docTypeService, Documents: documentService,
		Resources: resourceRegistry, Methods: methodRegistry, Hooks: hookRegistry}
	if err := registerModules(ctx, moduleContext, modules...); err != nil {
		_ = jobEngine.Shutdown(ctx)
		return nil, err
	}
	platformRuntime := platformruntime.New(resourceRegistry, methodRegistry, docTypeService, nil, documentService, hookRegistry)
	platformRuntime.SetJobEngine(jobEngine)
	platformRuntime.SetShutdownHook(moduleContext.lifecycle.Shutdown)
	return platformRuntime, nil
}
