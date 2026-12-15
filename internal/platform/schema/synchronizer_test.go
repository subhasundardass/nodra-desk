package schema

import (
	"context"
	"database/sql"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	_ "modernc.org/sqlite"
)

func TestEnsurePublishedTablesCreatesTypedDocTypeTable(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	definition := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{{
			FieldID:   "fld_title",
			Fieldname: "title",
			Label:     "Title",
			Fieldtype: "Data",
		}},
	}
	published := []metadata.VersionedDefinition{{Definition: definition, Version: 1}}

	if err := EnsurePublishedTables(context.Background(), db, SQLiteDialect{}, published); err != nil {
		t.Fatalf("ensure published tables: %v", err)
	}

	rows, err := db.Query("PRAGMA table_info(\"tbl_customer\")")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	columns := map[string]bool{}
	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatal(err)
		}
		columns[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"id", "name", "owner", "created_at", "updated_at", "revision", "docstatus", "f_fld_title"} {
		if !columns[name] {
			t.Errorf("expected physical column %q", name)
		}
	}
}

func TestEnsurePublishedTablesSkipsVirtualAndSingleDocTypes(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	definitions := []metadata.VersionedDefinition{
		{Definition: metadata.Definition{Name: "VirtualReport", Module: "Reports", IsVirtual: true}},
		{Definition: metadata.Definition{Name: "Settings", Module: "Core", IsSingle: true}},
	}
	if err := EnsurePublishedTables(context.Background(), db, SQLiteDialect{}, definitions); err != nil {
		t.Fatalf("ensure published tables: %v", err)
	}

	for _, name := range []string{"tbl_virtualreport", "tbl_settings"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Errorf("unexpected table %q was created", name)
		}
	}
}
