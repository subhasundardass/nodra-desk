package documents

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	_ "modernc.org/sqlite"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

func TestPhysicalCRUDAndLinkLookup(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_contact (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1,
		docstatus INTEGER NOT NULL DEFAULT 0,
		full_name TEXT,
		age INTEGER,
		profile JSON,
		active BOOLEAN
	)`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepositoryWithDB(nil, db, dialect.SQLite)
	definition := metadata.Definition{
		Name:   "Contact",
		Module: "CRM",
		Fields: []metadata.Field{
			{Fieldname: "full_name", Label: "Full Name", Fieldtype: "Data"},
			{Fieldname: "age", Label: "Age", Fieldtype: "Int"},
			{Fieldname: "profile", Label: "Profile", Fieldtype: "JSON"},
			{Fieldname: "active", Label: "Active", Fieldtype: "Check"},
		},
		TitleField:   "full_name",
		SearchFields: []string{"full_name"},
	}
	document := Document{
		Name:    "CONTACT-001",
		DocType: "Contact",
		Owner:   "admin",
		Values: map[string]any{
			"full_name": "Ada Lovelace",
			"age":       36,
			"profile":   map[string]any{"city": "London"},
			"active":    true,
		},
	}
	if err := repo.CreatePhysical(ctx, definition, document); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.GetPhysical(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Values["full_name"] != "Ada Lovelace" {
		t.Fatalf("unexpected values: %#v", got.Values)
	}
	if got.Revision != 1 {
		t.Fatalf("expected revision 1, got %d", got.Revision)
	}
	if got.Values["active"] != true {
		t.Fatalf("expected active boolean true, got %#v", got.Values["active"])
	}

	got.Values["full_name"] = "Augusta Ada King"
	if err := repo.UpdatePhysical(ctx, definition, got); err != nil {
		t.Fatalf("update: %v", err)
	}
	updated, err := repo.GetPhysical(ctx, definition, document.Name)
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Revision != 2 {
		t.Fatalf("expected revision 2, got %d", updated.Revision)
	}
	if updated.Values["full_name"] != "Augusta Ada King" {
		t.Fatalf("unexpected updated values: %#v", updated.Values)
	}

	stale := got
	if err := repo.UpdatePhysical(ctx, definition, stale); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("expected revision conflict, got %v", err)
	}

	options, err := repo.SearchLinkOptionsPhysical(ctx, definition, "augusta", 10)
	if err != nil {
		t.Fatalf("link lookup: %v", err)
	}
	if len(options) != 1 || options[0].Value != document.Name || options[0].Label != "Augusta Ada King" {
		t.Fatalf("unexpected link options: %#v", options)
	}

	if err := repo.DeletePhysical(ctx, definition, document.Name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetPhysical(ctx, definition, document.Name); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found after delete, got %v", err)
	}
}
