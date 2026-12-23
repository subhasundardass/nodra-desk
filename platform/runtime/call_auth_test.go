package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
)

func authTestRuntime(t *testing.T, registered methods.Method) *Runtime {
	t.Helper()
	resources := registry.NewRegistry()
	if err := resources.Register(registry.Resource{Name: "Auth", Methods: []string{registered.Name}}); err != nil {
		t.Fatal(err)
	}
	methodRegistry := methods.NewRegistry()
	if err := methodRegistry.Register(registered); err != nil {
		t.Fatal(err)
	}
	return New(resources, methodRegistry, nil, nil, nil, nil)
}

func TestCallAllowsOnlyExplicitPublicAuthLogin(t *testing.T) {
	called := false
	runtime := authTestRuntime(t, methods.Method{
		Name: "Auth.login", Resource: "Auth", Public: true,
		Handler: func(context.Context, methods.Call) (any, error) {
			called = true
			return "session", nil
		},
	})

	result, err := runtime.Call(context.Background(), Request{Resource: "Auth", Method: "Auth.login"})
	if err != nil {
		t.Fatalf("Call(Auth.login) error = %v", err)
	}
	if result != "session" || !called {
		t.Fatalf("Call(Auth.login) = %v, called = %v; want session and true", result, called)
	}
}

func TestCallRejectsOtherPublicAuthMethods(t *testing.T) {
	runtime := authTestRuntime(t, methods.Method{
		Name: "Auth.elevate", Resource: "Auth", Public: true,
		Handler: func(context.Context, methods.Call) (any, error) { return nil, nil },
	})

	_, err := runtime.Call(context.Background(), Request{Resource: "Auth", Method: "Auth.elevate"})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Call(Auth.elevate) error = %v; want ErrInvalidRequest", err)
	}
}

func TestCallRejectsAuthLoginUnlessExplicitlyPublic(t *testing.T) {
	runtime := authTestRuntime(t, methods.Method{
		Name: "Auth.login", Resource: "Auth",
		Handler: func(context.Context, methods.Call) (any, error) { return nil, nil },
	})

	_, err := runtime.Call(context.Background(), Request{Resource: "Auth", Method: "Auth.login"})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Call(Auth.login) error = %v; want ErrInvalidRequest", err)
	}
}

func TestCallRequiresSessionForProtectedAuthMethods(t *testing.T) {
	runtime := authTestRuntime(t, methods.Method{
		Name: "Auth.me", Resource: "Auth", Authenticated: true,
		Handler: func(context.Context, methods.Call) (any, error) { return nil, nil },
	})

	_, err := runtime.Call(context.Background(), Request{Resource: "Auth", Method: "Auth.me"})
	if err == nil || err.Error() != "authentication service is not configured" {
		t.Fatalf("Call(Auth.me) error = %v; want authentication service configuration error", err)
	}
}

func TestCallRejectsUnclassifiedAuthMethods(t *testing.T) {
	runtime := authTestRuntime(t, methods.Method{
		Name: "Auth.custom", Resource: "Auth",
		Handler: func(context.Context, methods.Call) (any, error) { return nil, nil },
	})

	_, err := runtime.Call(context.Background(), Request{Resource: "Auth", Method: "Auth.custom"})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Call(Auth.custom) error = %v; want ErrInvalidRequest", err)
	}
}
