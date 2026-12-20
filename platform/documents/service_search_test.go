package documents

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/platform/metadata"
	_ "modernc.org/sqlite"
)

func TestSearchLinkOptionsForDefinitionKeepsNonSearchableTitleForDisplay(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, sqlDB)))
	defer client.Close()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatal(err)
	}

	_, err = client.Document.Create().
		SetName("PTY-0001").
		SetDoctype("Party").
		SetValues(map[string]any{
			"title":   "North Tea Traders",
			"payload": "Siliguri",
		}).
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	definition := metadata.Definition{
		Name:   "Party",
		Module: "Testing",
		Fields: []metadata.Field{
			{Fieldname: "title", Label: "Title", Fieldtype: "Data"},
			{Fieldname: "payload", Label: "Payload", Fieldtype: "JSON"},
			{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "Party Item"},
		},
		SearchFields: []string{"title"},
		TitleField:   "payload",
	}
	repository := NewRepositoryWithDB(client, sqlDB, dialect.SQLite)
	service := NewService(repository)

	bySearchableField, err := service.SearchLinkOptionsForDefinition(ctx, definition, "north", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(bySearchableField) != 1 {
		t.Fatalf("expected one match by searchable field, got %#v", bySearchableField)
	}
	if bySearchableField[0].Label != "Siliguri" {
		t.Fatalf("label = %q, want non-searchable title value Siliguri", bySearchableField[0].Label)
	}

	byNonSearchableTitle, err := service.SearchLinkOptionsForDefinition(ctx, definition, "siliguri", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(byNonSearchableTitle) != 0 {
		t.Fatalf("non-searchable title must not be searched, got %#v", byNonSearchableTitle)
	}
}

func TestSearchableLinkFieldsIncludesSearchableTitleButPreservesDisplayTitle(t *testing.T) {
	definition := metadata.Definition{
		Name: "Party",
		Fields: []metadata.Field{
			{Fieldname: "title", Fieldtype: "Data"},
			{Fieldname: "payload", Fieldtype: "JSON"},
		},
		SearchFields: []string{"payload"},
		TitleField:   "title",
	}

	fields, titleField := searchableLinkFields(definition)
	if len(fields) != 1 || fields[0] != "title" {
		t.Fatalf("search fields = %#v, want only searchable title", fields)
	}
	if titleField != "title" {
		t.Fatalf("display title = %q, want title", titleField)
	}
}
