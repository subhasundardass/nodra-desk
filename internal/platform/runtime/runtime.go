package runtime

import (
	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	"github.com/incurl/nodra-desk/internal/platform/query"
	"github.com/incurl/nodra-desk/internal/platform/reports"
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
	reportDefinitions *reports.Repository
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

// SetReportRepository attaches the saved report definition catalog.
func (r *Runtime) SetReportRepository(repository *reports.Repository) {
	if r != nil { r.reportDefinitions = repository }
}

// ReportRepository returns the saved report definition catalog.
func (r *Runtime) ReportRepository() *reports.Repository {
	if r == nil { return nil }
	return r.reportDefinitions
}

// SetQueryExecutor attaches the metadata-aware SQL query engine to the runtime.
func (r *Runtime) SetQueryExecutor(executor *query.Executor) {
	if r != nil { r.queries = executor }
}
