package documents

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	_ "modernc.org/sqlite"

	"github.com/incurl/nodra-desk/platform/metadata"
)

func TestFormatNameSeries(t *testing.T) {
	at := time.Date(2026, time.December, 20, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		pattern string
		number int64
		want string
		key string
	}{
		{"INVYY#####", 1, "INV2600001", "INV26#####"},
		{"PO-YYYY-MM-####", 23, "PO-2026-12-0023", "PO-2026-12-####"},
		{"LOT-YYMM-####", 10001, "LOT-2612-10001", "LOT-2612-####"},
		{"DAY-DD-###", 7, "DAY-20-007", "DAY-20-###"},
	}
	for _, test := range tests {
		t.Run(test.pattern, func(t *testing.T) {
			got, key, err := FormatNameSeries(test.pattern, at, test.number)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want || key != test.key {
				t.Fatalf("FormatNameSeries() = (%q, %q), want (%q, %q)", got, key, test.want, test.key)
			}
		})
	}
	if _, _, err := FormatNameSeries("BAD-##-##", at, 1); err == nil {
		t.Fatal("expected multiple placeholder groups to fail")
	}
}

func TestCreateWithNameSeriesConcurrentPhysical(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:name-series-physical?mode=memory&cache=shared&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`CREATE TABLE tbl_invoice (
		name TEXT PRIMARY KEY,
		owner TEXT,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1,
		docstatus INTEGER NOT NULL DEFAULT 0,
		amount NUMERIC
	)`)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepositoryWithDB(nil, db, dialect.SQLite)
	if err := repo.MigrateNameSeries(ctx); err != nil {
		t.Fatal(err)
	}
	definition := metadata.Definition{
		Name: "Invoice", Module: "Sales",
		NamingRule: "series", NamingSeries: "INVYY#####",
		Fields: []metadata.Field{{Fieldname: "amount", Label: "Amount", Fieldtype: "Currency"}},
	}
	const count = 24
	names := make(chan string, count)
	errors := make(chan error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name, err := repo.CreateWithNameSeries(ctx, definition, Document{
				DocType: "Invoice", Values: map[string]any{"amount": i + 1},
			})
			if err != nil {
				errors <- err
				return
			}
			names <- name
		}(i)
	}
	wg.Wait()
	close(names)
	close(errors)
	for err := range errors {
		t.Errorf("create: %v", err)
	}
	seen := map[string]bool{}
	for name := range names {
		if seen[name] {
			t.Errorf("duplicate generated name %q", name)
		}
		seen[name] = true
	}
	if len(seen) != count {
		t.Fatalf("created %d unique names, want %d", len(seen), count)
	}
	var current int
	if err := db.QueryRow("SELECT current_value FROM name_series WHERE doctype = ? AND series_key = ?", "Invoice", "INV26#####").Scan(&current); err != nil {
		t.Fatal(err)
	}
	if current != count {
		t.Fatalf("counter = %d, want %d", current, count)
	}
}

func TestCreateWithNameSeriesGenericStorage(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE documents (
		name TEXT NOT NULL,
		doctype TEXT NOT NULL,
		owner TEXT NOT NULL DEFAULT '',
		"values" JSON NOT NULL,
		docstatus INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		revision INTEGER NOT NULL DEFAULT 1,
		UNIQUE(doctype, name)
	)`)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepositoryWithDB(nil, db, dialect.SQLite)
	if err := repo.MigrateNameSeries(ctx); err != nil {
		t.Fatal(err)
	}
	definition := metadata.Definition{
		Name: "Order", Module: "Sales", NamingRule: "series", NamingSeries: "ORD-####",
		Fields: []metadata.Field{{Fieldname: "items", Label: "Items", Fieldtype: "Table", Options: "OrderItem"}},
	}
	name, err := repo.CreateWithNameSeries(ctx, definition, Document{
		DocType: "Order", Values: map[string]any{"items": []any{map[string]any{"qty": 2}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "ORD-0001" {
		t.Fatalf("generated name = %q, want ORD-0001", name)
	}
	var stored string
	if err := db.QueryRow("SELECT name FROM documents WHERE doctype = ?", "Order").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != name {
		t.Fatalf("stored name = %q, want %q", stored, name)
	}
}

func TestNameSeriesRollbackDoesNotConsumeNumber(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE tbl_invoice (
		name TEXT PRIMARY KEY, owner TEXT, created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL, revision INTEGER NOT NULL, docstatus INTEGER NOT NULL,
		amount NUMERIC
	)`)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepositoryWithDB(nil, db, dialect.SQLite)
	if err := repo.MigrateNameSeries(ctx); err != nil {
		t.Fatal(err)
	}
	definition := metadata.Definition{Name: "Invoice", Module: "Sales", NamingRule: "series", NamingSeries: "INV-##",
		Fields: []metadata.Field{{Fieldname: "amount", Label: "Amount", Fieldtype: "Currency"}}}
	if _, err := repo.CreateWithNameSeries(ctx, definition, Document{DocType: "Invoice", Values: map[string]any{"unknown": 1}}); err == nil {
		t.Fatal("expected invalid physical field to fail")
	}
	name, err := repo.CreateWithNameSeries(ctx, definition, Document{DocType: "Invoice", Values: map[string]any{"amount": 10}})
	if err != nil {
		t.Fatal(err)
	}
	if name != "INV-01" {
		t.Fatalf("first successful name = %q, want INV-01", name)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tbl_invoice").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("physical documents = %d, want 1 (%s)", count, fmt.Sprint(name))
	}
}
