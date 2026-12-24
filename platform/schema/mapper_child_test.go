package schema

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestMapChildCreatesPhysicalParentAndOrderingColumns(t *testing.T) {
	mapper := NewMapper()
	child, err := mapper.MapChild(metadata.Definition{
		Name: "InvoiceItem", Module: "Accounts", IsChild: true,
		Fields: []metadata.Field{
			{Fieldname: "item_code", Label: "Item", Fieldtype: "Data", Required: true},
			{Fieldname: "qty", Label: "Quantity", Fieldtype: "Float"},
		},
	})
	if err != nil {
		t.Fatalf("MapChild() error = %v", err)
	}
	if child.Name != "tbl_invoiceitem" {
		t.Fatalf("child table = %q", child.Name)
	}
	want := []string{"id", "parent_id", "parent_field", "idx", "item_code", "qty"}
	if len(child.Columns) != len(want) {
		t.Fatalf("got %d columns, want %d: %#v", len(child.Columns), len(want), child.Columns)
	}
	for i, name := range want {
		if child.Columns[i].Name != name {
			t.Fatalf("column %d = %q, want %q", i, child.Columns[i].Name, name)
		}
	}
	if len(child.Indexes) != 3 || !child.Indexes[2].Unique {
		t.Fatalf("expected parent/field/order indexes, got %#v", child.Indexes)
	}
}

func TestMapChildRejectsNonChildAndNestedTables(t *testing.T) {
	mapper := NewMapper()
	if _, err := mapper.MapChild(metadata.Definition{Name: "Ordinary", Module: "Core"}); err == nil {
		t.Fatal("MapChild should reject a non-child DocType")
	}
	_, err := mapper.MapChild(metadata.Definition{
		Name: "Nested", Module: "Core", IsChild: true,
		Fields: []metadata.Field{{Fieldname: "rows", Label: "Rows", Fieldtype: "Table", Options: "AnotherChild"}},
	})
	if err == nil {
		t.Fatal("MapChild should reject nested Table fields")
	}
}

func TestMapRejectsChildDefinition(t *testing.T) {
	_, err := NewMapper().Map(metadata.Definition{Name: "Child", Module: "Core", IsChild: true})
	if err == nil {
		t.Fatal("Map should direct child DocTypes to MapChild")
	}
}
