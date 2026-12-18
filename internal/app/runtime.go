package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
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
	moduleContext := &ModuleContext{
		Metadata:  docTypeService,
		Documents: documentService,
		Resources: resourceRegistry,
		Methods:   methodRegistry,
		Hooks:     hookRegistry,
	}
	if err := registerModules(moduleContext, modules...); err != nil {
		return nil, err
	}

	return platformruntime.New(
		resourceRegistry,
		methodRegistry,
		docTypeService,
		nil,
		documentService,
		hookRegistry,
	), nil
}
