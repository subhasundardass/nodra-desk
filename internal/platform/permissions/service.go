package permissions

import (
	"context"
	"errors"
	"strings"
)

// Service evaluates DocType and workflow permissions for application operations.
type Service struct {
	permissions []Permission
	repository *SQLRepository
}

func NewService(records []Permission) *Service {
	return &Service{permissions: append([]Permission(nil), records...)}
}

func NewSQLService(repository *SQLRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) RoleExists(ctx context.Context, role string) bool {
	return s != nil && s.repository != nil && s.repository.RoleExists(ctx, role)
}

func (s *Service) Can(role, resource, action string) bool {
	if s == nil { return false }
	role, resource, action = strings.TrimSpace(role), strings.TrimSpace(resource), strings.TrimSpace(action)
	if role == "" || resource == "" || action == "" { return false }
	if s.repository != nil { return s.repository.Can(context.Background(), role, resource, action) }
	for _, p := range s.permissions {
		if p.Role != role || p.Resource != resource { continue }
		switch action {
		case "read": return p.Read
		case "create": return p.Create
		case "update", "write": return p.Update
		case "delete": return p.Delete
		case "submit": return p.Submit
		case "cancel": return p.Cancel
		default: return false
		}
	}
	return false
}

func (s *Service) CanTransition(role, doctype, transition string) bool {
	if s == nil || s.repository == nil { return false }
	return s.repository.CanTransition(context.Background(), role, doctype, transition)
}

func (s *Service) RolePermissions(ctx context.Context, role string) ([]RolePermission, error) {
	if s == nil || s.repository == nil { return nil, nil }
	return s.repository.ListRolePermissions(ctx, role)
}

func (s *Service) SaveRolePermissions(ctx context.Context, role string, records []RolePermission) error {
	if s == nil || s.repository == nil { return errors.New("database-backed permission service is required") }
	return s.repository.ReplaceRolePermissions(ctx, role, records)
}

func (s *Service) WorkflowPermissions(ctx context.Context, doctype string) ([]WorkflowPermission, error) {
	if s == nil || s.repository == nil { return nil, nil }
	return s.repository.ListWorkflowPermissions(ctx, doctype)
}

func (s *Service) SaveWorkflowPermissions(ctx context.Context, doctype string, records []WorkflowPermission) error {
	if s == nil || s.repository == nil { return errors.New("database-backed permission service is required") }
	return s.repository.ReplaceWorkflowPermissions(ctx, doctype, records)
}
