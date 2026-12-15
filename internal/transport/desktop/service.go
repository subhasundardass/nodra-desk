package desktop

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformauth "github.com/incurl/nodra-desk/internal/platform/auth"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/permissions"
	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
	platformreports "github.com/incurl/nodra-desk/internal/platform/reports"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type Service struct {
	jobs    *jobs.Service
	auth    *platformauth.Service
	runtime *platformruntime.Runtime
}

func NewService(
	jobService *jobs.Service,
	authService *platformauth.Service,
	runtimeService *platformruntime.Runtime,
) *Service {
	return &Service{
		jobs:    jobService,
		auth:    authService,
		runtime: runtimeService,
	}
}

func (s *Service) Login(
	ctx context.Context,
	request platformauth.LoginRequest,
) (platformauth.LoginResponse, error) {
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

// GetCurrentSession validates a saved token and returns the current user.
func (s *Service) GetCurrentSession(ctx context.Context, token string) (platformauth.SessionDTO, error) {
	if s.auth == nil {
		return platformauth.SessionDTO{}, errors.New("authentication service is required")
	}
	return s.auth.CurrentSession(ctx, token)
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

func (s *Service) Call(
	ctx context.Context,
	token string,
	request platformruntime.Request,
) (any, error) {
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

func (s *Service) permissionAdmin(ctx context.Context, token string) ([]string, error) {
	if s.auth == nil { return nil, errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return nil, err }
	roles := make([]string, 0, len(user.Roles))
	admin := false
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
		if strings.EqualFold(role.Name, "Administrator") || strings.EqualFold(role.Name, "System Manager") { admin = true }
	}
	if !admin { return nil, errors.New("administrator role required") }
	if s.runtime == nil { return nil, errors.New("runtime is required") }
	return roles, nil
}

func (s *Service) GetPublishedDocTypes(ctx context.Context, token string) ([]metadata.VersionedDefinition, error) {
	if s.auth == nil { return nil, errors.New("authentication service is required") }
	if _, err := s.auth.Authenticate(ctx, token); err != nil { return nil, err }
	if s.runtime == nil { return nil, errors.New("runtime is required") }
	return s.runtime.PublishedDocTypes(), nil
}

func (s *Service) GetRolePermissions(ctx context.Context, token, role string) ([]permissions.RolePermission, error) {
	if _, err := s.permissionAdmin(ctx, token); err != nil { return nil, err }
	return s.runtime.RolePermissions(ctx, role)
}

func (s *Service) SaveRolePermissions(ctx context.Context, token, role string, records []permissions.RolePermission) error {
	if _, err := s.permissionAdmin(ctx, token); err != nil { return err }
	return s.runtime.SaveRolePermissions(ctx, role, records)
}

func (s *Service) GetWorkflowPermissions(ctx context.Context, token, doctype string) ([]permissions.WorkflowPermission, error) {
	if _, err := s.permissionAdmin(ctx, token); err != nil { return nil, err }
	return s.runtime.WorkflowPermissions(ctx, doctype)
}

func (s *Service) SaveWorkflowPermissions(ctx context.Context, token, doctype string, records []permissions.WorkflowPermission) error {
	if _, err := s.permissionAdmin(ctx, token); err != nil { return err }
	return s.runtime.SaveWorkflowPermissions(ctx, doctype, records)
}

func (s *Service) Transition(ctx context.Context, token, doctype, name, action string) error {
	if s.auth == nil { return errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return err }
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles { roles = append(roles, role.Name) }
	if s.runtime == nil { return errors.New("runtime is required") }
	return s.runtime.Transition(ctx, platformruntime.Request{
		Resource: doctype, Method: doctype + ".transition", Roles: roles, Document: name,
	}, action)
}

func (s *Service) GetPermissionRoles(ctx context.Context, token string) ([]string, error) {
	if _, err := s.permissionAdmin(ctx, token); err != nil { return nil, err }
	roles, err := s.auth.ListRoles(ctx)
	if err != nil { return nil, err }
	names := make([]string, 0, len(roles))
	for _, role := range roles { names = append(names, role.Name) }
	return names, nil
}

func (s *Service) RunQuery(ctx context.Context, token, doctype string, request platformquery.Request) (platformquery.Result, error) {
	if s.auth == nil { return platformquery.Result{}, errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return platformquery.Result{}, err }
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles { roles = append(roles, role.Name) }
	if s.runtime == nil { return platformquery.Result{}, errors.New("runtime is required") }
	return s.runtime.Query(ctx, platformruntime.Request{Resource:doctype, Method:doctype+".query", Roles:roles}, request)
}

func (s *Service) ListReports(ctx context.Context, token string) ([]platformreports.Definition, error) {
	if s.auth == nil { return nil, errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return nil, err }
	if s.runtime == nil || s.runtime.ReportRepository() == nil { return nil, errors.New("report catalog is unavailable") }
	canManage := false
	for _, role := range user.Roles {
		if strings.EqualFold(role.Name, "Administrator") || strings.EqualFold(role.Name, "System Manager") { canManage = true }
	}
	return s.runtime.ReportRepository().List(ctx, strconv.Itoa(user.ID), canManage)
}

func (s *Service) SaveReport(ctx context.Context, token string, definition platformreports.Definition) (platformreports.Definition, error) {
	if s.auth == nil { return platformreports.Definition{}, errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return platformreports.Definition{}, err }
	if s.runtime == nil || s.runtime.ReportRepository() == nil { return platformreports.Definition{}, errors.New("report catalog is unavailable") }
	roles := make([]string, 0, len(user.Roles))
	canManage := false
	for _, role := range user.Roles {
		roles = append(roles, role.Name)
		if strings.EqualFold(role.Name, "Administrator") || strings.EqualFold(role.Name, "System Manager") { canManage = true }
	}
	if err := s.runtime.ValidateQuery(ctx, platformruntime.Request{Resource:definition.DocType, Method:definition.DocType+".query", Roles:roles}, definition.Query); err != nil {
		return platformreports.Definition{}, err
	}
	return s.runtime.ReportRepository().Save(ctx, strconv.Itoa(user.ID), definition, canManage)
}

func (s *Service) DeleteReport(ctx context.Context, token, name string) error {
	if s.auth == nil { return errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return err }
	if s.runtime == nil || s.runtime.ReportRepository() == nil { return errors.New("report catalog is unavailable") }
	canManage := false
	for _, role := range user.Roles {
		if strings.EqualFold(role.Name, "Administrator") || strings.EqualFold(role.Name, "System Manager") { canManage = true }
	}
	return s.runtime.ReportRepository().Delete(ctx, name, strconv.Itoa(user.ID), canManage)
}

type ReportCSVExport struct {
	CSV string `json:"csv"`
	Truncated bool `json:"truncated"`
}

func (s *Service) ExportReportCSV(ctx context.Context, token, doctype string, request platformquery.Request) (ReportCSVExport, error) {
	if s.auth == nil { return ReportCSVExport{}, errors.New("authentication service is required") }
	user, err := s.auth.Authenticate(ctx, token)
	if err != nil { return ReportCSVExport{}, err }
	if s.runtime == nil { return ReportCSVExport{}, errors.New("runtime is required") }
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles { roles = append(roles, role.Name) }
	content, truncated, err := s.runtime.ExportCSV(ctx, platformruntime.Request{
		Resource: doctype, Method: doctype + ".query", Roles: roles,
	}, request)
	if err != nil { return ReportCSVExport{}, err }
	return ReportCSVExport{CSV: content, Truncated: truncated}, nil
}
