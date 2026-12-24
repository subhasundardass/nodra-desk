package audit

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSQLRepositoryMigrateCreateAndList(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	db.SetMaxOpenConns(1)
	repository, err := NewSQLRepository(db, "sqlite")
	if err != nil { t.Fatal(err) }
	ctx := context.Background()
	if err := repository.Migrate(ctx); err != nil { t.Fatal(err) }
	first := Entry{ID: "entry-1", Actor: "user:1", Action: "create", Resource: "SalesInvoice", Document: "INV-1", Changes: map[string]any{"status": "Draft"}, CreatedAt: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)}
	second := Entry{ID: "entry-2", Actor: "user:2", Action: "update", Resource: "SalesInvoice", Document: "INV-2", CreatedAt: time.Date(2026, 12, 23, 11, 0, 0, 0, time.UTC)}
	if err := repository.Create(ctx, first); err != nil { t.Fatal(err) }
	if err := repository.Create(ctx, second); err != nil { t.Fatal(err) }
	entries, total, err := repository.List(ctx, Filter{Resource: "salesinvoice", Limit: 10})
	if err != nil { t.Fatal(err) }
	if total != 2 || len(entries) != 2 { t.Fatalf("List() returned %d entries, total %d", len(entries), total) }
	if entries[0].ID != "entry-2" || entries[1].ID != "entry-1" { t.Fatalf("entries are not newest first: %#v", entries) }
	if entries[1].Changes["status"] != "Draft" { t.Fatalf("changes not persisted: %#v", entries[1].Changes) }
	filtered, count, err := repository.List(ctx, Filter{Actor: "user:1", From: first.CreatedAt, To: first.CreatedAt, Limit: 10})
	if err != nil { t.Fatal(err) }
	if count != 1 || len(filtered) != 1 || filtered[0].ID != first.ID { t.Fatalf("filtered result = %#v, total %d", filtered, count) }
}
