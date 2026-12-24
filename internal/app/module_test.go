package app

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/incurl/nodra-desk/platform/hooks"
	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

type testModule struct {
	name       string
	register   func(*ModuleContext) error
	initialize func(context.Context) error
	shutdown   func(context.Context) error
}

func (m testModule) Name() string { return m.name }
func (m testModule) Register(ctx *ModuleContext) error {
	if m.register != nil {
		return m.register(ctx)
	}
	return nil
}
func (m testModule) Initialize(ctx context.Context) error {
	if m.initialize != nil {
		return m.initialize(ctx)
	}
	return nil
}
func (m testModule) Shutdown(ctx context.Context) error {
	if m.shutdown != nil {
		return m.shutdown(ctx)
	}
	return nil
}

func testModuleContext() *ModuleContext {
	return &ModuleContext{Resources: registry.NewRegistry(), Methods: methods.NewRegistry(), Hooks: hooks.NewRegistry()}
}

func TestRegisterModulesContributesSharedRegistries(t *testing.T) {
	ctx := testModuleContext()
	handler := func(_ context.Context, _ methods.Call) (any, error) { return "ok", nil }
	module := testModule{name: "sales", register: func(ctx *ModuleContext) error {
		if err := ctx.Resources.Register(registry.Resource{Name: "Sales Invoice", Methods: []string{"Sales Invoice.recalculate"}}); err != nil {
			return err
		}
		if err := ctx.Methods.Register(methods.Method{Name: "Sales Invoice.recalculate", Resource: "Sales Invoice", Action: "update", Handler: handler}); err != nil {
			return err
		}
		return ctx.Hooks.Register("before_create", func(any) error { return nil })
	}}
	if err := registerModules(context.Background(), ctx, module); err != nil {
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
	module := testModule{name: "sales"}
	if err := registerModules(context.Background(), testModuleContext(), module, module); err == nil {
		t.Fatal("expected duplicate module error")
	}
}

func TestRegisterModulesWrapsModuleErrors(t *testing.T) {
	want := errors.New("invalid module setup")
	err := registerModules(context.Background(), &ModuleContext{}, testModule{name: "broken", register: func(*ModuleContext) error { return want }})
	if !errors.Is(err, want) {
		t.Fatalf("expected wrapped module error, got %v", err)
	}
}

func TestModuleLifecycleInitializesAfterRegistrationAndShutsDownInReverse(t *testing.T) {
	var events []string
	first := testModule{name: "first",
		register:   func(*ModuleContext) error { events = append(events, "register:first"); return nil },
		initialize: func(context.Context) error { events = append(events, "init:first"); return nil },
		shutdown:   func(context.Context) error { events = append(events, "stop:first"); return nil }}
	second := testModule{name: "second",
		register:   func(*ModuleContext) error { events = append(events, "register:second"); return nil },
		initialize: func(context.Context) error { events = append(events, "init:second"); return nil },
		shutdown:   func(context.Context) error { events = append(events, "stop:second"); return nil }}
	ctx := testModuleContext()
	if err := registerModules(context.Background(), ctx, first, second); err != nil {
		t.Fatal(err)
	}
	if err := ctx.lifecycle.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"register:first", "register:second", "init:first", "init:second", "stop:second", "stop:first"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("unexpected lifecycle order: %v", events)
	}
}

func TestModuleInitializationFailureRollsBackInitializedModules(t *testing.T) {
	wantErr := errors.New("startup failed")
	var stopped []string
	first := testModule{name: "first", initialize: func(context.Context) error { return nil }, shutdown: func(context.Context) error { stopped = append(stopped, "first"); return nil }}
	second := testModule{name: "second", initialize: func(context.Context) error { return wantErr }, shutdown: func(context.Context) error { stopped = append(stopped, "second"); return nil }}
	err := registerModules(context.Background(), testModuleContext(), first, second)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected initialization error, got %v", err)
	}
	if !reflect.DeepEqual(stopped, []string{"first"}) {
		t.Fatalf("unexpected rollback order: %v", stopped)
	}
}
