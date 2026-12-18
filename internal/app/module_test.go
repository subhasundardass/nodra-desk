package app

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/hooks"
	"github.com/incurl/nodra-desk/internal/platform/methods"
	"github.com/incurl/nodra-desk/internal/platform/registry"
)

type testModule struct {
	name     string
	register func(*ModuleContext) error
}

func (m testModule) Name() string { return m.name }

func (m testModule) Register(ctx *ModuleContext) error {
	if m.register != nil {
		return m.register(ctx)
	}
	return nil
}

func TestRegisterModulesContributesSharedRegistries(t *testing.T) {
	ctx := &ModuleContext{
		Resources: registry.NewRegistry(),
		Methods:   methods.NewRegistry(),
		Hooks:     hooks.NewRegistry(),
	}
	handler := func(_ context.Context, _ methods.Call) (any, error) { return "ok", nil }
	module := testModule{
		name: "sales",
		register: func(ctx *ModuleContext) error {
			if err := ctx.Resources.Register(registry.Resource{
				Name: "Sales Invoice", Methods: []string{"Sales Invoice.recalculate"},
			}); err != nil {
				return err
			}
			if err := ctx.Methods.Register(methods.Method{
				Name: "Sales Invoice.recalculate", Resource: "Sales Invoice",
				Action: "update", Handler: handler,
			}); err != nil {
				return err
			}
			return ctx.Hooks.Register("before_create", func(any) error { return nil })
		},
	}

	if err := registerModules(ctx, module); err != nil {
		t.Fatalf("register module: %v", err)
	}
	if _, ok := ctx.Resources.Get("Sales Invoice"); !ok {
		t.Fatal("module resource was not registered")
	}
	if method, ok := ctx.Methods.Get("Sales Invoice.recalculate"); !ok || method.Handler == nil {
		t.Fatal("module method handler was not registered")
	}
}

func TestRegisterModulesRejectsDuplicateNames(t *testing.T) {
	ctx := &ModuleContext{
		Resources: registry.NewRegistry(),
		Methods:   methods.NewRegistry(),
		Hooks:     hooks.NewRegistry(),
	}
	module := testModule{name: "sales"}
	if err := registerModules(ctx, module, module); err == nil {
		t.Fatal("expected duplicate module error")
	}
}

func TestRegisterModulesWrapsModuleErrors(t *testing.T) {
	want := errors.New("invalid module setup")
	err := registerModules(&ModuleContext{}, testModule{
		name:     "broken",
		register: func(*ModuleContext) error { return want },
	})
	if !errors.Is(err, want) {
		t.Fatalf("expected wrapped module error, got %v", err)
	}
}
