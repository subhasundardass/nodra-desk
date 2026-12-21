package documents

import (
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestPhysicalDefinitionRejectsChildTableFields(t *testing.T) {
	definition := metadata.Definition{
		Name: "Order", Module: "Sales",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
			{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "OrderItem"},
		},
	}
	err := validatePhysicalDefinition(definition)
	if err == nil || !strings.Contains(err.Error(), "physical child-row storage must be enabled") {
		t.Fatalf("validatePhysicalDefinition() error = %v, want explicit child-row rejection", err)
	}
}
