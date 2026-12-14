package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/methods"
)

// Call executes a registered method. Method names are always resolved using
// the canonical <Resource>.<operation> registry key.
func (r *Runtime) Call(
	ctx context.Context,
	request Request,
) (any, error) {
	if r == nil {
		return nil, errors.New("runtime is required")
	}

	if r.methods == nil {
		return nil, errors.New("runtime method registry is required")
	}

	request.Resource = strings.TrimSpace(request.Resource)
	request.Method = strings.TrimSpace(request.Method)
	if request.Method != "" && !strings.Contains(request.Method, ".") {
		request.Method = QualifiedMethod(request.Resource, request.Method)
	}

	method, ok := r.methods.Get(request.Method)
	if !ok {
		return nil, ErrMethodNotRegistered
	}

	if request.Resource == "" {
		request.Resource = method.Resource
	} else if request.Resource != method.Resource {
		return nil, ErrInvalidRequest
	}

	// Standard document operations use the existing runtime methods.
	switch method.Name[strings.LastIndex(method.Name, ".")+1:] {
	case "get":
		return r.Get(ctx, request)

	case "create":
		return nil, r.Create(ctx, request)

	case "update":
		return nil, r.Update(ctx, request)

	case "delete":
		return nil, r.Delete(ctx, request)

	case "submit":
		return nil, r.Submit(ctx, request)

	case "cancel":
		return nil, r.Cancel(ctx, request)
	}

	// Application-defined methods use their registered handler.
	if method.Handler == nil {
		return nil, errors.New("method handler is not registered")
	}

	if method.Action == "" {
		return nil, errors.New("method action is required")
	}

	if err := r.Validate(request, method.Action); err != nil {
		return nil, err
	}

	roles := request.Roles
	if len(roles) == 0 && request.Role != "" {
		roles = []string{request.Role}
	}

	return method.Handler(ctx, methods.Call{
		Resource: request.Resource,
		Method:   request.Method,
		Roles:    roles,
		Document: request.Document,
		Values:   request.Values,
	})
}
