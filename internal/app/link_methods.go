package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func registerLinkMethods(resources *registry.Registry, methodRegistry *methods.Registry, runtime *platformruntime.Runtime) error {
	if resources == nil || methodRegistry == nil || runtime == nil {
		return fmt.Errorf("link method dependencies are required")
	}
	if err := resources.Register(registry.Resource{Name: "Link", Description: "Permission-aware linked document search", Methods: []string{"Link.search_options"}}); err != nil {
		return fmt.Errorf("register Link resource: %w", err)
	}
	return methodRegistry.Register(methods.Method{
		Name: "Link.search_options", Resource: "Link", Description: "Search linked document options", Authenticated: true,
		Handler: func(ctx context.Context, call methods.Call) (any, error) {
			doctype, _ := call.Values["doctype"].(string)
			query, _ := call.Values["query"].(string)
			doctype = strings.TrimSpace(doctype)
			if doctype == "" {
				return nil, platformruntime.ErrInvalidRequest
			}
			limit := 20
			if raw, ok := call.Values["limit"]; ok {
				switch value := raw.(type) {
				case int:
					limit = value
				case int64:
					limit = int(value)
				case float64:
					if value != float64(int(value)) {
						return nil, platformruntime.ErrInvalidRequest
					}
					limit = int(value)
				case string:
					parsed, err := strconv.Atoi(value)
					if err != nil {
						return nil, platformruntime.ErrInvalidRequest
					}
					limit = parsed
				default:
					return nil, platformruntime.ErrInvalidRequest
				}
			}
			return runtime.SearchLinks(ctx, platformruntime.Request{Resource: doctype, Roles: call.Roles, ActorID: call.ActorID}, query, limit)
		},
	})
}
