package schema

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestMapperMapsDynamicLinkAsIndexedTextColumn(t *testing.T) {
	definition := metadata.Definition{
		Name: "PartyReference",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "party_type", Label: "Party Type", Fieldtype: "Select", Options: []string{"Buyer", "Broker"}},
			{Fieldname: "party", Label: "Party", Fieldtype: "Dynamic Link", Options: "party_type"},
		},
	}
	result, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("Map() returned error: %v", err)
	}
	var partyColumn *ColumnSchema
	for i := range result.Table.Columns {
		if result.Table.Columns[i].Fieldname == "party" {
			partyColumn = &result.Table.Columns[i]
			break
		}
	}
	if partyColumn == nil {
		t.Fatal("Dynamic Link column was not mapped")
	}
	if partyColumn.DataType != TypeText {
		t.Fatalf("Dynamic Link data type = %q, want %q", partyColumn.DataType, TypeText)
	}
	indexed := false
	for _, index := range result.Table.Indexes {
		if len(index.Columns) == 1 && index.Columns[0] == "party" {
			indexed = true
			break
		}
	}
	if !indexed {
		t.Fatal("Dynamic Link column should receive an index")
	}
}
