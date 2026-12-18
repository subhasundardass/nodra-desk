package methods

import "testing"

// TestRegistryRegisterAndGet verifies method registration and lookup.
func TestRegistryRegisterAndGet(t *testing.T) {
	registry := NewRegistry()

	method := Method{
		Name:        "sales.invoice.create",
		Resource:    "SalesInvoice",
		Description: "Create a sales invoice",
	}

	if err := registry.Register(method); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	got, exists := registry.Get(method.Name)
	if !exists {
		t.Fatal("Get() did not find registered method")
	}

	if got.Name != method.Name ||
		got.Resource != method.Resource ||
		got.Description != method.Description ||
		got.Action != method.Action {
		t.Fatalf("Get() = %+v, want %+v", got, method)
	}
}

// TestRegistryRejectsDuplicate verifies duplicate method names are rejected.
func TestRegistryRejectsDuplicate(t *testing.T) {
	registry := NewRegistry()

	method := Method{
		Name:     "sales.invoice.create",
		Resource: "SalesInvoice",
	}

	if err := registry.Register(method); err != nil {
		t.Fatalf("first Register() error = %v", err)
	}

	if err := registry.Register(method); err == nil {
		t.Fatal("second Register() should return an error")
	}
}

// TestRegistryRejectsInvalidMethod verifies required fields.
func TestRegistryRejectsInvalidMethod(t *testing.T) {
	registry := NewRegistry()

	tests := []struct {
		name   string
		method Method
	}{
		{
			name: "missing name",
			method: Method{
				Resource: "SalesInvoice",
			},
		},
		{
			name: "missing resource",
			method: Method{
				Name: "sales.invoice.create",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := registry.Register(test.method); err == nil {
				t.Fatal("Register() should return an error")
			}
		})
	}
}

// TestNilRegistry verifies nil registry handling.
func TestNilRegistry(t *testing.T) {
	var registry *Registry

	if err := registry.Register(Method{
		Name:     "sales.invoice.create",
		Resource: "SalesInvoice",
	}); err == nil {
		t.Fatal("Register() on nil registry should return an error")
	}

	if _, exists := registry.Get("sales.invoice.create"); exists {
		t.Fatal("Get() on nil registry should not find a method")
	}
}


// TestRegistryNormalizesMethodIdentity verifies registration and lookup use
// trimmed method and resource names consistently.
func TestRegistryNormalizesMethodIdentity(t *testing.T) {
	registry := NewRegistry()
	method := Method{
		Name:     "  sales.invoice.preview  ",
		Resource: "  SalesInvoice  ",
	}
	if err := registry.Register(method); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	got, exists := registry.Get(" sales.invoice.preview ")
	if !exists {
		t.Fatal("Get() should trim whitespace around method name")
	}
	if got.Name != "sales.invoice.preview" {
		t.Fatalf("Name = %q, want trimmed method name", got.Name)
	}
	if got.Resource != "SalesInvoice" {
		t.Fatalf("Resource = %q, want trimmed resource name", got.Resource)
	}
}
