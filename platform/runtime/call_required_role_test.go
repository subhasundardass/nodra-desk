package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/permissions"
	"github.com/incurl/nodra-desk/platform/registry"
)

func TestRuntimeCallEnforcesRequiredRole(t *testing.T) {
	resources := registry.NewRegistry()
	if err := resources.Register(registry.Resource{Name: "Meta", Methods: []string{"Meta.publish"}}); err != nil {
		t.Fatal(err)
	}
	methodRegistry := methods.NewRegistry()
	if err := methodRegistry.Register(methods.Method{
		Name: "Meta.publish", Resource: "Meta", Action: "read",
		RequiredRole: "Administrator",
		Handler:      func(context.Context, methods.Call) (any, error) { return "published", nil },
	}); err != nil {
		t.Fatal(err)
	}
	permissionService := permissions.NewService([]permissions.Permission{
		{Role: "Administrator", Resource: "Meta", Read: true},
		{Role: "System User", Resource: "Meta", Read: true},
	})
	runtime := New(resources, methodRegistry, nil, permissionService, nil, nil)

	_, err := runtime.Call(context.Background(), Request{
		Resource: "Meta", Method: "Meta.publish", Role: "System User",
	})
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("expected required-role denial, got %v", err)
	}

	result, err := runtime.Call(context.Background(), Request{
		Resource: "Meta", Method: "Meta.publish", Role: "Administrator",
	})
	if err != nil {
		t.Fatalf("administrator call failed: %v", err)
	}
	if result != "published" {
		t.Fatalf("unexpected result: %#v", result)
	}
}
