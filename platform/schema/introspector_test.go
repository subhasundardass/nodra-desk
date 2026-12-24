package schema

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSQLiteIntrospectorWithSingleConnection(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if _, err := db.ExecContext(
		context.Background(),
		`CREATE TABLE tbl_customer (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			customer_name TEXT
		)`,
	); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := db.ExecContext(
		context.Background(),
		"CREATE INDEX idx_tbl_customer_customer_name ON tbl_customer(customer_name)",
	); err != nil {
		t.Fatalf("create index: %v", err)
	}

	dialect, err := NewDialect(DialectSQLite)
	if err != nil {
		t.Fatalf("create SQLite dialect: %v", err)
	}
	introspector, err := NewIntrospector(db, dialect)
	if err != nil {
		t.Fatalf("create introspector: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	table, err := introspector.InspectTable(ctx, "tbl_customer")
	if err != nil {
		t.Fatalf("InspectTable() with one connection: %v", err)
	}
	if len(table.Columns) != 3 {
		t.Fatalf("columns = %d, want 3", len(table.Columns))
	}
	if len(table.Indexes) != 1 {
		t.Fatalf("indexes = %d, want 1", len(table.Indexes))
	}
	if table.Indexes[0].Name != "idx_tbl_customer_customer_name" {
		t.Fatalf("index name = %q, want idx_tbl_customer_customer_name", table.Indexes[0].Name)
	}
}
