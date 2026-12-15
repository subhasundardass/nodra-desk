package schema

import (
	"strings"
	"testing"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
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
				FieldID:   "fld_customer",
				Fieldname: "customer",
				Label:     "Customer",
				Fieldtype: "Link",
				Options:   "Customer",
			},
			{
				FieldID:   "fld_amount",
				Fieldname: "grand_total",
				Label:     "Grand Total",
				Fieldtype: "Currency",
				Required:  true,
			},
			{
				FieldID:   "fld_posting_date",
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

	// Verify stable FieldID-based physical column names.
	expectedColumns := map[string]DataType{
		"f_fld_customer":     TypeText,
		"f_fld_amount":       TypeDecimal,
		"f_fld_posting_date": TypeDate,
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

	if columns["f_fld_amount"].Nullable {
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

func TestTableNameSeparatesSystemAndApplicationTables(t *testing.T) {
	tests := map[string]string{
		"NameSeries":       "naming_series",
		"Name Series":      "naming_series",
		"name-series":      "naming_series",
		"NamingSeries":     "naming_series",
		"Naming Series":    "naming_series",
		"ReportDefinition": "report_definition",
		"ReportDefination": "report_definition",
		"Customer":         "tbl_customer",
	}
	for docType, want := range tests {
		if got := TableName(docType); got != want {
			t.Errorf("TableName(%q) = %q, want %q", docType, got, want)
		}
	}
}

func TestMapperDoesNotCreateDuplicateIndexes(t *testing.T) {
	definition := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				FieldID:          "fld_customer",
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
		if len(index.Columns) == 1 && index.Columns[0] == "f_fld_customer" {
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
				FieldID:   "fld_items",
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

	if relation.FieldID != "fld_items" {
		t.Errorf("FieldID = %q, want fld_items", relation.FieldID)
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

	// Table fields must not become scalar columns.
	for _, column := range result.Table.Columns {
		if column.FieldID == "fld_items" {
			t.Error("Table field should not become a scalar column")
		}
	}
}

func TestMapperRejectsUnsupportedFieldType(t *testing.T) {
	definition := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				FieldID:   "fld_unknown",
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

// TestMapperUsesFieldID verifies that changing a field's display name does
// not change its physical database column name.
func TestMapperUsesFieldID(t *testing.T) {
	mapper := NewMapper()

	first := metadata.Definition{
		Name:       "Customer",
		Module:     "CRM",
		NamingRule: "hash",
		Fields: []metadata.Field{
			{
				FieldID:   "fld_001",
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
				FieldID:   "fld_001",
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
		if column.Name == "f_fld_001" {
			firstFound = true
		}
	}

	for _, column := range secondSchema.Table.Columns {
		if column.Name == "f_fld_001" {
			secondFound = true
		}
	}

	if !firstFound || !secondFound {
		t.Error("physical column name should remain stable when Fieldname changes")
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

// TestPlannerCreatesNewTable verifies that a missing table produces a
// create-table operation and the required column and index operations.
func TestPlannerCreatesNewTable(t *testing.T) {
	desired := TableSchema{
		Name:    "tbl_customer",
		DocType: "Customer",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true, System: true},
			{Name: "name", DataType: TypeText, Nullable: false, System: true},
			{Name: "f_fld_001", FieldID: "fld_001", DataType: TypeText, Nullable: true},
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
	foundAddColumn := false
	foundCreateIndex := false

	for _, operation := range plan.Operations {
		switch operation.Kind {
		case OperationCreateTable:
			foundCreateTable = true
		case OperationAddColumn:
			foundAddColumn = true
		case OperationCreateIndex:
			foundCreateIndex = true
		}
	}

	if !foundCreateTable {
		t.Error("expected create-table operation")
	}
	if foundAddColumn {
		t.Error("new tables should be created with all columns in one operation")
	}
	for _, operation := range plan.Operations {
		if operation.Kind == OperationCreateTable && operation.TableDef == nil {
			t.Error("create-table operation should carry the complete table definition")
		}
	}
	if !foundCreateIndex {
		t.Error("expected create-index operation")
	}
}

// TestPlannerDetectsAddedColumn verifies that the planner identifies a
// column that exists in the desired schema but not in the database schema.
func TestCreateTableSQLIncludesAllRequiredColumns(t *testing.T) {
	definition := TableSchema{
		Name: "tbl_invoice",
		Columns: []ColumnSchema{
			{Name: "id", DataType: TypeInteger, PrimaryKey: true},
			{Name: "name", DataType: TypeText, Nullable: false},
			{Name: "created_at", DataType: TypeTimestamp, Nullable: false},
			{Name: "revision", DataType: TypeInteger, Nullable: false, Default: 1},
			{Name: "f_total", DataType: TypeDecimal, Nullable: true},
		},
	}
	for _, dialectName := range []Dialect{DialectSQLite, DialectPostgres} {
		dialect, err := NewDialect(dialectName)
		if err != nil {
			t.Fatalf("create %s dialect: %v", dialectName, err)
		}
		executor := NewExecutor(nil, dialect)
		table, err := dialect.QuoteIdentifier(definition.Name)
		if err != nil {
			t.Fatal(err)
		}
		query, err := executor.createTableSQL(table, definition)
		if err != nil {
			t.Fatalf("%s create table SQL: %v", dialectName, err)
		}
		for _, expected := range []string{"id", "name", "created_at", "revision", "f_total", "NOT NULL", "DEFAULT 1"} {
			if !strings.Contains(query, expected) {
				t.Errorf("%s DDL missing %q: %s", dialectName, expected, query)
			}
		}
		if strings.Contains(query, "ALTER TABLE") {
			t.Errorf("%s DDL should create all columns in one statement: %s", dialectName, query)
		}
	}
}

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
			{Name: "f_fld_001", FieldID: "fld_001", DataType: TypeText, Nullable: true},
		},
	}

	plan, err := NewPlanner().Plan(desired, existing)
	if err != nil {
		t.Fatalf("Plan() returned error: %v", err)
	}

	found := false
	for _, operation := range plan.Operations {
		if operation.Kind == OperationAddColumn &&
			operation.Column == "f_fld_001" {
			found = true
		}
	}

	if !found {
		t.Error("expected add-column operation for f_fld_001")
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
