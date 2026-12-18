package documents

import (
	"context"
	"database/sql"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	_ "modernc.org/sqlite"
)

func TestSearchLinkOptionsMatchesConfiguredFieldsAndUsesTitle(t *testing.T) {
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
		SetName("PTY-0001").SetDoctype("Party").
		SetValues(map[string]any{"title": "North Tea Traders", "city": "Siliguri"}).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Document.Create().
		SetName("PTY-0002").SetDoctype("Party").
		SetValues(map[string]any{"title": "Eastern Supplies", "city": "Kolkata"}).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}

	repository := NewRepositoryWithDB(client, sqlDB, dialect.SQLite)
	got, err := repository.SearchLinkOptions(ctx, "Party", "siliguri", []string{"city"}, "title", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected one match, got %#v", got)
	}
	if got[0].Value != "PTY-0001" || got[0].Label != "North Tea Traders" || got[0].Description != "PTY-0001" {
		t.Fatalf("unexpected link option: %#v", got[0])
	}
}

func TestSearchLinkOptionsEnforcesLimit(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	repository := NewRepositoryWithDB(nil, sqlDB, dialect.SQLite)
	if _, err := repository.SearchLinkOptions(context.Background(), "Party", "", nil, "", 101); err == nil {
		t.Fatal("expected invalid limit error")
	}
}
