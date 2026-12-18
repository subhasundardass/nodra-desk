package app

import (
	"fmt"
	"strings"

	platformdocuments "github.com/incurl/nodra-desk/internal/platform/documents"
	"github.com/incurl/nodra-desk/internal/platform/hooks"
	platformmetadata "github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/registry"
)

// Module contributes application-specific resources, methods, and lifecycle hooks
// to the shared Nodra runtime. Modules are registered during application startup.
type Module interface {
	Name() string
	Register(*ModuleContext) error
}

// ModuleContext exposes shared platform services to an application module.
// Modules should register behavior here instead of creating parallel CRUD or
// transport-specific business logic.
type ModuleContext struct {
	Metadata  *platformmetadata.Service
	Documents *platformdocuments.Service
	Resources *registry.Registry
	Methods   *methods.Registry
	Hooks     *hooks.Registry
}

func registerModules(ctx *ModuleContext, modules ...Module) error {
	if ctx == nil {
		return fmt.Errorf("module context is required")
	}

	registered := make(map[string]struct{}, len(modules))
	for _, module := range modules {
		if module == nil {
			return fmt.Errorf("application module is nil")
		}

		name := strings.TrimSpace(module.Name())
		if name == "" {
			return fmt.Errorf("application module name is required")
		}
		if _, exists := registered[name]; exists {
			return fmt.Errorf("application module %q is registered more than once", name)
		}
		registered[name] = struct{}{}

		if err := module.Register(ctx); err != nil {
			return fmt.Errorf("register application module %q: %w", name, err)
		}
	}

	return nil
}
