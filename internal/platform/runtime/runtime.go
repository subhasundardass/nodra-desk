package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
 platformjob "github.com/incurl/nodra-desk/internal/platform/job"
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
	jobs        *platformjob.Engine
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

// SetJobEngine attaches the platform background job engine to the runtime.
func (r *Runtime) SetJobEngine(engine *platformjob.Engine) {
	if r != nil { r.jobs = engine }
}

// JobEngine returns the platform background job engine.
func (r *Runtime) JobEngine() *platformjob.Engine {
	if r == nil { return nil }
	return r.jobs
}

// MetadataService returns the metadata service shared by runtime and transports.
// Returning the same instance ensures HTTP metadata reads observe runtime refreshes.
func (r *Runtime) MetadataService() *metadata.Service {
	if r == nil {
		return nil
	}
	return r.metadata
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

// Runtime errors describe failures returned by platform operations.
var (
	ErrPermissionDenied      = errors.New("permission denied")
	ErrResourceNotRegistered = errors.New("resource is not registered")
	ErrMethodNotRegistered   = errors.New("method is not registered")
	ErrInvalidRequest        = errors.New("invalid runtime request")
	ErrValidation            = errors.New("document validation failed")
	ErrInfrastructure        = errors.New("infrastructure operation failed")
)

// Request represents an operation requested against a registered resource.
type Request struct {
	Resource string
	Method   string
	Role     string
	Roles    []string
	Document string
	Values   map[string]any
}

// QualifiedMethod returns the canonical method name for a resource operation.
func QualifiedMethod(resource, operation string) string {
	resource = strings.TrimSpace(resource)
	operation = strings.TrimSpace(operation)
	if resource == "" || operation == "" {
		return ""
	}
	return resource + "." + operation
}

// Context returns the request context used by runtime operations.
type Context struct {
	Context context.Context
}

// authorize resolves DocType permissions from the current metadata snapshot.
// Non-DocType resources continue to use the injected permission service.
func (r *Runtime) authorize(role, resource, action string) bool {
	if r == nil {
		return false
	}
	if r.metadata != nil {
		published, err := r.metadata.GetPublished(resource)
		if err == nil {
			for _, permission := range published.Definition.Permissions {
				if permission.Role != role {
					continue
				}
				switch action {
				case "read":
					return permission.Read
				case "create":
					return permission.Create
				case "update":
					return permission.Write
				case "delete":
					return permission.Delete
				case "submit":
					return permission.Submit
				case "cancel":
					return permission.Cancel
				default:
					return false
				}
			}
			return false
		}
		if !errors.Is(err, metadata.ErrNotFound) {
			return false
		}
	}
	return r.permissions != nil && r.permissions.Can(role, resource, action)
}
