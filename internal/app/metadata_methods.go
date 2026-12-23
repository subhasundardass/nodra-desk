package app

import (
	"context"
	"fmt"

	platformmetadata "github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func registerMetadataMethods(resources *registry.Registry, methodRegistry *methods.Registry, service *platformmetadata.Service) error {
	if resources == nil || methodRegistry == nil || service == nil {
		return fmt.Errorf("metadata method dependencies are required")
	}

	names := []string{
		"Meta.list",
		"Meta.list_catalog",
		"Meta.get",
		"Meta.publish",
		"Meta.validate",
		"Meta.plan_migration",
	}
	if err := resources.Register(registry.Resource{
		Name:        "Meta",
		Description: "Published DocType metadata and schema administration",
		Methods:     names,
	}); err != nil {
		return fmt.Errorf("register Meta resource: %w", err)
	}

	catalog := platformmetadata.NewCatalog("")
	register := func(name, description, requiredRole string, handler methods.Handler) error {
		return methodRegistry.Register(methods.Method{
			Name:          name,
			Resource:      "Meta",
			Description:   description,
			Authenticated: true,
			RequiredRole:  requiredRole,
			Handler:       handler,
		})
	}
	definitionFromCall := func(call methods.Call) (platformmetadata.Definition, error) {
		raw, ok := call.Values["definition"].(map[string]any)
		if !ok || raw == nil {
			return platformmetadata.Definition{}, fmt.Errorf("DocType definition is required")
		}
		return platformmetadata.FromJSONMap(raw)
	}

	if err := register("Meta.list", "List published DocTypes", "", func(_ context.Context, _ methods.Call) (any, error) {
		return service.ListPublished(), nil
	}); err != nil {
		return err
	}
	if err := register("Meta.list_catalog", "List project DocType catalog entries", "", func(ctx context.Context, _ methods.Call) (any, error) {
		return catalog.List(ctx, service.ListPublished())
	}); err != nil {
		return err
	}
	if err := register("Meta.get", "Get a published DocType definition", "", func(_ context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		if name == "" {
			return nil, fmt.Errorf("DocType name is required")
		}
		return service.GetPublished(name)
	}); err != nil {
		return err
	}
	if err := register("Meta.publish", "Publish a DocType definition", "Administrator", func(ctx context.Context, call methods.Call) (any, error) {
		definition, err := definitionFromCall(call)
		if err != nil {
			return nil, err
		}
		if _, err := service.Validate(definition); err != nil {
			return nil, fmt.Errorf("%w: %v", platformruntime.ErrValidation, err)
		}
		return service.Publish(ctx, definition)
	}); err != nil {
		return err
	}
	if err := register("Meta.validate", "Validate a DocType definition", "Administrator", func(_ context.Context, call methods.Call) (any, error) {
		definition, err := definitionFromCall(call)
		if err != nil {
			return nil, err
		}
		validated, err := service.Validate(definition)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", platformruntime.ErrValidation, err)
		}
		return map[string]any{"valid": true, "definition": validated}, nil
	}); err != nil {
		return err
	}
	if err := register("Meta.plan_migration", "Plan a DocType schema migration", "Administrator", func(ctx context.Context, call methods.Call) (any, error) {
		name, _ := call.Values["name"].(string)
		definition, err := definitionFromCall(call)
		if err != nil {
			return nil, err
		}
		if definition.Name != name {
			return nil, fmt.Errorf("%w: path name must match definition name", platformruntime.ErrInvalidRequest)
		}
		if _, err := service.Validate(definition); err != nil {
			return nil, fmt.Errorf("%w: %v", platformruntime.ErrValidation, err)
		}
		return service.Plan(ctx, definition)
	}); err != nil {
		return err
	}

	return nil
}
