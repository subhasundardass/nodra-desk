package runtime

import (
	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	platformregistry "github.com/incurl/nodra-desk/internal/platform/registry"
)

// Runtime coordinates the platform services and registries.
type Runtime struct {
	resources   *platformregistry.Registry
	methods     *methods.Registry
	metadata    *metadata.Service
	permissions *permissions.Service
	documents   *documents.Service
	hooks       *hooks.Registry
}

// New creates a runtime with its required platform dependencies.
func New(
	resources *platformregistry.Registry,
	methodRegistry *methods.Registry,
	metadataService *metadata.Service,
	permissionService *permissions.Service,
	documentService *documents.Service,
	hookRegistry *hooks.Registry,
) *Runtime {
	if permissionService == nil {
		permissionService = permissionsFromMetadata(metadataService)
	}

	return &Runtime{
		resources:   resources,
		methods:     methodRegistry,
		metadata:    metadataService,
		permissions: permissionService,
		documents:   documentService,
		hooks:       hookRegistry,
	}
}

func permissionsFromMetadata(service *metadata.Service) *permissions.Service {
	if service == nil {
		return permissions.NewService(nil)
	}

	var records []permissions.Permission

	for _, published := range service.ListPublished() {
		definition := published.Definition

		for _, permission := range definition.Permissions {
			records = append(records, permissions.Permission{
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

	return permissions.NewService(records)
}
