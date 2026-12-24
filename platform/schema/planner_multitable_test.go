package schema

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestPlanTablesAndExecutorCreateParentAndChildTables(t *testing.T) {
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

	parent := TableSchema{
		Name: "tbl_order", DocType: "Order",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true},
			{Name: "name", DataType: TypeText},
		},
		Indexes: []IndexSchema{{Name: "idx_tbl_order_name", Columns: []string{"name"}, Unique: true}},
	}
	child := TableSchema{
		Name: "tbl_order_item", DocType: "OrderItem",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true},
			{Name: "parent_id", DataType: TypeInteger},
			{Name: "parent_field", DataType: TypeText},
			{Name: "idx", DataType: TypeInteger},
			{Name: "item_code", DataType: TypeText},
		},
		Indexes: []IndexSchema{{Name: "idx_tbl_order_item_parent_id", Columns: []string{"parent_id"}}},
	}

	plan, err := NewPlanner().PlanTables([]TableSchema{parent, child}, nil)
	if err != nil {
		t.Fatalf("plan related tables: %v", err)
	}
	if plan.Table != parent.Name {
		t.Fatalf("root table = %q, want %q", plan.Table, parent.Name)
	}
	if len(plan.Tables) != 2 {
		t.Fatalf("declared tables = %d, want 2", len(plan.Tables))
	}
	if err := NewExecutor(db, dialect).Execute(ctx, plan, true, false); err != nil {
		t.Fatalf("execute multi-table migration: %v", err)
	}

	for _, name := range []string{parent.Name, child.Name} {
		var count int
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name,
		).Scan(&count); err != nil {
			t.Fatalf("check table %q: %v", name, err)
		}
		if count != 1 {
			t.Errorf("table %q was not created", name)
		}
	}
}

func TestExecutorRejectsUndeclaredMigrationTable(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open SQLite database: %v", err)
	}
	defer db.Close()
	dialect, err := NewDialect(DialectSQLite)
	if err != nil {
		t.Fatalf("create SQLite dialect: %v", err)
	}
	plan := MigrationPlan{
		DocType: "Order", Table: "tbl_order",
		Tables: []TableSchema{{Name: "tbl_order", DocType: "Order"}},
		Operations: []MigrationOperation{{
			Kind: OperationCreateTable, Table: "tbl_unrelated",
			TableDef: &TableSchema{Name: "tbl_unrelated", Columns: []ColumnSchema{{Name: "id", DataType: TypeInteger, PrimaryKey: true}}},
		}},
	}
	if err := NewExecutor(db, dialect).Execute(context.Background(), plan, true, false); err == nil {
		t.Fatal("expected undeclared table operation to be rejected")
	}
}

func TestPlanTablesRejectsDuplicatePhysicalTable(t *testing.T) {
	table := TableSchema{
		Name: "tbl_shared_item", DocType: "SharedItem",
		Columns: []ColumnSchema{{Name: "id", DataType: TypeInteger, PrimaryKey: true}},
	}
	if _, err := NewPlanner().PlanTables([]TableSchema{table, table}, nil); err == nil {
		t.Fatal("expected duplicate physical table to be rejected")
	}
}
