package runtime

import (
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
)

// Validate checks whether a request is registered and authorized.
func (r *Runtime) Validate(request Request, action string) error {
	if r == nil {
		return errors.New("runtime is required")
	}

	resourceName := strings.TrimSpace(request.Resource)
	methodName := strings.TrimSpace(request.Method)
	action = strings.TrimSpace(action)
	if resourceName == "" {
		return fmt.Errorf("%w: resource is required", ErrInvalidRequest)
	}
	if methodName == "" {
		return fmt.Errorf("%w: method is required", ErrInvalidRequest)
	}
	if action == "" {
		return fmt.Errorf("%w: action is required", ErrInvalidRequest)
	}

	roles := request.Roles
	if len(roles) == 0 && strings.TrimSpace(request.Role) != "" {
		roles = []string{request.Role}
	}
	if len(roles) == 0 {
		return fmt.Errorf("%w: role is required", ErrInvalidRequest)
	}

	// Published DocTypes are resolved from the live metadata snapshot. This
	// avoids mutating registries that may also contain application-owned items.
	metadataResource := false
	if r.metadata != nil {
		published, err := r.metadata.GetPublished(resourceName)
		if err == nil {
			metadataResource = !published.Definition.IsChild && !published.Definition.IsVirtual
		} else if !errors.Is(err, metadata.ErrNotFound) {
			return fmt.Errorf("resolve published DocType: %w", err)
		}
	}

	var resourceMethods []string
	resourceRegistered := false
	if r.resources != nil {
		resource, ok := r.resources.Get(resourceName)
		if ok {
			resourceRegistered = true
			resourceMethods = resource.Methods
		}
	}
	if !resourceRegistered && !metadataResource {
		return ErrResourceNotRegistered
	}

	var method methods.Method
	methodRegistered := false
	if r.methods != nil {
		method, methodRegistered = r.methods.Get(methodName)
	}
	metadataOperation := metadataResource && (isStandardMetadataOperation(methodName, resourceName) || isLinkSearchOperation(methodName, resourceName))
	if !methodRegistered && metadataOperation {
		method = methods.Method{Name: methodName, Resource: resourceName}
		methodRegistered = true
	}
	if !methodRegistered {
		return ErrMethodNotRegistered
	}
	if method.Resource != resourceName {
		return fmt.Errorf("%w: method does not belong to resource", ErrInvalidRequest)
	}

	allowedMethod := metadataOperation
	if !allowedMethod && metadataResource && methodRegistered {
		// Module methods may extend a published DocType without registering a
		// duplicate resource entry. The method's Resource field is authoritative.
		allowedMethod = true
	}
	if !allowedMethod {
		for _, registeredMethod := range resourceMethods {
			if registeredMethod == methodName {
				allowedMethod = true
				break
			}
		}
	}
	if !allowedMethod {
		return fmt.Errorf("%w: method is not allowed for resource", ErrInvalidRequest)
	}

	// A permission granted by any assigned role is sufficient.
	for _, role := range roles {
		role = strings.TrimSpace(role)
		if role != "" && (r.authorize(role, resourceName, action) || hasRoleGrant(request.RolePermissions[role], resourceName, action)) {
			return nil
		}
	}
	return ErrPermissionDenied
}

func isStandardMetadataOperation(methodName, resourceName string) bool {
	operation := methodName
	if strings.HasPrefix(methodName, resourceName+".") {
		operation = strings.TrimPrefix(methodName, resourceName+".")
	} else if strings.Contains(methodName, ".") {
		return false
	}
	switch operation {
	case "get", "get_list", "create", "update", "delete", "submit", "cancel":
		return true
	default:
		return false
	}
}


func hasRoleGrant(grants []string, resource, action string) bool {
	expected := strings.TrimSpace(resource) + ":" + strings.TrimSpace(action)
	if expected == ":" { return false }
	for _, grant := range grants {
		if strings.TrimSpace(grant) == expected { return true }
	}
	return false
}
