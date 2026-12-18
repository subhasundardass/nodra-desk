package documents

import (
	"context"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestSearchLinkOptionsForDefinitionFiltersNonSearchableFields(t *testing.T) {
	definition := metadata.Definition{
		Name: "Party",
		Fields: []metadata.Field{
			{Fieldname: "title", Fieldtype: "Data"},
			{Fieldname: "payload", Fieldtype: "JSON"},
		},
		SearchFields: []string{"title", "payload"},
		TitleField: "payload",
	}

	searchFields, titleField := searchableListFields(definition)
	if len(searchFields) != 1 || searchFields[0] != "title" {
		t.Fatalf("search fields = %#v, want only title", searchFields)
	}
	if titleField != "" {
		t.Fatalf("title field = %q, want empty", titleField)
	}

	// A nil repository is rejected before issuing a query; this also ensures
	// the definition-level helper is independent of storage initialization.
	service := NewService(nil)
	if _, err := service.SearchLinkOptionsForDefinition(context.Background(), definition, "ada", 10); err == nil {
		t.Fatal("expected missing repository error")
	}
}
