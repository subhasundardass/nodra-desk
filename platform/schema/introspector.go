package schema

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
)

// DatabaseIntrospector reads the physical database schema.
type DatabaseIntrospector interface {
	InspectTable(ctx context.Context, tableName string) (TableSchema, error)
	TableExists(ctx context.Context, tableName string) (bool, error)
}

// SQLIntrospector implements schema inspection using database/sql.
type SQLIntrospector struct {
	db      *sql.DB
	dialect SQLDialect
}

// NewIntrospector creates a database schema introspector.
func NewIntrospector(db *sql.DB, dialect SQLDialect) (*SQLIntrospector, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is required")
	}
	if dialect == nil {
		return nil, fmt.Errorf("database dialect is required")
	}

	return &SQLIntrospector{
		db:      db,
		dialect: dialect,
	}, nil
}

// TableExists checks whether a physical table exists.
func (i *SQLIntrospector) TableExists(
	ctx context.Context,
	tableName string,
) (bool, error) {
	if tableName == "" {
		return false, fmt.Errorf("table name is required")
	}

	switch i.dialect.Name() {
	case DialectSQLite:
		var count int

		err := i.db.QueryRowContext(
			ctx,
			`SELECT COUNT(*)
			 FROM sqlite_master
			 WHERE type = 'table' AND name = ?`,
			tableName,
		).Scan(&count)
		if err != nil {
			return false, fmt.Errorf("check SQLite table existence: %w", err)
		}

		return count > 0, nil

	case DialectPostgres:
		var exists bool

		err := i.db.QueryRowContext(
			ctx,
			`SELECT EXISTS (
				SELECT 1
				FROM information_schema.tables
				WHERE table_schema = current_schema()
				  AND table_name = $1
				  AND table_type = 'BASE TABLE'
			)`,
			tableName,
		).Scan(&exists)
		if err != nil {
			return false, fmt.Errorf("check PostgreSQL table existence: %w", err)
		}

		return exists, nil

	default:
		return false, fmt.Errorf(
			"unsupported database dialect %q",
			i.dialect.Name(),
		)
	}
}

// InspectTable reads columns and indexes from an existing table.
func (i *SQLIntrospector) InspectTable(
	ctx context.Context,
	tableName string,
) (TableSchema, error) {
	exists, err := i.TableExists(ctx, tableName)
	if err != nil {
		return TableSchema{}, err
	}
	if !exists {
		return TableSchema{}, fmt.Errorf("table %q does not exist", tableName)
	}

	switch i.dialect.Name() {
	case DialectSQLite:
		return i.inspectSQLiteTable(ctx, tableName)

	case DialectPostgres:
		return i.inspectPostgresTable(ctx, tableName)

	default:
		return TableSchema{}, fmt.Errorf(
			"unsupported database dialect %q",
			i.dialect.Name(),
		)
	}
}

// inspectSQLiteTable reads SQLite table columns and indexes.
func (i *SQLIntrospector) inspectSQLiteTable(
	ctx context.Context,
	tableName string,
) (TableSchema, error) {
	quoted, err := i.dialect.QuoteIdentifier(tableName)
	if err != nil {
		return TableSchema{}, err
	}

	result := TableSchema{Name: tableName, Dialect: i.dialect.Name()}

	rows, err := i.db.QueryContext(
		ctx,
		"PRAGMA table_info("+quoted+")",
	)
	if err != nil {
		return TableSchema{}, fmt.Errorf("inspect SQLite columns: %w", err)
	}

	for rows.Next() {
		var (
			cid          int
			name         string
			columnType   string
			notNull      int
			defaultValue sql.NullString
			primaryKey   int
		)

		if err := rows.Scan(
			&cid,
			&name,
			&columnType,
			&notNull,
			&defaultValue,
			&primaryKey,
		); err != nil {
			rows.Close()
			return TableSchema{}, fmt.Errorf("scan SQLite column: %w", err)
		}

		result.Columns = append(result.Columns, ColumnSchema{
			Name:       name,
			DataType:   normalizeSQLType(columnType),
			Nullable:   notNull == 0 && primaryKey == 0,
			PrimaryKey: primaryKey > 0,
			Default:    defaultValueValue(defaultValue),
			System:     isSystemColumn(name),
		})
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return TableSchema{}, fmt.Errorf("iterate SQLite columns: %w", err)
	}

	if err := rows.Close(); err != nil {
		return TableSchema{}, fmt.Errorf("close SQLite column rows: %w", err)
	}

	type sqliteIndex struct {
		name   string
		unique bool
	}

	indexRows, err := i.db.QueryContext(
		ctx,
		"PRAGMA index_list("+quoted+")",
	)
	if err != nil {
		return TableSchema{}, fmt.Errorf("inspect SQLite indexes: %w", err)
	}

	// Collect index names first and close the result set before inspecting
	// individual indexes. This is required when the SQLite pool has one
	// connection (the framework default), otherwise the nested query waits
	// forever for the connection held by indexRows.
	indexes := make([]sqliteIndex, 0)
	for indexRows.Next() {
		var (
			sequence int
			name     string
			unique   int
			origin   string
			partial  int
		)

		if err := indexRows.Scan(
			&sequence,
			&name,
			&unique,
			&origin,
			&partial,
		); err != nil {
			indexRows.Close()
			return TableSchema{}, fmt.Errorf("scan SQLite index: %w", err)
		}

		// Only standalone indexes are managed by DocType metadata.
		// Constraint-backed indexes are owned by primary/unique constraints.
		if partial != 0 || origin != "c" {
			continue
		}

		indexes = append(indexes, sqliteIndex{name: name, unique: unique > 0})
	}

	if err := indexRows.Err(); err != nil {
		indexRows.Close()
		return TableSchema{}, fmt.Errorf("iterate SQLite indexes: %w", err)
	}

	if err := indexRows.Close(); err != nil {
		return TableSchema{}, fmt.Errorf("close SQLite index rows: %w", err)
	}

	for _, item := range indexes {
		index, err := i.inspectSQLiteIndex(ctx, item.name, item.unique)
		if err != nil {
			return TableSchema{}, err
		}
		result.Indexes = append(result.Indexes, index)
	}

	return result, nil
}

// inspectSQLiteIndex reads the columns belonging to one SQLite index.
func (i *SQLIntrospector) inspectSQLiteIndex(
	ctx context.Context,
	indexName string,
	unique bool,
) (IndexSchema, error) {
	quoted, err := i.dialect.QuoteIdentifier(indexName)
	if err != nil {
		return IndexSchema{}, err
	}

	rows, err := i.db.QueryContext(
		ctx,
		"PRAGMA index_info("+quoted+")",
	)
	if err != nil {
		return IndexSchema{}, fmt.Errorf(
			"inspect SQLite index %q: %w",
			indexName,
			err,
		)
	}
	defer rows.Close()

	index := IndexSchema{
		Name:   indexName,
		Unique: unique,
	}

	for rows.Next() {
		var (
			sequence int
			cid      int
			name     sql.NullString
		)

		if err := rows.Scan(&sequence, &cid, &name); err != nil {
			return IndexSchema{}, fmt.Errorf(
				"scan SQLite index column: %w",
				err,
			)
		}

		// A NULL name represents an expression index.
		if !name.Valid {
			return IndexSchema{}, fmt.Errorf(
				"SQLite expression index %q is not supported",
				indexName,
			)
		}

		index.Columns = append(index.Columns, name.String)
	}

	if err := rows.Err(); err != nil {
		return IndexSchema{}, fmt.Errorf(
			"iterate SQLite index columns: %w",
			err,
		)
	}

	return index, nil
}

// inspectPostgresTable reads PostgreSQL table columns and indexes
// from the current schema.
func (i *SQLIntrospector) inspectPostgresTable(
	ctx context.Context,
	tableName string,
) (TableSchema, error) {
	result := TableSchema{Name: tableName, Dialect: i.dialect.Name()}

	rows, err := i.db.QueryContext(
		ctx,
		`SELECT
			c.column_name,
			c.data_type,
			c.udt_name,
			c.is_nullable,
			c.column_default,
			CASE WHEN pk.column_name IS NOT NULL THEN TRUE ELSE FALSE END
		FROM information_schema.columns c
		LEFT JOIN (
			SELECT ku.column_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku
			  ON tc.constraint_name = ku.constraint_name
			 AND tc.table_schema = ku.table_schema
			 AND tc.table_name = ku.table_name
			WHERE tc.constraint_type = 'PRIMARY KEY'
			  AND tc.table_schema = current_schema()
			  AND tc.table_name = $1
		) pk ON pk.column_name = c.column_name
		WHERE c.table_schema = current_schema()
		  AND c.table_name = $1
		ORDER BY c.ordinal_position`,
		tableName,
	)
	if err != nil {
		return TableSchema{}, fmt.Errorf(
			"inspect PostgreSQL columns: %w",
			err,
		)
	}

	for rows.Next() {
		var (
			name         string
			dataType     string
			udtName      string
			nullable     string
			defaultValue sql.NullString
			primaryKey   bool
		)

		if err := rows.Scan(
			&name,
			&dataType,
			&udtName,
			&nullable,
			&defaultValue,
			&primaryKey,
		); err != nil {
			rows.Close()
			return TableSchema{}, fmt.Errorf(
				"scan PostgreSQL column: %w",
				err,
			)
		}

		result.Columns = append(result.Columns, ColumnSchema{
			Name:       name,
			DataType:   normalizePostgresType(dataType, udtName),
			Nullable:   nullable == "YES",
			PrimaryKey: primaryKey,
			Default:    defaultValueValue(defaultValue),
			System:     isSystemColumn(name),
		})
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return TableSchema{}, fmt.Errorf(
			"iterate PostgreSQL columns: %w",
			err,
		)
	}

	if err := rows.Close(); err != nil {
		return TableSchema{}, fmt.Errorf(
			"close PostgreSQL column rows: %w",
			err,
		)
	}

	indexRows, err := i.db.QueryContext(
		ctx,
		`SELECT
			i.relname,
			ix.indisunique,
			a.attname
		FROM pg_class t
		JOIN pg_namespace n ON n.oid = t.relnamespace
		JOIN pg_index ix ON ix.indrelid = t.oid
		JOIN pg_class i ON i.oid = ix.indexrelid
		LEFT JOIN LATERAL unnest(ix.indkey) WITH ORDINALITY AS k(attnum, ord)
			ON k.ord <= ix.indnkeyatts
		LEFT JOIN pg_attribute a
			ON a.attrelid = t.oid AND a.attnum = k.attnum
		WHERE n.nspname = current_schema()
		  AND t.relname = $1
		  AND ix.indpred IS NULL
		  AND ix.indexprs IS NULL
		  AND NOT EXISTS (
			SELECT 1
			FROM pg_constraint con
			WHERE con.conindid = ix.indexrelid
		  )
		ORDER BY i.relname, k.ord`,
		tableName,
	)
	if err != nil {
		return TableSchema{}, fmt.Errorf(
			"inspect PostgreSQL indexes: %w",
			err,
		)
	}
	defer indexRows.Close()

	indexMap := make(map[string]*IndexSchema)

	for indexRows.Next() {
		var (
			name   string
			unique bool
			column sql.NullString
		)

		if err := indexRows.Scan(&name, &unique, &column); err != nil {
			return TableSchema{}, fmt.Errorf(
				"scan PostgreSQL index: %w",
				err,
			)
		}

		index, ok := indexMap[name]
		if !ok {
			index = &IndexSchema{
				Name:   name,
				Unique: unique,
			}
			indexMap[name] = index
		}

		if column.Valid {
			index.Columns = append(index.Columns, column.String)
		}
	}

	if err := indexRows.Err(); err != nil {
		return TableSchema{}, fmt.Errorf(
			"iterate PostgreSQL indexes: %w",
			err,
		)
	}

	indexNames := make([]string, 0, len(indexMap))
	for name := range indexMap {
		indexNames = append(indexNames, name)
	}
	sort.Strings(indexNames)

	for _, name := range indexNames {
		result.Indexes = append(result.Indexes, *indexMap[name])
	}

	return result, nil
}

// normalizeSQLType maps common SQL types to framework data types.
func normalizeSQLType(sqlType string) DataType {
	value := strings.ToUpper(strings.TrimSpace(sqlType))

	switch {
	case strings.Contains(value, "INT"):
		return TypeInteger

	case strings.Contains(value, "REAL"),
		strings.Contains(value, "FLOAT"),
		strings.Contains(value, "DOUBLE"):
		return TypeReal

	case strings.Contains(value, "NUMERIC"),
		strings.Contains(value, "DECIMAL"):
		return TypeDecimal

	case strings.Contains(value, "BOOL"):
		return TypeBoolean

	case strings.Contains(value, "DATE") && !strings.Contains(value, "TIME"):
		return TypeDate

	case strings.Contains(value, "TIME"):
		return TypeTimestamp

	case strings.Contains(value, "JSON"):
		return TypeJSON

	default:
		return TypeText
	}
}

// normalizePostgresType maps PostgreSQL types using their native UDT names.
func normalizePostgresType(dataType, udtName string) DataType {
	switch strings.ToLower(udtName) {
	case "int2", "int4", "int8":
		return TypeInteger

	case "float4", "float8":
		return TypeReal

	case "numeric":
		return TypeDecimal

	case "bool":
		return TypeBoolean

	case "date":
		return TypeDate

	case "timestamp", "timestamptz":
		return TypeTimestamp

	case "json", "jsonb":
		return TypeJSON
	}

	return normalizeSQLType(dataType)
}

// defaultValueValue returns a database default when one exists.
func defaultValueValue(value sql.NullString) any {
	if !value.Valid {
		return nil
	}

	return value.String
}

// isSystemColumn identifies framework-managed physical columns.
func isSystemColumn(name string) bool {
	switch name {
	case systemIDColumn,
		systemNameColumn,
		systemOwnerColumn,
		systemCreatedAtColumn,
		systemUpdatedAtColumn,
		systemRevisionColumn,
		systemDocStatusColumn:
		return true

	default:
		return false
	}
}
