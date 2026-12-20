package documents

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestStorageResolverUsesPhysicalStorageForSingleDocTypes(t *testing.T) {
	resolver := StorageResolver{}

	single := metadata.Definition{Name: "System Settings", IsSingle: true}
	if got := resolver.Resolve(single); got != PhysicalStorage {
		t.Fatalf("single DocType storage = %v, want PhysicalStorage", got)
	}

	withChildTable := metadata.Definition{
		Name: "Sales Invoice",
		Fields: []metadata.Field{
			{Fieldname: "items", Fieldtype: "Table", Options: "Sales Invoice Item"},
		},
	}
	if got := resolver.Resolve(withChildTable); got != GenericStorage {
		t.Fatalf("DocType with child table storage = %v, want GenericStorage", got)
	}
}
