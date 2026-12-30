package schema

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSQLitePlannerTreatsEquivalentPhysicalDefinitionsAsCurrent(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE tbl_salesinvoice (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			owner TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			revision INTEGER NOT NULL DEFAULT 1,
			docstatus INTEGER NOT NULL DEFAULT 0,
			invoice_date TEXT NOT NULL,
			status TEXT DEFAULT 'Open',
			workflow_state TEXT NOT NULL DEFAULT 'Draft'
		)
	`)
	if err != nil {
		t.Fatalf("create existing table: %v", err)
	}

	dialect, err := NewDialect(DialectSQLite)
	if err != nil {
		t.Fatalf("create SQLite dialect: %v", err)
	}
	introspector, err := NewIntrospector(db, dialect)
	if err != nil {
		t.Fatalf("create introspector: %v", err)
	}
	existing, err := introspector.InspectTable(context.Background(), "tbl_salesinvoice")
	if err != nil {
		t.Fatalf("inspect existing table: %v", err)
	}

	desired := TableSchema{
		Name: "tbl_salesinvoice",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, Nullable: false, PrimaryKey: true},
			{Name: "name", DataType: TypeText, Nullable: false},
			{Name: "owner", DataType: TypeText, Nullable: true},
			{Name: "created_at", DataType: TypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: TypeTimestamp, Nullable: false},
			{Name: "revision", DataType: TypeInteger, Nullable: false, Default: 1},
			{Name: "docstatus", DataType: TypeInteger, Nullable: false, Default: 0},
			{Name: "invoice_date", DataType: TypeDate, Nullable: false},
			{Name: "status", DataType: TypeText, Nullable: true, Default: "Open"},
			{Name: "workflow_state", DataType: TypeText, Nullable: false, Default: "Draft"},
		},
	}

	plan, err := NewPlanner().Plan(desired, &existing)
	if err != nil {
		t.Fatalf("plan schema: %v", err)
	}
	if len(plan.Operations) != 0 {
		t.Fatalf("operations = %#v, want no changes", plan.Operations)
	}
	if plan.Breaking {
		t.Fatal("plan is marked breaking, want current schema")
	}
	if !plan.Executable {
		t.Fatal("plan is not executable despite having no operations")
	}

	changed := desired
	changed.Columns = append([]ColumnSchema(nil), desired.Columns...)
	changed.Columns[8].Default = "Closed"
	changePlan, err := NewPlanner().Plan(changed, &existing)
	if err != nil {
		t.Fatalf("plan changed default: %v", err)
	}
	if len(changePlan.Operations) != 1 ||
		changePlan.Operations[0].Kind != OperationAlterColumn ||
		changePlan.Operations[0].Column != "status" ||
		!changePlan.Breaking {
		t.Fatalf("changed default plan = %#v, want one breaking status alteration", changePlan)
	}
}

func TestPlannerKeepsRealSQLiteChangesAndPostgresTypeChangesVisible(t *testing.T) {
	if !dataTypesEqual(TypeTimestamp, TypeText, DialectSQLite) {
		t.Fatal("SQLite TEXT and timestamp should share physical affinity")
	}
	if !dataTypesEqual(TypeDate, TypeJSON, DialectSQLite) {
		t.Fatal("SQLite date and JSON should share physical affinity")
	}
	if !dataTypesEqual(TypeBoolean, TypeInteger, DialectSQLite) {
		t.Fatal("SQLite boolean and integer should share physical affinity")
	}
	if dataTypesEqual(TypeTimestamp, TypeText, DialectPostgres) {
		t.Fatal("PostgreSQL text and timestamp must remain distinct")
	}
	if dataTypesEqual(TypeInteger, TypeReal, DialectSQLite) {
		t.Fatal("SQLite integer and real must remain distinct")
	}

	if !defaultsEqual(" 'Draft' ", "Draft", DialectSQLite) {
		t.Fatal("quoted SQL string default should match metadata string")
	}
	if !defaultsEqual("('Draft')", "Draft", DialectSQLite) {
		t.Fatal("quoted string default with parentheses should match metadata string")
	}
	if !defaultsEqual("(1)", 1, DialectSQLite) {
		t.Fatal("numeric SQL default should match numeric metadata default")
	}
	if defaultsEqual("'Open'", "Closed", DialectSQLite) {
		t.Fatal("different string defaults must remain different")
	}
}

func TestPlannerRequiresBreakingApprovalForNewUniqueIndex(t *testing.T) {
	existing := TableSchema{
		Name: "tbl_company",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true},
			{Name: "gstin", DataType: TypeText, Nullable: false},
		},
	}
	desired := existing
	desired.Indexes = []IndexSchema{
		{Name: "idx_tbl_company_gstin", Columns: []string{"gstin"}, Unique: true},
	}

	plan, err := NewPlanner().Plan(desired, &existing)
	if err != nil {
		t.Fatalf("plan unique index: %v", err)
	}
	if !plan.Breaking {
		t.Fatal("adding a unique index to an existing table must require breaking approval")
	}
	if !plan.Executable {
		t.Fatal("unique index creation should remain executable after approval")
	}
	if len(plan.Operations) != 1 || plan.Operations[0].Kind != OperationCreateIndex || !plan.Operations[0].Breaking {
		t.Fatalf("operations = %#v, want one breaking create-index operation", plan.Operations)
	}
}
