package app

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"
	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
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

	resourceRegistry := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()

	permissionRecords := make([]permissions.Permission, 0)

	operations := []string{
		"get",
		"create",
		"update",
		"delete",
		"submit",
		"cancel",
	}

	for _, published := range docTypeService.ListPublished() {
		definition := published.Definition

		if definition.IsChild || definition.IsVirtual {
			continue
		}

		resourceMethods := make([]string, 0, len(operations))

		for _, operation := range operations {
			methodName := definition.Name + "." + operation

			if err := methodRegistry.Register(methods.Method{
				Name:     methodName,
				Resource: definition.Name,
			}); err != nil {
				return nil, fmt.Errorf("register method %q: %w", methodName, err)
			}

			resourceMethods = append(resourceMethods, methodName)
		}

		if err := resourceRegistry.Register(registry.Resource{
			Name:        definition.Name,
			Description: definition.Description,
			Methods:     resourceMethods,
		}); err != nil {
			return nil, fmt.Errorf("register resource %q: %w", definition.Name, err)
		}

		for _, permission := range definition.Permissions {
			permissionRecords = append(permissionRecords, permissions.Permission{
				Role:     permission.Role,
				Resource: definition.Name,
				Read:     permission.Read,
				Create:   permission.Create,
				Update:   permission.Write,
				Delete:   permission.Delete,
				Submit:   permission.Submit,
				Cancel:   permission.Cancel,
			})
		}
	}

	permissionService := permissions.NewService(permissionRecords)

	documentService := platformdocuments.NewService(
		platformdocuments.NewRepositoryWithDB(client, db.SQLDB(), db.Dialect()),
	)

	hookRegistry := hooks.NewRegistry()
	moduleContext := &ModuleContext{Metadata: docTypeService, Documents: documentService, Resources: resourceRegistry, Methods: methodRegistry, Hooks: hookRegistry}
	if err := registerModules(moduleContext, modules...); err != nil { return nil, err }

	return platformruntime.New(
		resourceRegistry,
		methodRegistry,
		docTypeService,
		permissionService,
		documentService,
		hookRegistry,
	), nil
}
