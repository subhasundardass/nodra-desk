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

func TestMigrateSystemTableNamesRemovesPrefixAndPreservesRows(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, table := range []string{"tbl_naming_series", "tbl_report_defination"} {
		if _, err := db.Exec("CREATE TABLE " + table + " (id INTEGER PRIMARY KEY, value TEXT NOT NULL)"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO " + table + " (id,value) VALUES (1,'preserve-me')"); err != nil {
			t.Fatal(err)
		}
	}
	renamed, err := MigrateSystemTableNames(ctx, db, SQLiteDialect{})
	if err != nil {
		t.Fatalf("migrate system table names: %v", err)
	}
	if renamed != 2 {
		t.Fatalf("renamed = %d, want 2", renamed)
	}
	for _, table := range []string{"naming_series", "report_definition"} {
		var value string
		if err := db.QueryRow("SELECT value FROM " + table + " WHERE id=1").Scan(&value); err != nil {
			t.Fatal(err)
		}
		if value != "preserve-me" {
			t.Fatalf("data in %s was not preserved", table)
		}
	}
}

func TestMigrateLegacyTableNamesRenamesAndPreservesRows(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE dt_customer (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO dt_customer (id,name) VALUES (1,'CUST-001')"); err != nil {
		t.Fatal(err)
	}
	published := []metadata.VersionedDefinition{{Definition: metadata.Definition{Name: "Customer", Module: "CRM"}, Version: 1}}
	if err := MigrateLegacyTableNames(ctx, db, SQLiteDialect{}, published); err != nil {
		t.Fatalf("migrate legacy table name: %v", err)
	}
	var name string
	if err := db.QueryRow("SELECT name FROM tbl_customer WHERE id=1").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "CUST-001" {
		t.Fatalf("unexpected migrated row name %q", name)
	}
	var oldExists int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='dt_customer'").Scan(&oldExists); err != nil {
		t.Fatal(err)
	}
	if oldExists != 0 {
		t.Fatal("legacy dt_* table still exists after rename")
	}
}

func TestMigrateLegacyTableNamesFailsSafelyWhenBothTablesHaveRows(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, table := range []string{"dt_customer", "tbl_customer"} {
		if _, err := db.Exec("CREATE TABLE " + table + " (id INTEGER PRIMARY KEY, name TEXT NOT NULL)"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO "+table+" (id,name) VALUES (1,?)", table); err != nil {
			t.Fatal(err)
		}
	}
	published := []metadata.VersionedDefinition{{Definition: metadata.Definition{Name: "Customer", Module: "CRM"}, Version: 1}}
	if err := MigrateLegacyTableNames(ctx, db, SQLiteDialect{}, published); err == nil {
		t.Fatal("expected populated-table collision to fail safely")
	}
	for _, table := range []string{"dt_customer", "tbl_customer"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("data in %s was not preserved", table)
		}
	}
}
