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
	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	"github.com/incurl/nodra-desk/internal/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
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

	// Jobs.
	jobService := jobs.NewService(entjobs.New(client))

	// Metadata.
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
				return nil, fmt.Errorf(
					"register method %q: %w",
					methodName,
					err,
				)
			}

			resourceMethods = append(resourceMethods, methodName)
		}

		if err := resourceRegistry.Register(registry.Resource{
			Name:        definition.Name,
			Description: definition.Description,
			Methods:     resourceMethods,
		}); err != nil {
			return nil, fmt.Errorf(
				"register resource %q: %w",
				definition.Name,
				err,
			)
		}

		for _, permission := range definition.Permissions {
			permissionRecords = append(
				permissionRecords,
				permissions.Permission{
					Role:     permission.Role,
					Resource: definition.Name,
					Read:     permission.Read,
					Create:   permission.Create,
					Update:   permission.Write,
					Delete:   permission.Delete,
					Submit:   permission.Submit,
					Cancel:   permission.Cancel,
				},
			)
		}
	}

	permissionService := permissions.NewService(permissionRecords)

	// Documents.
	documentService := platformdocuments.NewService(
		platformdocuments.NewRepository(client),
	)

	// Hooks.
	hookRegistry := hooks.NewRegistry()

	// Runtime.
	runtimeService := platformruntime.New(
		resourceRegistry,
		methodRegistry,
		docTypeService,
		permissionService,
		documentService,
		hookRegistry,
	)

	// Runtime is initialized here. HTTP transport still needs to accept
	// runtimeService before document operations can be exposed over HTTP.
	_ = runtimeService

	return &http.Server{
		Handler: httptransport.New(
			jobService,
			docTypeService,
			authService,
			logger,
		).Handler(),
	}, nil
}
