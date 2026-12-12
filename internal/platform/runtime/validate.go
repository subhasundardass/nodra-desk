package runtime

import (
	"errors"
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
	role := strings.TrimSpace(request.Role)
	action = strings.TrimSpace(action)

	if resourceName == "" {
		return errors.New("resource is required")
	}

	if methodName == "" {
		return errors.New("method is required")
	}

	if role == "" {
		return errors.New("role is required")
	}

	if action == "" {
		return errors.New("action is required")
	}

	resource, ok := r.resources.Get(resourceName)
	if !ok {
		return errors.New("resource is not registered")
	}

	method, ok := r.methods.Get(methodName)
	if !ok {
		return errors.New("method is not registered")
	}

	if method.Resource != resource.Name {
		return errors.New("method does not belong to resource")
	}

	allowed := false
	for _, registeredMethod := range resource.Methods {
		if registeredMethod == methodName {
			allowed = true
			break
		}
	}

	if !allowed {
		return errors.New("method is not allowed for resource")
	}

	if !r.authorize(role, resourceName, action) {
		return errors.New("permission denied")
	}

	return nil
}
