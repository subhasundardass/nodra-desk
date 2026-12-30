package schema

import (
	"testing"

	"github.com/incurl/nodra-desk/platform/metadata"
)

// TestMapperMapsDefinition verifies that DocType metadata is converted into
// stable physical table and column definitions.
func TestMapperMapsDefinition(t *testing.T) {
	definition := metadata.Definition{
		Name:       "SalesInvoice",
		Module:     "Accounts",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "customer",
				Label:     "Customer",
				Fieldtype: "Link",
				Options:   "Customer",
			},
			{
				Fieldname: "grand_total",
				Label:     "Grand Total",
				Fieldtype: "Currency",
				Required:  true,
			},
			{
				Fieldname: "posting_date",
				Label:     "Posting Date",
				Fieldtype: "Date",
			},
		},
	}

	result, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("Map() returned error: %v", err)
	}

	if result.DocType != "SalesInvoice" {
		t.Errorf("DocType = %q, want SalesInvoice", result.DocType)
	}

	if result.Table.Name != "tbl_salesinvoice" {
		t.Errorf("table name = %q, want tbl_salesinvoice", result.Table.Name)
	}

	columns := make(map[string]ColumnSchema)
	for _, column := range result.Table.Columns {
		columns[column.Name] = column
	}

	// Verify Fieldname-based physical column names.
	expectedColumns := map[string]DataType{
		"customer":     TypeText,
		"grand_total":  TypeDecimal,
		"posting_date": TypeDate,
	}

	for name, expectedType := range expectedColumns {
		column, exists := columns[name]
		if !exists {
			t.Errorf("expected column %q was not mapped", name)
			continue
		}

		if column.DataType != expectedType {
			t.Errorf(
				"column %q type = %q, want %q",
				name,
				column.DataType,
				expectedType,
			)
		}
	}

	if columns["grand_total"].Nullable {
		t.Error("required grand_total column should not be nullable")
	}

	// Verify framework-managed columns are included.
	for _, name := range []string{
		"id",
		"name",
		"owner",
		"created_at",
		"updated_at",
		"revision",
		"docstatus",
	} {
		if _, exists := columns[name]; !exists {
			t.Errorf("system column %q is missing", name)
		}
	}

	// Link fields should receive an index.
	if len(result.Table.Indexes) == 0 {
		t.Error("expected an index for the Link field")
	}
}

func TestMapperDoesNotCreateDuplicateIndexes(t *testing.T) {
	definition := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname:        "customer",
				Label:            "Customer",
				Fieldtype:        "Link",
				Options:          "Customer",
				InStandardFilter: true,
			},
		},
	}

	result, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("Map() returned error: %v", err)
	}

	count := 0
	for _, index := range result.Table.Indexes {
		if len(index.Columns) == 1 && index.Columns[0] == "customer" {
			count++
		}
	}

	if count != 1 {
		t.Errorf("expected one index for Link field, got %d", count)
	}
}

func TestMapperMapsChildTableRelationship(t *testing.T) {
	definition := metadata.Definition{
		Name:       "SalesInvoice",
		Module:     "Accounts",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "items",
				Label:     "Items",
				Fieldtype: "Table",
				Options:   "SalesInvoiceItem",
			},
		},
	}

	result, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("Map() returned error: %v", err)
	}

	if len(result.ChildRelations) != 1 {
		t.Fatalf(
			"child relations = %d, want 1",
			len(result.ChildRelations),
		)
	}

	relation := result.ChildRelations[0]
	if relation.Fieldname != "items" {
		t.Errorf("Fieldname = %q, want items", relation.Fieldname)
	}

	if relation.ChildDocType != "SalesInvoiceItem" {
		t.Errorf(
			"ChildDocType = %q, want SalesInvoiceItem",
			relation.ChildDocType,
		)
	}

	if relation.ParentColumn != "parent_id" {
		t.Errorf(
			"ParentColumn = %q, want parent_id",
			relation.ParentColumn,
		)
	}

	if relation.OrderColumn != "idx" {
		t.Errorf("OrderColumn = %q, want idx", relation.OrderColumn)
	}

}

func TestMapperRejectsUnsupportedFieldType(t *testing.T) {
	definition := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "unknown",
				Fieldtype: "UnsupportedType",
			},
		},
	}

	_, err := NewMapper().Map(definition)
	if err == nil {
		t.Fatal("Map() should reject an unsupported field type")
	}
}

func TestDialectRejectsControlCharactersInIdentifiers(t *testing.T) {
	for _, name := range []Dialect{DialectSQLite, DialectPostgres} {
		dialect, err := NewDialect(name)
		if err != nil {
			t.Fatalf("NewDialect(%q): %v", name, err)
		}

		if _, err := dialect.QuoteIdentifier("valid\ninvalid"); err == nil {
			t.Errorf(
				"%s should reject identifiers containing control characters",
				name,
			)
		}
	}
}

// TestMapperUsesFieldname verifies that fieldname is the permanent physical column identity.
func TestMapperUsesFieldname(t *testing.T) {
	mapper := NewMapper()

	first := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "customer_name",
				Label:     "Customer Name",
				Fieldtype: "Data",
			},
		},
	}

	second := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				Fieldname: "display_name",
				Label:     "Display Name",
				Fieldtype: "Data",
			},
		},
	}

	firstSchema, err := mapper.Map(first)
	if err != nil {
		t.Fatalf("mapping first definition: %v", err)
	}

	secondSchema, err := mapper.Map(second)
	if err != nil {
		t.Fatalf("mapping second definition: %v", err)
	}

	if firstSchema.Table.Columns == nil || secondSchema.Table.Columns == nil {
		t.Fatal("expected mapped columns")
	}

	firstFound := false
	secondFound := false

	for _, column := range firstSchema.Table.Columns {
		if column.Name == "customer_name" {
			firstFound = true
		}
	}

	for _, column := range secondSchema.Table.Columns {
		if column.Name == "display_name" {
			secondFound = true
		}
	}

	if !firstFound || !secondFound {
		t.Error("physical column name should follow Fieldname when it changes")
	}
}

// TestDialectSQLTypes verifies logical types are translated for each database.
func TestDialectSQLTypes(t *testing.T) {
	tests := []struct {
		name     string
		dialect  Dialect
		dataType DataType
		want     string
	}{
		{"SQLite integer", DialectSQLite, TypeInteger, "INTEGER"},
		{"SQLite decimal", DialectSQLite, TypeDecimal, "NUMERIC"},
		{"SQLite text", DialectSQLite, TypeText, "TEXT"},
		{"PostgreSQL integer", DialectPostgres, TypeInteger, "BIGINT"},
		{"PostgreSQL decimal", DialectPostgres, TypeDecimal, "NUMERIC"},
		{"PostgreSQL JSON", DialectPostgres, TypeJSON, "JSONB"},
		{"PostgreSQL timestamp", DialectPostgres, TypeTimestamp, "TIMESTAMPTZ"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dialect, err := NewDialect(test.dialect)
			if err != nil {
				t.Fatalf("NewDialect() returned error: %v", err)
			}

			got, err := dialect.SQLType(test.dataType)
			if err != nil {
				t.Fatalf("SQLType() returned error: %v", err)
			}

			if got != test.want {
				t.Errorf("SQLType() = %q, want %q", got, test.want)
			}
		})
	}
}

// TestDialectQuotesIdentifiers verifies identifier quoting and escaping.
func TestDialectQuotesIdentifiers(t *testing.T) {
	for _, name := range []Dialect{DialectSQLite, DialectPostgres} {
		dialect, err := NewDialect(name)
		if err != nil {
			t.Fatalf("NewDialect(%q): %v", name, err)
		}

		got, err := dialect.QuoteIdentifier(`sales"invoice`)
		if err != nil {
			t.Fatalf("QuoteIdentifier() returned error: %v", err)
		}

		if got != `"sales""invoice"` {
			t.Errorf("QuoteIdentifier() = %q, want %q", got, `"sales""invoice"`)
		}

		if _, err := dialect.QuoteIdentifier(""); err == nil {
			t.Error("QuoteIdentifier() should reject an empty identifier")
		}
	}
}

// TestPlannerCreatesNewTable verifies that a missing table produces one
// complete create-table operation and the required index operations.
func TestPlannerCreatesNewTable(t *testing.T) {
	desired := TableSchema{
		Name:    "tbl_customer",
		DocType: "Customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "name", DataType: TypeText, Nullable: false, System: true},
			{Name: "customer_name", DataType: TypeText, Nullable: true},
		},
		Indexes: []IndexSchema{
			{Name: "idx_customer_name", Columns: []string{"name"}, Unique: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, nil)
	if err != nil {
		t.Fatalf("Plan() returned error: %v", err)
	}

	if plan.DocType != "Customer" {
		t.Errorf("plan DocType = %q, want Customer", plan.DocType)
	}

	if plan.Table != "tbl_customer" {
		t.Errorf("plan Table = %q, want tbl_customer", plan.Table)
	}

	if len(plan.Operations) == 0 {
		t.Fatal("expected migration operations for a new table")
	}

	foundCreateTable := false
	foundTableDefinition := false
	foundCreateIndex := false

	for _, operation := range plan.Operations {
		switch operation.Kind {
		case OperationCreateTable:
			foundCreateTable = true
			if operation.TableDef != nil && len(operation.TableDef.Columns) == len(desired.Columns) {
				foundTableDefinition = true
			}
		case OperationCreateIndex:
			foundCreateIndex = true
		}
	}

	if !foundCreateTable {
		t.Error("expected create-table operation")
	}
	if !foundTableDefinition {
		t.Error("expected create-table operation to contain all column definitions")
	}
	if !foundCreateIndex {
		t.Error("expected create-index operation")
	}
}

// TestPlannerDetectsAddedColumn verifies that the planner identifies a
// column that exists in the desired schema but not in the database schema.
func TestPlannerDetectsAddedColumn(t *testing.T) {
	existing := &TableSchema{
		Name:    "tbl_customer",
		DocType: "Customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
		},
	}

	desired := TableSchema{
		Name:    "tbl_customer",
		DocType: "Customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "customer_name", DataType: TypeText, Nullable: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, existing)
	if err != nil {
		t.Fatalf("Plan() returned error: %v", err)
	}

	found := false
	for _, operation := range plan.Operations {
		if operation.Kind == OperationAddColumn &&
			operation.Column == "customer_name" {
			found = true
		}
	}

	if !found {
		t.Error("expected add-column operation for customer_name")
	}
}

// TestPlannerDetectsRemovedColumn verifies that removing an existing column
// is identified as a breaking migration.
func TestPlannerDetectsRemovedColumn(t *testing.T) {
	existing := &TableSchema{
		Name: "tbl_customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "f_old_field", DataType: TypeText, Nullable: true},
		},
	}

	desired := TableSchema{
		Name: "tbl_customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, existing)
	if err != nil {
		t.Fatalf("Plan() returned error: %v", err)
	}

	if !plan.Breaking {
		t.Error("removing a column should mark the migration as breaking")
	}

	found := false
	for _, operation := range plan.Operations {
		if operation.Kind == OperationDropColumn &&
			operation.Column == "f_old_field" {
			found = true
		}
	}

	if !found {
		t.Error("expected drop-column operation for f_old_field")
	}
}

func TestPlannerPreservesCustomIndexes(t *testing.T) {
	existing := &TableSchema{
		Name: "tbl_customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "name", DataType: TypeText, Nullable: false, System: true},
		},
		Indexes: []IndexSchema{
			{Name: "custom_customer_lookup", Columns: []string{"name"}},
			{Name: "idx_tbl_customer_f_old_field", Columns: []string{"name"}},
		},
	}
	desired := TableSchema{
		Name: "tbl_customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "name", DataType: TypeText, Nullable: false, System: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, existing)
	if err != nil {
		t.Fatalf("Plan() returned error: %v", err)
	}

	if len(plan.Operations) != 1 {
		t.Fatalf("operations = %d, want one stale managed-index removal", len(plan.Operations))
	}
	if plan.Operations[0].Kind != OperationDropIndex ||
		plan.Operations[0].Index != "idx_tbl_customer_f_old_field" {
		t.Fatalf("unexpected operation: %#v", plan.Operations[0])
	}
}

func TestMapperMapsUniqueFieldToUniqueIndex(t *testing.T) {
	definition := metadata.Definition{
		Name: "Company",
		Module: "Base",
		Fields: []metadata.Field{
			{Fieldname: "gstin", Label: "GSTIN", Fieldtype: "Data", Required: true, Unique: true},
		},
	}
	result, err := NewMapper().Map(definition)
	if err != nil {
		t.Fatalf("Map() error = %v", err)
	}
	found := false
	for _, index := range result.Table.Indexes {
		if len(index.Columns) == 1 && index.Columns[0] == "gstin" {
			found = true
			if !index.Unique {
				t.Fatal("GSTIN index must be unique")
			}
		}
	}
	if !found {
		t.Fatal("expected a unique index for GSTIN")
	}
}

func TestPostgresUniqueFieldIndexSQL(t *testing.T) {
	dialect, err := NewDialect(DialectPostgres)
	if err != nil {
		t.Fatalf("create PostgreSQL dialect: %v", err)
	}
	executor := NewExecutor(nil, dialect)
	query, err := executor.createIndexSQL("tbl_company", IndexSchema{
		Name: "idx_tbl_company_gstin",
		Columns: []string{"gstin"},
		Unique: true,
	})
	if err != nil {
		t.Fatalf("build unique index SQL: %v", err)
	}
	want := `CREATE UNIQUE INDEX "idx_tbl_company_gstin" ON "tbl_company" ("gstin")`
	if query != want {
		t.Fatalf("unique index SQL = %q, want %q", query, want)
	}
}
