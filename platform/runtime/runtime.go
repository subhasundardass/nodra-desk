package runtime

import (
	"context"
	"errors"
	"fmt"
	"log"
	platformaudit "github.com/incurl/nodra-desk/platform/audit"
	"strings"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/documents"
	platformfiles "github.com/incurl/nodra-desk/platform/files"
	"github.com/incurl/nodra-desk/platform/hooks"
	platformjob "github.com/incurl/nodra-desk/platform/job"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/permissions"
	platformregistry "github.com/incurl/nodra-desk/platform/registry"
)

type Runtime struct {
	auth         *platformauth.Service
	audit        *platformaudit.Service
	resources    *platformregistry.Registry
	methods      *methods.Registry
	metadata     *metadata.Service
	permissions  *permissions.Service
	documents    *documents.Service
	files        *platformfiles.Service
	hooks        *hooks.Registry
	jobs         *platformjob.Engine
	shutdownHook func(context.Context) error
}

func New(resources *platformregistry.Registry, methodRegistry *methods.Registry, metadataService *metadata.Service, permissionService *permissions.Service, documentService *documents.Service, hookRegistry *hooks.Registry) *Runtime {
	if permissionService == nil {
		permissionService = permissionsFromMetadata(metadataService)
	}
	return &Runtime{resources: resources, methods: methodRegistry, metadata: metadataService, permissions: permissionService, documents: documentService, hooks: hookRegistry}
}
func (r *Runtime) SetAuthService(service *platformauth.Service) {
	if r != nil {
		r.auth = service
	}
}
func (r *Runtime) AuthService() *platformauth.Service {
	if r == nil {
		return nil
	}
	return r.auth
}
func (r *Runtime) SetJobEngine(engine *platformjob.Engine) {
	if r != nil {
		r.jobs = engine
	}
}
func (r *Runtime) JobEngine() *platformjob.Engine {
	if r == nil {
		return nil
	}
	return r.jobs
}
func (r *Runtime) MetadataService() *metadata.Service {
	if r == nil {
		return nil
	}
	return r.metadata
}
func (r *Runtime) FileService() *platformfiles.Service {
	if r == nil {
		return nil
	}
	return r.files
}
func (r *Runtime) SetFileService(service *platformfiles.Service) {
	if r != nil {
		r.files = service
	}
}
func (r *Runtime) SetShutdownHook(hook func(context.Context) error) {
	if r != nil {
		r.shutdownHook = hook
	}
}

// Shutdown stops shared workers before releasing initialized modules.
func (r *Runtime) Shutdown(ctx context.Context) error {
	if r == nil {
		return nil
	}
	var result error
	if r.jobs != nil {
		result = errors.Join(result, r.jobs.Shutdown(ctx))
	}
	if r.shutdownHook != nil {
		result = errors.Join(result, r.shutdownHook(ctx))
	}
	return result
}

func permissionsFromMetadata(service *metadata.Service) *permissions.Service {
	if service == nil {
		return permissions.NewService(nil)
	}
	var records []permissions.Permission
	for _, published := range service.ListPublished() {
		definition := published.Definition
		for _, permission := range definition.Permissions {
			records = append(records, permissions.Permission{Role: permission.Role, Resource: definition.Name,
				Read: permission.Read, Create: permission.Create, Update: permission.Write, Delete: permission.Delete,
				Submit: permission.Submit, Cancel: permission.Cancel})
		}
	}
	return permissions.NewService(records)
}

var (
	ErrPermissionDenied      = errors.New("permission denied")
	ErrResourceNotRegistered = errors.New("resource is not registered")
	ErrMethodNotRegistered   = errors.New("method is not registered")
	ErrInvalidRequest        = errors.New("invalid runtime request")
	ErrValidation            = errors.New("document validation failed")
	ErrInfrastructure        = errors.New("infrastructure operation failed")
)

type Request struct {
	SessionToken string
	Resource     string
	Method       string
	Role         string
	Roles        []string
	rolePermissions map[string][]string
	ActorID      int
	Document     string
	Values       map[string]any
}

func QualifiedMethod(resource, operation string) string {
	resource = strings.TrimSpace(resource)
	operation = strings.TrimSpace(operation)
	if resource == "" || operation == "" {
		return ""
	}
	return resource + "." + operation
}

type Context struct{ Context context.Context }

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


// WithRolePermissions attaches trusted grants loaded from the authenticated user's roles.
func WithRolePermissions(request Request, grants map[string][]string) Request {
	request.rolePermissions = make(map[string][]string, len(grants))
	for role, permissions := range grants {
		request.rolePermissions[role] = append([]string(nil), permissions...)
	}
	return request
}


func (r *Runtime) SetAuditService(service *platformaudit.Service) {
	if r != nil { r.audit = service }
}

func (r *Runtime) recordAudit(ctx context.Context, request Request, action, document string) {
	if r == nil || r.audit == nil || action == "" || request.Resource == "Audit" || isReadAuditAction(action) { return }
	actor := "anonymous"
	if request.ActorID > 0 { actor = fmt.Sprintf("user:%d", request.ActorID) }
	if document == "" { document = request.Document }
	if document == "" && request.Values != nil {
		for _, key := range []string{"user_id", "role_name", "name", "email"} {
			if value, ok := request.Values[key]; ok { document = strings.TrimSpace(fmt.Sprint(value)); break }
		}
	}
	if err := r.audit.Record(ctx, platformaudit.Entry{Actor: actor, Action: action, Resource: request.Resource, Document: document, Changes: request.Values}); err != nil {
		log.Printf("audit record failed for %s.%s: %v", request.Resource, action, err)
	}
}

func isReadAuditAction(action string) bool {
	switch action {
	case "read", "get", "get_list", "list", "list_users", "list_roles", "list_sessions", "me", "search_link_options": return true
	default: return false
	}
}
