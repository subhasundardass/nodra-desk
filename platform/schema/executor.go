package schema

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Executor applies approved schema migration operations using database
// transactions and the configured SQL dialect.
type Executor struct {
	db      *sql.DB
	dialect SQLDialect
}

// NewExecutor creates an executor for the supplied database and dialect.
func NewExecutor(db *sql.DB, dialect SQLDialect) *Executor {
	return &Executor{
		db:      db,
		dialect: dialect,
	}
}

// Execute validates approval and the migration plan before applying
// supported schema operations inside a database transaction.
func (e *Executor) Execute(
	ctx context.Context,
	plan MigrationPlan,
	approved bool,
	allowBreaking bool,
) error {
	if e.db == nil {
		return fmt.Errorf("schema executor: database is nil")
	}
	if e.dialect == nil {
		return fmt.Errorf("schema executor: dialect is nil")
	}
	if !approved {
		return fmt.Errorf("schema migration requires explicit approval")
	}
	if plan.Breaking && !allowBreaking {
		return fmt.Errorf("breaking schema migration requires explicit approval")
	}
	if plan.Table == "" {
		return fmt.Errorf("schema migration has no table name")
	}

	if len(plan.Operations) == 0 {
		return nil
	}

	// Validate every operation before opening the transaction. Older plans
	// contain only the root table; multi-table plans explicitly declare all
	// tables they are allowed to modify.
	allowedTables := make(map[string]bool, len(plan.Tables)+1)
	if len(plan.Tables) == 0 {
		allowedTables[plan.Table] = true
	}
	for _, table := range plan.Tables {
		if table.Name == "" || allowedTables[table.Name] {
			return fmt.Errorf("migration contains an empty or duplicate table %q", table.Name)
		}
		allowedTables[table.Name] = true
	}
	if !allowedTables[plan.Table] {
		return fmt.Errorf("root migration table %q is not declared", plan.Table)
	}
	for _, operation := range plan.Operations {
		if !allowedTables[operation.Table] {
			return fmt.Errorf("operation table %q is not declared in migration", operation.Table)
		}

		if err := e.validateOperation(operation); err != nil {
			return fmt.Errorf(
				"invalid schema operation %q: %w",
				operation.Kind,
				err,
			)
		}
	}

	operations := append([]MigrationOperation(nil), plan.Operations...)

	sort.SliceStable(operations, func(i, j int) bool {
		return operationOrder(operations[i].Kind) <
			operationOrder(operations[j].Kind)
	})

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin schema migration: %w", err)
	}
	defer tx.Rollback()

	for _, operation := range operations {
		if err := e.executeOperation(ctx, tx, operation); err != nil {
			return fmt.Errorf(
				"execute schema operation %q on table %q: %w",
				operation.Kind,
				operation.Table,
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema migration: %w", err)
	}

	return nil
}

// validateOperation rejects malformed and unsupported operations before
// any database changes are attempted.
func (e *Executor) validateOperation(
	operation MigrationOperation,
) error {
	switch operation.Kind {
	case OperationCreateTable:
		if operation.TableDef == nil {
			return fmt.Errorf("create-table operation has no table definition")
		}
		if operation.TableDef.Name != operation.Table {
			return fmt.Errorf("create-table definition name does not match operation table")
		}

	case OperationAddColumn:
		if operation.Definition == nil {
			return fmt.Errorf("add-column operation has no column definition")
		}

	case OperationCreateIndex:
		if operation.IndexDef == nil {
			return fmt.Errorf("create-index operation has no index definition")
		}
		if len(operation.IndexDef.Columns) == 0 {
			return fmt.Errorf("index %q has no columns", operation.IndexDef.Name)
		}

	case OperationDropIndex:
		if operation.Index == "" {
			return fmt.Errorf("drop-index operation has no index name")
		}

	case OperationAlterColumn:
		return fmt.Errorf("alter-column operation is not supported yet")

	case OperationDropColumn:
		return fmt.Errorf("drop-column operation is not supported yet")

	default:
		return fmt.Errorf("unsupported migration operation: %q", operation.Kind)
	}

	return nil
}

// executeOperation translates one migration operation into dialect-aware SQL.
func (e *Executor) executeOperation(
	ctx context.Context,
	tx *sql.Tx,
	operation MigrationOperation,
) error {
	table, err := e.dialect.QuoteIdentifier(operation.Table)
	if err != nil {
		return err
	}

	var query string

	switch operation.Kind {
	case OperationCreateTable:
		query, err = e.createTableSQL(table, *operation.TableDef)

	case OperationAddColumn:
		query, err = e.addColumnSQL(table, *operation.Definition)

	case OperationCreateIndex:
		query, err = e.createIndexSQL(operation.Table, *operation.IndexDef)

	case OperationDropIndex:
		query, err = e.dropIndexSQL(operation.Index)

	default:
		return fmt.Errorf("unsupported migration operation: %q", operation.Kind)
	}

	if err != nil {
		return err
	}

	if query == "" {
		return nil
	}

	if _, err := tx.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("execute SQL: %w", err)
	}

	return nil
}

// createTableSQL creates a complete new DocType table in one statement.
// Creating all columns together also supports required fields on SQLite,
// where adding a NOT NULL column without a default is not permitted.
func (e *Executor) createTableSQL(table string, schema TableSchema) (string, error) {
	definitions := make([]string, 0, len(schema.Columns))
	for _, column := range schema.Columns {
		name, err := e.dialect.QuoteIdentifier(column.Name)
		if err != nil {
			return "", err
		}

		if column.Name == "id" && column.PrimaryKey {
			switch e.dialect.Name() {
			case DialectSQLite:
				definitions = append(definitions, name+" INTEGER PRIMARY KEY")
			case DialectPostgres:
				definitions = append(definitions, name+" BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY")
			default:
				return "", fmt.Errorf("unsupported SQL dialect: %q", e.dialect.Name())
			}
			continue
		}

		sqlType, err := e.dialect.SQLType(column.DataType)
		if err != nil {
			return "", err
		}
		definition := name + " " + sqlType
		if !column.Nullable {
			definition += " NOT NULL"
		}
		if column.Unique {
			definition += " UNIQUE"
		}
		if column.PrimaryKey {
			definition += " PRIMARY KEY"
		}
		if column.Default != nil {
			value, err := formatDefault(column.Default)
			if err != nil {
				return "", fmt.Errorf("column %q default: %w", column.Name, err)
			}
			definition += " DEFAULT " + value
		}
		definitions = append(definitions, definition)
	}

	if len(definitions) == 0 {
		return "", fmt.Errorf("table %q has no column definitions", schema.Name)
	}
	return fmt.Sprintf("CREATE TABLE %s (%s)", table, strings.Join(definitions, ", ")), nil
}

// addColumnSQL creates one column using the configured dialect.
func (e *Executor) addColumnSQL(
	table string,
	column ColumnSchema,
) (string, error) {
	// The primary key is created by createTableSQL.
	if column.Name == "id" {
		return "", nil
	}

	name, err := e.dialect.QuoteIdentifier(column.Name)
	if err != nil {
		return "", err
	}

	sqlType, err := e.dialect.SQLType(column.DataType)
	if err != nil {
		return "", err
	}

	var definition strings.Builder

	fmt.Fprintf(
		&definition,
		"ALTER TABLE %s ADD COLUMN %s %s",
		table,
		name,
		sqlType,
	)

	if !column.Nullable {
		definition.WriteString(" NOT NULL")
	}

	if column.Unique {
		definition.WriteString(" UNIQUE")
	}

	if column.PrimaryKey {
		definition.WriteString(" PRIMARY KEY")
	}

	if column.Default != nil {
		value, err := formatDefault(column.Default)
		if err != nil {
			return "", fmt.Errorf(
				"column %q default: %w",
				column.Name,
				err,
			)
		}

		definition.WriteString(" DEFAULT ")
		definition.WriteString(value)
	}

	return definition.String(), nil
}

// createIndexSQL creates an index after validating its identifiers.
func (e *Executor) createIndexSQL(
	tableName string,
	index IndexSchema,
) (string, error) {
	table, err := e.dialect.QuoteIdentifier(tableName)
	if err != nil {
		return "", err
	}

	indexName, err := e.dialect.QuoteIdentifier(index.Name)
	if err != nil {
		return "", err
	}

	if len(index.Columns) == 0 {
		return "", fmt.Errorf("index %q has no columns", index.Name)
	}

	columns := make([]string, 0, len(index.Columns))

	for _, column := range index.Columns {
		quoted, err := e.dialect.QuoteIdentifier(column)
		if err != nil {
			return "", err
		}

		columns = append(columns, quoted)
	}

	unique := ""
	if index.Unique {
		unique = "UNIQUE "
	}

	return fmt.Sprintf(
		"CREATE %sINDEX %s ON %s (%s)",
		unique,
		indexName,
		table,
		strings.Join(columns, ", "),
	), nil
}

// dropIndexSQL removes an index by its physical name.
func (e *Executor) dropIndexSQL(indexName string) (string, error) {
	name, err := e.dialect.QuoteIdentifier(indexName)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("DROP INDEX %s", name), nil
}

// formatDefault converts supported Go values into safe SQL literals.
func formatDefault(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return "'" + strings.ReplaceAll(v, "'", "''") + "'", nil

	case bool:
		if v {
			return "TRUE", nil
		}
		return "FALSE", nil

	case int:
		return strconv.Itoa(v), nil

	case int8, int16, int32, int64:
		return fmt.Sprint(v), nil

	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(v), nil

	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 64), nil

	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), nil

	default:
		return "", fmt.Errorf("unsupported default value type %T", value)
	}
}

// operationOrder ensures table creation and column changes happen before
// index creation.
func operationOrder(kind OperationKind) int {
	switch kind {
	case OperationCreateTable:
		return 0
	case OperationDropIndex:
		return 1
	case OperationAddColumn:
		return 2
	case OperationCreateIndex:
		return 3
	default:
		return 99
	}
}
