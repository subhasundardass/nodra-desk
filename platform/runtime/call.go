package runtime

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/platform/diagnostics"
	"github.com/incurl/nodra-desk/platform/documents"

	"github.com/incurl/nodra-desk/platform/methods"
)

// Call executes a registered method while accepting canonical qualified names
// and legacy operation-only registrations. Standard operations on published
// DocTypes can also be resolved directly from the current metadata snapshot.
func (r *Runtime) Call(ctx context.Context, request Request) (result any, callErr error) {
	defer func() { if callErr != nil { callErr = diagnostics.Capture(callErr) } }()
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

	if !ok && request.Resource != "" && isLinkSearchOperation(request.Method, request.Resource) && r.metadata != nil {
		if published, err := r.metadata.GetPublished(request.Resource); err == nil &&
			!published.Definition.IsChild && !published.Definition.IsVirtual && !published.Definition.IsSingle {
			resource := request.Resource
			method = methods.Method{
				Name:     QualifiedMethod(resource, "search_link_options"),
				Resource: resource,
				Action:   "read",
				Handler: func(ctx context.Context, call methods.Call) (any, error) {
					query, _ := call.Values["query"].(string)
					limit := 20
					if value, exists := call.Values["limit"]; exists {
						parsed, err := strconv.Atoi(fmt.Sprint(value))
						if err != nil {
							return nil, ErrInvalidRequest
						}
						limit = parsed
					}
					return r.SearchLinks(ctx, Request{Resource: resource, Roles: call.Roles, rolePermissions: call.RolePermissions, ActorID: call.ActorID}, query, limit)
				},
			}
			ok = true
		}
	}
	if !ok && request.Resource != "" && isDocumentListOperation(request.Method, request.Resource) && r.metadata != nil {
		if published, err := r.metadata.GetPublished(request.Resource); err == nil &&
			!published.Definition.IsChild && !published.Definition.IsVirtual {
			resource := request.Resource
			method = methods.Method{
				Name:     QualifiedMethod(resource, "get_list"),
				Resource: resource,
				Action:   "read",
				Handler: func(ctx context.Context, call methods.Call) (any, error) {
					options, err := documentListOptions(call.Values)
					if err != nil {
						return nil, err
					}
					return r.List(ctx, Request{
						Resource: resource,
						Method:   QualifiedMethod(resource, "get"),
						Roles:    call.Roles,
						rolePermissions: call.RolePermissions,
						ActorID:  call.ActorID,
					}, options)
				},
			}
			ok = true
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

	// Built-in lifecycle dispatch is reserved for published DocTypes. A
	// registered application method on an ordinary resource must not be
	// mistaken for a DocType operation merely because its name ends in .get,
	// .create, or another standard operation.
	metadataResource := false
	if r.metadata != nil {
		if published, err := r.metadata.GetPublished(request.Resource); err == nil {
			metadataResource = !published.Definition.IsChild && !published.Definition.IsVirtual
		}
	}
	if metadataResource && method.Handler == nil && method.Action == "" &&
		isStandardMetadataOperation(method.Name, request.Resource) {
		switch method.Name[strings.LastIndex(method.Name, ".")+1:] {
		case "get":
			return r.Get(ctx, request)
		case "create":
			result, err := r.CreateWithResult(ctx, request)
			if err == nil { r.recordAudit(ctx, request, "create", fmt.Sprint(result)) }
			return result, err
		case "update":
			err := r.Update(ctx, request)
			if err == nil { r.recordAudit(ctx, request, "update", request.Document) }
			return nil, err
		case "delete":
			err := r.Delete(ctx, request)
			if err == nil { r.recordAudit(ctx, request, "delete", request.Document) }
			return nil, err
		case "submit":
			err := r.Submit(ctx, request)
			if err == nil { r.recordAudit(ctx, request, "submit", request.Document) }
			return nil, err
		case "cancel":
			err := r.Cancel(ctx, request)
			if err == nil { r.recordAudit(ctx, request, "cancel", request.Document) }
			return nil, err
		}
	}

	if method.Handler == nil {
		return nil, errors.New("method handler is not registered")
	}

	authMethod := request.Resource == "Auth"
	if method.Authenticated || authMethod {
		if r.resources == nil {
			return nil, ErrResourceNotRegistered
		}
		resource, registered := r.resources.Get(request.Resource)
		if !registered {
			return nil, ErrResourceNotRegistered
		}
		allowed := false
		for _, registeredMethod := range resource.Methods {
			if registeredMethod == method.Name {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, ErrInvalidRequest
		}
	}
	if method.Public && method.Authenticated {
		return nil, ErrInvalidRequest
	}
	if method.Public && (!authMethod || method.Name != "Auth.login") {
		return nil, ErrInvalidRequest
	}
	if authMethod && method.Name == "Auth.login" && !method.Public {
		return nil, ErrInvalidRequest
	}
	if authMethod && method.Name != "Auth.login" && !method.Authenticated {
		return nil, ErrInvalidRequest
	}

	if method.Authenticated {
		if r.auth == nil {
			return nil, errors.New("authentication service is not configured")
		}
		user, err := r.auth.Authenticate(ctx, request.SessionToken)
		if err != nil {
			return nil, err
		}
		request.ActorID = user.ID
		request.Roles = make([]string, 0, len(user.Roles))
		request.rolePermissions = make(map[string][]string, len(user.Roles))
		for _, role := range user.Roles {
			request.Roles = append(request.Roles, role.Name)
			request.rolePermissions[role.Name] = append([]string(nil), role.Permissions...)
		}
		// Authentication establishes identity; Action additionally enforces
		// the resource permission declared by an authenticated method.
		if err := r.authorizeAuthenticatedMethod(request, method); err != nil {
			return nil, err
		}
	} else if !method.Public {
		if method.Action == "" {
			return nil, errors.New("method action is required")
		}
		if err := r.Validate(request, method.Action); err != nil {
			return nil, err
		}
	}

	roles := request.Roles
	if len(roles) == 0 && request.Role != "" {
		roles = []string{request.Role}
	}
	if method.RequiredRole != "" {
		required := false
		for _, role := range roles {
			if strings.TrimSpace(role) == method.RequiredRole {
				required = true
				break
			}
		}
		if !required {
			return nil, ErrPermissionDenied
		}
	}
	sessionToken := ""
	if authMethod {
		sessionToken = request.SessionToken
	}
	result, handlerErr := method.Handler(ctx, methods.Call{
		SessionToken: sessionToken,
		Resource:     request.Resource,
		Method:       request.Method,
		Roles:        roles,
		RolePermissions: request.rolePermissions,
		ActorID:      request.ActorID,
		Document:     request.Document,
		Values:       request.Values,
	})
	if handlerErr == nil && !method.Public {
		action := method.Action
		if action == "" { action = method.Name[strings.LastIndex(method.Name, ".")+1:] }
		r.recordAudit(ctx, request, action, request.Document)
	}
	return result, handlerErr
}

func isDocumentListOperation(methodName, resourceName string) bool {
	return methodName == "get_list" || methodName == QualifiedMethod(resourceName, "get_list")
}

func documentListOptions(values map[string]any) (documents.ListOptions, error) {
	options := documents.ListOptions{Limit: 20, Offset: 0, SortBy: "name", SortOrder: "asc", Filters: map[string]string{}}
	if values == nil {
		return options, nil
	}
	if value, ok := values["search"]; ok {
		options.Search = strings.TrimSpace(fmt.Sprint(value))
	}
	if len(options.Search) > 100 {
		return documents.ListOptions{}, ErrInvalidRequest
	}
	if value, ok := values["sort_by"]; ok {
		options.SortBy = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, ok := values["sortBy"]; ok {
		options.SortBy = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, ok := values["sort_order"]; ok {
		options.SortOrder = strings.TrimSpace(fmt.Sprint(value))
	}
	if value, ok := values["sortOrder"]; ok {
		options.SortOrder = strings.TrimSpace(fmt.Sprint(value))
	}
	for key, target := range map[string]*int{"limit": &options.Limit, "offset": &options.Offset} {
		if value, ok := values[key]; ok {
			parsed, err := strconv.Atoi(fmt.Sprint(value))
			if err != nil {
				return documents.ListOptions{}, ErrInvalidRequest
			}
			*target = parsed
		}
	}
	if raw, ok := values["filters"]; ok && raw != nil {
		filters, valid := raw.(map[string]any)
		if !valid {
			return documents.ListOptions{}, ErrInvalidRequest
		}
		for key, value := range filters {
			if _, ok := value.(string); !ok {
				return documents.ListOptions{}, ErrInvalidRequest
			}
			options.Filters[key] = value.(string)
		}
	}
	return options, nil
}

func isLinkSearchOperation(methodName, resourceName string) bool {
	return methodName == "search_link_options" || methodName == QualifiedMethod(resourceName, "search_link_options")
}


// authorizeAuthenticatedMethod applies the permission action declared by an
// authenticated method after the runtime has populated trusted actor roles.
func (r *Runtime) authorizeAuthenticatedMethod(request Request, method methods.Method) error {
	if method.Action == "" {
		return nil
	}
	return r.Validate(request, method.Action)
}
