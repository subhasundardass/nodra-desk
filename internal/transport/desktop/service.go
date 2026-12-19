package desktop

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/internal/platform/documents"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type Service struct {
	jobs     *jobs.Service
	auth     *platformauth.Service
	metadata *metadata.Service
	runtime  *platformruntime.Runtime
}

func NewService(
	jobService *jobs.Service,
	authService *platformauth.Service,
	runtimeService *platformruntime.Runtime,
	metadataServices ...*metadata.Service,
) *Service {
	service := &Service{
		jobs:    jobService,
		auth:    authService,
		runtime: runtimeService,
	}
	if len(metadataServices) > 0 {
		service.metadata = metadataServices[0]
	}
	return service
}

func (s *Service) Login(ctx context.Context, request platformauth.LoginRequest) (platformauth.LoginResponse, error) {
	if s.auth == nil {
		return platformauth.LoginResponse{}, errors.New("authentication service is required")
	}
	return s.auth.Login(ctx, request)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if s.auth == nil {
		return errors.New("authentication service is required")
	}
	return s.auth.Logout(ctx, token)
}

func (s *Service) GetJobs(ctx context.Context, limit, offset int) ([]jobs.DTO, error) {
	return s.jobs.List(ctx, limit, offset)
}

func (s *Service) CreateJob(ctx context.Context, name string, input map[string]any) (jobs.DTO, error) {
	return s.jobs.Create(ctx, name, input)
}

func (s *Service) CancelJob(ctx context.Context, id int) error {
	return s.jobs.Cancel(ctx, id)
}

func (s *Service) GetDocTypes(context.Context) ([]metadata.VersionedDefinition, error) {
	if s.metadata == nil {
		return nil, errors.New("metadata service is required")
	}
	return s.metadata.ListPublished(), nil
}

func (s *Service) GetDocType(_ context.Context, name string) (metadata.VersionedDefinition, error) {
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
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil {
		return nil, err
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
	}
	// Never trust roles supplied by the frontend.
	request.Role = ""
	request.Roles = roles
	return s.runtime.Call(ctx, request)
}

// SearchLinkOptions performs an authenticated Link lookup in desktop mode.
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
	return s.runtime.SearchLinks(ctx, platformruntime.Request{Resource: doctype, Roles: roles}, query, limit)
}

// GetDocument retrieves a document through the authenticated runtime.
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

// CreateDocument creates a document through the authenticated runtime.
func (s *Service) CreateDocument(ctx context.Context, token, doctype, name string, values map[string]any) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype, Method: doctype + ".create", Document: name, Values: values,
	})
	return err
}

// UpdateDocument saves changes to an existing document.
func (s *Service) UpdateDocument(ctx context.Context, token, doctype, name string, values map[string]any) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype, Method: doctype + ".update", Document: name, Values: values,
	})
	return err
}

// DeleteDocument deletes a document through the authenticated runtime.
func (s *Service) DeleteDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype, Method: doctype + ".delete", Document: name,
	})
	return err
}

// SubmitDocument submits a document through the authenticated runtime.
func (s *Service) SubmitDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype, Method: doctype + ".submit", Document: name,
	})
	return err
}

// CancelDocument cancels a submitted document through the authenticated runtime.
func (s *Service) CancelDocument(ctx context.Context, token, doctype, name string) error {
	_, err := s.Call(ctx, token, platformruntime.Request{
		Resource: doctype, Method: doctype + ".cancel", Document: name,
	})
	return err
}

// ListDocuments returns a permission-checked page of documents in desktop mode.
func (s *Service) ListDocuments(ctx context.Context, token, doctype, search string, filters map[string]string, sortBy, sortOrder string, limit, offset int) (documents.ListResult, error) {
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
	return s.runtime.List(ctx, platformruntime.Request{
		Resource: doctype,
		Roles:    roles,
	}, documents.ListOptions{
		Search:    search,
		Filters:   filters,
		SortBy:    sortBy,
		SortOrder: sortOrder,
		Limit:     limit,
		Offset:    offset,
	})
}
