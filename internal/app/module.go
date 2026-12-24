package app

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/infrastructure/database"

	platformdocuments "github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/hooks"
	platformmetadata "github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

type Module interface {
	Name() string
	Register(*ModuleContext) error
}

type ModuleInitializer interface {
	Initialize(context.Context) error
}

type ModuleShutdowner interface {
	Shutdown(context.Context) error
}

type ModuleContext struct {
	Database  *database.Database
	Metadata  *platformmetadata.Service
	Documents *platformdocuments.Service
	Resources *registry.Registry
	Methods   *methods.Registry
	Hooks     *hooks.Registry

	lifecycle *moduleLifecycle
}

type moduleLifecycle struct{ initialized []Module }

func (l *moduleLifecycle) Shutdown(ctx context.Context) error {
	if l == nil {
		return nil
	}
	var result error
	for i := len(l.initialized) - 1; i >= 0; i-- {
		if shutdowner, ok := l.initialized[i].(ModuleShutdowner); ok {
			if err := shutdowner.Shutdown(ctx); err != nil {
				result = errors.Join(result, fmt.Errorf("shutdown application module %q: %w", l.initialized[i].Name(), err))
			}
		}
	}
	l.initialized = nil
	return result
}

func registerModules(startup context.Context, ctx *ModuleContext, modules ...Module) error {
	if ctx == nil {
		return fmt.Errorf("module context is required")
	}
	if startup == nil {
		startup = context.Background()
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
	}
	for _, module := range modules {
		if err := module.Register(ctx); err != nil {
			return fmt.Errorf("register application module %q: %w", module.Name(), err)
		}
	}
	lifecycle := &moduleLifecycle{}
	for _, module := range modules {
		initializer, ok := module.(ModuleInitializer)
		if !ok {
			continue
		}
		if err := initializer.Initialize(startup); err != nil {
			rollbackErr := lifecycle.Shutdown(context.Background())
			return errors.Join(fmt.Errorf("initialize application module %q: %w", module.Name(), err), rollbackErr)
		}
		lifecycle.initialized = append(lifecycle.initialized, module)
	}
	ctx.lifecycle = lifecycle
	return nil
}
