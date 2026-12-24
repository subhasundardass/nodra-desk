package registry

import "testing"

// TestRegistryRegisterAndGet verifies resource registration and retrieval.
func TestRegistryRegisterAndGet(t *testing.T) {
	registry := NewRegistry()

	resource := Resource{
		Name:        "SalesInvoice",
		Description: "Sales invoice resource",
		Methods:     []string{"create", "get", "update"},
	}

	if err := registry.Register(resource); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	got, exists := registry.Get("SalesInvoice")
	if !exists {
		t.Fatal("Get() did not find registered resource")
	}

	if got.Name != resource.Name ||
		got.Description != resource.Description {
		t.Fatalf("Get() = %+v, want %+v", got, resource)
	}

	if len(got.Methods) != len(resource.Methods) {
		t.Fatalf("Methods length = %d, want %d", len(got.Methods), len(resource.Methods))
	}

	for i, method := range resource.Methods {
		if got.Methods[i] != method {
			t.Errorf("Methods[%d] = %q, want %q", i, got.Methods[i], method)
		}
	}
}

// TestRegistryRejectsDuplicate verifies duplicate resource names are rejected.
func TestRegistryRejectsDuplicate(t *testing.T) {
	registry := NewRegistry()

	resource := Resource{Name: "SalesInvoice"}

	if err := registry.Register(resource); err != nil {
		t.Fatalf("first Register() error = %v", err)
	}

	if err := registry.Register(resource); err == nil {
		t.Fatal("second Register() should return an error")
	}
}

// TestRegistryRejectsEmptyName verifies that resource names are required.
func TestRegistryRejectsEmptyName(t *testing.T) {
	registry := NewRegistry()

	tests := []string{"", " ", "\t"}

	for _, name := range tests {
		if err := registry.Register(Resource{Name: name}); err == nil {
			t.Errorf("Register(%q) should return an error", name)
		}
	}
}

// TestRegistryCopiesMethods verifies that registered methods are isolated.
func TestRegistryCopiesMethods(t *testing.T) {
	registry := NewRegistry()

	methods := []string{"create", "get"}
	resource := Resource{
		Name:    "SalesInvoice",
		Methods: methods,
	}

	if err := registry.Register(resource); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	methods[0] = "delete"

	got, exists := registry.Get("SalesInvoice")
	if !exists {
		t.Fatal("Get() did not find registered resource")
	}

	if got.Methods[0] != "create" {
		t.Fatal("registry methods changed when input slice was modified")
	}

	got.Methods[0] = "delete"

	again, exists := registry.Get("SalesInvoice")
	if !exists {
		t.Fatal("second Get() did not find registered resource")
	}

	if again.Methods[0] != "create" {
		t.Fatal("registry methods changed when returned slice was modified")
	}
}

// TestNilRegistry verifies nil registry handling.
func TestNilRegistry(t *testing.T) {
	var registry *Registry

	if err := registry.Register(Resource{Name: "SalesInvoice"}); err == nil {
		t.Fatal("Register() on nil registry should return an error")
	}

	if _, exists := registry.Get("SalesInvoice"); exists {
		t.Fatal("Get() on nil registry should not find a resource")
	}
}

// TestRegistryGetTrimsName verifies whitespace around lookup names is ignored.
func TestRegistryGetTrimsName(t *testing.T) {
	registry := NewRegistry()

	if err := registry.Register(Resource{Name: "SalesInvoice"}); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if _, exists := registry.Get(" SalesInvoice "); !exists {
		t.Fatal("Get() should trim whitespace around resource name")
	}
}
