package runtime

import (
	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	"github.com/incurl/nodra-desk/internal/platform/query"
	platformregistry "github.com/incurl/nodra-desk/internal/platform/registry"
)

// Runtime coordinates the platform services and registries.
type Runtime struct {
	resources   *platformregistry.Registry
	methods     *methods.Registry
	metadata    *metadata.Service
	permissions *permissions.Service
	documents   *documents.Service
	queries     *query.Executor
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
		permissionService = permissions.NewService(nil)
	}
	return &Runtime{
		resources: resources, methods: methodRegistry, metadata: metadataService,
		permissions: permissionService, documents: documentService, hooks: hookRegistry,
	}
}

// SetQueryExecutor attaches the metadata-aware SQL query engine to the runtime.
func (r *Runtime) SetQueryExecutor(executor *query.Executor) {
	if r != nil { r.queries = executor }
}
