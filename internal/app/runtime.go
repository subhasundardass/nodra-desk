package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
 platformjob "github.com/incurl/nodra-desk/internal/platform/job"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

func NewRuntime(ctx context.Context, db *database.Database) (*platformruntime.Runtime, error) {
	return NewRuntimeWithModules(ctx, db)
}

func NewRuntimeWithModules(ctx context.Context, db *database.Database, modules ...Module) (*platformruntime.Runtime, error) {
	if db == nil {
		return nil, fmt.Errorf("database is required")
	}

	client := db.Client()

	docTypeService, err := platformmetadata.NewService(
		ctx,
		platformmetadata.NewRepository(client),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize metadata service: %w", err)
	}

	// Registries contain application-owned resources and methods only.
	// Published DocTypes and their standard operations are resolved directly
	// from the live metadata snapshot by the runtime.
	resourceRegistry := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()

	documentService := platformdocuments.NewService(
		platformdocuments.NewRepositoryWithDB(client, db.SQLDB(), db.Dialect()),
	)

	hookRegistry := hooks.NewRegistry()
	jobStore, err := platformjob.NewStore(db.SQLDB(), db.Dialect())
	if err != nil { return nil, fmt.Errorf("initialize job store: %w", err) }
	if err := jobStore.Migrate(ctx); err != nil { return nil, fmt.Errorf("migrate job store: %w", err) }
	jobEngine, err := platformjob.NewEngine(jobStore, nil, platformjob.Config{})
	if err != nil { return nil, fmt.Errorf("initialize job engine: %w", err) }
	moduleContext := &ModuleContext{
		Metadata:  docTypeService,
		Documents: documentService,
		Resources: resourceRegistry,
		Methods:   methodRegistry,
		Hooks:     hookRegistry,
		Jobs:      jobEngine,
	}
	if err := registerModules(moduleContext, modules...); err != nil {
		return nil, err
	}

	platformRuntime := platformruntime.New(
		resourceRegistry,
		methodRegistry,
		docTypeService,
		nil,
		documentService,
		hookRegistry,
	)
	platformRuntime.SetJobEngine(jobEngine)
	return platformRuntime, nil
}
