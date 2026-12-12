package permissions

import "strings"

// Service evaluates permissions for application operations.
type Service struct {
	permissions []Permission
}

// NewService creates a permission service.
func NewService(permissions []Permission) *Service {
	return &Service{
		permissions: append([]Permission(nil), permissions...),
	}
}

// Can checks whether a role can perform an operation on a resource.
func (s *Service) Can(role, resource, action string) bool {
	if s == nil {
		return false
	}

	role = strings.TrimSpace(role)
	resource = strings.TrimSpace(resource)
	action = strings.TrimSpace(action)

	if role == "" || resource == "" || action == "" {
		return false
	}

	for _, permission := range s.permissions {
		if permission.Role != role || permission.Resource != resource {
			continue
		}

		switch action {
		case "read":
			return permission.Read
		case "create":
			return permission.Create
		case "update":
			return permission.Update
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
