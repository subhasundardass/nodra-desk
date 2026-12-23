package desktop

import (
	"context"
	"errors"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

type Service struct {
	auth     *platformauth.Service
	metadata *metadata.Service
	catalog  *metadata.Catalog
	runtime  *platformruntime.Runtime
}

func NewService(
	authService *platformauth.Service,
	runtimeService *platformruntime.Runtime,
	metadataService *metadata.Service,
) *Service {
	return &Service{
		auth:     authService,
		runtime:  runtimeService,
		metadata: metadataService,
		catalog:  metadata.NewCatalog(""),
	}
}

func (s *Service) Login(ctx context.Context, request platformauth.LoginRequest) (platformauth.LoginResponse, error) {
	if s.auth == nil {
		return platformauth.LoginResponse{}, errors.New("authentication service is required")
	}
	return s.auth.Login(ctx, request)
}

func (s *Service) GetCurrentSession(ctx context.Context, token string) (platformauth.SessionDTO, error) {
	if s.auth == nil {
		return platformauth.SessionDTO{}, errors.New("authentication service is required")
	}
	return s.auth.CurrentSession(ctx, token)
}

func (s *Service) ListSessions(ctx context.Context, token string) ([]platformauth.SessionInfoDTO, error) {
	if s.auth == nil {
		return nil, errors.New("authentication service is required")
	}
	return s.auth.ListSessions(ctx, token)
}

func (s *Service) RevokeSession(ctx context.Context, token string, sessionID int) error {
	if s.auth == nil {
		return errors.New("authentication service is required")
	}
	return s.auth.RevokeSession(ctx, token, sessionID)
}

func (s *Service) ChangePassword(ctx context.Context, token string, request platformauth.ChangePasswordRequest) error {
	if s.auth == nil {
		return errors.New("authentication service is required")
	}
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return err
	}
	return s.auth.ChangePassword(ctx, user.ID, request)
}

func (s *Service) UpdateProfile(ctx context.Context, token string, request platformauth.UpdateProfileRequest) (platformauth.UserDTO, error) {
	if s.auth == nil {
		return platformauth.UserDTO{}, errors.New("authentication service is required")
	}
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return platformauth.UserDTO{}, err
	}
	return s.auth.UpdateProfile(ctx, user.ID, request)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if s.auth == nil {
		return errors.New("authentication service is required")
	}
	return s.auth.Logout(ctx, token)
}

func (s *Service) GetDocTypes(ctx context.Context, token string) ([]metadata.VersionedDefinition, error) {
	if s.auth == nil {
		return nil, errors.New("authentication service is required")
	}
	if _, err := s.auth.Authenticate(ctx, token); err != nil {
		return nil, err
	}
	if s.metadata == nil {
		return nil, errors.New("metadata service is required")
	}
	return s.metadata.ListPublished(), nil
}

func (s *Service) GetDocTypeCatalog(ctx context.Context, token string) ([]metadata.CatalogEntry, error) {
	if s.auth == nil {
		return nil, errors.New("authentication service is required")
	}
	if _, err := s.auth.Authenticate(ctx, token); err != nil {
		return nil, err
	}
	if s.metadata == nil || s.catalog == nil {
		return nil, errors.New("metadata catalog is not configured")
	}
	return s.catalog.List(ctx, s.metadata.ListPublished())
}

func (s *Service) PublishDocType(ctx context.Context, token string, definition metadata.Definition) (metadata.VersionedDefinition, error) {
	if s.auth == nil {
		return metadata.VersionedDefinition{}, errors.New("authentication service is required")
	}
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return metadata.VersionedDefinition{}, err
	}
	isAdministrator := false
	for _, role := range user.Roles {
		if role.Name == "Administrator" {
			isAdministrator = true
			break
		}
	}
	if !isAdministrator {
		return metadata.VersionedDefinition{}, errors.New("Administrator role is required to publish DocTypes")
	}
	if s.metadata == nil {
		return metadata.VersionedDefinition{}, errors.New("metadata service is required")
	}
	return s.metadata.Publish(ctx, definition)
}

func (s *Service) GetDocType(ctx context.Context, token, name string) (metadata.VersionedDefinition, error) {
	if s.auth == nil {
		return metadata.VersionedDefinition{}, errors.New("authentication service is required")
	}
	if _, err := s.auth.Authenticate(ctx, token); err != nil {
		return metadata.VersionedDefinition{}, err
	}
	if s.metadata == nil {
		return metadata.VersionedDefinition{}, errors.New("metadata service is required")
	}
	return s.metadata.GetPublished(name)
}

func (s *Service) Call(ctx context.Context, token string, request platformruntime.Request) (any, error) {
	if s.auth == nil {
		return nil, errors.New("authentication service is required")
	}
	if s.runtime == nil {
		return nil, errors.New("runtime is required")
	}
	request.SessionToken = token
	if request.Method == "Auth.login" {
		request.Role = ""
		request.Roles = nil
		request.ActorID = 0
		return s.runtime.Call(ctx, request)
	}
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return nil, err
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}
	request.Role = ""
	request.Roles = roles
	request.ActorID = user.ID
	request = platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles))
	return s.runtime.Call(ctx, request)
}

func (s *Service) SearchLinkOptions(ctx context.Context, token, doctype, query string, limit int) ([]documents.LinkOption, error) {
	if s.auth == nil {
		return nil, errors.New("authentication service is required")
	}
	if s.runtime == nil {
		return nil, errors.New("runtime is required")
	}
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return nil, err
	}

	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	request := platformruntime.Request{Resource: doctype, Roles: roles, ActorID: user.ID}
	request = platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles))
	return s.runtime.SearchLinks(ctx, request, query, limit)
}

func (s *Service) GetDocument(ctx context.Context, token, doctype, name string) (documents.Document, error) {
	result, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".get",
		Document: name,
	})
	if err != nil {
		return documents.Document{}, err
	}

	document, ok := result.(documents.Document)
	if !ok {
		return documents.Document{}, errors.New("runtime returned an invalid document")
	}
	return document, nil
}

func (s *Service) CreateDocument(ctx context.Context, token, doctype, name string, values map[string]any) (string, error) {
	result, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".create",
		Document: name,
		Values:   values,
	})
	if err != nil {
		return "", err
	}
	generatedName, ok := result.(string)
	if !ok {
		return "", errors.New("runtime returned an invalid document name")
	}
	return generatedName, nil
}

func (s *Service) UpdateDocument(ctx context.Context, token, doctype, name string, values map[string]any) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".update",
		Document: name,
		Values:   values,
	})
	return err
}

func (s *Service) DeleteDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".delete",
		Document: name,
	})
	return err
}

func (s *Service) SubmitDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".submit",
		Document: name,
	})
	return err
}

func (s *Service) CancelDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype,
		Method:   doctype + ".cancel",
		Document: name,
	})
	return err
}

func (s *Service) ListDocuments(
	ctx context.Context,
	token, doctype, search string,
	filters map[string]string,
	sortBy, sortOrder string,
	limit, offset int,
) (documents.ListResult, error) {
	if s.auth == nil {
		return documents.ListResult{}, errors.New("authentication service is required")
	}
	if s.runtime == nil {
		return documents.ListResult{}, errors.New("runtime is required")
	}

	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return documents.ListResult{}, err
	}

	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}

	request := platformruntime.Request{Resource: doctype, Roles: roles, ActorID: user.ID}
	request = platformruntime.WithRolePermissions(request, rolePermissionMap(user.Roles))
	return s.runtime.List(ctx, request, documents.ListOptions{
		Search:    search,
		Filters:   filters,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     limit,
		Offset:    offset,
	})
}

func (s *Service) ValidateDocType(ctx context.Context, token string, definition metadata.Definition) (DocTypeValidationResult, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return DocTypeValidationResult{}, err
	}
	if s.metadata == nil {
		return DocTypeValidationResult{}, errors.New("metadata service is required")
	}
	validated, err := s.metadata.Validate(definition)
	if err != nil {
		return DocTypeValidationResult{}, err
	}
	return DocTypeValidationResult{Valid: true, Definition: validated}, nil
}

func (s *Service) PlanDocTypeMigration(ctx context.Context, token, name string, definition metadata.Definition) (metadata.MigrationPlan, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return metadata.MigrationPlan{}, err
	}
	if definition.Name != name {
		return metadata.MigrationPlan{}, errors.New("path name must match definition name")
	}
	if s.metadata == nil {
		return metadata.MigrationPlan{}, errors.New("metadata service is required")
	}
	return s.metadata.Plan(ctx, definition)
}


func rolePermissionMap(roles []platformauth.Role) map[string][]string {
	result := make(map[string][]string, len(roles))
	for _, role := range roles { result[role.Name] = append([]string(nil), role.Permissions...) }
	return result
}


func (s *Service) ListUsers(ctx context.Context, token string) ([]platformauth.UserDTO, error) {
	if s.auth == nil { return nil, errors.New("authentication service is required") }
	return s.auth.ListUsers(ctx, token)
}

func (s *Service) CreateUser(ctx context.Context, token string, request platformauth.CreateUserRequest) (platformauth.UserDTO, error) {
	if s.auth == nil { return platformauth.UserDTO{}, errors.New("authentication service is required") }
	return s.auth.CreateUser(ctx, token, request)
}

func (s *Service) UpdateUser(ctx context.Context, token string, userID int, request platformauth.UpdateUserRequest) (platformauth.UserDTO, error) {
	if s.auth == nil { return platformauth.UserDTO{}, errors.New("authentication service is required") }
	return s.auth.UpdateUser(ctx, token, userID, request)
}

func (s *Service) ListRoles(ctx context.Context, token string) ([]platformauth.RoleDTO, error) {
	if s.auth == nil { return nil, errors.New("authentication service is required") }
	return s.auth.ListRoles(ctx, token)
}

func (s *Service) CreateRole(ctx context.Context, token string, request platformauth.CreateRoleRequest) (platformauth.RoleDTO, error) {
	if s.auth == nil { return platformauth.RoleDTO{}, errors.New("authentication service is required") }
	return s.auth.CreateRole(ctx, token, request)
}

func (s *Service) UpdateRole(ctx context.Context, token, name string, request platformauth.UpdateRoleRequest) (platformauth.RoleDTO, error) {
	if s.auth == nil { return platformauth.RoleDTO{}, errors.New("authentication service is required") }
	return s.auth.UpdateRole(ctx, token, name, request)
}

func (s *Service) DeleteRole(ctx context.Context, token, name string) error {
	if s.auth == nil { return errors.New("authentication service is required") }
	return s.auth.DeleteRole(ctx, token, name)
}
