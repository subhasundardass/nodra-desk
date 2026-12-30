package schema

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// OperationKind identifies a physical database schema change.
type OperationKind string

const (
	OperationCreateTable OperationKind = "create_table"
	OperationAddColumn   OperationKind = "add_column"
	OperationAlterColumn OperationKind = "alter_column"
	OperationDropColumn  OperationKind = "drop_column"
	OperationCreateIndex OperationKind = "create_index"
	OperationDropIndex   OperationKind = "drop_index"
)

// MigrationOperation describes one planned database schema change.
type MigrationOperation struct {
	Kind       OperationKind
	Table      string
	Column     string
	Index      string
	Definition *ColumnSchema
	TableDef   *TableSchema
	IndexDef   *IndexSchema
	Breaking   bool
	Reason     string
}

// MigrationPlan describes the changes needed to align a database
// table with its desired schema. It is a preview and is not executable
// until explicitly approved.
type MigrationPlan struct {
	// Tables lists every physical table covered by this approved migration.
	// Table remains the root DocType table for backwards compatibility.
	Tables     []TableSchema
	DocType    string
	Table      string
	Breaking   bool
	Executable bool
	Operations []MigrationOperation
}

// Planner compares desired schemas with existing database schemas.
type Planner struct{}

// NewPlanner creates a schema migration planner.
func NewPlanner() *Planner {
	return &Planner{}
}

// Plan creates a migration preview by comparing desired and existing schemas.
// A nil existing schema means the table does not currently exist.
func (p *Planner) Plan(
	desired TableSchema,
	existing *TableSchema,
) (MigrationPlan, error) {
	if desired.Name == "" {
		return MigrationPlan{}, fmt.Errorf("desired table name is required")
	}

	if err := validateTableSchema(desired); err != nil {
		return MigrationPlan{}, fmt.Errorf("invalid desired schema: %w", err)
	}

	plan := MigrationPlan{
		DocType:    desired.DocType,
		Table:      desired.Name,
		Executable: true,
	}

	if existing == nil {
		plan.Operations = append(plan.Operations, MigrationOperation{
			Kind:     OperationCreateTable,
			Table:    desired.Name,
			TableDef: tablePointer(desired),
			Reason:   "table does not exist",
		})

		for i := range desired.Indexes {
			index := desired.Indexes[i]
			plan.Operations = append(plan.Operations, MigrationOperation{
				Kind:     OperationCreateIndex,
				Table:    desired.Name,
				Index:    index.Name,
				IndexDef: indexPointer(index),
				Reason:   "index belongs to a new table",
			})
		}

		sortOperations(plan.Operations)
		return plan, nil
	}

	if existing.Name != desired.Name {
		return MigrationPlan{}, fmt.Errorf(
			"cannot compare different tables: desired %q, existing %q",
			desired.Name,
			existing.Name,
		)
	}

	if err := validateTableSchema(*existing); err != nil {
		return MigrationPlan{}, fmt.Errorf("invalid existing schema: %w", err)
	}

	existingColumns := make(map[string]ColumnSchema, len(existing.Columns))
	for _, column := range existing.Columns {
		existingColumns[column.Name] = column
	}

	desiredColumns := make(map[string]ColumnSchema, len(desired.Columns))

	for _, column := range desired.Columns {
		desiredColumns[column.Name] = column

		oldColumn, found := existingColumns[column.Name]
		if !found {
			breaking := !column.Nullable && column.Default == nil

			plan.Operations = append(plan.Operations, MigrationOperation{
				Kind:       OperationAddColumn,
				Table:      desired.Name,
				Column:     column.Name,
				Definition: columnPointer(column),
				Breaking:   breaking,
				Reason:     "column does not exist",
			})

			if breaking {
				plan.Breaking = true
			}
			continue
		}

		if !dataTypesEqual(oldColumn.DataType, column.DataType, existing.Dialect) ||
			oldColumn.Nullable != column.Nullable ||
			oldColumn.Unique != column.Unique ||
			oldColumn.PrimaryKey != column.PrimaryKey ||
			!defaultsEqual(oldColumn.Default, column.Default, existing.Dialect) {

			plan.Operations = append(plan.Operations, MigrationOperation{
				Kind:       OperationAlterColumn,
				Table:      desired.Name,
				Column:     column.Name,
				Definition: columnPointer(column),
				Breaking:   true,
				Reason:     "column definition has changed",
			})

			plan.Breaking = true
			plan.Executable = false
		}
	}

	// Removed columns require a destructive migration.
	for _, oldColumn := range existing.Columns {
		if _, found := desiredColumns[oldColumn.Name]; found {
			continue
		}

		plan.Operations = append(plan.Operations, MigrationOperation{
			Kind:     OperationDropColumn,
			Table:    desired.Name,
			Column:   oldColumn.Name,
			Breaking: true,
			Reason:   "column is no longer present in the desired schema",
		})

		plan.Breaking = true
		plan.Executable = false
	}

	indexOperations := p.planIndexes(desired, *existing)
	for i := range indexOperations {
		operation := &indexOperations[i]
		if operation.Kind == OperationCreateIndex && operation.IndexDef != nil && operation.IndexDef.Unique {
			operation.Breaking = true
			operation.Reason = "adding a unique index can reject existing duplicate values"
			plan.Breaking = true
		}
	}
	plan.Operations = append(plan.Operations, indexOperations...)

	sortOperations(plan.Operations)
	return plan, nil
}


// PlanTables plans a set of related physical tables as one atomic migration.
// The first table is the root DocType table; remaining tables are its physical
// child tables. Operations retain their own target table names.
func (p *Planner) PlanTables(desired []TableSchema, existing map[string]*TableSchema) (MigrationPlan, error) {
	if len(desired) == 0 {
		return MigrationPlan{}, fmt.Errorf("at least one desired table is required")
	}
	root := desired[0]
	combined := MigrationPlan{DocType: root.DocType, Table: root.Name, Executable: true}
	seen := make(map[string]bool, len(desired))
	for _, table := range desired {
		if table.Name == "" || seen[table.Name] {
			return MigrationPlan{}, fmt.Errorf("empty or duplicate migration table %q", table.Name)
		}
		seen[table.Name] = true
		combined.Tables = append(combined.Tables, table)
		part, err := p.Plan(table, existing[table.Name])
		if err != nil {
			return MigrationPlan{}, fmt.Errorf("plan table %q: %w", table.Name, err)
		}
		combined.Operations = append(combined.Operations, part.Operations...)
		combined.Breaking = combined.Breaking || part.Breaking
		combined.Executable = combined.Executable && part.Executable
	}
	sortOperations(combined.Operations)
	return combined, nil
}

// planIndexes compares existing and desired indexes.
func (p *Planner) planIndexes(
	desired TableSchema,
	existing TableSchema,
) []MigrationOperation {
	existingIndexes := make(map[string]IndexSchema, len(existing.Indexes))

	for _, index := range existing.Indexes {
		existingIndexes[index.Name] = index
	}

	desiredIndexes := make(map[string]IndexSchema, len(desired.Indexes))
	var operations []MigrationOperation

	for _, index := range desired.Indexes {
		desiredIndexes[index.Name] = index

		oldIndex, found := existingIndexes[index.Name]
		if !found {
			operations = append(operations, MigrationOperation{
				Kind:     OperationCreateIndex,
				Table:    desired.Name,
				Index:    index.Name,
				IndexDef: indexPointer(index),
				Reason:   "index does not exist",
			})
			continue
		}

		if oldIndex.Unique != index.Unique ||
			!stringSlicesEqual(oldIndex.Columns, index.Columns) {

			operations = append(operations, MigrationOperation{
				Kind:     OperationDropIndex,
				Table:    desired.Name,
				Index:    oldIndex.Name,
				IndexDef: indexPointer(oldIndex),
				Reason:   "existing index definition has changed",
			})

			operations = append(operations, MigrationOperation{
				Kind:     OperationCreateIndex,
				Table:    desired.Name,
				Index:    index.Name,
				IndexDef: indexPointer(index),
				Reason:   "replacement index definition",
			})
		}
	}

	for _, oldIndex := range existing.Indexes {
		if _, found := desiredIndexes[oldIndex.Name]; found {
			continue
		}
		// Only remove indexes generated by the Nodra DocType mapper.
		// Application-owned/custom indexes must remain untouched.
		if !strings.HasPrefix(oldIndex.Name, "idx_"+desired.Name+"_") {
			continue
		}

		operations = append(operations, MigrationOperation{
			Kind:     OperationDropIndex,
			Table:    desired.Name,
			Index:    oldIndex.Name,
			IndexDef: indexPointer(oldIndex),
			Reason:   "index is no longer present in the desired schema",
		})
	}

	return operations
}

// validateTableSchema checks required names and duplicate schema entries.
func validateTableSchema(table TableSchema) error {
	columns := make(map[string]struct{}, len(table.Columns))

	for _, column := range table.Columns {
		if column.Name == "" {
			return fmt.Errorf("column name is required")
		}

		if _, exists := columns[column.Name]; exists {
			return fmt.Errorf("duplicate column %q", column.Name)
		}

		columns[column.Name] = struct{}{}
	}

	indexes := make(map[string]struct{}, len(table.Indexes))

	for _, index := range table.Indexes {
		if index.Name == "" {
			return fmt.Errorf("index name is required")
		}

		if _, exists := indexes[index.Name]; exists {
			return fmt.Errorf("duplicate index %q", index.Name)
		}

		if len(index.Columns) == 0 {
			return fmt.Errorf("index %q has no columns", index.Name)
		}

		for _, column := range index.Columns {
			if _, exists := columns[column]; !exists {
				return fmt.Errorf(
					"index %q references unknown column %q",
					index.Name,
					column,
				)
			}
		}

		indexes[index.Name] = struct{}{}
	}

	return nil
}

func tablePointer(table TableSchema) *TableSchema {
	copy := table
	return &copy
}

func columnPointer(column ColumnSchema) *ColumnSchema {
	copy := column
	return &copy
}

func indexPointer(index IndexSchema) *IndexSchema {
	copy := index
	return &copy
}

// dataTypesEqual compares logical types using the physical capabilities of
// the database. SQLite stores dates, timestamps, JSON and ordinary text using
// TEXT affinity, and booleans and integers using INTEGER affinity. Those
// logical distinctions cannot produce an ALTER COLUMN operation in SQLite.
func dataTypesEqual(existing, desired DataType, dialect Dialect) bool {
	if existing == desired {
		return true
	}
	if dialect != DialectSQLite {
		return false
	}

	return sqliteAffinity(existing) == sqliteAffinity(desired)
}

func sqliteAffinity(dataType DataType) string {
	switch dataType {
	case TypeInteger, TypeBoolean:
		return "INTEGER"
	case TypeReal:
		return "REAL"
	case TypeDecimal:
		return "NUMERIC"
	case TypeDate, TypeTimestamp, TypeText, TypeJSON:
		return "TEXT"
	default:
		return string(dataType)
	}
}

// defaultsEqual compares metadata defaults with values returned by the
// database introspector. Each dialect has its own SQL literal representation.
func defaultsEqual(existing, desired any, dialect Dialect) bool {
	switch dialect {
	case DialectPostgres:
		return normalizePostgresExistingDefault(existing) ==
			normalizePostgresMetadataDefault(desired)
	default:
		return normalizeDefault(existing) == normalizeDefault(desired)
	}
}

// normalizePostgresMetadataDefault treats strings as literal metadata values.
// The schema mapper and executor quote metadata strings instead of accepting
// SQL expressions, so a value such as "now()" is still ordinary text here.
func normalizePostgresMetadataDefault(value any) string {
	switch v := value.(type) {
	case string:
		return "string:" + v
	default:
		return normalizePostgresExistingDefault(value)
	}
}

// normalizePostgresExistingDefault handles PostgreSQL's deparser output for simple
// defaults. PostgreSQL commonly appends casts to literals, for example
// 'Draft'::text, '2025-01-01'::date, or '{}'::jsonb. Only known literal casts
// are removed; expressions such as nextval(...) and now() remain expressions.
func normalizePostgresExistingDefault(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		if v {
			return "bool:true"
		}
		return "bool:false"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return normalizeDefaultNumber(fmt.Sprint(v))
	case string:
		return normalizePostgresDefaultString(v)
	default:
		return fmt.Sprintf("%T:%v", value, value)
	}
}

func normalizePostgresDefaultString(value string) string {
	value = strings.TrimSpace(value)
	for len(value) >= 2 && value[0] == '(' && value[len(value)-1] == ')' &&
		hasBalancedOuterParentheses(value) {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}

	if castAt := strings.LastIndex(value, "::"); castAt > 0 {
		literal := strings.TrimSpace(value[:castAt])
		castType := strings.ToLower(strings.TrimSpace(value[castAt+2:]))
		if isPostgresLiteralCast(castType) {
			if unquoted, ok := unquoteSQLStringLiteral(literal); ok {
				switch castType {
				case "boolean", "bool":
					switch strings.ToLower(unquoted) {
					case "true", "t", "yes", "y", "on", "1":
						return "bool:true"
					case "false", "f", "no", "n", "off", "0":
						return "bool:false"
					}
				case "smallint", "integer", "bigint", "numeric", "decimal",
					"real", "double precision":
					if number := normalizeDefaultNumber(unquoted); strings.HasPrefix(number, "number:") {
						return number
					}
				}
				return "string:" + unquoted
			}
			if strings.EqualFold(literal, "null") {
				return "null"
			}
			if (castType == "boolean" || castType == "bool") &&
				(strings.EqualFold(literal, "true") || strings.EqualFold(literal, "false")) {
				return "bool:" + strings.ToLower(literal)
			}
			if number := normalizeDefaultNumber(literal); strings.HasPrefix(number, "number:") &&
				isPostgresNumericCast(castType) {
				return number
			}
		}
	}

	if unquoted, ok := unquoteSQLStringLiteral(value); ok {
		return "string:" + unquoted
	}

	switch strings.ToUpper(value) {
	case "TRUE":
		return "bool:true"
	case "FALSE":
		return "bool:false"
	case "NULL":
		return "null"
	}
	if number := normalizeDefaultNumber(value); strings.HasPrefix(number, "number:") {
		return number
	}

	return "postgres-expression:" + value
}

func isPostgresLiteralCast(castType string) bool {
	switch castType {
	case "text", "character varying", "character", "varchar", "char",
		"date", "timestamp without time zone", "timestamp with time zone",
		"timestamptz", "json", "jsonb", "boolean", "bool",
		"smallint", "integer", "bigint", "numeric", "decimal",
		"real", "double precision":
		return true
	default:
		return false
	}
}

func isPostgresNumericCast(castType string) bool {
	switch castType {
	case "smallint", "integer", "bigint", "numeric", "decimal", "real", "double precision":
		return true
	default:
		return false
	}
}

// unquoteSQLStringLiteral decodes one complete SQL single-quoted string.
func unquoteSQLStringLiteral(value string) (string, bool) {
	if len(value) < 2 || value[0] != '\'' || value[len(value)-1] != '\'' {
		return "", false
	}
	return strings.ReplaceAll(value[1:len(value)-1], "''", "'"), true
}

func normalizeDefault(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case string:
		return normalizeDefaultString(v)
	case bool:
		if v {
			return "bool:true"
		}
		return "bool:false"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64,
		float32, float64:
		return normalizeDefaultNumber(fmt.Sprint(v))
	default:
		return fmt.Sprintf("%T:%v", value, value)
	}
}

func normalizeDefaultString(value string) string {
	value = strings.TrimSpace(value)
	for len(value) >= 2 && value[0] == '(' && value[len(value)-1] == ')' &&
		hasBalancedOuterParentheses(value) {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}

	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return "string:" + strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		return "string:" + strings.ReplaceAll(value[1:len(value)-1], "\"\"", "\"")
	}

	switch strings.ToUpper(value) {
	case "TRUE":
		return "bool:true"
	case "FALSE":
		return "bool:false"
	case "NULL":
		return "null"
	}

	if number := normalizeDefaultNumber(value); strings.HasPrefix(number, "number:") {
		return number
	}

	return "string:" + value
}

func normalizeDefaultNumber(value string) string {
	number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return ""
	}
	return "number:" + strconv.FormatFloat(number, 'g', -1, 64)
}

func hasBalancedOuterParentheses(value string) bool {
	depth := 0
	inSingleQuote := false
	for index, character := range value {
		if character == '\'' {
			if inSingleQuote && index+1 < len(value) && value[index+1] == '\'' {
				continue
			}
			inSingleQuote = !inSingleQuote
		}
		if inSingleQuote {
			continue
		}
		switch character {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && index != len(value)-1 {
				return false
			}
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0 && !inSingleQuote
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// sortOperations keeps operations in a predictable execution order.
func sortOperations(operations []MigrationOperation) {
	sort.SliceStable(operations, func(i, j int) bool {
		a, b := operations[i], operations[j]

		if operationOrder(a.Kind) != operationOrder(b.Kind) {
			return operationOrder(a.Kind) < operationOrder(b.Kind)
		}

		if a.Column != b.Column {
			return a.Column < b.Column
		}

		return a.Index < b.Index
	})
}
