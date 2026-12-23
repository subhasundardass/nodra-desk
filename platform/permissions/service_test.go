package permissions

import "testing"

// TestServiceCan verifies allowed and denied operations.
func TestServiceCan(t *testing.T) {
	service := NewService([]Permission{
		{
			Role:     "Administrator",
			Resource: "SalesInvoice",
			Read:     true,
			Create:   true,
			Update:   true,
			Delete:   false,
			Submit:   true,
			Cancel:   false,
		},
	})

	tests := []struct {
		name     string
		role     string
		resource string
		action   string
		want     bool
	}{
		{"allowed read", "Administrator", "SalesInvoice", "read", true},
		{"allowed create", "Administrator", "SalesInvoice", "create", true},
		{"allowed update", "Administrator", "SalesInvoice", "update", true},
		{"denied delete", "Administrator", "SalesInvoice", "delete", false},
		{"allowed submit", "Administrator", "SalesInvoice", "submit", true},
		{"denied cancel", "Administrator", "SalesInvoice", "cancel", false},
		{"unknown role", "Guest", "SalesInvoice", "read", false},
		{"unknown resource", "Administrator", "PurchaseInvoice", "read", false},
		{"unknown action", "Administrator", "SalesInvoice", "approve", false},
		{"empty role", "", "SalesInvoice", "read", false},
		{"empty resource", "Administrator", "", "read", false},
		{"empty action", "Administrator", "SalesInvoice", "", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := service.Can(test.role, test.resource, test.action)
			if got != test.want {
				t.Errorf("Can() = %v, want %v", got, test.want)
			}
		})
	}
}

// TestServiceNil verifies that a nil service denies all operations.
func TestServiceNil(t *testing.T) {
	var service *Service

	if service.Can("Administrator", "SalesInvoice", "read") {
		t.Fatal("nil service should deny access")
	}
}

// TestNewServiceCopiesPermissions verifies that the service copies its input.
func TestNewServiceCopiesPermissions(t *testing.T) {
	permissions := []Permission{
		{Role: "Administrator", Resource: "SalesInvoice", Read: true},
	}

	service := NewService(permissions)
	permissions[0].Read = false

	if !service.Can("Administrator", "SalesInvoice", "read") {
		t.Fatal("service permissions should not change when input is modified")
	}
}


