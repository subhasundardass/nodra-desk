package documents

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestDefinitionAcceptsChildTableFields(t *testing.T) {
	definition := metadata.Definition{
		Name: "Order", Module: "Sales",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
			{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "OrderItem"},
		},
	}
	if err := validateDefinition(definition); err != nil {
		t.Fatalf("validateDefinition() rejected a supported Table field: %v", err)
	}
}
