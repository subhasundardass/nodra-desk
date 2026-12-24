package app

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/methods"
	"github.com/incurl/nodra-desk/platform/registry"
	platformruntime "github.com/incurl/nodra-desk/platform/runtime"
)

func TestRegisterLinkMethods(t *testing.T) {
	resources := registry.NewRegistry()
	methodRegistry := methods.NewRegistry()
	runtime := platformruntime.New(resources, methodRegistry, nil, nil, nil, nil)
	if err := registerLinkMethods(resources, methodRegistry, runtime); err != nil {
		t.Fatalf("register Link methods: %v", err)
	}
	resource, ok := resources.Get("Link")
	if !ok {
		t.Fatal("Link resource was not registered")
	}
	if len(resource.Methods) != 1 || resource.Methods[0] != "Link.search_options" {
		t.Fatalf("unexpected Link methods: %#v", resource.Methods)
	}
	method, ok := methodRegistry.Get("Link.search_options")
	if !ok {
		t.Fatal("Link.search_options was not registered")
	}
	if !method.Authenticated {
		t.Fatal("Link.search_options must require authentication")
	}
	if method.Public {
		t.Fatal("Link.search_options must not be public")
	}
}
