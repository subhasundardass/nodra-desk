package metadata

import (
	"strings"
	"testing"
)

func TestDynamicLinkRequiresSelectTargetField(t *testing.T) {
	definition := Definition{
		Name: "PartyReference",
		Module: "Testing",
		Fields: []Field{
			{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Select", Options: []string{"Buyer", "Broker"}},
			{Fieldname: "party", Label: "Party", Fieldtype: "Dynamic Link", Options: "party_type"},
		},
	}
	if err := definition.Validate(); err != nil {
		t.Fatalf("valid Dynamic Link definition rejected: %v", err)
	}
}

func TestDynamicLinkRejectsMissingOrNonSelectTargetField(t *testing.T) {
	tests := []struct {
		name string
		fields []Field
	}{
		{
			name: "missing target",
			fields: []Field{
				{Fieldname: "party", Label: "Party", Fieldtype: "Dynamic Link", Options: "party_type"},
			},
		},
		{
			name: "non-select target",
			fields: []Field{
				{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Data"},
				{Fieldname: "party", Label: "Party", Fieldtype: "Dynamic Link", Options: "party_type"},
			},
		},
		{
			name: "invalid target field name",
			fields: []Field{
				{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Select", Options: []string{"Buyer"}},
				{Fieldname: "party", Label: "Party", Fieldtype: "Dynamic Link", Options: "Party Type"},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (Definition{Name: "PartyReference", Module: "Testing", Fields: test.fields}).Validate()
			if err == nil || !strings.Contains(err.Error(), "options") {
				t.Fatalf("Validate() error = %v, want Dynamic Link options validation error", err)
			}
		})
	}
}

func TestDynamicLinkIsRegisteredAsRelation(t *testing.T) {
	info, ok := LookupFieldType("Dynamic Link")
	if !ok {
		t.Fatal("Dynamic Link is not registered")
	}
	if info.Kind != FieldTypeRelation || info.StorageType != "text" || info.SchemaType != "text" {
		t.Fatalf("unexpected Dynamic Link field type info: %#v", info)
	}
}
