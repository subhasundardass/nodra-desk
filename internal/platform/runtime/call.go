package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/methods"
)

// Call executes a registered method while accepting canonical qualified names
// and legacy operation-only registrations. Standard operations on published
// DocTypes can also be resolved directly from the current metadata snapshot.
func (r *Runtime) Call(ctx context.Context, request Request) (any, error) {
	if r == nil {
		return nil, errors.New("runtime is required")
	}

	request.Resource = strings.TrimSpace(request.Resource)
	request.Method = strings.TrimSpace(request.Method)
	if request.Method == "" {
		return nil, ErrInvalidRequest
	}

	var method methods.Method
	ok := false
	if r.methods != nil {
		method, ok = r.methods.Get(request.Method)
	}
	if !ok {
		if strings.Contains(request.Method, ".") {
			operation := request.Method[strings.LastIndex(request.Method, ".")+1:]
			if r.methods != nil {
				method, ok = r.methods.Get(operation)
			}
		} else if r.methods != nil {
			method, ok = r.methods.Get(QualifiedMethod(request.Resource, request.Method))
			if !ok {
				method, ok = r.methods.Get(request.Method)
			}
		}
	}

	if !ok && r.metadata != nil && request.Resource != "" && isStandardMetadataOperation(request.Method, request.Resource) {
		if _, err := r.metadata.GetPublished(request.Resource); err == nil {
			operation := request.Method
			if strings.HasPrefix(operation, request.Resource+".") {
				operation = strings.TrimPrefix(operation, request.Resource+".")
			}
			method = methods.Method{
				Name:     QualifiedMethod(request.Resource, operation),
				Resource: request.Resource,
			}
			ok = true
		}
	}
	if !ok {
		return nil, ErrMethodNotRegistered
	}

	if request.Resource == "" {
		request.Resource = method.Resource
	}
	if request.Resource != method.Resource {
		return nil, ErrInvalidRequest
	}
	request.Method = method.Name

	// Only metadata-resolved standard operations use the built-in document
	// lifecycle. A registered application handler always takes precedence,
	// including when its qualified name ends in a standard operation.
	if method.Handler == nil && method.Action == "" &&
		r.metadata != nil && isStandardMetadataOperation(method.Name, request.Resource) {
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
	}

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
