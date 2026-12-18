package documents

import (
	"reflect"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestSearchableListFieldsRespectFieldTypeCapabilities(t *testing.T) {
	definition := metadata.Definition{
		Fields: []metadata.Field{
			{Fieldname: "title", Fieldtype: "Data"},
			{Fieldname: "payload", Fieldtype: "JSON"},
			{Fieldname: "count", Fieldtype: "Int"},
		},
		SearchFields: []string{"title", "payload", "count", "name"},
		TitleField:   "payload",
	}

	fields, title := searchableListFields(definition)
	if !reflect.DeepEqual(fields, []string{"title"}) {
		t.Fatalf("search fields = %#v, want []string{"title"}", fields)
	}
	if title != "" {
		t.Fatalf("title field = %q, want empty for non-searchable JSON field", title)
	}
}

func TestSearchableListFieldsKeepsSearchableTitle(t *testing.T) {
	definition := metadata.Definition{
		Fields: []metadata.Field{
			{Fieldname: "title", Fieldtype: "Data"},
		},
		TitleField: "title",
	}

	fields, title := searchableListFields(definition)
	if len(fields) != 0 {
		t.Fatalf("search fields = %#v, want none", fields)
	}
	if title != "title" {
		t.Fatalf("title field = %q, want title", title)
	}
}
