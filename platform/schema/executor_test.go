package schema

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
	_ "modernc.org/sqlite"
)

func TestExecutorCreatesCompleteSQLiteDocTypeTable(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open SQLite database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	dialect, err := NewDialect(DialectSQLite)
	if err != nil {
		t.Fatalf("create SQLite dialect: %v", err)
	}

	desired := TableSchema{
		Name:    "dt_customer",
		DocType: "Customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "name", DataType: TypeText, Nullable: false, System: true},
			{Name: "f_required", DataType: TypeText, Nullable: false},
			{Name: "f_optional", DataType: TypeText, Nullable: true},
		},
		Indexes: []IndexSchema{
			{Name: "idx_dt_customer_name", Columns: []string{"name"}, Unique: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, nil)
	if err != nil {
		t.Fatalf("create migration plan: %v", err)
	}
	if err := NewExecutor(db, dialect).Execute(ctx, plan, true, false); err != nil {
		t.Fatalf("execute new-table migration: %v", err)
	}

	rows, err := db.QueryContext(ctx, "PRAGMA table_info('dt_customer')")
	if err != nil {
		t.Fatalf("inspect created table: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var (
			cid          int
			name         string
			dataType     string
			notNull      int
			defaultValue sql.NullString
			primaryKey   int
		)
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			t.Fatalf("scan table column: %v", err)
		}
		columns[name] = true
		if name == "f_required" && notNull != 1 {
			t.Error("required field should be created as NOT NULL")
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table columns: %v", err)
	}
	for _, name := range []string{"id", "name", "f_required", "f_optional"} {
		if !columns[name] {
			t.Errorf("created table is missing column %q", name)
		}
	}

	var indexSQL string
	if err := db.QueryRowContext(ctx,
		"SELECT sql FROM sqlite_master WHERE type = 'index' AND name = ?",
		"idx_dt_customer_name",
	).Scan(&indexSQL); err != nil {
		t.Fatalf("find created index: %v", err)
	}
	if !strings.Contains(indexSQL, "UNIQUE INDEX") {
		t.Errorf("expected unique index SQL, got %q", indexSQL)
	}
}

func TestExecutorEnforcesUniqueDocTypeField(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open SQLite database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	dialect, err := NewDialect(DialectSQLite)
	if err != nil {
		t.Fatalf("create SQLite dialect: %v", err)
	}
	definition := metadata.Definition{
		Name: "Company",
		Module: "Base",
		Fields: []metadata.Field{
			{Fieldname: "gstin", Label: "GSTIN", Fieldtype: "Data", Required: true, Unique: true},
		},
	}
	mapped, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("map Company DocType: %v", err)
	}
	plan, err := NewPlanner().Plan(mapped.Table, nil)
	if err != nil {
		t.Fatalf("plan Company table: %v", err)
	}
	if err := NewExecutor(db, dialect).Execute(ctx, plan, true, false); err != nil {
		t.Fatalf("execute Company schema: %v", err)
	}

	insert := `INSERT INTO tbl_company (name, created_at, updated_at, gstin) VALUES (?, ?, ?, ?)`
	if _, err := db.ExecContext(ctx, insert, "Company A", "2026-12-30", "2026-12-30", "22AAAAA0000A1Z5"); err != nil {
		t.Fatalf("insert first Company: %v", err)
	}
	if _, err := db.ExecContext(ctx, insert, "Company B", "2026-12-30", "2026-12-30", "22AAAAA0000A1Z5"); err == nil {
		t.Fatal("duplicate GSTIN insert succeeded; expected database unique constraint failure")
	}
}
