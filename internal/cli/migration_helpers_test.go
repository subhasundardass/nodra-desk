package cli

import (
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestOrderDocTypesForMigrationPutsChildrenFirst(t *testing.T) {
	parent := metadata.Normalize(metadata.Definition{
		Name: "Parent", Module: "Test",
		Fields: []metadata.Field{{Fieldname: "rows", Label: "Rows", Fieldtype: "Table", Options: "Child"}},
	})
	child := metadata.Normalize(metadata.Definition{
		Name: "Child", Module: "Test", IsChild: true,
		Fields: []metadata.Field{{Fieldname: "value", Label: "Value", Fieldtype: "Data"}},
	})
	ordered, err := orderDocTypesForMigration([]metadata.VersionedDefinition{
		{Definition: parent}, {Definition: child},
	})
	if err != nil { t.Fatal(err) }
	if len(ordered) != 2 || ordered[0].Definition.Name != "Child" || ordered[1].Definition.Name != "Parent" {
		t.Fatalf("unexpected migration order: %#v", ordered)
	}
}

func TestOrderDocTypesForMigrationRejectsMissingOrNonChildTarget(t *testing.T) {
	tests := []struct {
		name string
		items []metadata.VersionedDefinition
	}{
		{
			name: "missing child",
			items: []metadata.VersionedDefinition{{Definition: metadata.Normalize(metadata.Definition{
				Name: "Parent", Module: "Test",
				Fields: []metadata.Field{{Fieldname: "rows", Label: "Rows", Fieldtype: "Table", Options: "Missing"}},
			})}},
		},
		{
			name: "target is not child",
			items: []metadata.VersionedDefinition{
				{Definition: metadata.Normalize(metadata.Definition{
					Name: "Parent", Module: "Test",
					Fields: []metadata.Field{{Fieldname: "rows", Label: "Rows", Fieldtype: "Table", Options: "Regular"}},
				})},
				{Definition: metadata.Normalize(metadata.Definition{
					Name: "Regular", Module: "Test",
					Fields: []metadata.Field{{Fieldname: "value", Label: "Value", Fieldtype: "Data"}},
				})},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := orderDocTypesForMigration(test.items); err == nil {
				t.Fatal("expected invalid child relation to be rejected")
			}
		})
	}
}
