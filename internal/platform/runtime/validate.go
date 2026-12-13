package runtime

import (
	"errors"
	"fmt"
	"strings"
)

// Validate checks whether a request is registered and authorized.

func (r *Runtime) Validate(request Request, action string) error {
	if r == nil {
		return errors.New("runtime is required")
	}

	if r.resources == nil {
		return errors.New("runtime resource registry is required")
	}

	if r.methods == nil {
		return errors.New("runtime method registry is required")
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

	// Retain compatibility with existing single-role callers.
	if len(roles) == 0 && strings.TrimSpace(request.Role) != "" {
		roles = []string{request.Role}
	}

	if len(roles) == 0 {
		return fmt.Errorf("%w: role is required", ErrInvalidRequest)
	}

	resource, ok := r.resources.Get(resourceName)
	if !ok {
		return ErrResourceNotRegistered
	}

	method, ok := r.methods.Get(methodName)
	if !ok {
		return ErrMethodNotRegistered
	}

	if method.Resource != resource.Name {
		return fmt.Errorf("%w: method does not belong to resource", ErrInvalidRequest)
	}

	allowedMethod := false
	for _, registeredMethod := range resource.Methods {
		if registeredMethod == methodName {
			allowedMethod = true
			break
		}
	}

	if !allowedMethod {
		return fmt.Errorf("%w: method is not allowed for resource", ErrInvalidRequest)
	}

	// A permission granted by any assigned role is sufficient.
	for _, role := range roles {
		role = strings.TrimSpace(role)
		if role == "" {
			continue
		}

		if r.authorize(role, resourceName, action) {
			return nil
		}
	}

	return ErrPermissionDenied
}
